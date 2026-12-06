// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/PalWorks/whatscli/config"
	_ "github.com/mattn/go-sqlite3" // SQLite driver

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
)

// SessionManager deals with the connection and receives commands from the UI
// it updates the UI accordingly
type SessionManager struct {
	db               *MessageDatabase
	currentReceiver  string // currently selected chat for message handling
	browsingOlder    bool
	viewAnchor       uint64 // oldest timestamp shown in the open chat (chat_view.go)
	uiHandler        UiMessageHandler
	client           *whatsmeow.Client
	container        *sqlstore.Container
	BatteryChannel   chan BatteryMsg
	StatusChannel    chan StatusMsg
	CommandChannel   chan Command
	ChatChannel      chan Chat
	TextChannel      chan *waProto.Message
	statusInfo       SessionStatus
	activityChannel  chan activityEvent
	started          bool
	reconnecting     bool // guards against duplicate reconnect goroutines
	loggedOut        bool // set on explicit logout to suppress auto-reconnect
	stop             chan struct{}
	managerDone      chan struct{}
	shuttingDown     bool
	resetOnShutdown  bool
	storagePrefix    string
	shutdownErr      error
	stopOnce         sync.Once
	shutdownOnce     sync.Once
	workers          sync.WaitGroup
	notificationOnce sync.Once
	notifications    chan notificationInput
	networkOnce      sync.Once
	networkJobs      chan func()
	sendOverride     func(context.Context, types.JID, *waE2E.Message) (whatsmeow.SendResponse, error)
	connectionInit   sync.Mutex
	connectionOp     sync.Mutex
	attemptCtx       context.Context
	attemptCancel    context.CancelFunc
	eventHandler     *eventHandler
	mu               sync.RWMutex
	priorityQueue    PriorityQueue
	convByJID        map[string]*Conversation

	// Root context for work that outlives a command: downloads, backlog
	// requests and polling, revoke requests. Cancelled by Shutdown. Created
	// lazily (rootContext) so test SessionManagers built without Init work.
	ctxOnce    sync.Once
	rootCtx    context.Context
	rootCancel context.CancelFunc

	// Test seams; nil in production. Set before use, never mutated afterwards.
	lidMapperOverride    lidMapper        // replaces client.Store.LIDs
	groupInfoOverride    groupInfoFetcher // replaces client.GetGroupInfo
	contactNamesOverride contactNames     // replaces client.Store.Contacts
}

// initialize the SessionManager
func (sm *SessionManager) Init(handler UiMessageHandler) error {
	sm.storagePrefix = config.GetSessionFilePath()
	sm.db = &MessageDatabase{}
	if err := sm.db.Init(); err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}

	// Initialize Priority Queue and lookup map
	sm.priorityQueue = make(PriorityQueue, 0)
	heap.Init(&sm.priorityQueue)
	sm.convByJID = make(map[string]*Conversation)

	// Drop contact entries stored as empty chats by older versions.
	if _, err := sm.db.DeleteEmptyConversations(); err != nil {
		sm.db.Close()
		return fmt.Errorf("database cleanup failed: %w", err)
	}

	// Load conversations from SQLite into PriorityQueue
	convs, err := sm.db.GetConversations()
	if err != nil {
		sm.db.Close()
		return fmt.Errorf("load conversations: %w", err)
	}
	{
		for _, c := range convs {
			conv := c
			heap.Push(&sm.priorityQueue, &conv)
			sm.convByJID[conv.JID] = &conv
		}
	}

	sm.uiHandler = handler
	sm.BatteryChannel = make(chan BatteryMsg, 10)
	sm.StatusChannel = make(chan StatusMsg, 10)
	sm.activityChannel = make(chan activityEvent, 10)
	sm.CommandChannel = make(chan Command, 10)
	sm.ChatChannel = make(chan Chat, 10)
	sm.TextChannel = make(chan *waProto.Message, 10)
	sm.eventHandler = &eventHandler{sm: sm}

	// Remove temp files left by downloads cut short by quitting (row 11).
	sweepDownloadFolders(config.Config.General.DownloadPath, config.Config.General.PreviewPath)
	return nil
}

// rootContext returns the context cancelled by Shutdown.
func (sm *SessionManager) rootContext() context.Context {
	sm.ctxOnce.Do(sm.initRootContext)
	return sm.rootCtx
}

func (sm *SessionManager) initRootContext() {
	sm.rootCtx, sm.rootCancel = context.WithCancel(context.Background())
}

// starts the receiver and message handling go routine
func (sm *SessionManager) StartManager() error { return sm.startManager(true) }

// StartOffline serves local history without opening or pairing an account.
func (sm *SessionManager) StartOffline() error { return sm.startManager(false) }

func (sm *SessionManager) startManager(connect bool) error {
	sm.mu.Lock()
	if sm.started || sm.shuttingDown || sm.rootContext().Err() != nil {
		sm.mu.Unlock()
		return errors.New("session manager already running or stopped")
	}
	sm.started = true
	sm.stop = make(chan struct{})
	sm.managerDone = make(chan struct{})
	safeList := sm.snapshotPQ()
	sm.mu.Unlock()
	sm.uiHandler.UpdateChatList(safeList)
	go func() { defer close(sm.managerDone); sm.runManager(connect) }()
	return nil
}

