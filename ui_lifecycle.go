// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"fmt"
	"maps"
	"os"
)

// queueUI admits updates before shutdown and tracks them until tview has
// executed them. Normal quit drains the backend and these updates before Stop.
func queueUI(update func()) bool {
	target := ctx
	return startUIWork(func() { target.App.QueueUpdateDraw(update) })
}

func startUIWork(work func()) bool {
	target := ctx
	if target == nil || target.App == nil {
		return false
	}
	target.uiMu.Lock()
	if target.uiClosing {
		target.uiMu.Unlock()
		return false
	}
	target.uiWork.Add(1)
	target.uiMu.Unlock()
	go func() { defer target.uiWork.Done(); work() }()
	return true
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
				target.SessionManager.Stop()
			}
			target.uiMu.Lock()
			target.uiClosing = true
			target.uiMu.Unlock()
			target.uiWork.Wait()
			var drafts map[string]string
			target.App.QueueUpdate(func() { saveDraft(); drafts = maps.Clone(target.Drafts) })
			if target.SessionManager != nil {
				if err := target.SessionManager.SaveDrafts(drafts); err != nil {
					fmt.Fprintln(os.Stderr, "wa: draft snapshot could not be saved")
				}
				if err := target.SessionManager.Shutdown(); err != nil {
					fmt.Fprintln(os.Stderr, "wa: local session cleanup failed")
				}
			}
			cleanupClipboardFiles(target.ClipboardFiles)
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
