// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/PalWorks/whatscli/config"
	"github.com/PalWorks/whatscli/messages"
)

const cliHelp = `wp-cli - personal WhatsApp terminal client

Usage: wp-cli [--offline] [--no-intro] [command]

  wp-cli           Open the keyboard-driven interface
  wp-cli --offline Browse local history without connecting
  wp-cli login     Open the interface to pair or restore the saved device
  wp-cli logout    Unlink the stored device, retaining local message history
  wp-cli status    Inspect the running process and its last connection event
  wp-cli version   Show build and Go version
  wp-cli doctor    Inspect local prerequisites without contacting WhatsApp
  wp-cli config    Show settings and storage locations without creating them
  wp-cli help      Show this help

  --no-intro     Skip the 1.3-second Vural opening
  --intro-only   Preview the opening without opening an account

No command sends messages from the command line. Pairing requires scanning
an on-screen QR code. Use Ctrl+G for TUI help and Ctrl+Q to quit.
The legacy --debug flag is accepted; protocol logging remains disabled.
`

func runCLI(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("wp-cli", flag.ContinueOnError)
	flags.SetOutput(errOut)
	noIntro := flags.Bool("no-intro", false, "skip startup animation")
	introOnly := flags.Bool("intro-only", false, "preview startup animation without an account")
	offline := flags.Bool("offline", false, "browse local history without connecting")
	help := flags.Bool("help", false, "show help")
	shortHelp := flags.Bool("h", false, "show help")
	version := flags.Bool("version", false, "show version")
	_ = flags.Bool("debug", false, "legacy flag; protocol logging is disabled")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *help || *shortHelp {
		fmt.Fprint(out, cliHelp)
		return 0
	}
	remaining := flags.Args()
	if len(remaining) > 1 {
		fmt.Fprintln(errOut, "wp-cli: expected one command; run wp-cli help")
		return 2
	}
	command := ""
	if len(remaining) == 1 {
		command = remaining[0]
	}
	if *version {
		command = "version"
	}
	var err error
	if *introOnly {
		if len(remaining) != 0 {
			fmt.Fprintln(errOut, "wp-cli: --intro-only cannot be combined with a command")
			return 2
		}
		if err := playStartupIntro(out); err != nil {
			return 1
		}
		return 0
	}
	switch command {
	case "help":
		fmt.Fprint(out, cliHelp)
	case "version":
		fmt.Fprintf(out, "wp-cli %s (%s/%s; %s)\n", appVersion(), runtime.GOOS, runtime.GOARCH, runtime.Version())
	case "config":
		err = printConfig(out)
	case "doctor":
		err = doctor(out)
	case "status":
		var status runtimeStatus
		status, err = inspectStatus(config.GetSessionFilePath())
		if err == nil {
			if !status.Running {
				fmt.Fprintln(out, "stopped (no process holds this session lock)")
			} else {
				fmt.Fprintf(out, "running: %s", status.State)
				if status.Mode != "" {
					fmt.Fprintf(out, " (%s)", status.Mode)
				}
				if !status.Updated.IsZero() {
					fmt.Fprintf(out, "; last event %s", status.Updated.Format("2006-01-02T15:04:05Z07:00"))
				}
				fmt.Fprintln(out)
			}
		}
	case "logout":
		err = runLogout()
		if err == nil {
			fmt.Fprintln(out, "Logout complete. Local message history retained.")
		}
	case "", "login":
		err = runTUI(*offline, !*noIntro)
	default:
		fmt.Fprintf(errOut, "wp-cli: unknown command %q; run wp-cli help\n", messages.SafeLabel(command))
		return 2
	}
	if err != nil {
		fmt.Fprintln(errOut, reportCLIError(err))
		return 1
	}
	return 0
}

func printConfig(out io.Writer) error {
	if err := config.ReadConfig(); err != nil {
		return err
	}
	fmt.Fprintf(out, "settings: %s\nstorage: %s\n", messages.SafeLabel(config.GetConfigFilePath()), messages.SafeLabel(filepath.Dir(config.GetSessionFilePath())))
	fmt.Fprintf(out, "notifications: %t; message previews: %t\n", config.Config.General.EnableNotifications, config.Config.General.NotificationPreview)
	fmt.Fprintln(out, "local encryption: none (private file permissions only)")
	return nil
}

func doctor(out io.Writer) error {
	fmt.Fprintf(out, "platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(out, "terminal: %s\n", presence(os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb"))
	fmt.Fprintf(out, "Wayland environment: %s\n", presence(os.Getenv("WAYLAND_DISPLAY") != ""))
	fmt.Fprintf(out, "D-Bus session environment: %s (reachability not tested)\n", presence(os.Getenv("DBUS_SESSION_BUS_ADDRESS") != ""))
	for _, name := range []string{"wl-copy", "wl-paste", "xdg-open"} {
		_, err := exec.LookPath(name)
		fmt.Fprintf(out, "%s: %s\n", name, presence(err == nil))
	}
	if err := config.ReadConfig(); err != nil {
		return fmt.Errorf("invalid settings: %w", err)
	}
	for _, path := range []string{config.GetConfigFilePath(), config.GetSessionFilePath() + ".db", config.GetSessionFilePath() + "_meta.db"} {
		info, err := os.Lstat(path)
		switch {
		case os.IsNotExist(err):
			fmt.Fprintf(out, "%s: not created\n", filepath.Base(path))
		case err != nil:
			return err
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s must be a regular file", filepath.Base(path))
		case info.Mode().Perm()&0077 != 0:
			fmt.Fprintf(out, "%s: permissions need tightening on next interactive start\n", filepath.Base(path))
		default:
			fmt.Fprintf(out, "%s: private\n", filepath.Base(path))
		}
	}
	fmt.Fprintln(out, "network/account: not contacted; SQLite is built into this binary via CGO")
	return nil
}

func presence(ok bool) string {
	if ok {
		return "available"
	}
	return "missing (optional for headless inspection)"
}
