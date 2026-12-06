// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func syntheticWorkspace(t *testing.T) {
	t.Helper()
	savedCtx, savedPages, savedStyles, savedOverlay := ctx, pages, tview.Styles, overlayName
	t.Cleanup(func() {
		ctx, pages, tview.Styles, overlayName = savedCtx, savedPages, savedStyles, savedOverlay
		chatChoices = nil
	})
	overlayName = ""
	ctx = &AppContext{SessionManager: &messages.SessionManager{CommandChannel: make(chan messages.Command, 10)}}
	setupUI()
	LoadShortcuts()
	ctx.AllChats = []*messages.Conversation{
		{JID: "synthetic@s.whatsapp.net", Name: "İpek", Preview: "Yarın görüşürüz", Unread: 2, LastMsgTime: time.Now().Unix()},
		{JID: "synthetic@g.us", Name: "Çalışma grubu", Preview: "Merhaba 👋", LastMsgTime: time.Now().Unix()},
	}
	RenderChatTable()
}

func screenText(s tcell.SimulationScreen) string {
	cells, w, _ := s.GetContents()
	var b strings.Builder
	for i, c := range cells {
		if len(c.Runes) > 0 {
			b.WriteRune(c.Runes[0])
		} else {
			b.WriteByte(' ')
		}
		if w > 0 && (i+1)%w == 0 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func TestResponsiveWorkspace(t *testing.T) {
	syntheticWorkspace(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	for _, size := range [][2]int{{120, 32}, {60, 18}, {30, 8}, {12, 3}, {1, 1}, {100, 24}} {
		screen.SetSize(size[0], size[1])
		ctx.Workspace.SetRect(0, 0, size[0], size[1])
		ctx.App.SetFocus(ctx.ChatTable)
		screen.Clear()
		ctx.Workspace.Draw(screen)
		screen.Show()
		if size[0] == 120 || size[0] == 60 {
			t.Logf("Chats at %dx%d:\n%s", size[0], size[1], screenText(screen))
		}
		if size[0] >= 30 && !strings.Contains(screenText(screen), "Chats") {
			t.Fatalf("chats missing at %v: %s", size, screenText(screen))
		}
		ctx.App.SetFocus(ctx.TextInput)
		screen.Clear()
		ctx.Workspace.Draw(screen)
		screen.Show()
		if size[0] == 120 || size[0] == 60 {
			t.Logf("Messages at %dx%d:\n%s", size[0], size[1], screenText(screen))
		}
		if size[0] >= 30 && !strings.Contains(screenText(screen), "Messages") {
			t.Fatalf("message pane missing at %v", size)
		}
		if size[0] == 60 && strings.Contains(screenText(screen), "Çalışma grubu") {
			t.Fatal("narrow message pane still shows sidebar")
		}
	}
}

func TestSidebarSearchPreservesDraft(t *testing.T) {
	syntheticWorkspace(t)
	ctx.CurrentReceiver = messages.Chat{Id: "synthetic@s.whatsapp.net"}
	ctx.TextInput.SetText("taslak")
	handleFindChat(nil)
	ctx.SearchInput.SetText("çalışma")
	if ctx.ChatTable.GetRowCount() != 1 {
		t.Fatal("Turkish group search did not filter")
	}
	openSelectedChat()
	if ctx.CurrentReceiver.Id != "synthetic@g.us" {
		t.Fatal("search did not open group")
	}
	SetDisplayedChat(messages.Chat{Id: "synthetic@s.whatsapp.net"})
	if ctx.TextInput.GetText() != "taslak" {
		t.Fatal("search discarded draft")
	}
}

func TestSyntheticApplicationLifecycle(t *testing.T) {
	syntheticWorkspace(t)
	app := ctx.App
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	finished := make(chan error, 1)
	stopRequested := false
	go func() { finished <- app.Run() }()
	t.Cleanup(func() {
		if !stopRequested {
			app.QueueUpdate(func() { app.Stop() })
		}
		select {
		case err := <-finished:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(2 * time.Second):
			t.Error("TUI did not shut down")
		}
	})
	app.QueueUpdateDraw(func() {
		ctx.TextInput.SetText("sentetik taslak")
		globalKeys(tcell.NewEventKey(tcell.KeyCtrlJ, 0, tcell.ModNone))
	})
	screen.SetSize(48, 12)
	app.QueueEvent(tcell.NewEventResize(48, 12))
	active := false
	app.QueueUpdateDraw(func() {
		active = ctx.MultilineActive
		globalKeys(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	})
	if !active {
		t.Fatal("multiline editor failed in live event loop")
	}
	stopRequested = true
	app.QueueUpdate(func() { globalKeys(tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModNone)) })
}

func TestKeyboardNavigationAndTyping(t *testing.T) {
	syntheticWorkspace(t)
	for _, key := range []tcell.Key{tcell.KeyTab, tcell.KeyTab, tcell.KeyTab} {
		globalKeys(tcell.NewEventKey(key, 0, tcell.ModNone))
	}
	if !ctx.TextInput.HasFocus() {
		t.Fatal("Tab cycle did not return to input")
	}
	globalKeys(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone))
	if !ctx.TextView.HasFocus() {
		t.Fatal("Shift+Tab did not select messages")
	}
	ctx.App.SetFocus(ctx.TextInput)
	for _, r := range "rdsjığü" {
		ev := tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)
		if globalKeys(ev) != ev {
			t.Fatalf("typing %c triggered navigation", r)
		}
	}
	if len(ctx.SessionManager.CommandChannel) != 0 {
		t.Fatal("typing dispatched a command")
	}
	ctx.App.SetFocus(ctx.ChatTable)
	ctx.ChatTable.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), func(p tview.Primitive) { ctx.App.SetFocus(p) })
	if len(ctx.SessionManager.CommandChannel) != 0 {
		t.Fatal("arrow movement opened a chat")
	}
	ctx.ChatTable.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) { ctx.App.SetFocus(p) })
	if ctx.CurrentReceiver.Id != "synthetic@g.us" || !ctx.TextInput.HasFocus() {
		t.Fatal("Enter did not open selected group")
	}
}

