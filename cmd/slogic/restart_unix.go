//go:build sform && !windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

// restartOnRebuild zastępuje proces nową wersją programu, gdy ktoś zbudował ją w tym samym miejscu: działający
// proces sam nie zauważa nowej binarki, a drugi egzemplarz nie dostałby zajętego portu. Argumenty i adres
// zostają te same; okna otwarte w przeglądarce tracą stan. To samo jest w cmd/slogic i w tools/slrun, bo
// to dwa moduły, a biblioteka nie importuje os.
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
			continue // plik jest właśnie podmieniany
		}
		changed := now.ModTime() != first.ModTime() || now.Size() != first.Size()
		// dwa takie same odczyty z rzędu: kompilator skończył pisać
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
