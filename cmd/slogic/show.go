//go:build sform

package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// openedEnv zaznacza w środowisku, że okno już otwarto: proces zastąpiony nową wersją programu
// (restartOnRebuild) nie otwiera go drugi raz.
const openedEnv = "SLOGIC_OPENED"

// validRunMode: wartości flagi -runmode i wiersza runmode w app.slogic (ADR 0001 pkt 147).
func validRunMode(mode string) bool {
	return mode == "browser" || mode == "window" || mode == "server"
}

// listenAndShow słucha pod adresem, pokazuje program według trybu i obsługuje żądania. Okno otwiera dopiero
// po zajęciu portu, żeby nie pokazać strony programu, który nie wystartował. To samo jest w cmd/slogic
// i w tools/demo, bo to dwa moduły, a biblioteka nie importuje os/exec.
func listenAndShow(addr, mode string, handler http.Handler) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	url := "http://" + l.Addr().String() + "/"
	fmt.Println(url)
	if mode != "server" && os.Getenv(openedEnv) == "" {
		os.Setenv(openedEnv, "1")
		if err := show(url, mode == "window"); err != nil {
			fmt.Fprintln(os.Stderr, "cannot open the browser:", err)
		}
	}
	return http.Serve(l, handler)
}

// show otwiera adres: w oknie aplikacji (Edge albo Chrome z --app=, bez pasków i kart), a gdy window jest
// fałszem albo żadnej z tych przeglądarek nie ma, w domyślnej przeglądarce.
func show(url string, window bool) error {
	if window {
		if exe := appBrowser(); exe != "" {
			if err := exec.Command(exe, "--app="+url).Start(); err == nil {
				return nil
			}
		}
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	}
	return exec.Command("xdg-open", url).Start()
}

// appBrowser szuka Edge albo Chrome w zwykłych miejscach instalacji; pusty tekst, gdy żadnej nie ma.
func appBrowser() string {
	var paths []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
			if base != "" {
				paths = append(paths,
					filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
					filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
			}
		}
	case "darwin":
		paths = []string{
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		}
	default:
		for _, name := range []string{"microsoft-edge", "google-chrome", "chromium", "chromium-browser"} {
			if exe, err := exec.LookPath(name); err == nil {
				return exe
			}
		}
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