func TestDraftsAndMultiline(t *testing.T) {
	syntheticWorkspace(t)
	first := messages.Chat{Id: "first@s.whatsapp.net", Name: "Bir"}
	second := messages.Chat{Id: "second@s.whatsapp.net", Name: "İki"}
	SetDisplayedChat(first)
	ctx.TextInput.SetText("Türkçe taslak")
	SetDisplayedChat(second)
	ctx.TextInput.SetText("ikinci")
	SetDisplayedChat(first)
	if got := ctx.TextInput.GetText(); got != "Türkçe taslak" {
		t.Fatal(got)
	}
	beginInputCommand("/select ")
	SetDisplayedChat(first)
	if ctx.TextInput.GetText() != "Türkçe taslak" {
		t.Fatal("search lost draft")
	}
	ctx.App.SetFocus(ctx.TextInput)
	globalKeys(tcell.NewEventKey(tcell.KeyCtrlJ, 0, tcell.ModNone))
	if !ctx.MultilineActive {
		t.Fatal("Ctrl+J did not open editor")
	}
	ctx.Multiline.SetText("Merhaba\nİyi günler 👋", true)
	globalKeys(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if ctx.TextInput.GetText() != "Merhaba\nİyi günler 👋" {
		t.Fatal("Esc lost multiline draft")
	}
	EnterCommand(tcell.KeyEnter)
	var last messages.Command
	for len(ctx.SessionManager.CommandChannel) > 0 {
		last = <-ctx.SessionManager.CommandChannel
	}
	if last.Name != "send" || len(last.Params) != 2 || last.Params[1] != "Merhaba\nİyi günler 👋" {
		t.Fatalf("wrong multiline payload: %+v", last)
	}
}

func TestFullQueuePreservesInput(t *testing.T) {
	syntheticWorkspace(t)
	ctx.CurrentReceiver = messages.Chat{Id: "synthetic@s.whatsapp.net"}
	ctx.TextInput.SetText("kaybolmasın")
	for i := 0; i < cap(ctx.SessionManager.CommandChannel); i++ {
		ctx.SessionManager.CommandChannel <- messages.Command{Name: "info"}
	}
	EnterCommand(tcell.KeyEnter)
	if ctx.TextInput.GetText() != "kaybolmasın" {
		t.Fatal("full queue lost draft")
	}
}
