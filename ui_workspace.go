// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// workspaceLayout adapts to terminal size during drawing, without polling or
// calling back into Application while it holds its draw lock.
type workspaceLayout struct {
	*tview.Flex
	content      *tview.Flex
	right        *tview.Flex
	separator    *tview.Box
	showChats    bool
	narrow       bool
	sidebarWidth int
}

func (w *workspaceLayout) Draw(screen tcell.Screen) {
	_, _, width, _ := w.GetRect()
	w.narrow = width < 80
	if ctx.ChatTable.HasFocus() || ctx.SearchInput.HasFocus() {
		w.showChats = true
	}
	if ctx.TextInput.HasFocus() || ctx.TextView.HasFocus() || ctx.Multiline.HasFocus() {
		w.showChats = false
	}
	w.content.Clear()
	if w.narrow {
		if w.sidebarWidth != width {
			setChatColumnWidths(width)
			w.sidebarWidth = width
		}
		if w.showChats {
			w.content.AddItem(ctx.LeftPane, 0, 1, false)
		} else {
			w.content.AddItem(w.right, 0, 1, false)
		}
	} else {
		sidebar := config.Config.Ui.ChatSidebarWidth
		if sidebar < 24 {
			sidebar = 24
		}
		if sidebar > width/2 {
			sidebar = width / 2
		}
		if w.sidebarWidth != sidebar {
			setChatColumnWidths(sidebar)
			w.sidebarWidth = sidebar
		}
		w.content.AddItem(ctx.LeftPane, sidebar, 0, false).
			AddItem(w.separator, 1, 0, false).AddItem(w.right, 0, 1, false)
	}
	title := "Messages"
	if ctx.CurrentReceiver.Id != "" {
		title = messages.SafeLabel(ctx.CurrentReceiver.Name)
	}
	ctx.ChatHeader.SetText("[::b]" + tview.Escape(title) + "[::-]")
	ctx.ComposePane.Clear()
	composerHeight := 1
	if target, ok := ctx.ReplyTargets[ctx.CurrentReceiver.Id]; ok {
		preview := messages.SafeLabel(target.Text)
		if r := []rune(preview); len(r) > 100 {
			preview = string(r[:100]) + "…"
		}
		ctx.ReplyPreview.SetText("[::d]Reply: " + tview.Escape(preview) + " (Esc cancels)[::-]")
		ctx.ComposePane.AddItem(ctx.ReplyPreview, 1, 0, false)
		composerHeight++
	}
	if ctx.MultilineActive {
		ctx.ComposePane.AddItem(ctx.Multiline, 0, 1, true)
		composerHeight += 4
	} else {
		ctx.ComposePane.AddItem(ctx.TextInput, 0, 1, true)
	}
	w.right.ResizeItem(ctx.ComposePane, composerHeight, 0)

	hints := "Tab panels  Ctrl+F chats  Ctrl+K commands  Ctrl+G help  Ctrl+Q quit"
	if w.narrow {
		hints = "Esc chats  Ctrl+G help"
	}
	if ctx.MultilineActive {
		hints = "Enter newline  Ctrl+S send  Esc save draft  Ctrl+G help"
		if w.narrow {
			hints = "Enter newline  Ctrl+S send  Esc save"
		}
	}
	if ctx.ChatTable.HasFocus() || ctx.SearchInput.HasFocus() {
		hints = "Enter open  Ctrl+F search  Tab messages  Ctrl+G help"
		if w.narrow {
			hints = "Enter open  Ctrl+F find  Tab messages"
		}
	}
	if ctx.Typing && ctx.TypingChat == ctx.CurrentReceiver.Id {
		hints = "typing…  " + hints
	}
	if ctx.Syncing {
		hints = "syncing…  " + hints
	}
	if ctx.LastSeen != "" {
		hints = tview.Escape(messages.SafeLabel(ctx.LastSeen)) + "  " + hints
	}
	if ctx.Quitting {
		hints = "Closing session and flushing local storage..."
	}
	ctx.TopBar.SetText(statusText(ctx.Connected) + "  [::d]" + hints + "[::-]")
	w.Flex.Draw(screen)
}

