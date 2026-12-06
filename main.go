// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
)

// VERSION is set at build time with -X main.VERSION=<tag> (make build and the
// release workflow). When it is empty, appVersion falls back to the module
// version that go install records.
var VERSION string

func main() {
	// Protect SQLite sidecars and files created by dependencies.
	privateUmask()
	// T-2: Parse --debug flag before anything else.
	debugMode := flag.Bool("debug", false, "Legacy flag; protocol logging is disabled for privacy")
	flag.Parse()

	err := config.InitConfig()
	if err != nil {
		fmt.Printf("Failed to initialize config: %v\n", err)
		os.Exit(1)
	}
	lock, err := lockInstance(config.GetSessionFilePath() + ".lock")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer lock.Close()

	// Initialize the application context (replaces package-level globals)
	ctx = &AppContext{
		MouseState: true,
	}

	ctx.UiHandler = UiHandler{}
	ctx.SessionManager = &messages.SessionManager{}
	ctx.SessionManager.SetDebug(*debugMode)
	if err := ctx.SessionManager.Init(ctx.UiHandler); err != nil {
		fmt.Printf("Failed to initialize session: %v\n", err)
		return
	}

	setupUI()

	if err := ctx.SessionManager.StartManager(); err != nil {
		PrintError(err)
	}
	LoadShortcuts()
	ctx.App.Run()
	ctx.SessionManager.Shutdown()
}