func (sm *SessionManager) runManager(connect bool) {
	if connect {
		sm.startConnectionAction(sm.loginUnlocked)
	}
	var typingTimer *time.Timer
	var typingExpired <-chan time.Time
	syncing := 0
	defer func() {
		if typingTimer != nil {
			typingTimer.Stop()
		}
	}()
	for {
		select {
		case <-sm.stop:
			return
		case command := <-sm.CommandChannel:
			sm.execCommand(command)
		case <-typingExpired:
			sm.statusInfo.Typing = false
			typingExpired = nil
			sm.uiHandler.SetStatus(sm.statusInfo)
		case activity := <-sm.activityChannel:
			if activity.syncDelta != 0 {
				syncing += activity.syncDelta
				if syncing < 0 {
					syncing = 0
				}
				sm.statusInfo.Syncing = syncing > 0
			} else {
				sm.statusInfo.TypingChat = activity.chat
				sm.statusInfo.Typing = activity.typing
				if typingTimer != nil {
					typingTimer.Stop()
				}
				if activity.typing {
					typingTimer = time.NewTimer(12 * time.Second)
					typingExpired = typingTimer.C
				} else {
					typingExpired = nil
				}
			}
			sm.uiHandler.SetStatus(sm.statusInfo)
		case battery := <-sm.BatteryChannel:
			sm.statusInfo.BatteryLoading = battery.loading
			sm.statusInfo.BatteryPowersave = battery.powersave
			sm.statusInfo.BatteryCharge = battery.charge
			sm.uiHandler.SetStatus(sm.statusInfo)
		case status := <-sm.StatusChannel:
			previous := sm.statusInfo.Connected
			sm.statusInfo.Connected = status.connected
			sm.uiHandler.SetStatus(sm.statusInfo)
			if status.err != nil {
				sm.uiHandler.PrintError(status.err)
			}
			if previous != status.connected {
				if status.connected {
					sm.uiHandler.PrintText("connected")
				} else {
					sm.uiHandler.PrintText("disconnected")
				}
			}
		}
	}
}

// beginWork makes admission atomic with shutdown. No WaitGroup Add can race
// with the shutdown Wait once shuttingDown has been set under sm.mu.
func (sm *SessionManager) beginWork() bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.shuttingDown || sm.rootContext().Err() != nil {
		return false
	}
	sm.workers.Add(1)
	return true
}

func (sm *SessionManager) goTask(task func()) bool {
	if !sm.beginWork() {
		return false
	}
	go func() { defer sm.workers.Done(); task() }()
	return true
}

func (sm *SessionManager) publishStatus(connected bool, err error) {
	select {
	case <-sm.rootContext().Done():
		return
	default:
	}
	select {
	case sm.StatusChannel <- StatusMsg{connected, err}:
	case <-sm.rootContext().Done():
	}
}

// Shutdown cancels work, drains admitted jobs and callbacks, then closes both
// SQLite stores. A cancelled manager cannot be restarted.
func (sm *SessionManager) Stop() {
	sm.stopOnce.Do(func() {
		sm.rootContext()
		sm.mu.Lock()
		sm.shuttingDown = true
		sm.loggedOut = true
		sm.rootCancel()
		if sm.started {
			close(sm.stop)
			sm.started = false
		}
		done := sm.managerDone
		sm.mu.Unlock()
		if client := sm.getClient(); client != nil {
			client.Disconnect()
		}
		if done != nil {
			<-done
		}
		sm.workers.Wait()
		// All registered callbacks are admitted via beginWork. New ones now return
		// without touching storage, and the library lock drains active dispatches.
		if client := sm.getClient(); client != nil {
			client.RemoveEventHandlers()
			client.Disconnect()
		}
		// Preserve text from accepted UI commands the cancelled loop did not dispatch.
		for {
			select {
			case command := <-sm.CommandChannel:
				if command.Name == "send" && len(command.Params) >= 2 {
					sm.uiHandler.SendFailed(command.Params[0], strings.Join(command.Params[1:], " "))
				}
				if command.Name == "reply" && len(command.Params) >= 2 {
					if target, found, err := sm.db.GetMessage(command.Params[0]); err == nil && found {
						sm.uiHandler.SendFailed(target.ChatId, strings.Join(command.Params[1:], " "))
					}
				}
			default:
				return
			}
		}
	})
}

func (sm *SessionManager) Shutdown() error {
	sm.Stop()
	sm.shutdownOnce.Do(func() {
		sm.mu.Lock()
		container := sm.container
		sm.container = nil
		sm.client = nil
		sm.mu.Unlock()
		if container != nil {
			sm.shutdownErr = errors.Join(sm.shutdownErr, container.Close())
		}
		if sm.db != nil {
			sm.shutdownErr = errors.Join(sm.shutdownErr, sm.db.Close())
		}
		if sm.resetOnShutdown {
			sm.shutdownErr = errors.Join(sm.shutdownErr, purgeLocalSession(sm.storagePrefix))
		}
	})
	return sm.shutdownErr
}

// executes a command via the command registry
func (sm *SessionManager) execCommand(command Command) {
	client := sm.getClient()

	handler, ok := commandRegistry[command.Name]
	if !ok {
		sm.uiHandler.PrintText("[" + config.Config.Colors.Negative + "]Unknown command: [-]" + DisplayText(command.Name))
		return
	}
	handler(sm, client, command.Name, command.Params)
}

// helper for built-in command help
func (sm *SessionManager) printCommandUsage(command string, usage string) {
	sm.uiHandler.PrintText("[" + config.Config.Colors.Negative + "]Usage:[-] " + command + " " + usage)
}

// check if parameters for command are okay
func checkParam(arr []string, length int) bool {
	if arr == nil || len(arr) < length {
		return false
	}
	return true
}