func setupUI() {
	ctx.uiCtx, ctx.uiCancel = context.WithCancel(context.Background())
	// Start every widget with the terminal's foreground and background. Only
	// connection state and errors use semantic colors.
	tview.Styles = tview.Theme{
		PrimitiveBackgroundColor: tcell.ColorDefault, ContrastBackgroundColor: tcell.ColorDefault,
		MoreContrastBackgroundColor: tcell.ColorDefault, BorderColor: tcell.ColorGray,
		TitleColor: tcell.ColorDefault, GraphicsColor: tcell.ColorGray,
		PrimaryTextColor: tcell.ColorDefault, SecondaryTextColor: tcell.ColorDefault,
		TertiaryTextColor: tcell.ColorGray, InverseTextColor: tcell.ColorDefault,
		ContrastSecondaryTextColor: tcell.ColorDefault,
	}
	ctx.App = tview.NewApplication()
	ctx.TopBar = tview.NewTextView().SetDynamicColors(true).SetScrollable(false).SetWrap(false)
	ctx.ChatHeader = tview.NewTextView().SetDynamicColors(true).SetScrollable(false).SetWrap(false)
	ctx.TextView = tview.NewTextView().SetDynamicColors(true).SetRegions(true).SetWordWrap(true)
	ctx.TextView.SetBackgroundColor(tcell.ColorNames[config.Config.Colors.Background])
	ctx.TextView.SetTextColor(tcell.ColorNames[config.Config.Colors.Text])
	ctx.TextInput = tview.NewInputField().SetLabel("> ")
	ctx.TextInput.SetFieldBackgroundColor(tcell.ColorNames[config.Config.Colors.InputBackground])
	ctx.TextInput.SetFieldTextColor(tcell.ColorNames[config.Config.Colors.InputText])
	ctx.TextInput.SetDoneFunc(EnterCommand)
	ctx.TextInput.SetAutocompleteStyles(tcell.ColorDefault, tcell.StyleDefault, tcell.StyleDefault.Reverse(true))
	ctx.Multiline = tview.NewTextArea().SetWrap(true).SetWordWrap(true)
	ctx.Multiline.SetTextStyle(tcell.StyleDefault)
	ctx.ComposePane = tview.NewFlex().SetDirection(tview.FlexRow)
	ctx.ReplyPreview = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	setupCommandCompletion(ctx.TextInput)
	SetupLeftPane()
	right := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(ctx.ChatHeader, 1, 0, false).AddItem(ctx.TextView, 0, 1, false).AddItem(ctx.ComposePane, 1, 0, true)
	right.SetBorderPadding(0, 0, 1, 1)
	content := tview.NewFlex()
	ctx.Workspace = &workspaceLayout{Flex: tview.NewFlex().SetDirection(tview.FlexRow), content: content, right: right, separator: tview.NewBox()}
	ctx.Workspace.AddItem(content, 0, 1, false).AddItem(ctx.TopBar, 1, 0, false)
	pages = tview.NewPages().AddPage("main", ctx.Workspace, true, true)
	ctx.App.SetRoot(pages, true).EnableMouse(false).EnablePaste(true)
	ctx.App.SetFocus(ctx.TextInput)
	ctx.MouseState = false
	PrintHelp()
}

// openMultiline uses Ctrl+J as a portable alternative to Shift+Enter, which
// many terminals encode as an ordinary Enter key.
func openMultiline() {
	if !ctx.TextInput.HasFocus() {
		return
	}
	ctx.Multiline.SetText(ctx.TextInput.GetText()+"\n", true)
	ctx.MultilineActive = true
	ctx.App.SetFocus(ctx.Multiline)
}
