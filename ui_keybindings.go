// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"codeberg.org/tslocum/cbind"
	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func handleFocusMessage(ev *tcell.EventKey) *tcell.EventKey {
	if !ctx.TextView.HasFocus() {
		ctx.App.SetFocus(ctx.TextView)
		if ctx.CurRegions != nil && len(ctx.CurRegions) > 0 {
			ctx.TextView.Highlight(ctx.CurRegions[len(ctx.CurRegions)-1].Id)
		}
	}
	return nil
}

func handleFocusInput(ev *tcell.EventKey) *tcell.EventKey {
	ResetMsgSelection()
	if !ctx.TextInput.HasFocus() {
		ctx.App.SetFocus(ctx.TextInput)
	}
	return nil
}

func handleFocusContacts(ev *tcell.EventKey) *tcell.EventKey {
	ResetMsgSelection()
	if !ctx.ChatTable.HasFocus() {
		ctx.App.SetFocus(ctx.ChatTable)
	}
	return nil
}

func handleSwitchPanels(ev *tcell.EventKey) *tcell.EventKey {
	if ctx.TextInput.HasFocus() && commandListOpen() {
		return ev
	}
	cycleFocus(1)
	return nil
}

func cycleFocus(direction int) {
	order := []tview.Primitive{ctx.ChatTable, ctx.TextView, ctx.TextInput}
	if ctx.MultilineActive {
		order[2] = ctx.Multiline
	}
	current := ctx.App.GetFocus()
	for i, p := range order {
		if p == current {
			ctx.App.SetFocus(order[(i+direction+len(order))%len(order)])
			return
		}
	}
	ctx.App.SetFocus(ctx.ChatTable)
}

func handleCommand(command string) func(ev *tcell.EventKey) *tcell.EventKey {
	return func(ev *tcell.EventKey) *tcell.EventKey {
		enqueueCommand(messages.Command{Name: command, Params: nil})
		return nil
	}
}

func handleCopyUser(ev *tcell.EventKey) *tcell.EventKey {
	if hls := ctx.TextView.GetHighlights(); len(hls) > 0 {
		for _, val := range ctx.CurRegions {
			if val.Id == hls[0] {
				if err := safeWriteClipboard(val.ContactId); err != nil {
					PrintError(err)
				} else {
					PrintText("copied id of " + tview.Escape(messages.SafeLabel(val.ContactName)) + " to clipboard")
				}
			}
		}
		ResetMsgSelection()
	} else if ctx.CurrentReceiver.Id != "" {
		if err := safeWriteClipboard(ctx.CurrentReceiver.Id); err != nil {
			PrintError(err)
		} else {
			PrintText("copied id of " + tview.Escape(messages.SafeLabel(ctx.CurrentReceiver.Name)) + " to clipboard")
		}
	}
	return nil
}

func handlePasteUser(ev *tcell.EventKey) *tcell.EventKey {
	chat := ctx.CurrentReceiver.Id
	startUIWork(func() {
		text, err := safeReadClipboard()
		queueUI(func() {
			if err != nil {
				PrintError(err)
				return
			}
			if ctx.CurrentReceiver.Id != chat {
				PrintText("Chat changed; paste again in the intended chat.")
				return
			}
			ctx.TextInput.SetText(ctx.TextInput.GetText() + text)
		})
	})
	return nil
}

// safeReadClipboard wraps clipboard.ReadAll so a missing clipboard backend
// (no xclip/xsel/wl-clipboard, headless session) is reported instead of
// crashing the TUI (upstream 02b3fbb).
func safeReadClipboard() (text string, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("clipboard paste is unavailable: %v", rec)
		}
	}()
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		var data []byte
		data, err = clipboardRead("text", clipboardLimit)
		text = string(data)
	} else {
		text, err = clipboard.ReadAll()
	}
	if err != nil {
		return "", fmt.Errorf("failed to paste: %w", err)
	}
	return text, nil
}

// safeWriteClipboard is the copy counterpart of safeReadClipboard.
func safeWriteClipboard(text string) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("clipboard copy is unavailable: %v", rec)
		}
	}()
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		err = clipboardWrite(text)
	} else {
		err = clipboard.WriteAll(text)
	}
	if err != nil {
		return fmt.Errorf("failed to copy: %w", err)
	}
	return nil
}

