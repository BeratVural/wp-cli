// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/adrg/xdg"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func isolatedSessionPaths(t *testing.T) {
	t.Helper()
	t.Cleanup(xdg.Reload)
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(base, "data"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(base, "cache"))
	xdg.Reload()
}

func storedSyntheticSession(t *testing.T) (*SessionManager, *whatsmeow.Client) {
	t.Helper()
	sm := &SessionManager{uiHandler: NewMockUiHandler(), StatusChannel: make(chan StatusMsg, 10)}
	sm.eventHandler = &eventHandler{sm: sm}
	client, err := sm.getConnection()
	if err != nil {
		t.Fatal(err)
	}
	// NewDevice provides fresh random test keys. These are not real credentials
	// and are never sent over a network or printed by the test.
	id := types.NewJID("synthetic-device", types.DefaultUserServer)
	client.Store.ID = &id
	client.Store.Account = &waAdv.ADVSignedDeviceIdentity{Details: []byte("synthetic"), AccountSignature: make([]byte, 64), AccountSignatureKey: make([]byte, 32), DeviceSignature: make([]byte, 64)}
	if err := client.Store.Save(sm.rootContext()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sm.Shutdown() })
	return sm, client
}

type failingTransport struct{ calls atomic.Int32 }

func (f *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	f.calls.Add(1)
	return nil, errors.New("synthetic network outage")
}

func TestSessionReuseAndPersistenceWithoutNetwork(t *testing.T) {
	isolatedSessionPaths(t)
	sm, client := storedSyntheticSession(t)
	originalContainer := sm.container
	transport := &failingTransport{}
	client.SetWebsocketHTTPClient(&http.Client{Transport: transport})
	for i := 0; i < 3; i++ {
		if err := sm.login(); err == nil {
			t.Fatal("outage unexpectedly connected")
		}
		if client.Store.Deleted || client.Store.ID == nil {
			t.Fatal("network failure deleted device keys")
		}
		reused, err := sm.getConnection()
		if err != nil || reused != client || sm.container != originalContainer {
			t.Fatal("connection/store was replaced on retry")
		}
	}
	if transport.calls.Load() != 3 {
		t.Fatalf("fake transport calls: %d", transport.calls.Load())
	}
	if client.EnableAutoReconnect || client.InitialAutoReconnect {
		t.Fatal("competing reconnect loop enabled")
	}
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
	second := &SessionManager{}
	reopened, err := second.getConnection()
	if err != nil {
		t.Fatal(err)
	}
	defer second.Shutdown()
	if reopened.Store.ID == nil || reopened.Store.ID.User != "synthetic-device" {
		t.Fatal("synthetic device did not persist")
	}
	info, err := os.Stat(config.GetSessionFilePath() + ".db")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("session file permissions: %v %v", info, err)
	}
}

func TestConcurrentConnectionInitialization(t *testing.T) {
	isolatedSessionPaths(t)
	sm := &SessionManager{}
	defer sm.Shutdown()
	var wg sync.WaitGroup
	clients := make(chan *whatsmeow.Client, 12)
	errs := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c, err := sm.getConnection(); clients <- c; errs <- err }()
	}
	wg.Wait()
	close(clients)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var first *whatsmeow.Client
	for c := range clients {
		if first == nil {
			first = c
		}
		if c != first {
			t.Fatal("concurrent initialization created multiple clients")
		}
	}
}

func TestConfirmedLogoutAllowsFreshPairingDevice(t *testing.T) {
	isolatedSessionPaths(t)
	sm, original := storedSyntheticSession(t)
	if err := original.Store.Delete(sm.rootContext()); err != nil {
		t.Fatal(err)
	}
	fresh, err := sm.getConnection()
	if err != nil {
		t.Fatal(err)
	}
	if fresh == original || fresh.Store.Deleted || fresh.Store.ID != nil {
		t.Fatal("explicit login reused an invalidated device")
	}
}

