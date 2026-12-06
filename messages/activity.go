// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

type activityEvent struct {
	chat      string
	typing    bool
	syncDelta int
}

func (sm *SessionManager) publishActivity(event activityEvent) {
	if sm.activityChannel == nil {
		return
	} // A manager not initialized has no UI event loop.
	select {
	case sm.activityChannel <- event:
	case <-sm.rootContext().Done():
	}
}

func (sm *SessionManager) handleReceipt(event *events.Receipt) {
	if event.IsFromMe {
		return
	}
	level := 0
	switch event.Type {
	case types.ReceiptTypeDelivered:
		level = 2
	case types.ReceiptTypeRead, types.ReceiptTypePlayed:
		level = 3
	default:
		return
	}
	chat := sm.canonicalChatJID(event.Chat).String()
	if event.Chat.Server != types.GroupServer && !sm.sameUser(event.Sender, event.Chat) && !sm.sameUser(event.SenderAlt, event.Chat) {
		return
	}
	changed := false
	for _, id := range event.MessageIDs {
		target, found, err := sm.db.GetMessage(id)
		if err != nil {
			sm.uiHandler.PrintError(err)
			continue
		}
		if !found || target.ChatId != chat || !target.FromMe || level <= target.Delivery {
			continue
		}
		if err := sm.db.MarkDelivery(chat, id, level); err != nil {
			sm.uiHandler.PrintError(err)
		} else {
			changed = true
		}
	}
	if changed && sm.refreshTarget(chat) != "" {
		sm.uiHandler.NewScreen(sm.getMessages(chat))
	}
}

func (sm *SessionManager) handleReaction(source types.MessageSource, reaction *waE2E.ReactionMessage) {
	target, found, err := sm.db.GetMessage(reaction.GetKey().GetID())
	if err != nil {
		sm.uiHandler.PrintError(err)
		return
	}
	if !found || !sm.revokeChatMatches(source, target.ChatId) {
		return
	}
	emoji := reaction.GetText()
	if len([]rune(emoji)) > 16 || SafeText(emoji) != emoji {
		return
	}
	sender := sm.canonicalUserJID(source.Sender).String()
	if source.IsFromMe {
		sender = "self"
	}
	stamp := reaction.GetSenderTimestampMS()
	if stamp <= 0 {
		stamp = time.Now().UnixMilli()
	}
	if err := sm.db.SetReaction(target.ChatId, target.Id, sender, emoji, stamp); err != nil {
		sm.uiHandler.PrintError(err)
		return
	}
	if chat := sm.refreshTarget(target.ChatId); chat != "" {
		sm.uiHandler.NewScreen(sm.getMessages(chat))
	}
}

func attachReply(msg *Message, wire *waE2E.Message) {
	var context *waE2E.ContextInfo
	switch {
	case wire.GetExtendedTextMessage() != nil:
		context = wire.GetExtendedTextMessage().GetContextInfo()
	case wire.GetImageMessage() != nil:
		context = wire.GetImageMessage().GetContextInfo()
	case wire.GetVideoMessage() != nil:
		context = wire.GetVideoMessage().GetContextInfo()
	case wire.GetDocumentMessage() != nil:
		context = wire.GetDocumentMessage().GetContextInfo()
	case wire.GetAudioMessage() != nil:
		context = wire.GetAudioMessage().GetContextInfo()
	}
	if context == nil || context.GetStanzaID() == "" {
		return
	}
	msg.ReplyID = context.GetStanzaID()
	msg.ReplySender = context.GetParticipant()
	msg.ReplyText, _ = extractMessageContent(context.GetQuotedMessage())
}
