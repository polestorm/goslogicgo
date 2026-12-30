//go:build sform

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

// This file is the same in cmd/slogic and in tools/slrun (except the lines before "package"), because these are two
// modules, and the library does not import os/exec; a test in internal/project guards it.

// openedEnv marks in the environment that the window has already been opened: a process replaced by a new version of
// the program (restartOnRebuild) does not open it a second time.
const openedEnv = "SLOGIC_OPENED"

// instancePath is the address where a running program confirms that it is the one from the instance file.
const instancePath = "/~slogic-instance"

// sparePorts: the program tries this many following ports when the first one is taken.
const sparePorts = 20

// validRunMode: the values of the flag -runmode and of the line runmode in app.slogic (ADR 0001 point 147).
func validRunMode(mode string) bool {
	return mode == "browser" || mode == "window" || mode == "server"
}

// instance is the record of a program running in the mode window: a second start of the same directory opens the
// window of the first one and ends.
type instance struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// listenAndShow listens at the address, shows the program according to the mode and serves requests. It opens the
// window only after it has taken the port, so as not to show the page of a program that did not start. In the mode
// window a program runs once per directory. When the port is taken, it takes one of the following ones in the mode
// window, and also when spare is set and the program is not a server (the default address, not one given explicitly);
// the address of a server is always exact.
func listenAndShow(addr, mode, dir string, spare bool, handler http.Handler) error {
	window := mode == "window"
	file := ""
	if window {
		file = instanceFile(dir)
		if in, ok := runningInstance(file); ok {
			fmt.Println("already running:", in.URL)
			return show(in.URL, true)
		}
	}
	l, err := listen(addr, window || spare && mode != "server")
	if err != nil {
		return err
	}
	url := "http://" + l.Addr().String() + "/"
	fmt.Println(url)
	if window && file != "" {
		in := instance{URL: url, Token: token()}
		if writeInstance(file, in) == nil {
			handler = withInstance(handler, in.Token)
			instanceToRemove = file
			go quitOnSignal()
		}
	}
	if mode != "server" && os.Getenv(openedEnv) == "" {
		os.Setenv(openedEnv, "1")
		if err := show(url, window); err != nil {
			fmt.Fprintln(os.Stderr, "cannot open the browser:", err)
		}
	}
	return http.Serve(l, handler)
}

// listen takes the port from the address or, when spare is set and the port is taken, one of the following ones.
func listen(addr string, spare bool) (net.Listener, error) {
	l, err := net.Listen("tcp", addr)
	if err == nil || !spare {
		return l, err
	}
	host, port, splitErr := net.SplitHostPort(addr)
	first, convErr := strconv.Atoi(port)
	if splitErr != nil || convErr != nil || first == 0 {
		return nil, err
	}
	for n := first + 1; n < first+sparePorts && n < 65536; n++ {
		if l, next := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(n))); next == nil {
			return l, nil
		}
	}
	return nil, err
}

// programKey is a hash of the directory of the program: the instance file and the settings of the user lie under it.
// It is an empty text when the directory cannot be determined.
func programKey(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	sum := sha256.Sum256([]byte(abs))
	return hex.EncodeToString(sum[:8])
}

// instanceFile gives the path of the instance file for the directory of a program, in the cache directory of the
// user; an empty text when there is no such directory (the program then runs without guarding a single instance).
func instanceFile(dir string) string {
	key := programKey(dir)
	cache, err := os.UserCacheDir()
	if key == "" || err != nil {
		return ""
	}
	return filepath.Join(cache, "slogic", "instances", key+".json")
}

// settingsDir gives the directory with the settings of the user for the program (ADR 0001 point 148), in the
// configuration directory of the user in the system; an empty text when there is no such directory (the program then
// runs without remembering settings).
func settingsDir(dir string) string {
	key := programKey(dir)
	config, err := os.UserConfigDir()
	if key == "" || err != nil {
		return ""
	}
	return filepath.Join(config, "slogic", "settings", key)
}

// runningInstance reads the instance file and asks the saved address for the token: a file left by a program that
// has ended, or an address taken by somebody else, does not count as a running program.
func runningInstance(file string) (instance, bool) {
	var in instance
	data, err := os.ReadFile(file)
	if file == "" || err != nil || json.Unmarshal(data, &in) != nil || in.URL == "" || in.Token == "" {
		return in, false
	}
	client := http.Client{Timeout: time.Second}
	resp, err := client.Get(in.URL + instancePath[1:])
	if err != nil {
		return in, false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 100))
	return in, resp.StatusCode == http.StatusOK && string(body) == in.Token
}

func writeInstance(file string, in instance) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600)
}

// withInstance answers with the token at instancePath and passes the rest to the program.
func withInstance(app http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == instancePath {
			io.WriteString(w, token)
			return
		}
		app.ServeHTTP(w, r)
	})
}

// instanceToRemove is the instance file of this process or an empty text.
var instanceToRemove string

// quit ends a program in the mode window: after the last window was closed or after a signal. The open streams of
// pages would not let the server end gracefully, so the process simply exits.
func quit() {
	if instanceToRemove != "" {
		os.Remove(instanceToRemove)
	}
	os.Exit(0)
}

// quitOnSignal removes the instance file when the program is being stopped.
func quitOnSignal() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	quit()
}

func token() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// show opens the address: in an application window (Edge or Chrome with --app=, without bars and tabs), or in the
// default browser when window is false or neither of these browsers is there.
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

// appBrowser looks for Edge or Chrome in the usual places of installation; an empty text when there is none.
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
