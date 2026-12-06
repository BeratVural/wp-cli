// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/PalWorks/whatscli/config"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// LogoutStoredSession unlinks the stored device without starting a TUI or QR
// flow. The caller must hold the same lifetime lock as the interactive client.
func LogoutStoredSession(ctx context.Context) (bool, error) {
	return logoutStoredSession(ctx, func(d *store.Device) *whatsmeow.Client { return whatsmeow.NewClient(d, waLog.Noop) })
}

func logoutStoredSession(ctx context.Context, makeClient func(*store.Device) *whatsmeow.Client) (bool, error) {
	path := config.GetSessionFilePath() + ".db"
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err := config.PrivateSQLiteFile(path); err != nil {
		return false, err
	}
	container, err := sqlstore.New(ctx, "sqlite3", config.SQLiteDSN(path, url.Values{"_foreign_keys": {"on"}, "_busy_timeout": {"5000"}}), waLog.Noop)
	if err != nil {
		return false, err
	}
	defer container.Close()
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return false, err
	}
	if device.ID == nil {
		return false, nil
	}
	client := makeClient(device)
	client.EnableAutoReconnect = false
	client.InitialAutoReconnect = false
	client.BackgroundEventCtx = ctx
	defer client.Disconnect()
	ready := make(chan bool, 1)
	client.AddEventHandler(func(event interface{}) {
		switch event.(type) {
		case *events.Connected:
			select {
			case ready <- true:
			default:
			}
		case *events.LoggedOut:
			select {
			case ready <- false:
			default:
			}
		}
	})
	if err := client.ConnectContext(ctx); err != nil {
		return false, fmt.Errorf("logout could not connect; saved keys retained: %w", err)
	}
	select {
	case loggedIn := <-ready:
		if !loggedIn {
			return true, nil
		}
	case <-ctx.Done():
		return false, fmt.Errorf("logout cancelled; saved keys retained: %w", ctx.Err())
	}
	if err := client.Logout(ctx); err != nil {
		return false, fmt.Errorf("remote logout failed; retry or unlink from the phone: %w", err)
	}
	return true, nil
}
