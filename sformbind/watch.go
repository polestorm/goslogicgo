//go:build sform

package sformbind

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"time"
)

// Watcher serves a program and builds it again when one of its files changes, so that an author sees a
// change without starting the tool again. It is a tool for writing a program, not a part of the language:
// open windows lose their state, and a changed schema file does not change a database that already exists.
//
// T is what the tool serves, usually the handler of the application; the binding itself does not touch the
// network.
type Watcher[T any] struct {
	dir   fs.FS
	build func() (T, error)
	log   func(string)

	mu      sync.RWMutex
	current T
	stamp   string

	stopOnce sync.Once
	stopped  chan struct{}
}

// NewWatcher builds the program once; the error of that first build is returned. The function build reads
// the directory and returns the application; log receives one line for every change.
func NewWatcher[T any](dir fs.FS, build func() (T, error), log func(string)) (*Watcher[T], error) {
	h, err := build()
	if err != nil {
		return nil, err
	}
	return &Watcher[T]{dir: dir, build: build, log: log, current: h, stamp: stamp(dir), stopped: make(chan struct{})}, nil
}

// Current returns the build of the program being served now.
func (w *Watcher[T]) Current() T {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.current
}

// Check looks at the files once and builds the program again when they changed; it reports whether a new
// build is being served. A build with errors leaves the old one in place.
func (w *Watcher[T]) Check() bool {
	now := stamp(w.dir)
	w.mu.RLock()
	same := now == w.stamp
	w.mu.RUnlock()
	if same {
		return false
	}
	h, err := w.build()
	w.mu.Lock()
	w.stamp = now // also after an error: the same files are not built over and over
	if err == nil {
		w.current = h
	}
	w.mu.Unlock()
	if err != nil {
		w.log(fmt.Sprintf("the files changed, but the program has errors and the old one keeps running: %v", err))
		return false
	}
	w.log("the files changed: the program was read again; reload the page")
	return true
}

// Run calls Check every interval and returns after Stop.
func (w *Watcher[T]) Run(interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-w.stopped:
			return
		case <-tick.C:
			w.Check()
		}
	}
}

// Stop ends Run; Current keeps returning the last build. A tool that serves many programs stops the watcher
// of one it no longer needs. Stop may be called more than once.
func (w *Watcher[T]) Stop() { w.stopOnce.Do(func() { close(w.stopped) }) }

// stamp describes the files of the program: the name, the size and the time of change of every script, form and SQL file.
func stamp(dir fs.FS) string {
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return err.Error()
	}
	var parts []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !(strings.HasSuffix(name, ".slogic") || strings.HasSuffix(name, ".sform.xml") || strings.HasSuffix(name, ".sql")) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d %d", name, info.Size(), info.ModTime().UnixNano()))
	}
	sort.Strings(parts)
	return strings.Join(parts, "\n")
}
