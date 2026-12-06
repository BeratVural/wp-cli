// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"strings"

	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
)

func selectedMessage() (messages.Message, bool) {
	highlights := ctx.TextView.GetHighlights()
	if len(highlights) > 0 {
		for _, msg := range ctx.CurRegions {
			if msg.Id == highlights[0] && msg.ChatId == ctx.CurrentReceiver.Id {
				return msg, true
			}
		}
	}
	if len(ctx.CurRegions) > 0 {
		msg := ctx.CurRegions[len(ctx.CurRegions)-1]
		if msg.ChatId == ctx.CurrentReceiver.Id {
			return msg, true
		}
	}
	return messages.Message{}, false
}

func handleReply(_ *tcell.EventKey) *tcell.EventKey {
	msg, ok := selectedMessage()
	if !ok || msg.Text == messages.RevokedText {
		PrintText("Select a message in the open chat to reply.")
		return nil
	}
	if ctx.ReplyTargets == nil {
		ctx.ReplyTargets = make(map[string]messages.Message)
	}
	ctx.ReplyTargets[msg.ChatId] = msg
	ctx.App.SetFocus(ctx.TextInput)
	return nil
}

func (u UiHandler) SendFailed(chat, text string) { queueUI(func() { restoreFailedDraft(chat, text) }) }

func restoreFailedDraft(chat, text string) {

	if ctx.Drafts == nil {
		ctx.Drafts = make(map[string]string)
	}
	draft := ctx.Drafts[chat]
	if ctx.CurrentReceiver.Id == chat {
		draft = ctx.TextInput.GetText()
		if ctx.MultilineActive {
			draft = ctx.Multiline.GetText()
		}
	}
	if draft != text && !strings.HasPrefix(draft, text+"\n") {
		if draft != "" {
			draft = text + "\n" + draft
		} else {
			draft = text
		}
	}
	ctx.Drafts[chat] = draft
	if ctx.CurrentReceiver.Id == chat {
		if ctx.MultilineActive {
			ctx.Multiline.SetText(draft, true)
		} else {
			ctx.TextInput.SetText(draft)
		}
	}
}

func handleCopyMessage(_ *tcell.EventKey) *tcell.EventKey {
	msg, ok := selectedMessage()
	if !ok {
		return nil
	}
	startUIWork(func() {
		err := safeWriteClipboard(msg.Text)
		queueUI(func() {
			if err != nil {
				PrintError(err)
			} else {
				PrintText("Message copied")
			}
		})
	})
	return nil
}

func handleEditMessage(_ *tcell.EventKey) *tcell.EventKey {
	msg, ok := selectedMessage()
	if !ok || !msg.FromMe || msg.Text == messages.RevokedText {
		PrintText("Select your own text message to edit.")
		return nil
	}
	beginInputCommand(commandPrefix() + "edit " + msg.Id + " " + strings.TrimSuffix(msg.Text, " "+messages.EditedMark))
	return nil
}

func (u UiHandler) ClipboardAttachment() { queueUI(handleClipboardAttachment) }
