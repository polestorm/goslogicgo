//go:build sform && windows

package main

// restartOnRebuild: on Windows the file of a running program cannot be overwritten, so there is nothing to watch.
func restartOnRebuild() {}
