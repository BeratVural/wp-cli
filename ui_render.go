// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// get a string representation of all messages for chat
func getMessagesString(msgs []messages.Message) string {
	var out strings.Builder
	day := ""
	for _, msg := range msgs {
		if strings.TrimSpace(msg.Text) == "" {
			continue // skip empty/protocol messages
		}
		if date := messageDate(msg.Timestamp); date != day {
			day = date
			out.WriteString("[::d]" + day + "[::-]\n")
		}
		out.WriteString(getTextMessageString(&msg))
		out.WriteByte('\n')
	}
	return out.String()
}

func messageDate(timestamp uint64) string {
	return time.Unix(int64(timestamp), 0).Format("02 Jan 2006")
}

// create a formatted string with regions based on message ID from a text message
func getTextMessageString(msg *messages.Message) string {
	colorMe := config.Config.Colors.ChatMe
	colorContact := config.Config.Colors.ChatContact
	out := ""
	text := tview.Escape(messages.SafeText(msg.Text))
	if msg.ReplyID != "" {
		text = "[::d]> " + tview.Escape(messages.SafeLabel(msg.ReplyText)) + "[::-]\n    " + text
	}
	if msg.Reactions != "" {
		text += " [::d]" + tview.Escape(messages.SafeLabel(msg.Reactions)) + "[::-]"
	}
	if msg.FromMe {
		switch msg.Delivery {
		case 0, 1:
			text += " [::d](sent)[::-]"
		case 2:
			text += " [::d](delivered)[::-]"
		case 3:
			text += " [::d](read)[::-]"
		}
	}
	if msg.Forwarded {
		text = "[" + config.Config.Colors.ForwardedText + "]" + text + "[-]"
	}
	tim := time.Unix(int64(msg.Timestamp), 0)
	time := tim.Format("15:04")
	out += "[\""
	out += strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, msg.Id)
	out += "\"]"
	if msg.FromMe { //msg from me
		out += "[-::d](" + time + ") [" + colorMe + "::b]Me: [-::-]" + text
	} else { // message from others
		out += "[-::d](" + time + ") [" + colorContact + "::b]" + tview.Escape(messages.SafeLabel(msg.ContactShort)) + ": [-::-]" + text
	}
	out += "[\"\"]"
	return out
}

// formatRelativeTime formats a Unix timestamp into a WhatsApp Web–style
// relative label: "just now", "5m", "2h", "Yesterday", weekday, or "Jan 02".
func formatRelativeTime(timestamp int64) string {
	if timestamp <= 0 {
		return ""
	}
	now := time.Now()
	t := time.Unix(timestamp, 0)
	diff := now.Sub(t)

	// Guard against future timestamps (clock skew / server-side drift)
	if diff < 0 {
		return "just now"
	}

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		return fmt.Sprintf("%dm", int(diff.Minutes()))
	case diff < 24*time.Hour:
		// Same calendar day check
		yN, mN, dN := now.Date()
		yT, mT, dT := t.Date()
		if yN == yT && mN == mT && dN == dT {
			return fmt.Sprintf("%dh", int(diff.Hours()))
		}
		return "Yesterday"
	case diff < 48*time.Hour:
		return "Yesterday"
	case diff < 7*24*time.Hour:
		return t.Weekday().String()[:3] // "Mon", "Tue", etc.
	default:
		// Same year → "Jan 02"; an earlier year → "Jan '06" (short, so
		// chat names keep more room in the list)
		if t.Year() == now.Year() {
			return t.Format("Jan 02")
		}
		return t.Format("Jan '06")
	}
}

// chatTimeText is the right-hand cell of a chat list row: the unread count,
// if any, then the time of the last message.
func chatTimeText(conv *messages.Conversation) string {
	ts := formatRelativeTime(conv.LastMsgTime)
	if ts == "just now" {
		ts = "now"
	}
	if conv.Unread == 0 {
		return ts
	}
	unread := "([" + config.Config.Colors.UnreadCount + "]" + fmt.Sprint(conv.Unread) + "[-])"
	if ts == "" {
		return unread
	}
	return unread + " " + ts
}

