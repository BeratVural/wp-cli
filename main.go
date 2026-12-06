// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
)

// VERSION is injected by the build; appVersion retains the upstream fallback.
var VERSION string

func main() {
	privateUmask()
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runTUI(offline, intro bool) (result error) {
	if err := config.InitConfig(); err != nil {
		return err
	}
	prefix := config.GetSessionFilePath()
	lock, err := lockInstance(prefix + ".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	if intro {
		if err := playStartupIntro(os.Stdout); err != nil {
			return err
		}
	}
	reporter, err := newStatusReporter(lock, prefix+".status.json")
	if err != nil {
		return err
	}
	defer reporter.Close()
	ctx = &AppContext{}
	ctx.UiHandler = UiHandler{reporter: reporter}
	ctx.SessionManager = &messages.SessionManager{}
	if err := ctx.SessionManager.Init(ctx.UiHandler); err != nil {
		return err
	}
	defer func() {
		result = errors.Join(result, ctx.SessionManager.Shutdown())
		cleanupClipboardFiles(ctx.ClipboardFiles)
	}()
	ctx.Drafts, err = ctx.SessionManager.LoadDrafts()
	if err != nil {
		return err
	}
	setupUI()
	defer func() { ctx.uiCancel(); ctx.uiMu.Lock(); ctx.uiClosing = true; ctx.uiMu.Unlock() }()
	// Do not start WhatsApp if terminal initialization fails.
	var start sync.Once
	ctx.App.SetBeforeDrawFunc(func(tcell.Screen) bool {
		start.Do(func() {
			startManager := ctx.SessionManager.StartManager
			if offline {
				startManager = ctx.SessionManager.StartOffline
			}
			if err := startManager(); err != nil {
				queueUI(func() { PrintError(err) })
			}
		})
		return false
	})
	LoadShortcuts()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	finished := make(chan struct{})
	defer close(finished)
	app := ctx.App
	go func() {
		select {
		case <-signals:
			app.QueueEvent(tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModNone))
		case <-finished:
		}
	}()
	return app.Run()
}

func runLogout() error {
	if err := config.ReadConfig(); err != nil {
		return err
	}
	lock, err := lockInstance(config.GetSessionFilePath() + ".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	operation, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err = messages.LogoutStoredSession(operation)
	return err
}

func reportCLIError(err error) string {
	return fmt.Sprintf("wp-cli: %s", messages.SafeText(err.Error()))
}
