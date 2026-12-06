// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/qrcode"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// SetDebug is retained for source compatibility. Protocol logging is disabled
// because it can expose identifiers, message contents and session metadata.
func (sm *SessionManager) SetDebug(_ bool) {}

// getConnection creates or returns the existing WhatsApp client.
func (sm *SessionManager) getConnection() (*whatsmeow.Client, error) {
	sm.connectionInit.Lock()
	defer sm.connectionInit.Unlock()
	if err := sm.rootContext().Err(); err != nil {
		return nil, err
	}
	if client := sm.getClient(); client != nil {
		if !client.Store.Deleted {
			return client, nil
		}
		// A confirmed server logout invalidates this device object. Explicit
		// login must create a fresh device instead of retrying a deleted store.
		client.RemoveEventHandlers()
		client.Disconnect()
		sm.mu.Lock()
		oldStore := sm.container
		sm.client, sm.container = nil, nil
		sm.mu.Unlock()
		if oldStore != nil {
			if err := oldStore.Close(); err != nil {
				return nil, err
			}
		}
	}
	path := config.GetSessionFilePath() + ".db"
	if err := config.PrivateSQLiteFile(path); err != nil {
		return nil, err
	}
	container, err := sqlstore.New(sm.rootContext(), "sqlite3", config.SQLiteDSN(path, url.Values{"_foreign_keys": {"on"}, "_busy_timeout": {"5000"}}), waLog.Noop)
	if err != nil {
		return nil, fmt.Errorf("open session store: %w", err)
	}
	device, err := container.GetFirstDevice(sm.rootContext())
	if err != nil {
		container.Close()
		return nil, fmt.Errorf("load device: %w", err)
	}
	client := whatsmeow.NewClient(device, waLog.Noop)
	// The manager alone owns retry policy. Two independent retry loops can
	// otherwise open concurrent sockets and replace each other's sessions.
	client.EnableAutoReconnect = false
	client.InitialAutoReconnect = false
	client.BackgroundEventCtx = sm.rootContext()
	client.AddEventHandler(func(event interface{}) {
		if !sm.beginWork() {
			return
		}
		defer sm.workers.Done()
		sm.eventHandler.Handle(event)
	})
	sm.mu.Lock()
	if sm.shuttingDown {
		sm.mu.Unlock()
		container.Close()
		return nil, context.Canceled
	}
	sm.client, sm.container = client, container
	sm.mu.Unlock()
	return client, nil
}

// startConnectionAction keeps login/QR/logout waits off the command loop and
// admits at most one account operation at a time.
func (sm *SessionManager) startConnectionAction(action func() error) {
	if !sm.connectionOp.TryLock() {
		sm.uiHandler.PrintError(errors.New("a connection operation is already in progress"))
		return
	}
	if !sm.goTask(func() {
		defer sm.connectionOp.Unlock()
		if err := action(); err != nil && sm.rootContext().Err() == nil {
			sm.uiHandler.PrintError(err)
		}
	}) {
		sm.connectionOp.Unlock()
	}
}

// getClient safely returns the current client pointer under a read lock.
func (sm *SessionManager) getClient() *whatsmeow.Client {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.client
}

// login logs in the user. It tries to see if a session already exists. If not,
// tries to create a new one using qr scanned on the terminal.
func (sm *SessionManager) login() error {
	if !sm.connectionOp.TryLock() {
		return errors.New("connection operation already in progress")
	}
	defer sm.connectionOp.Unlock()
	return sm.loginUnlocked()
}

func (sm *SessionManager) loginUnlocked() error {
	client, err := sm.getConnection()
	if err != nil {
		return err
	}
	if client.IsConnected() {
		return nil
	}
	attempt, cancel := context.WithCancel(sm.rootContext())
	sm.mu.Lock()
	if sm.attemptCancel != nil {
		sm.attemptCancel()
	}
	sm.attemptCtx, sm.attemptCancel = attempt, cancel
	sm.mu.Unlock()
	err = sm.loginWithConnection(client)
	if err != nil {
		cancel()
		client.Disconnect()
	}
	return err
}

func (sm *SessionManager) connectionContext() context.Context {
	sm.mu.RLock()
	attempt := sm.attemptCtx
	sm.mu.RUnlock()
	if attempt != nil {
		return attempt
	}
	return sm.rootContext()
}

