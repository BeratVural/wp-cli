// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"fmt"
	"os"
)

// queueUI admits updates before shutdown and tracks them until tview has
// executed them. Normal quit drains the backend and these updates before Stop.
func queueUI(update func()) {
	target := ctx
	startUIWork(func() { target.App.QueueUpdateDraw(update) })
}

func startUIWork(work func()) {
	target := ctx
	if target == nil || target.App == nil {
		return
	}
	target.uiMu.Lock()
	if target.uiClosing {
		target.uiMu.Unlock()
		return
	}
	target.uiWork.Add(1)
	target.uiMu.Unlock()
	go func() { defer target.uiWork.Done(); work() }()
}

func requestQuit() {
	target := ctx
	target.quitOnce.Do(func() {
		target.Quitting = true
		if target.uiCancel != nil {
			target.uiCancel()
		}
		go func() {
			if target.SessionManager != nil {
				if err := target.SessionManager.Shutdown(); err != nil {
					// No raw database or protocol error is emitted during cleanup.
					fmt.Fprintln(os.Stderr, "wa: local session cleanup failed; data retained where possible")
				}
			}
			target.uiMu.Lock()
			target.uiClosing = true
			target.uiMu.Unlock()
			target.uiWork.Wait()
			target.App.QueueUpdate(func() { target.App.Stop() })
		}()
	})
}

func uiContext() context.Context {
	if ctx.uiCtx != nil {
		return ctx.uiCtx
	}
	return context.Background()
}
