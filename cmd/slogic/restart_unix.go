//go:build sform && !windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

// restartOnRebuild replaces the process with a new version of the program when somebody built it in the same place:
// a running process does not notice a new binary by itself, and a second copy would not get the port, which is
// taken. The arguments and the address stay the same; windows open in the browser lose their state. The same code
// is in cmd/slogic and in tools/slrun, because these are two modules, and the library does not import os.
func restartOnRebuild() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	first, err := os.Stat(exe)
	if err != nil {
		return
	}
	last := first
	for {
		time.Sleep(500 * time.Millisecond)
		now, err := os.Stat(exe)
		if err != nil {
			continue // the file is being replaced right now
		}
		changed := now.ModTime() != first.ModTime() || now.Size() != first.Size()
		// two equal readings in a row: the compiler has finished writing
		if changed && now.ModTime() == last.ModTime() && now.Size() == last.Size() {
			fmt.Fprintln(os.Stderr, "the program was built again: starting the new version")
			if err := syscall.Exec(exe, os.Args, os.Environ()); err != nil {
				fmt.Fprintln(os.Stderr, "restart:", err)
				first = now
			}
		}
		last = now
	}
}
