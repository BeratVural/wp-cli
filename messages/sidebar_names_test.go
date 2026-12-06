// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestSidebarNamesAfterNameOnlyHistory(t *testing.T) {
	sm, _ := newTestSessionManager(t)
	jid := "905550001111@s.whatsapp.net"
	sm.updateSentConversation(Message{ChatId: jid, Timestamp: 10, Text: "test"})
	sm.storeHistorySync(&waHistorySync.HistorySync{
		Pushnames: []*waHistorySync.Pushname{{ID: proto.String(jid), Pushname: proto.String("Ayşe")}},
	}, testParser)
	if got := sm.convByJID[jid].Name; got != "Ayşe" {
		t.Fatalf("name-only sync label = %q", got)
	}
	rows, err := sm.db.GetConversations()
	if err != nil || len(rows) != 1 || rows[0].Name != "Ayşe" {
		t.Fatalf("name not persisted: %+v, %v", rows, err)
	}
}

func TestSidebarNamesRefreshOnContactEvents(t *testing.T) {
	for _, event := range []interface{}{
		&events.Contact{JID: pnJID("905550001111")},
		&events.PushName{JID: pnJID("905550001111")},
		&events.BusinessName{JID: pnJID("905550001111")},
	} {
		sm, _ := newTestSessionManager(t)
		jid := "905550001111@s.whatsapp.net"
		sm.updateSentConversation(Message{ChatId: jid, Timestamp: 10})
		sm.contactNamesOverride = fakeContacts{jid: {"Ayşe Yılmaz", "Ayşe"}}.names
		(&eventHandler{sm: sm}).Handle(event)
		if got := sm.convByJID[jid].Name; got != "Ayşe Yılmaz" {
			t.Errorf("%T: got %q", event, got)
		}
	}
}

func TestSidebarNamesSavedContactWinsHistory(t *testing.T) {
	sm, _ := newTestSessionManager(t)
	jid := "905550001111@s.whatsapp.net"
	sm.contactNamesOverride = fakeContacts{jid: {"Ayşe Yılmaz", "Ayşe"}}.names
	sm.storeHistorySync(&waHistorySync.HistorySync{
		Conversations: []*waHistorySync.Conversation{{ID: proto.String(jid), LastMsgTimestamp: proto.Uint64(10)}},
		Pushnames:     []*waHistorySync.Pushname{{ID: proto.String(jid), Pushname: proto.String("Profile name")}},
	}, testParser)
	if got := sm.convByJID[jid].Name; got != "Ayşe Yılmaz" {
		t.Fatalf("history label = %q", got)
	}
}

func TestSidebarNamesUnnamedContactsKeepExistingName(t *testing.T) {
	sm, _ := newTestSessionManager(t)
	jid := "905550001111@s.whatsapp.net"
	sm.contactNamesOverride = fakeContacts{jid: {"Ayşe Yılmaz", ""}}.names
	sm.updateSentConversation(Message{ChatId: jid, Timestamp: 10})
	sm.importContacts(map[types.JID]types.ContactInfo{pnJID("905550001111"): {Found: true}}, nil)
	if got := sm.convByJID[jid].Name; got != "Ayşe Yılmaz" {
		t.Fatalf("saved label replaced by number: %q", got)
	}
}
