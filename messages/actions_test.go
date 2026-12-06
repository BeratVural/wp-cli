// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"golang.org/x/sys/unix"
	"google.golang.org/protobuf/proto"
)

func actionManager(t *testing.T) (*SessionManager, *MockUiHandler) {
	t.Helper()
	sm, mock := newTestSessionManager(t)
	sm.currentReceiver = "peer@s.whatsapp.net"
	t.Cleanup(func() { sm.Shutdown() })
	return sm, mock
}

func drainNetwork(t *testing.T, sm *SessionManager) {
	t.Helper()
	done := make(chan struct{})
	if !sm.queueNetwork(func() { close(done) }) {
		t.Fatal("network barrier rejected")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("network worker did not finish")
	}
}

func TestReplyUsesQuotedContextAndPersists(t *testing.T) {
	sm, _ := actionManager(t)
	target := Message{Id: "ORIGINAL", ChatId: sm.currentReceiver, ContactId: sm.currentReceiver, Text: "İlk mesaj 👋", Timestamp: 1}
	if _, err := sm.db.AddMessage(target); err != nil {
		t.Fatal(err)
	}
	var wire *waE2E.Message
	sm.sendOverride = func(_ context.Context, chat types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		wire = message
		if chat.String() != target.ChatId {
			return whatsmeow.SendResponse{}, errors.New("wrong recipient")
		}
		return whatsmeow.SendResponse{ID: "REPLY", Timestamp: time.Unix(5, 0)}, nil
	}
	cmdReply(sm, nil, "reply", []string{target.Id, "Yanıt\nİkinci satır"})
	drainNetwork(t, sm)
	info := wire.GetExtendedTextMessage().GetContextInfo()
	if info.GetStanzaID() != target.Id || info.GetParticipant() != target.ContactId || info.GetQuotedMessage().GetConversation() != target.Text {
		t.Fatal("reply context mismatch")
	}
	stored, found, err := sm.db.GetMessage("REPLY")
	if err != nil || !found || stored.ReplyID != target.Id || stored.ReplyText != target.Text || stored.Text != "Yanıt\nİkinci satır" || stored.Delivery != 1 {
		t.Fatalf("reply not persisted: %+v %v", stored, err)
	}
	conversations, err := sm.db.GetConversations()
	if err != nil || len(conversations) != 1 || conversations[0].LastMsgTime != 5 {
		t.Fatal("sent message did not update conversation")
	}
}

