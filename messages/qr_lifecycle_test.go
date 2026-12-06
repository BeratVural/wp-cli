// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
)

func TestQRClosedAndTimeout(t *testing.T) {
	for _, event := range []string{"closed", "timeout", "error"} {
		t.Run(event, func(t *testing.T) {
			sm := &SessionManager{uiHandler: NewMockUiHandler()}
			defer sm.rootCancelForTest()
			ch := make(chan whatsmeow.QRChannelItem, 1)
			if event != "closed" {
				ch <- whatsmeow.QRChannelItem{Event: event}
			}
			close(ch)
			done := make(chan error, 1)
			go func() { done <- sm.consumeQREvents(ch) }()
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("terminal QR state accepted")
				}
			case <-time.After(time.Second):
				t.Fatal("closed QR channel did not terminate")
			}
		})
	}
}

func (sm *SessionManager) rootCancelForTest() { sm.rootContext(); sm.rootCancel() }

func TestQRCancelled(t *testing.T) {
	sm := &SessionManager{uiHandler: NewMockUiHandler()}
	sm.rootCancelForTest()
	err := sm.consumeQREvents(make(chan whatsmeow.QRChannelItem))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestQRLimit(t *testing.T) {
	sm := &SessionManager{uiHandler: NewMockUiHandler()}
	defer sm.rootCancelForTest()
	ch := make(chan whatsmeow.QRChannelItem, 7)
	for i := 0; i < 7; i++ {
		ch <- whatsmeow.QRChannelItem{Event: "code", Code: "synthetic-not-a-session", Timeout: time.Minute}
	}
	err := sm.consumeQREvents(ch)
	if err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("got %v", err)
	}
}
