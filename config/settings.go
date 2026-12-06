// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/adrg/xdg"
	"gopkg.in/ini.v1"
)

var configFilePath string

type IniFile struct {
	*General
	*Keymap
	*Ui
	*Colors
}

type General struct {
	DownloadPath        string
	PreviewPath         string
	CmdPrefix           string
	ShowCommand         string
	OnlinePresence      bool
	EnableNotifications bool
	NotificationPreview bool
	UseTerminalBell     bool
	NotificationTimeout int64
	BacklogMsgQuantity  int
}

type Keymap struct {
	SwitchPanels    string
	FocusMessages   string
	FocusInput      string
	FocusChats      string
	FindChat        string
	Copyuser        string
	Pasteuser       string
	CommandBacklog  string
	CommandRead     string
	CommandConnect  string
	CommandQuit     string
	CommandHelp     string
	MessageDownload string
	MessageOpen     string
	MessageShow     string
	MessageUrl      string
	MessageInfo     string
	MessageRevoke   string
}

type Ui struct {
	ChatSidebarWidth int
}

type Colors struct {
	Background      string
	Text            string
	ForwardedText   string
	ListHeader      string
	ListContact     string
	ListGroup       string
	ChatContact     string
	ChatMe          string
	Borders         string
	InputBackground string
	InputText       string
	UnreadCount     string
	Positive        string
	Negative        string
}

var Config = defaultConfig()

func defaultConfig() IniFile {
	return IniFile{
		&General{
			DownloadPath:        GetHomeDir() + "Downloads",
			PreviewPath:         GetHomeDir() + "Downloads",
			CmdPrefix:           "/",
			ShowCommand:         "jp2a --color",
			OnlinePresence:      true,
			EnableNotifications: false,
			NotificationPreview: false,
			UseTerminalBell:     false,
			NotificationTimeout: 60,
			BacklogMsgQuantity:  10,
		},
		&Keymap{
			SwitchPanels:    "Tab",
			FocusMessages:   "Ctrl+w",
			FocusInput:      "Ctrl+Space",
			FocusChats:      "Ctrl+e",
			FindChat:        "Ctrl+f",
			CommandBacklog:  "Ctrl+b",
			CommandRead:     "Alt+r",
			Copyuser:        "Ctrl+c",
			Pasteuser:       "Ctrl+v",
			CommandConnect:  "Ctrl+o",
			CommandQuit:     "Ctrl+q",
			CommandHelp:     "Ctrl+g",
			MessageDownload: "d",
			MessageInfo:     "i",
			MessageOpen:     "o",
			MessageUrl:      "u",
			MessageRevoke:   "r",
			MessageShow:     "s",
		},
		&Ui{
			ChatSidebarWidth: 30,
		},
		&Colors{
			Background:      "default",
			Text:            "default",
			ForwardedText:   "gray",
			ListHeader:      "darkorchid",
			ListContact:     "darkorchid",
			ListGroup:       "darkorchid",
			ChatContact:     "default",
			ChatMe:          "darkorchid",
			Borders:         "gray",
			InputBackground: "default",
			InputText:       "darkorchid",
			UnreadCount:     "darkorchid",
			Positive:        "green",
			Negative:        "red",
		},
	}
}

// InitConfig loads settings and creates private defaults on first launch.
func InitConfig() error { return loadConfig(true) }

// ReadConfig loads existing settings without creating or chmodding any files.
func ReadConfig() error { return loadConfig(false) }

func loadConfig(create bool) error {
	configFilePath = GetConfigFilePath()
	if create {
		if err := PrivateFile(configFilePath); err != nil {
			return err
		}
	}
	info, err := os.Lstat(configFilePath)
	if os.IsNotExist(err) && !create {
		Config = defaultConfig()
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("config must be a regular file")
	}
	cfg, err := ini.Load(configFilePath)
	if err != nil {
		return err
	}
	cfg.NameMapper = ini.TitleUnderscore
	cfg.ValueMapper = os.ExpandEnv
	next := defaultConfig()
	for name, target := range map[string]interface{}{"general": next.General, "keymap": next.Keymap, "ui": next.Ui, "colors": next.Colors} {
		if section, err := cfg.GetSection(name); err == nil {
			if err := section.StrictMapTo(target); err != nil {
				return fmt.Errorf("invalid %s settings: %w", name, err)
			}
		}
	}
	if section, err := cfg.GetSection("general"); err == nil {
		if key, err := section.GetKey("cmd_prefix"); err == nil && strings.TrimSpace(key.String()) == "" {
			return fmt.Errorf("cmd_prefix cannot be empty")
		}
	}
	if err := validateConfig(next); err != nil {
		return err
	}
	if create && info.Size() == 0 {
		if err := ini.ReflectFromWithMapper(cfg, &next, ini.TitleUnderscore); err != nil {
			return err
		}
		if err := cfg.SaveTo(configFilePath); err != nil {
			return err
		}
	}
	Config = next
	return nil
}

func validateConfig(c IniFile) error {
	if utf8.RuneCountInString(c.General.CmdPrefix) != 1 || strings.ContainsAny(c.General.CmdPrefix, "[]") {
		return fmt.Errorf("cmd_prefix must be one printable character other than a bracket")
	}
	for _, r := range c.General.CmdPrefix {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("cmd_prefix must be printable")
		}
	}
	if c.Ui.ChatSidebarWidth < 20 || c.Ui.ChatSidebarWidth > 80 {
		return fmt.Errorf("chat_sidebar_width must be between 20 and 80")
	}
	if c.General.BacklogMsgQuantity < 1 || c.General.BacklogMsgQuantity > 1000 {
		return fmt.Errorf("backlog_msg_quantity must be between 1 and 1000")
	}
	if c.General.NotificationTimeout < 0 || c.General.NotificationTimeout > 86400 {
		return fmt.Errorf("notification_timeout must be between 0 and 86400 seconds")
	}
	for _, path := range []string{c.General.DownloadPath, c.General.PreviewPath} {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("download and preview paths must be absolute")
		}
	}
	return nil
}

// GetConfigFilePath only resolves a path. Inspection commands must not create
// directories or change permissions as a side effect of locating settings.
func GetConfigFilePath() string { return filepath.Join(xdg.ConfigHome, "whatscli", "whatscli.config") }

// GetSessionFilePath preserves existing upstream storage without migrating or
// copying keys. Fresh sessions use XDG_DATA_HOME, separate from INI settings.
func GetSessionFilePath() string {
	legacy := filepath.Join(xdg.ConfigHome, "whatscli", "session")
	for _, suffix := range []string{".db", "_meta.db"} {
		if _, err := os.Lstat(legacy + suffix); !os.IsNotExist(err) {
			return legacy
		}
	}
	return filepath.Join(xdg.DataHome, "whatscli", "session")
}

// gets the OS home dir with a path separator at the end
func GetHomeDir() string {
	usr, err := user.Current()
	if err == nil {
		return usr.HomeDir + string(os.PathSeparator)
	}
	// Fallback to environment variable
	home := os.Getenv("HOME")
	if home != "" {
		return home + string(os.PathSeparator)
	}
	return "." + string(os.PathSeparator)
}