func handleQuit(ev *tcell.EventKey) *tcell.EventKey {
	requestQuit()
	return nil
}

func handleHelp(ev *tcell.EventKey) *tcell.EventKey {
	showOverlay("help")
	return nil
}

func handleToggleMouse(ev *tcell.EventKey) *tcell.EventKey {
	if ctx.MouseState {
		ctx.App.EnableMouse(false)
		ctx.MouseState = false
		PrintText("[::b]Mouse interaction DISABLED (Native selection enabled)[::-]")
	} else {
		ctx.App.EnableMouse(true)
		ctx.MouseState = true
		PrintText("[::b]Mouse interaction ENABLED (App selection enabled)[::-]")
	}
	return nil
}

func handleMessageCommand(command string) func(ev *tcell.EventKey) *tcell.EventKey {
	return func(ev *tcell.EventKey) *tcell.EventKey {
		hls := ctx.TextView.GetHighlights()
		if len(hls) > 0 {
			// Keep the selection and focus so several keys can be used on
			// the same message; Esc returns to the input field.
			enqueueCommand(messages.Command{Name: command, Params: []string{hls[0]}})
		}
		return nil
	}
}

func handleMessagesMove(amount int) func(ev *tcell.EventKey) *tcell.EventKey {
	return func(ev *tcell.EventKey) *tcell.EventKey {
		if ctx.CurRegions == nil || len(ctx.CurRegions) == 0 {
			return nil
		}
		hls := ctx.TextView.GetHighlights()
		if len(hls) > 0 {
			newId := GetOffsetMsgId(hls[0], amount)
			if newId != "" {
				ctx.TextView.Highlight(newId)
			}
		} else {
			if amount < 0 {
				ctx.TextView.Highlight(ctx.CurRegions[0].Id)
			} else {
				ctx.TextView.Highlight(ctx.CurRegions[len(ctx.CurRegions)-1].Id)
			}
		}
		ctx.TextView.ScrollToHighlight()
		return nil
	}
}

func handleChatPanelUp(ev *tcell.EventKey) *tcell.EventKey {
	row, _ := ctx.ChatTable.GetSelection()
	if row > 0 {
		ctx.ChatTable.Select(row-1, 0)
	} else {
		// Jump to Status if at top
		if ctx.StatusTable.GetRowCount() > 0 {
			ctx.App.SetFocus(ctx.StatusTable)
			ctx.StatusTable.Select(0, 0)
		}
	}
	return nil
}

func handleChatPanelDown(ev *tcell.EventKey) *tcell.EventKey {
	row, _ := ctx.ChatTable.GetSelection()
	if row < ctx.ChatTable.GetRowCount()-1 {
		ctx.ChatTable.Select(row+1, 0)
	} else {
		// Jump to groups if at bottom
		if ctx.GroupTable.GetRowCount() > 0 {
			ctx.App.SetFocus(ctx.GroupTable)
			// Select first group
			ctx.GroupTable.Select(0, 0)
		}
	}
	return nil
}

func handleGroupPanelUp(ev *tcell.EventKey) *tcell.EventKey {
	row, _ := ctx.GroupTable.GetSelection()
	if row > 0 {
		ctx.GroupTable.Select(row-1, 0)
	} else {
		// Jump back to chats if at top
		if ctx.ChatTable.GetRowCount() > 0 {
			ctx.App.SetFocus(ctx.ChatTable)
			// Select last chat
			ctx.ChatTable.Select(ctx.ChatTable.GetRowCount()-1, 0)
		}
	}
	return nil
}

func handleGroupPanelDown(ev *tcell.EventKey) *tcell.EventKey {
	row, _ := ctx.GroupTable.GetSelection()
	if row < ctx.GroupTable.GetRowCount()-1 {
		ctx.GroupTable.Select(row+1, 0)
	}
	return nil
}

func handleStatusPanelUp(ev *tcell.EventKey) *tcell.EventKey {
	// Status usually has only 1 item, so maybe no-op or cycle?
	// If at top, maybe nothing?
	return nil
}

func handleStatusPanelDown(ev *tcell.EventKey) *tcell.EventKey {
	// Jump to Chats
	if ctx.ChatTable.GetRowCount() > 0 {
		ctx.App.SetFocus(ctx.ChatTable)
		ctx.ChatTable.Select(0, 0)
	}
	return nil
}

