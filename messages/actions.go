// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// queueNetwork keeps sends and uploads in user order without blocking the
// manager. One bounded worker is cancelled and drained with other jobs.
func (sm *SessionManager) queueNetwork(job func()) bool {
	if sm.rootContext().Err() != nil {
		return false
	}
	sm.networkOnce.Do(func() {
		sm.networkJobs = make(chan func(), 10)
		sm.goTask(func() {
			for {
				select {
				case <-sm.rootContext().Done():
					// Cancelled sends still run their local failure path, preserving drafts.
					for {
						select {
						case pending := <-sm.networkJobs:
							pending()
						default:
							return
						}
					}
				case work := <-sm.networkJobs:
					work()
				}
			}
		})
	})
	sm.mu.Lock()
	if sm.shuttingDown || sm.rootContext().Err() != nil {
		sm.mu.Unlock()
		return false
	}
	select {
	case sm.networkJobs <- job:
		sm.mu.Unlock()
		return true
	default:
		sm.mu.Unlock()
		sm.uiHandler.PrintError(errors.New("network queue is full; retry shortly"))
		return false
	}
}

func (sm *SessionManager) sendProtocol(chat types.JID, msg *waE2E.Message) (whatsmeow.SendResponse, error) {
	if err := sm.rootContext().Err(); err != nil {
		return whatsmeow.SendResponse{}, err
	}
	operation, cancel := context.WithTimeout(sm.rootContext(), 60*time.Second)
	defer cancel()
	if sm.sendOverride != nil {
		return sm.sendOverride(operation, chat, msg)
	}
	client := sm.getClient()
	if client == nil || !client.IsConnected() {
		return whatsmeow.SendResponse{}, errors.New("not connected to WhatsApp")
	}
	return client.SendMessage(operation, chat, msg)
}

func validateChat(raw string) (types.JID, error) {
	chat, err := types.ParseJID(raw)
	if err != nil || chat.User == "" || !isHistoryChatServer(chat.Server) {
		return types.EmptyJID, errors.New("invalid chat ID; use a contact, LID or group JID")
	}
	return chat, nil
}

func validMessageText(text string) bool {
	return utf8.ValidString(text) && strings.TrimSpace(text) != "" && len(text) <= 65536
}

func (sm *SessionManager) sendText(wid, text string) { sm.sendTextReply(wid, text, nil) }

func (sm *SessionManager) sendTextReply(wid, text string, target *Message) {
	fail := func(err error) { sm.uiHandler.PrintError(err); sm.uiHandler.SendFailed(wid, text) }
	chat, err := validateChat(wid)
	if err != nil {
		fail(err)
		return
	}
	if !validMessageText(text) {
		fail(errors.New("message must contain text and fit within 64 KiB"))
		return
	}
	wire := &waE2E.Message{Conversation: proto.String(text)}
	local := Message{ChatId: wid, FromMe: true, Text: text, ContactName: "Me", ContactShort: "Me", Delivery: 1}
	if target != nil {
		sender := target.ContactId
		if target.FromMe {
			if client := sm.getClient(); client != nil && client.Store.ID != nil {
				sender = client.Store.ID.String()
			}
		}
		quoted := &waE2E.Message{Conversation: proto.String(target.Text)}
		if len(target.MediaProto) > 0 {
			if err := proto.Unmarshal(target.MediaProto, quoted); err != nil {
				fail(errors.New("stored attachment cannot be quoted"))
				return
			}
		}
		wire = &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String(text), ContextInfo: &waE2E.ContextInfo{
			StanzaID: proto.String(target.Id), Participant: proto.String(sender), QuotedMessage: quoted,
		}}}
		local.ReplyID, local.ReplySender, local.ReplyText = target.Id, sender, target.Text
	}
	if !sm.queueNetwork(func() {
		response, err := sm.sendProtocol(chat, wire)
		if err != nil {
			fail(errors.New("message was not sent; draft restored"))
			return
		}
		local.Id = response.ID
		local.Timestamp = uint64(response.Timestamp.Unix())
		if response.Timestamp.IsZero() {
			local.Timestamp = uint64(time.Now().Unix())
		}
		if client := sm.getClient(); client != nil && client.Store.ID != nil {
			local.ContactId = client.Store.ID.String()
		}
		if _, err := sm.db.AddMessage(local); err != nil {
			sm.uiHandler.PrintError(errors.New("message sent but local storage failed"))
			return
		}
		sm.updateSentConversation(local)
		if sm.refreshTarget(wid) != "" {
			sm.uiHandler.NewScreen(sm.getMessages(wid))
		}
	}) {
		sm.uiHandler.SendFailed(wid, text)
	}
}

func (sm *SessionManager) updateSentConversation(msg Message) {
	name := msg.ChatId
	if jid, err := types.ParseJID(msg.ChatId); err == nil && jid.Server != types.GroupServer {
		name = sm.getChatName(jid)
	}
	sm.mu.Lock()
	conv := sm.convByJID[msg.ChatId]
	if conv == nil {
		conv = &Conversation{JID: msg.ChatId, Name: name}
		sm.convByJID[msg.ChatId] = conv
		heap.Push(&sm.priorityQueue, conv)
	}
	if int64(msg.Timestamp) >= conv.LastMsgTime {
		conv.LastMsgTime = int64(msg.Timestamp)
		conv.Preview = truncatePreview(msg.Text)
	}
	sm.priorityQueue.Update(conv, conv.LastMsgTime, conv.IsPinned)
	saved := *conv
	snapshot := sm.snapshotPQ()
	sm.mu.Unlock()
	if err := sm.db.UpsertConversation(saved); err != nil {
		sm.uiHandler.PrintError(errors.New("conversation update failed"))
	}
	sm.uiHandler.UpdateChatList(snapshot)
}

