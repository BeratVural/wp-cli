// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/godbus/dbus/v5"
)

type notificationInput struct{ title, body string }

func notificationText(title, body string, preview bool) (string, string) {
	if !preview {
		return "WhatsApp", "New message"
	}
	limit := func(s string, n int) string {
		r := []rune(SafeLabel(s))
		if len(r) > n {
			return string(r[:n]) + "…"
		}
		return string(r)
	}
	return html.EscapeString(limit(title, 100)), html.EscapeString(limit(body, 300))
}

func sendDesktopNotification(parent context.Context, title, body string, timeout int32) error {
	operation, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	connection, err := dbus.ConnectSessionBus(dbus.WithContext(operation))
	if err != nil {
		return errors.New("desktop notification service is unavailable")
	}
	defer connection.Close()
	var id uint32
	err = connection.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications").CallWithContext(operation, "org.freedesktop.Notifications.Notify", 0,
		"wa", uint32(0), "", title, body, []string{}, map[string]dbus.Variant{}, timeout).Store(&id)
	if err != nil {
		return errors.New("desktop notification was not accepted")
	}
	return nil
}

func notify(title, body string) error { return notifyContext(context.Background(), title, body) }

func notifyContext(parent context.Context, title, body string) error {
	if !config.Config.General.EnableNotifications {
		return nil
	}
	if config.Config.General.UseTerminalBell {
		_, err := fmt.Print("\a")
		return err
	}
	title, body = notificationText(title, body, config.Config.General.NotificationPreview)
	return sendDesktopNotification(parent, title, body, int32(config.Config.General.NotificationTimeout*1000))
}

func (sm *SessionManager) queueNotification(title, body string) {
	if !config.Config.General.EnableNotifications || sm.rootContext().Err() != nil {
		return
	}
	sm.notificationOnce.Do(func() {
		sm.notifications = make(chan notificationInput, 10)
		sm.goTask(func() {
			for {
				select {
				case <-sm.rootContext().Done():
					return
				case message := <-sm.notifications:
					if err := notifyContext(sm.rootContext(), message.title, message.body); err != nil && sm.rootContext().Err() == nil {
						sm.uiHandler.PrintError(err)
					}
				}
			}
		})
	})
	input := notificationInput{title, body}
	select {
	case sm.notifications <- input:
	default:
		// Keep the most recent notifications without unbounded goroutine growth.
		select {
		case <-sm.notifications:
		default:
		}
		select {
		case sm.notifications <- input:
		default:
		}
	}
}