func TestShutdownDrainsAdmittedWork(t *testing.T) {
	sm, mock := newTestSessionManager(t)
	started := make(chan struct{})
	completed := make(chan struct{})
	sm.startConnectionAction(func() error {
		close(started)
		<-sm.rootContext().Done()
		if _, err := sm.db.CountMessages("synthetic"); err != nil {
			return err
		}
		close(completed)
		return nil
	})
	<-started
	sm.execCommand(Command{Name: "help"})
	if mock.HelpCalled != 1 {
		t.Fatal("connection wait blocked command processing")
	}
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-completed:
	default:
		t.Fatal("database closed before worker finished")
	}
	if sm.goTask(func() { t.Error("work admitted after shutdown") }) {
		t.Fatal("late work admitted")
	}
	if err := sm.StartManager(); err == nil {
		t.Fatal("cancelled manager restarted")
	}
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestDisconnectCancelsPairingWithoutWaitingForCommandLoop(t *testing.T) {
	sm, _ := newTestSessionManager(t)
	attempt, cancel := context.WithCancel(sm.rootContext())
	sm.attemptCtx, sm.attemptCancel = attempt, cancel
	entered := make(chan struct{})
	sm.startConnectionAction(func() error { close(entered); <-attempt.Done(); return attempt.Err() })
	<-entered
	cmdDisconnect(sm, nil, "disconnect", nil)
	select {
	case <-attempt.Done():
	case <-time.After(time.Second):
		t.Fatal("pairing not cancelled")
	}
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestResetRequiresConfirmationAndClosesBeforePurge(t *testing.T) {
	isolatedSessionPaths(t)
	sm, mock := newTestSessionManager(t)
	sm.storagePrefix = config.GetSessionFilePath()
	for _, suffix := range []string{".db", ".db-wal", "_meta.db", "_meta.db-shm"} {
		if err := config.PrivateFile(sm.storagePrefix + suffix); err != nil {
			t.Fatal(err)
		}
	}
	cmdReset(sm, nil, "reset", nil)
	if sm.resetOnShutdown || mock.QuitCalled != 0 {
		t.Fatal("unconfirmed reset changed lifecycle")
	}
	cmdReset(sm, nil, "reset", []string{"confirm"})
	if !sm.resetOnShutdown || mock.QuitCalled != 1 {
		t.Fatal("confirmed reset did not schedule exit")
	}
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{".db", ".db-wal", "_meta.db", "_meta.db-shm"} {
		if _, err := os.Lstat(sm.storagePrefix + suffix); !os.IsNotExist(err) {
			t.Fatal("reset left session file")
		}
	}
}

func TestPurgeDoesNotFollowSymlink(t *testing.T) {
	dir := t.TempDir()
	prefix := filepath.Join(dir, "session")
	target := filepath.Join(dir, "untouched")
	if err := os.WriteFile(target, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, prefix+".db"); err != nil {
		t.Fatal(err)
	}
	if err := purgeLocalSession(prefix); err == nil {
		t.Fatal("reset accepted non-regular database")
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal("symlink target removed")
	}
}

func TestLogoutNetworkFailureRetainsStoredSession(t *testing.T) {
	isolatedSessionPaths(t)
	sm, _ := storedSyntheticSession(t)
	if err := sm.Shutdown(); err != nil {
		t.Fatal(err)
	}
	transport := &failingTransport{}
	operation, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := logoutStoredSession(operation, func(d *store.Device) *whatsmeow.Client {
		client := whatsmeow.NewClient(d, waLog.Noop)
		client.SetWebsocketHTTPClient(&http.Client{Transport: transport})
		return client
	})
	if err == nil || transport.calls.Load() != 1 {
		t.Fatal("logout did not use failing transport")
	}
	check := &SessionManager{}
	defer check.Shutdown()
	client, err := check.getConnection()
	if err != nil {
		t.Fatal(err)
	}
	if client.Store.ID == nil || client.Store.Deleted {
		t.Fatal("failed remote logout removed local keys")
	}
}