// RenderChatTable renders the status, chat and group tables from ctx.AllChats
func RenderChatTable() {
	selected := ""
	row, _ := ctx.ChatTable.GetSelection()
	if row >= 0 && row < ctx.ChatTable.GetRowCount() {
		if c, ok := ctx.ChatTable.GetCell(row, 0).GetReference().(*messages.Conversation); ok {
			selected = c.JID
		}
	}
	offset, _ := ctx.ChatTable.GetOffset()
	ctx.RenderingList = true
	defer func() { ctx.RenderingList = false }()
	ctx.ChatTable.Clear()
	ctx.StatusTable.Clear()
	ctx.GroupTable.Clear()
	selectedRow := 0
	displayList := ctx.AllChats
	if ctx.ChatFilter != "" {
		displayList = matchChats(displayList, ctx.ChatFilter, len(displayList))
	}
	for _, conv := range displayList {
		if conv.IsArchived {
			continue
		}
		name := conv.Name
		if name == "" {
			name = conv.JID
		}
		if conv.IsPinned {
			name = "* " + name
		}
		if strings.HasSuffix(conv.JID, messages.GROUPSUFFIX) {
			name = "# " + name
		}
		// One compact row: the name leads, with a muted preview when space permits.
		label := tview.Escape(messages.SafeLabel(name))
		if conv.Unread > 0 {
			label = "[::b]" + label + "[::-]"
		}
		if conv.Preview != "" {
			label += "  [::d]· " + tview.Escape(messages.SafeLabel(conv.Preview)) + "[::-]"
		}
		row := ctx.ChatTable.GetRowCount()
		ctx.ChatTable.SetCell(row, 0, tview.NewTableCell(label).SetReference(conv).
			SetExpansion(1).SetMaxWidth(config.Config.Ui.ChatSidebarWidth-12).
			SetTextColor(tcell.ColorNames[config.Config.Colors.ListContact]))
		ctx.ChatTable.SetCell(row, 1, tview.NewTableCell(chatTimeText(conv)).
			SetAlign(tview.AlignRight).SetTextColor(tcell.ColorGray))
		if conv.JID == selected {
			selectedRow = row
		}
	}
	if ctx.ChatTable.GetRowCount() > 0 {
		ctx.ChatTable.Select(selectedRow, 0)
	}
	ctx.ChatTable.SetOffset(offset, 0)
	width := config.Config.Ui.ChatSidebarWidth
	if ctx.Workspace != nil && ctx.Workspace.sidebarWidth > 0 {
		width = ctx.Workspace.sidebarWidth
	}
	setChatColumnWidths(width)
}

func setChatColumnWidths(width int) {
	timeWidth := 0
	for row := 0; row < ctx.ChatTable.GetRowCount(); row++ {
		if w := tview.TaggedStringWidth(ctx.ChatTable.GetCell(row, 1).Text); w > timeWidth {
			timeWidth = w
		}
	}
	nameWidth := width - timeWidth - 3 // cell gap and sidebar padding
	if nameWidth < 1 {
		nameWidth = 1
	}
	for row := 0; row < ctx.ChatTable.GetRowCount(); row++ {
		ctx.ChatTable.GetCell(row, 0).SetMaxWidth(nameWidth)
	}
}

// imageViewerTimeout bounds one run of show_command, so a hung viewer is
// killed instead of leaving the image request pending forever.
const imageViewerTimeout = 15 * time.Second

// renderImage runs the image viewer showCommand on path and returns what it
// writes to standard output (ANSI text). It blocks until the viewer exits or
// timeout passes, so it must run off the UI goroutine (ROADMAP row 6); the
// process is always waited for, so no zombie is left.
//
// Only files strictly inside one of dirs (the configured download and
// preview directories) are shown. Both sides are symlink-resolved and
// containment is checked with filepath.Rel (audit S-2, REVIEW-3 finding 4).
func renderImage(showCommand, path string, timeout time.Duration, dirs ...string) ([]byte, error) {
	return renderImageContext(context.Background(), showCommand, path, timeout, dirs...)
}

func renderImageContext(parent context.Context, showCommand, path string, timeout time.Duration, dirs ...string) ([]byte, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("file not found: %v", err)
	}
	resolvedPath, err := messages.ResolveFileWithin(path, dirs...)
	if err != nil {
		return nil, err
	}

	cmdParts := strings.Fields(showCommand)
	if len(cmdParts) == 0 {
		return nil, errors.New("show_command is not configured")
	}
	cmdParts = append(cmdParts, resolvedPath)

	runCtx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, cmdParts[0], cmdParts[1:]...)
	// If the viewer leaves a child holding stdout open, stop waiting for it
	// shortly after the viewer itself was killed.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if runCtx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("image viewer %s timed out after %s", cmdParts[0], timeout)
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			msg := strings.TrimSpace(string(exitErr.Stderr))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
			return nil, fmt.Errorf("image viewer %s: %w: %s", cmdParts[0], err, msg)
		}
		return nil, fmt.Errorf("image viewer %s: %w", cmdParts[0], err)
	}
	return out, nil
}
