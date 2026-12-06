// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"codeberg.org/tslocum/cbind"
	"context"
	"github.com/PalWorks/whatscli/messages"
	"github.com/rivo/tview"
	"sync"
)

// AppContext holds all application state that was previously scattered across
// package-level variables. This makes dependencies explicit and the codebase
// easier to test and maintain.
type AppContext struct {
	Quitting       bool
	ClipboardFiles []string
	uiMu           sync.Mutex
	uiWork         sync.WaitGroup
	uiClosing      bool
	quitOnce       sync.Once
	uiCtx          context.Context
	uiCancel       context.CancelFunc
	// UI Widgets
	App             *tview.Application
	TextView        *tview.TextView
	TextInput       *tview.InputField
	SearchInput     *tview.InputField
	ChatFilter      string
	LastSeen        string
	TopBar          *tview.TextView
	ChatHeader      *tview.TextView
	Workspace       *workspaceLayout
	Multiline       *tview.TextArea
	ComposePane     *tview.Flex
	ReplyPreview    *tview.TextView
	ReplyTargets    map[string]messages.Message
	TypingChat      string
	Typing          bool
	Syncing         bool
	MultilineActive bool
	LeftPane        *tview.Flex
	ChatTable       *tview.Table
	GroupTable      *tview.Table
	StatusTable     *tview.Table

	// UI State
	CurrentReceiver messages.Chat
	CurRegions      []messages.Message
	MouseState      bool
	AllChats        []*messages.Conversation
	Drafts          map[string]string
	Connected       bool
	RenderingList   bool // true while RenderChatTable is restoring selection

	// Backend
	SessionManager *messages.SessionManager
	KeyBindings    *cbind.Configuration
	UiHandler      messages.UiMessageHandler
}

// Singleton application context, initialized in main().
var ctx *AppContext