func handleStatusPanelTab(ev *tcell.EventKey) *tcell.EventKey {
	ctx.App.SetFocus(ctx.ChatTable)
	return nil
}

func handleChatPanelTab(ev *tcell.EventKey) *tcell.EventKey {
	ctx.App.SetFocus(ctx.GroupTable)
	return nil
}

func handleGroupPanelTab(ev *tcell.EventKey) *tcell.EventKey {
	ctx.App.SetFocus(ctx.TextView)
	return nil
}

func handleMessagePanelTab(ev *tcell.EventKey) *tcell.EventKey {
	ctx.App.SetFocus(ctx.TextInput)
	return nil
}

func handleMessagesLast(ev *tcell.EventKey) *tcell.EventKey {
	if ctx.CurRegions == nil || len(ctx.CurRegions) == 0 {
		return nil
	}
	ctx.TextView.Highlight(ctx.CurRegions[len(ctx.CurRegions)-1].Id)
	ctx.TextView.ScrollToHighlight()
	return nil
}

func handleMessagesFirst(ev *tcell.EventKey) *tcell.EventKey {
	if ctx.CurRegions == nil || len(ctx.CurRegions) == 0 {
		return nil
	}
	ctx.TextView.Highlight(ctx.CurRegions[0].Id)
	ctx.TextView.ScrollToHighlight()
	return nil
}

func handleExitMessages(ev *tcell.EventKey) *tcell.EventKey {
	if ctx.CurRegions == nil || len(ctx.CurRegions) == 0 {
		return nil
	}
	ResetMsgSelection()
	ctx.App.SetFocus(ctx.TextInput)
	return nil
}

