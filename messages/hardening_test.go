// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSearchOutputDoesNotInterpretRemoteMarkup(t *testing.T) {
	sm, mock := newTestSessionManager(t)
	defer sm.Shutdown()
	sm.currentReceiver = "synthetic@s.whatsapp.net"
	if _, err := sm.db.AddMessage(Message{Id: "ESCAPE", ChatId: sm.currentReceiver, Text: "needle [red]\x1b[2J", ContactShort: "[\"fake\"]"}); err != nil {
		t.Fatal(err)
	}
	cmdSearch(sm, nil, "search", []string{"needle"})
	result := mock.Texts[len(mock.Texts)-1]
	if strings.ContainsRune(result, '\x1b') || !strings.Contains(result, "[red[]") || !strings.Contains(result, "[\"fake\"[]") {
		t.Fatalf("search markup injection: %q", result)
	}
}

func TestBoundedLiveWindowAndOlderNavigation(t *testing.T) {
	sm, mock := newTestSessionManager(t)
	defer sm.Shutdown()
	chat := "synthetic@s.whatsapp.net"
	for i := 0; i < 2500; i++ {
		if _, err := sm.db.AddMessage(Message{Id: fmt.Sprintf("M%04d", i), ChatId: chat, Timestamp: uint64(i + 1), Text: "synthetic"}); err != nil {
			t.Fatal(err)
		}
	}
	sm.currentReceiver = chat
	sm.viewAnchor = 1
	live := sm.getMessages(chat)
	if len(live) != maxDisplayMessages || live[0].Timestamp != 501 || live[len(live)-1].Timestamp != 2500 {
		t.Fatal("live window did not follow newest messages within its bound")
	}
	sm.browsingOlder = true
	older := sm.getMessages(chat)
	if len(older) != maxDisplayMessages || older[0].Timestamp != 1 || older[len(older)-1].Timestamp != 2000 {
		t.Fatal("bounded older history inaccessible")
	}
	cmdLatest(sm, nil, "latest", nil)
	if n := len(mock.Screens[len(mock.Screens)-1]); n != chatPageSize {
		t.Fatalf("latest view shows %d", n)
	}
}

func TestDraftSnapshotSurvivesRestartAndClearsDiscardedText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synthetic.db")
	open := func() *SessionManager {
		db, err := sql.Open("sqlite3", path)
		if err != nil {
			t.Fatal(err)
		}
		md := &MessageDatabase{}
		if err := md.InitWithDB(db); err != nil {
			t.Fatal(err)
		}
		return &SessionManager{db: md}
	}
	first := open()
	if err := first.SaveDrafts(map[string]string{"chat": "İyi günler\nTaslak 👋"}); err != nil {
		t.Fatal(err)
	}
	if err := first.Shutdown(); err != nil {
		t.Fatal(err)
	}
	second := open()
	drafts, err := second.LoadDrafts()
	if err != nil || drafts["chat"] != "İyi günler\nTaslak 👋" {
		t.Fatalf("draft persistence: %v %v", drafts, err)
	}
	if err := second.SaveDrafts(map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if err := second.Shutdown(); err != nil {
		t.Fatal(err)
	}
	third := open()
	defer third.Shutdown()
	drafts, err = third.LoadDrafts()
	if err != nil || len(drafts) != 0 {
		t.Fatal("discarded draft resurrected")
	}
	var integrity string
	if err := third.db.db.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("integrity: %s %v", integrity, err)
	}
}

func TestPendingUICommandsRestoredOnStop(t *testing.T) {
	sm, mock := newTestSessionManager(t)
	sm.CommandChannel <- Command{Name: "send", Params: []string{"synthetic@s.whatsapp.net", "accepted but not dispatched"}}
	sm.Stop()
	if len(mock.FailedSends) != 1 || mock.FailedSends[0].Text != "accepted but not dispatched" {
		t.Fatal("pending command text lost on shutdown")
	}
	sm.Shutdown()
}

func TestNotificationPreviewPrivacyAndMarkup(t *testing.T) {
	title, body := notificationText("private sender", "private message", false)
	if title != "WhatsApp" || body != "New message" {
		t.Fatal("private preview leaked")
	}
	title, body = notificationText("[red]\x1b[2JAli", "<b>İyi günler</b>\x1b]52;c;payload\a", true)
	if strings.ContainsAny(title+body, "\x1b\a") || strings.Contains(body, "payload") || !strings.Contains(body, "&lt;b&gt;") {
		t.Fatal("notification controls or markup survived")
	}
}

func TestDesktopNotificationIntegration(t *testing.T) {
	if os.Getenv("WA_TEST_DBUS") != "1" {
		t.Skip("explicit synthetic desktop integration run only")
	}
	operation, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sendDesktopNotification(operation, "wa integration check", "Synthetic local notification; no account data", 2000); err != nil {
		t.Fatal(err)
	}
}
