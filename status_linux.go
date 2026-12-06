// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PalWorks/whatscli/messages"
	"golang.org/x/sys/unix"
)

type runtimeStatus struct {
	Owner   string    `json:"owner"`
	Mode    string    `json:"mode"`
	State   string    `json:"state"`
	Syncing bool      `json:"syncing"`
	Updated time.Time `json:"updated"`
	Running bool      `json:"-"`
}

// statusReporter has one event-driven writer. No heartbeat, database reads,
// account identifiers or message contents are needed by wa status.
type statusReporter struct {
	path    string
	mu      sync.Mutex
	latest  runtimeStatus
	changed chan struct{}
	stop    chan struct{}
	done    chan struct{}
	once    sync.Once
}

func newStatusReporter(lock *os.File, path string) (*statusReporter, error) {
	owner := strconv.Itoa(os.Getpid()) + "/" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if err := lock.Truncate(0); err != nil {
		return nil, err
	}
	if _, err := lock.WriteAt([]byte(owner), 0); err != nil {
		return nil, err
	}
	r := &statusReporter{path: path, latest: runtimeStatus{Owner: owner, Mode: "tui", State: "starting", Updated: time.Now().UTC()}, changed: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{})}
	if err := writeRuntimeStatus(path, r.latest); err != nil {
		return nil, err
	}
	go r.run()
	return r, nil
}

func (r *statusReporter) Publish(status messages.SessionStatus) {
	if r == nil {
		return
	}
	r.mu.Lock()
	if status.Connected {
		r.latest.State = "online"
	} else {
		r.latest.State = "offline"
	}
	r.latest.Syncing = status.Syncing
	r.latest.Updated = time.Now().UTC()
	r.mu.Unlock()
	select {
	case r.changed <- struct{}{}:
	default:
	}
}

func (r *statusReporter) run() {
	defer close(r.done)
	for {
		select {
		case <-r.stop:
			return
		case <-r.changed:
			r.mu.Lock()
			snapshot := r.latest
			r.mu.Unlock()
			if err := writeRuntimeStatus(r.path, snapshot); err != nil {
				_ = os.Remove(r.path)
			}
		}
	}
}

func (r *statusReporter) Close() {
	if r == nil {
		return
	}
	r.once.Do(func() { close(r.stop); <-r.done; _ = os.Remove(r.path) })
}

func writeRuntimeStatus(path string, status runtimeStatus) error {
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".wa-status-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func readSmallRegular(path string) ([]byte, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return nil, fmt.Errorf("invalid runtime status file")
	}
	return io.ReadAll(io.LimitReader(f, 4096))
}

func inspectStatus(prefix string) (runtimeStatus, error) {
	stopped := runtimeStatus{State: "stopped"}
	fd, err := unix.Open(prefix+".lock", unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) {
		return stopped, nil
	}
	if err != nil {
		return stopped, err
	}
	f := os.NewFile(uintptr(fd), prefix+".lock")
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return stopped, fmt.Errorf("invalid session lock file")
	}
	err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
	if err == nil {
		return stopped, nil
	}
	if !errors.Is(err, unix.EWOULDBLOCK) {
		return stopped, err
	}
	unknown := runtimeStatus{Running: true, State: "starting or status unavailable"}
	owner, err := io.ReadAll(io.LimitReader(f, 4096))
	if err != nil {
		return unknown, err
	}
	data, err := readSmallRegular(prefix + ".status.json")
	if errors.Is(err, os.ErrNotExist) {
		return unknown, nil
	}
	if err != nil {
		return unknown, err
	}
	var status runtimeStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return unknown, nil
	}
	if status.Owner != strings.TrimSpace(string(owner)) || status.Mode != "tui" || (status.State != "starting" && status.State != "online" && status.State != "offline") {
		return unknown, nil
	}
	status.Running = true
	return status, nil
}