func (sm *SessionManager) actionTarget(id string, own bool) (Message, bool) {
	msg, found, err := sm.db.GetMessage(id)
	if err != nil {
		sm.uiHandler.PrintError(err)
		return Message{}, false
	}
	sm.mu.RLock()
	current := sm.currentReceiver
	sm.mu.RUnlock()
	if !found || msg.ChatId != current || msg.Text == RevokedText || (own && !msg.FromMe) {
		sm.uiHandler.PrintError(errors.New("select an available message in the open chat; editing requires your own message"))
		return Message{}, false
	}
	return msg, true
}

func cmdReply(sm *SessionManager, _ *whatsmeow.Client, name string, params []string) {
	if len(params) < 2 {
		sm.printCommandUsage(name, "<message-id> <text>")
		return
	}
	target, ok := sm.actionTarget(params[0], false)
	if !ok {
		return
	}
	sm.sendTextReply(target.ChatId, strings.Join(params[1:], " "), &target)
}

func cmdEdit(sm *SessionManager, _ *whatsmeow.Client, name string, params []string) {
	if len(params) < 2 {
		sm.printCommandUsage(name, "<message-id> <new text>")
		return
	}
	target, ok := sm.actionTarget(params[0], true)
	if !ok {
		return
	}
	text := strings.Join(params[1:], " ")
	if !validMessageText(text) {
		sm.uiHandler.PrintError(errors.New("invalid replacement text"))
		return
	}
	if target.MediaKind != "" {
		sm.uiHandler.PrintError(errors.New("attachment caption editing is not supported"))
		return
	}
	chat, err := validateChat(target.ChatId)
	if err != nil {
		sm.uiHandler.PrintError(err)
		return
	}
	wire := (*whatsmeow.Client)(nil).BuildEdit(chat, target.Id, &waE2E.Message{Conversation: proto.String(text)})
	sm.queueNetwork(func() {
		if _, err := sm.sendProtocol(chat, wire); err != nil {
			sm.uiHandler.PrintError(errors.New("edit was not accepted; original retained"))
			return
		}
		if _, err := sm.db.UpdateMessageText(target.ChatId, target.Id, text+" "+EditedMark); err != nil {
			sm.uiHandler.PrintError(err)
			return
		}
		sm.refreshPreviewAfterDelete(target)
		sm.showStatus(sm.refreshTarget(target.ChatId), "Message edited")
	})
}

func cmdReact(sm *SessionManager, _ *whatsmeow.Client, name string, params []string) {
	if len(params) != 2 {
		sm.printCommandUsage(name, "<message-id> <emoji|remove>")
		return
	}
	target, ok := sm.actionTarget(params[0], false)
	if !ok {
		return
	}
	emoji := params[1]
	if emoji == "remove" {
		emoji = ""
	}
	if emoji != "" && (strings.TrimSpace(emoji) == "" || !utf8.ValidString(emoji) || uniseg.GraphemeClusterCount(emoji) != 1 || len([]rune(emoji)) > 16 || SafeText(emoji) != emoji) {
		sm.uiHandler.PrintError(errors.New("reaction must be one visible character or emoji"))
		return
	}
	chat, err := validateChat(target.ChatId)
	if err != nil {
		sm.uiHandler.PrintError(err)
		return
	}
	sender := types.EmptyJID
	if !target.FromMe {
		sender, err = types.ParseJID(target.ContactId)
		if err != nil || sender.IsEmpty() {
			sm.uiHandler.PrintError(errors.New("message sender is unknown"))
			return
		}
	}
	client := sm.getClient()
	if client == nil && sm.sendOverride == nil {
		sm.uiHandler.PrintError(errors.New("not connected"))
		return
	}
	// BuildMessageKey needs our device for comparing incoming target senders.

	wire := client.BuildReaction(chat, sender, target.Id, emoji)
	sm.queueNetwork(func() {
		if _, err := sm.sendProtocol(chat, wire); err != nil {
			sm.uiHandler.PrintError(errors.New("reaction was not accepted"))
			return
		}
		if err := sm.db.SetReaction(target.ChatId, target.Id, "self", emoji, time.Now().UnixMilli()); err != nil {
			sm.uiHandler.PrintError(err)
			return
		}
		sm.showStatus(sm.refreshTarget(target.ChatId), "Reaction updated")
	})
}

func (md *MessageDatabase) SetReaction(chat, id, sender, emoji string, stamp int64) error {
	_, err := md.db.Exec(`INSERT INTO message_reactions(chat_id,message_id,sender,emoji,timestamp_ms)
 SELECT ?,?,?,?,? WHERE EXISTS(SELECT 1 FROM messages WHERE chat_id=? AND id=? AND text<>?)
 ON CONFLICT(chat_id,message_id,sender) DO UPDATE SET emoji=excluded.emoji,timestamp_ms=excluded.timestamp_ms
 WHERE excluded.timestamp_ms>=message_reactions.timestamp_ms`, chat, id, sender, emoji, stamp, chat, id, RevokedText)
	return err
}

func (md *MessageDatabase) MarkDelivery(chat, id string, level int) error {
	if level < 1 || level > 3 {
		return fmt.Errorf("invalid delivery level")
	}
	_, err := md.db.Exec(`UPDATE messages SET delivery=MAX(delivery,?) WHERE chat_id=? AND id=? AND from_me=1`, level, chat, id)
	return err
}
