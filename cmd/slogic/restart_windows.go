//go:build sform && windows

package main

// restartOnRebuild: w Windows działającego pliku programu nie da się nadpisać, więc nie ma czego pilnować.
func restartOnRebuild() {}