func TestMessageActionsRejectWrongChatAndForeignEdits(t *testing.T) {
	sm, mock := actionManager(t)
	for _, m := range []Message{{Id: "OTHER", ChatId: "other@s.whatsapp.net", FromMe: true, Text: "x"}, {Id: "FOREIGN", ChatId: sm.currentReceiver, Text: "original"}} {
		if _, err := sm.db.AddMessage(m); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	sm.sendOverride = func(context.Context, types.JID, *waE2E.Message) (whatsmeow.SendResponse, error) {
		calls++
		return whatsmeow.SendResponse{}, nil
	}
	cmdReply(sm, nil, "reply", []string{"OTHER", "no"})
	cmdEdit(sm, nil, "edit", []string{"FOREIGN", "no"})
	cmdReact(sm, nil, "react", []string{"OTHER", "👍"})
	drainNetwork(t, sm)
	if calls != 0 || len(mock.Errors) != 3 {
		t.Fatalf("invalid actions escaped validation: %d %v", calls, mock.Errors)
	}
}

func TestEditFailureKeepsOriginalAndSendRestoresDraft(t *testing.T) {
	sm, mock := actionManager(t)
	if _, err := sm.db.AddMessage(Message{Id: "OWN", ChatId: sm.currentReceiver, FromMe: true, Text: "original"}); err != nil {
		t.Fatal(err)
	}
	sm.sendOverride = func(context.Context, types.JID, *waE2E.Message) (whatsmeow.SendResponse, error) {
		return whatsmeow.SendResponse{}, errors.New("synthetic outage")
	}
	cmdEdit(sm, nil, "edit", []string{"OWN", "replacement"})
	sm.sendText(sm.currentReceiver, "kaybolmasın\nİyi günler")
	drainNetwork(t, sm)
	original, _, _ := sm.db.GetMessage("OWN")
	if original.Text != "original" {
		t.Fatal("failed edit changed local history")
	}
	if len(mock.FailedSends) != 1 || mock.FailedSends[0].Text != "kaybolmasın\nİyi günler" {
		t.Fatal("failed message draft lost")
	}
}

func TestEditAndReactionUseProtocolBuilders(t *testing.T) {
	sm, _ := actionManager(t)
	if _, err := sm.db.AddMessage(Message{Id: "OWN", ChatId: sm.currentReceiver, FromMe: true, Text: "old"}); err != nil {
		t.Fatal(err)
	}
	var sent []*waE2E.Message
	sm.sendOverride = func(_ context.Context, _ types.JID, msg *waE2E.Message) (whatsmeow.SendResponse, error) {
		sent = append(sent, msg)
		return whatsmeow.SendResponse{ID: "ACK"}, nil
	}
	cmdEdit(sm, nil, "edit", []string{"OWN", "yeni"})
	cmdReact(sm, nil, "react", []string{"OWN", "👍🏽"})
	drainNetwork(t, sm)
	if len(sent) != 2 || sent[0].GetEditedMessage().GetMessage().GetProtocolMessage().GetEditedMessage().GetConversation() != "yeni" || sent[1].GetReactionMessage().GetText() != "👍🏽" {
		t.Fatal("invalid protocol messages")
	}
	stored, found, err := sm.db.GetMessage("OWN")
	if err != nil || !found {
		t.Fatalf("stored action result: %v", err)
	}
	if stored.Text != "yeni "+EditedMark || stored.Reactions != "👍🏽" {
		t.Fatalf("actions not stored: %+v", stored)
	}
}

func TestReceiptAndReactionScopesAndOrdering(t *testing.T) {
	sm, _ := actionManager(t)
	peer := types.NewJID("peer", types.DefaultUserServer)
	other := types.NewJID("other", types.DefaultUserServer)
	if _, err := sm.db.AddMessage(Message{Id: "OWN", ChatId: sm.currentReceiver, FromMe: true, Text: "hello", Delivery: 1}); err != nil {
		t.Fatal(err)
	}
	source := types.MessageSource{Chat: peer, Sender: peer}
	sm.handleReceipt(&events.Receipt{MessageSource: types.MessageSource{Chat: other, Sender: other}, MessageIDs: []string{"OWN"}, Type: types.ReceiptTypeRead})
	original, _, _ := sm.db.GetMessage("OWN")
	if original.Delivery != 1 {
		t.Fatal("cross-chat receipt changed status")
	}
	sm.handleReceipt(&events.Receipt{MessageSource: source, MessageIDs: []string{"OWN"}, Type: types.ReceiptTypeRead})
	sm.handleReceipt(&events.Receipt{MessageSource: source, MessageIDs: []string{"OWN"}, Type: types.ReceiptTypeDelivered})
	original, _, _ = sm.db.GetMessage("OWN")
	if original.Delivery != 3 {
		t.Fatal("delivery regressed")
	}
	reaction := func(text string, stamp int64) *waE2E.ReactionMessage {
		return &waE2E.ReactionMessage{Key: &waCommon.MessageKey{ID: proto.String("OWN")}, Text: proto.String(text), SenderTimestampMS: proto.Int64(stamp)}
	}
	sm.handleReaction(source, reaction("👍", 20))
	sm.handleReaction(source, reaction("👎", 10))
	original, _, _ = sm.db.GetMessage("OWN")
	if original.Reactions != "👍" {
		t.Fatal("old reaction replaced new reaction")
	}
	sm.handleReaction(types.MessageSource{Chat: other, Sender: other}, reaction("👎", 30))
	original, _, _ = sm.db.GetMessage("OWN")
	if original.Reactions != "👍" {
		t.Fatal("cross-chat reaction applied")
	}
	sm.handleReaction(source, reaction("", 40))
	original, _, _ = sm.db.GetMessage("OWN")
	if original.Reactions != "" {
		t.Fatal("reaction removal ignored")
	}
}

func TestAttachmentReadIsBoundedAndRejectsSpecialFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file  with spaces.txt")
	if err := os.WriteFile(file, []byte("İyi günler"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAttachment(file, 3); err == nil {
		t.Fatal("oversized file accepted")
	}
	if data, err := readAttachment(file, 100); err != nil || string(data) != "İyi günler" {
		t.Fatalf("attachment read: %q %v", data, err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAttachment(fifo, 100); err == nil {
		t.Fatal("FIFO accepted")
	}
	if _, err := readAttachment(dir, 100); err == nil {
		t.Fatal("directory accepted")
	}
}

func TestIncomingReplySurvivesStorageAndHistoryReads(t *testing.T) {
	sm, _ := actionManager(t)
	wire := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: proto.String("Yanıt"), ContextInfo: &waE2E.ContextInfo{StanzaID: proto.String("ORIGINAL"), Participant: proto.String(sm.currentReceiver), QuotedMessage: &waE2E.Message{Conversation: proto.String("Alıntı 👋")}},
	}}
	msg := Message{Id: "INCOMING", ChatId: sm.currentReceiver, Text: "Yanıt"}
	attachReply(&msg, wire)
	if _, err := sm.db.AddMessage(msg); err != nil {
		t.Fatal(err)
	}
	history, err := sm.db.GetMessages(sm.currentReceiver)
	if err != nil || len(history) != 1 || history[0].ReplyID != "ORIGINAL" || history[0].ReplyText != "Alıntı 👋" {
		t.Fatalf("lost incoming quotation: %+v %v", history, err)
	}
}