// load the key map
func LoadShortcuts() {
	// global bindings for app
	ctx.KeyBindings = cbind.NewConfiguration()
	if err := ctx.KeyBindings.Set(config.Config.Keymap.FocusMessages, handleFocusMessage); err != nil {
		PrintErrorMsg("focus_messages:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.FocusInput, handleFocusInput); err != nil {
		PrintErrorMsg("focus_input:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.FocusChats, handleFocusContacts); err != nil {
		PrintErrorMsg("focus_contacts:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.FindChat, handleFindChat); err != nil {
		PrintErrorMsg("find_chat:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.SwitchPanels, handleSwitchPanels); err != nil {
		PrintErrorMsg("switch_panels:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.CommandRead, handleCommand("read")); err != nil {
		PrintErrorMsg("command_read:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.Copyuser, handleCopyUser); err != nil {
		PrintErrorMsg("copyuser:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.Pasteuser, handlePasteUser); err != nil {
		PrintErrorMsg("pasteuser:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.CommandBacklog, handleCommand("backlog")); err != nil {
		PrintErrorMsg("command_backlog:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.CommandConnect, handleCommand("login")); err != nil {
		PrintErrorMsg("command_connect:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.CommandQuit, handleQuit); err != nil {
		PrintErrorMsg("command_quit:", err)
	}
	if err := ctx.KeyBindings.Set(config.Config.Keymap.CommandHelp, handleHelp); err != nil {
		PrintErrorMsg("command_help:", err)
	}
	// Toggle mouse binding (Hardcoded for now as it's a new feature)
	ctx.KeyBindings.SetRune(tcell.ModCtrl, 'p', handleToggleMouse)

	ctx.App.SetInputCapture(globalKeys)
	// bindings for chat message text view
	keysMessages := cbind.NewConfiguration()
	if err := keysMessages.Set(config.Config.Keymap.MessageDownload, handleMessageCommand("download")); err != nil {
		PrintErrorMsg("message_download:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.MessageOpen, handleMessageCommand("open")); err != nil {
		PrintErrorMsg("message_open:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.Copyuser, handleCopyUser); err != nil {
		PrintErrorMsg("copyuser:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.Pasteuser, handlePasteUser); err != nil {
		PrintErrorMsg("pasteuser:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.MessageShow, handleMessageCommand("show")); err != nil {
		PrintErrorMsg("message_show:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.MessageUrl, handleMessageCommand("url")); err != nil {
		PrintErrorMsg("message_url:", err)
	}
	// The key shows chat or group info for the open chat; it is not a
	// message command, so no message ID is sent (ROADMAP row 24).
	if err := keysMessages.Set(config.Config.Keymap.MessageInfo, handleCommand("info")); err != nil {
		PrintErrorMsg("message_info:", err)
	}
	if err := keysMessages.Set(config.Config.Keymap.MessageRevoke, handleMessageCommand("revoke")); err != nil {
		PrintErrorMsg("message_revoke:", err)
	}
	keysMessages.SetRune(tcell.ModNone, 'y', handleCopyMessage)
	keysMessages.SetRune(tcell.ModNone, 'e', handleEditMessage)
	keysMessages.SetKey(tcell.ModNone, tcell.KeyCtrlR, handleReply)
	keysMessages.SetKey(tcell.ModNone, tcell.KeyEscape, handleExitMessages)
	keysMessages.SetKey(tcell.ModNone, tcell.KeyUp, handleMessagesMove(-1))
	keysMessages.SetKey(tcell.ModNone, tcell.KeyDown, handleMessagesMove(1))
	keysMessages.SetKey(tcell.ModNone, tcell.KeyPgUp, handleMessagesMove(-10))
	keysMessages.SetKey(tcell.ModNone, tcell.KeyPgDn, handleMessagesMove(10))
	keysMessages.SetRune(tcell.ModNone, 'k', handleMessagesMove(-1))
	keysMessages.SetRune(tcell.ModNone, 'j', handleMessagesMove(1))
	keysMessages.SetRune(tcell.ModNone, 'g', handleMessagesFirst)
	keysMessages.SetRune(tcell.ModNone, 'G', handleMessagesLast)
	keysMessages.SetRune(tcell.ModCtrl, 'u', handleMessagesMove(-10))
	keysMessages.SetRune(tcell.ModCtrl, 'd', handleMessagesMove(10))
	keysMessages.SetKey(tcell.ModNone, tcell.KeyTab, handleSwitchPanels)
	ctx.TextView.SetInputCapture(keysMessages.Capture)
	keysChatPanel := cbind.NewConfiguration()
	keysChatPanel.SetRune(tcell.ModCtrl, 'u', handleChatPanelUp)
	keysChatPanel.SetRune(tcell.ModCtrl, 'd', handleChatPanelDown)
	keysChatPanel.SetKey(tcell.ModNone, tcell.KeyUp, handleChatPanelUp)
	keysChatPanel.SetKey(tcell.ModNone, tcell.KeyDown, handleChatPanelDown)
	keysChatPanel.SetKey(tcell.ModNone, tcell.KeyTab, handleSwitchPanels)
	ctx.ChatTable.SetInputCapture(keysChatPanel.Capture)

	keysGroupPanel := cbind.NewConfiguration()
	keysGroupPanel.SetRune(tcell.ModCtrl, 'u', handleGroupPanelUp)
	keysGroupPanel.SetRune(tcell.ModCtrl, 'd', handleGroupPanelDown)
	keysGroupPanel.SetKey(tcell.ModNone, tcell.KeyUp, handleGroupPanelUp)
	keysGroupPanel.SetKey(tcell.ModNone, tcell.KeyDown, handleGroupPanelDown)
	keysGroupPanel.SetKey(tcell.ModNone, tcell.KeyTab, handleGroupPanelTab)
	ctx.GroupTable.SetInputCapture(keysGroupPanel.Capture)

	keysStatusPanel := cbind.NewConfiguration()
	keysStatusPanel.SetRune(tcell.ModCtrl, 'd', handleStatusPanelDown)
	keysStatusPanel.SetKey(tcell.ModNone, tcell.KeyDown, handleStatusPanelDown)
	keysStatusPanel.SetKey(tcell.ModNone, tcell.KeyTab, handleStatusPanelTab)
	ctx.StatusTable.SetInputCapture(keysStatusPanel.Capture)
}

// EnterCommand is the DoneFunc for the input field
func EnterCommand(key tcell.Key) {
	if key != tcell.KeyEnter {
		return
	}
	text := ctx.TextInput.GetText()
	if strings.TrimSpace(text) == "" {
		return
	}
	if strings.HasPrefix(text, commandPrefix()) {
		input := strings.Fields(strings.TrimPrefix(text, commandPrefix()))
		if len(input) == 0 {
			return
		}
		parsed := parseTypedCommand(text)
		name, params := parsed.Name, parsed.Params
		if name == "latest" {
			ctx.TextView.ScrollToEnd()
		}
		if name == "clipboard" {
			handleClipboardAttachment()
			return
		}
		if name == "select" && len(params) > 0 {
			target := strings.Join(params, " ")
			if openChatByName(target) {
				return
			}
			SetDisplayedChat(chatForID(target))
			return
		}
		if enqueueCommand(messages.Command{Name: name, Params: params}) {
			PrintText(commandEcho(text, time.Now()))
			ctx.TextInput.SetText(ctx.Drafts[ctx.CurrentReceiver.Id])
		}
		return
	}
	sendComposerText(text)
}

func sendComposerText(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	if ctx.CurrentReceiver.Id == "" {
		PrintText("Open a chat before sending; your draft is preserved.")
		return false
	}
	command := messages.Command{Name: "send", Params: []string{ctx.CurrentReceiver.Id, text}}
	if target, ok := ctx.ReplyTargets[ctx.CurrentReceiver.Id]; ok {
		command = messages.Command{Name: "reply", Params: []string{target.Id, text}}
	}
	if !enqueueCommand(command) {
		return false
	}
	delete(ctx.Drafts, ctx.CurrentReceiver.Id)
	delete(ctx.ReplyTargets, ctx.CurrentReceiver.Id)
	ctx.TextInput.SetText("")
	return true
}

// enqueueCommand never lets a full backend queue freeze keyboard input.
func enqueueCommand(command messages.Command) bool {
	select {
	case ctx.SessionManager.CommandChannel <- command:
		return true
	default:
		PrintText("Busy: command queue is full. Your input is preserved; retry shortly.")
		return false
	}
}

func saveDraft() {
	if ctx.Drafts == nil {
		ctx.Drafts = make(map[string]string)
	}
	text := ctx.TextInput.GetText()
	if ctx.MultilineActive {
		text = ctx.Multiline.GetText()
	}
	if !strings.HasPrefix(text, commandPrefix()) {
		ctx.Drafts[ctx.CurrentReceiver.Id] = text
	}
}

func beginInputCommand(text string) {
	saveDraft()
	ctx.MultilineActive = false
	ctx.TextInput.SetText(text)
	ctx.App.SetFocus(ctx.TextInput)
	ctx.TextInput.Autocomplete()
}

// get the next message id to select (highlighted + offset)
func GetOffsetMsgId(curId string, offset int) string {
	if ctx.CurRegions == nil || len(ctx.CurRegions) == 0 {
		return ""
	}
	for idx, val := range ctx.CurRegions {
		if val.Id == curId {
			arrPos := idx + offset
			if len(ctx.CurRegions) > arrPos && arrPos >= 0 {
				return ctx.CurRegions[arrPos].Id
			}
		}
	}
	if offset > 0 {
		return ctx.CurRegions[0].Id
	} else {
		return ctx.CurRegions[len(ctx.CurRegions)-1].Id
	}
}

// resets the selection in the textView and scrolls it down
func ResetMsgSelection() {
	if len(ctx.TextView.GetHighlights()) > 0 {
		ctx.TextView.Highlight("")
	}
	ctx.TextView.ScrollToEnd()
}

// parseTypedCommand keeps message whitespace and literal file paths intact.
func parseTypedCommand(text string) messages.Command {
	raw := strings.TrimPrefix(text, commandPrefix())
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return messages.Command{}
	}
	name := fields[0]
	tail := ""
	if at := strings.IndexFunc(raw, unicode.IsSpace); at >= 0 {
		tail = strings.TrimLeftFunc(raw[at:], unicode.IsSpace)
	}
	switch name {
	case "upload", "sendimage", "sendvideo", "sendaudio":
		if tail == "" {
			return messages.Command{Name: name}
		}
		return messages.Command{Name: name, Params: []string{tail}}
	case "send", "reply", "edit":
		if at := strings.IndexFunc(tail, unicode.IsSpace); at >= 0 {
			return messages.Command{Name: name, Params: []string{tail[:at], tail[at+1:]}}
		}
	}
	return messages.Command{Name: name, Params: fields[1:]}
}
