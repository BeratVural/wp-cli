// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// SetupLeftPane keeps the upstream table and backend contracts while showing
// contacts and groups together, in the order of their most recent message.
func SetupLeftPane() *tview.Flex {
	ctx.StatusTable = tview.NewTable()
	ctx.GroupTable = tview.NewTable()
	ctx.ChatTable = tview.NewTable().SetSelectable(true, false)
	ctx.ChatTable.SetSelectedStyle(tcell.StyleDefault.Reverse(true).Bold(true))
	ctx.ChatTable.SetSelectedFunc(func(row, column int) { openSelectedChat() })
	ctx.SearchInput = tview.NewInputField().SetLabel("/ ").SetPlaceholder("Search chats")
	ctx.SearchInput.SetChangedFunc(func(text string) {
		ctx.ChatFilter = text
		RenderChatTable()
	})
	ctx.SearchInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			openSelectedChat()
		}
	})
	ctx.SearchInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyDown {
			ctx.App.SetFocus(ctx.ChatTable)
			return nil
		}
		return event
	})
	header := tview.NewTextView().SetDynamicColors(true).SetText("[::b]Chats[::-]  [::d]Ctrl+F search[::-]")
	ctx.LeftPane = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).AddItem(ctx.SearchInput, 1, 0, false).AddItem(ctx.ChatTable, 0, 1, true)
	ctx.LeftPane.SetBorderPadding(0, 0, 1, 1)
	return ctx.LeftPane
}

func openSelectedChat() {
	row, _ := ctx.ChatTable.GetSelection()
	if row < 0 || row >= ctx.ChatTable.GetRowCount() {
		return
	}
	if conv, ok := ctx.ChatTable.GetCell(row, 0).GetReference().(*messages.Conversation); ok {
		SetDisplayedChat(chatFromConversation(conv))
		ctx.App.SetFocus(ctx.TextInput)
	}
}
