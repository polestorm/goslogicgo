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

// Ten plik jest taki sam w cmd/slogic i w tools/slrun (poza wierszami przed „package”), bo to dwa moduły,
// a biblioteka nie importuje os/exec; pilnuje tego test w internal/project.

// openedEnv zaznacza w środowisku, że okno już otwarto: proces zastąpiony nową wersją programu
// (restartOnRebuild) nie otwiera go drugi raz.
const openedEnv = "SLOGIC_OPENED"

// instancePath to adres, pod którym działający program potwierdza, że jest tym z pliku instancji.
const instancePath = "/~slogic-instance"

// sparePorts: tyle kolejnych portów próbuje program, gdy pierwszy jest zajęty.
const sparePorts = 20

// validRunMode: wartości flagi -runmode i wiersza runmode w app.slogic (ADR 0001 pkt 147).
func validRunMode(mode string) bool {
	return mode == "browser" || mode == "window" || mode == "server"
}

// instance to zapis działającego programu w trybie window: drugie uruchomienie tego samego katalogu
// otwiera okno pierwszego i się kończy.
type instance struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// listenAndShow słucha pod adresem, pokazuje program według trybu i obsługuje żądania. Okno otwiera dopiero
// po zajęciu portu, żeby nie pokazać strony programu, który nie wystartował. W trybie window program działa
// raz na katalog. Przy zajętym porcie bierze jeden z następnych w trybie window oraz wtedy, gdy spare i program
// nie jest serwerem (adres domyślny, nie podany wprost); adres serwera jest zawsze dokładny.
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

// listen zajmuje port z adresu, a gdy spare i port jest zajęty, jeden z następnych.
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

// programKey to skrót katalogu programu: pod nim leży plik instancji i ustawienia użytkownika. Pusty tekst, gdy
// katalogu nie da się ustalić.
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

// instanceFile daje ścieżkę pliku instancji dla katalogu programu, w katalogu podręcznym użytkownika;
// pusty tekst, gdy takiego katalogu nie ma (program działa wtedy bez pilnowania jednej instancji).
func instanceFile(dir string) string {
	key := programKey(dir)
	cache, err := os.UserCacheDir()
	if key == "" || err != nil {
		return ""
	}
	return filepath.Join(cache, "slogic", "instances", key+".json")
}

// settingsDir daje katalog ustawień użytkownika dla programu (ADR 0001 pkt 148), w katalogu ustawień użytkownika
// systemu; pusty tekst, gdy takiego katalogu nie ma (program działa wtedy bez pamiętania ustawień).
func settingsDir(dir string) string {
	key := programKey(dir)
	config, err := os.UserConfigDir()
	if key == "" || err != nil {
		return ""
	}
	return filepath.Join(config, "slogic", "settings", key)
}

// runningInstance czyta plik instancji i pyta zapisany adres o żeton: plik po programie, który się
// skończył, albo adres zajęty przez kogoś innego nie liczą się jako działający program.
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

// withInstance odpowiada żetonem pod instancePath, a resztę oddaje programowi.
func withInstance(app http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == instancePath {
			io.WriteString(w, token)
			return
		}
		app.ServeHTTP(w, r)
	})
}

// instanceToRemove to plik instancji tego procesu albo pusty tekst.
var instanceToRemove string

// quit kończy program w trybie window: po zamknięciu ostatniego okna albo po sygnale. Otwarte strumienie
// stron nie pozwoliłyby serwerowi skończyć łagodnie, więc proces po prostu wychodzi.
func quit() {
	if instanceToRemove != "" {
		os.Remove(instanceToRemove)
	}
	os.Exit(0)
}

// quitOnSignal sprząta plik instancji, gdy program jest zatrzymywany.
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
