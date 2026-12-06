// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"go.mau.fi/whatsmeow"
)

func cmdLogin(sm *SessionManager, client *whatsmeow.Client, cmdName string, params []string) {
	sm.startConnectionAction(func() error {
		sm.mu.Lock()
		sm.loggedOut = false
		sm.mu.Unlock()
		return sm.loginUnlocked()
	})
}

func cmdDisconnect(sm *SessionManager, client *whatsmeow.Client, cmdName string, params []string) {
	sm.cancelConnection()
	sm.goTask(func() { _ = sm.disconnect() })
}

func cmdLogout(sm *SessionManager, client *whatsmeow.Client, cmdName string, params []string) {
	sm.startConnectionAction(sm.logout)
}

func cmdReset(sm *SessionManager, client *whatsmeow.Client, cmdName string, params []string) {
	if len(params) != 1 || params[0] != "confirm" {
		sm.uiHandler.PrintText("Reset deletes local session keys and message history. It does not unlink the device on your phone. Use /logout first when possible. To proceed: /reset confirm")
		return
	}
	sm.mu.Lock()
	sm.resetOnShutdown = true
	sm.mu.Unlock()
	sm.uiHandler.Quit()
}