func (sm *SessionManager) cancelConnection() {
	sm.mu.Lock()
	sm.loggedOut = true
	cancel := sm.attemptCancel
	sm.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (sm *SessionManager) loginWithConnection(client *whatsmeow.Client) error {
	if client.IsConnected() {
		return nil
	}
	sm.uiHandler.PrintText("connecting...")
	if client.Store.ID == nil {
		return sm.loginWithQRCode(client)
	}
	// Network failures never delete credentials or fall back to pairing. A
	// confirmed LoggedOut event is the only server-driven invalidation.
	if err := client.ConnectContext(sm.connectionContext()); err != nil {
		return fmt.Errorf("connection failed; saved session retained: %w", err)
	}
	return nil // Connected event, not socket creation, confirms successful login.
}

// loginWithQRCode handles the QR code pairing flow.
func (sm *SessionManager) loginWithQRCode(client *whatsmeow.Client) error {
	sm.uiHandler.PrintText("Please scan the QR code with your phone")

	// Request QR code
	qrChan, err := client.GetQRChannel(sm.connectionContext())
	if err != nil {
		return fmt.Errorf("failed to get QR channel: %v", err)
	}
	err = client.ConnectContext(sm.connectionContext())
	if err != nil {
		return fmt.Errorf("error connecting to WhatsApp: %v", err)
	}

	return sm.consumeQREvents(qrChan)
}

// consumeQREvents reacts only to QR lifecycle events and cancellation. A
// closed channel is terminal, not a zero-value event to retry in a busy loop.
func (sm *SessionManager) consumeQREvents(qrChan <-chan whatsmeow.QRChannelItem) error {
	qrCount := 0
	for {
		select {
		case <-sm.connectionContext().Done():
			return sm.connectionContext().Err()
		case evt, ok := <-qrChan:
			if !ok {
				return errors.New("QR pairing ended without success; use /login to retry")
			}
			switch evt.Event {
			case "code":
				qrCount++
				if qrCount > 6 {
					return errors.New("QR code attempt limit reached")
				}
				qr := qrcode.New().Get(evt.Code)
				sm.uiHandler.UpdateQR(string(*qr), qrCount, int(evt.Timeout.Seconds()))
			case "success":
				sm.uiHandler.ReplaceText("Device paired; waiting for the connection")
				return nil

			case "timeout", "error":
				return errors.New("QR pairing timed out or failed; use /login to retry")
			}
		}
	}
}

// disconnect disconnects the WhatsApp session.
func (sm *SessionManager) disconnect() error {
	sm.cancelConnection()
	if client := sm.getClient(); client != nil {
		client.Disconnect()
	}
	sm.publishStatus(false, nil)
	return nil
}

// scheduleReconnect attempts to re-establish the WhatsApp connection using
// exponential backoff: 2s → 4s → 8s → 16s → 30s, max 5 attempts.
func (sm *SessionManager) scheduleReconnect() {
	backoff := 2 * time.Second
	const maxBackoff = 30 * time.Second
	const maxAttempts = 5

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		// Check if we should still reconnect
		sm.mu.RLock()
		abort := sm.loggedOut || !sm.started
		sm.mu.RUnlock()
		if abort {
			sm.mu.Lock()
			sm.reconnecting = false
			sm.mu.Unlock()
			return
		}

		sm.uiHandler.PrintText(fmt.Sprintf("Reconnecting in %v... (attempt %d/%d)", backoff, attempt, maxAttempts))

		// Wait with backoff — check stop channel to allow clean shutdown
		select {
		case <-sm.stop:
			sm.mu.Lock()
			sm.reconnecting = false
			sm.mu.Unlock()
			return
		case <-time.After(backoff):
		}

		// Re-check after wait — Shutdown() may have run during the backoff (audit R-5).
		sm.mu.RLock()
		abortAfterWait := sm.loggedOut || !sm.started
		sm.mu.RUnlock()
		if abortAfterWait {
			sm.mu.Lock()
			sm.reconnecting = false
			sm.mu.Unlock()
			return
		}

		if err := sm.login(); err != nil {
			sm.uiHandler.PrintText(fmt.Sprintf("Reconnect attempt %d failed; saved session retained", attempt))
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// Success — reconnecting flag will be cleared by Connected event
		return
	}

	sm.mu.Lock()
	sm.reconnecting = false
	sm.mu.Unlock()
	sm.uiHandler.PrintError(errors.New("auto-reconnect failed after 5 attempts — use /connect to retry"))
}

// logout asks WhatsApp to unlink this device. Failure retains local keys so
// the user can retry; disconnect alone must never masquerade as logout.
func (sm *SessionManager) logout() error {
	client := sm.getClient()
	if client == nil || client.Store.ID == nil {
		sm.uiHandler.PrintText("No paired session")
		return nil
	}
	sm.mu.Lock()
	sm.loggedOut = true
	sm.mu.Unlock()
	if !client.IsConnected() {
		return errors.New("connect before logging out; session keys were retained")
	}
	ctx, cancel := context.WithTimeout(sm.rootContext(), 30*time.Second)
	defer cancel()
	if err := client.Logout(ctx); err != nil {
		return fmt.Errorf("remote logout failed; session keys retained unless the server already removed them: %w", err)
	}
	sm.mu.Lock()
	container := sm.container
	sm.client = nil
	sm.container = nil
	sm.mu.Unlock()
	client.RemoveEventHandlers()
	if container != nil {
		if err := container.Close(); err != nil {
			return err
		}
	}
	sm.publishStatus(false, nil)
	sm.uiHandler.PrintText("Device unlinked; local message history retained")
	return nil
}
