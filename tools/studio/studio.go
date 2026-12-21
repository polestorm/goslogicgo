package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/gohighlightgo/highlight"
	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/tools/demo/program"
)

//go:embed assets
var assets embed.FS

// maxText ogranicza tekst przysłany przez stronę: plik programu jest mały, a serwer nie czyta bez końca.
const maxText = 4 << 20

// studio to edytor jednego katalogu programu. Służy tylko tej maszynie: zapisuje pliki na dysku.
type studio struct {
	dir string

	mu       sync.Mutex
	previews map[int]http.Handler // działające podglądy formularzy; trzymamy kilka ostatnich
	lastID   int

	runMu   sync.Mutex
	program *program.Program
	watcher *sformbind.Watcher[http.Handler]
	runLog  []string
}

func newStudio(dir string) *studio {
	return &studio{dir: dir, previews: map[int]http.Handler{}}
}

func (s *studio) handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "assets")
	mux.Handle("/", http.FileServerFS(static))
	mux.HandleFunc("GET /highlight.css", func(w http.ResponseWriter, r *http.Request) {
		css, _ := highlight.ThemeCSS("auto")
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		io.WriteString(w, css)
	})
	mux.Handle("GET /fonts/", http.FileServerFS(sformbind.Fonts))
	mux.HandleFunc("GET /api/project", s.serveProject)
	mux.HandleFunc("GET /api/file", s.serveFile)
	mux.HandleFunc("POST /api/save", s.serveSave)
	mux.HandleFunc("POST /api/unit", s.serveUnit)
	mux.HandleFunc("POST /api/highlight", s.serveHighlight)
	mux.HandleFunc("POST /api/check", s.serveCheck)
	mux.HandleFunc("POST /api/element", s.serveElement)
	mux.HandleFunc("POST /api/attribute", s.serveAttribute)
	mux.HandleFunc("POST /api/place", s.servePlace)
	mux.HandleFunc("GET /api/schema", s.serveSchema)
	mux.HandleFunc("POST /api/schema", s.serveSchema)
	mux.HandleFunc("POST /api/database", s.serveCreateDatabase)
	mux.HandleFunc("POST /api/table", s.serveTable)
	mux.HandleFunc("GET /api/data", s.serveData)
	mux.HandleFunc("POST /api/rebuild", s.serveRebuild)
	mux.HandleFunc("POST /api/generate", s.serveGenerate)
	mux.HandleFunc("/preview/{id}/", s.servePreview)
	mux.HandleFunc("/run/", s.serveRun)
	return local(mux)
}

// local przepuszcza tylko żądania tej maszyny do tej maszyny: adres rozmówcy i nazwa hosta są lokalne, a żądanie
// zmieniające coś przychodzi z naszej własnej strony. Bez tego obca strona w przeglądarce mogłaby pisać pliki.
func local(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopback(r.RemoteAddr) || !loopback(r.Host) {
			http.Error(w, "the studio serves the local machine only", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			if u, err := url.Parse(origin); err != nil || u.Host != r.Host {
				http.Error(w, "the request comes from another site", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func loopback(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// fail odpowiada błędem, którego tekst strona pokazuje autorowi.
func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxText)).Decode(into); err != nil {
		fail(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

type paletteItem struct {
	Name    string `json:"name"`
	Snippet string `json:"snippet"`
	// Container mówi, że element przyjmuje inne w środku: kontrolkę upuszczoną na jego środek wkłada się do niego.
	Container bool `json:"container,omitempty"`
}

// common to kontrolki, od których zaczyna się paleta; reszta słownika idzie po nich alfabetycznie.
var common = []string{"edit", "number", "date", "check", "choice", "lookup", "button", "row", "group", "grid", "note"}

func (s *studio) serveProject(w http.ResponseWriter, r *http.Request) {
	files, err := list(s.dir)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	abs, _ := filepath.Abs(s.dir)
	writeJSON(w, struct {
		Dir string `json:"dir"`
		listing
		Palette []paletteItem `json:"palette"`
	}{abs, files, palette()})
}

func (s *studio) serveFile(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if !editable(name) {
		fail(w, http.StatusBadRequest, fmt.Errorf("pliku %q nie otwiera się w edytorze", name))
		return
	}
	text, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		fail(w, http.StatusNotFound, fmt.Errorf("pliku %s nie ma w katalogu programu", name))
		return
	}
	writeJSON(w, map[string]string{"name": name, "text": string(text), "lang": language(name)})
}

func (s *studio) serveSave(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Text string }
	if !readJSON(w, r, &req) {
		return
	}
	if err := save(s.dir, req.Name, req.Text); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]bool{"saved": true})
}

func (s *studio) serveUnit(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if !readJSON(w, r, &req) {
		return
	}
	created, err := newUnit(s.dir, strings.TrimSpace(req.Name))
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]any{"created": created})
}

// colour zwraca tekst pliku jako HTML z klasami hl-…; nieznany język daje sam tekst bez kolorów.
func colour(lang, text string) string {
	if out, ok := highlight.HTML(lang, []byte(text)); ok {
		return string(out)
	}
	var b bytes.Buffer
	for _, r := range text {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *studio) serveHighlight(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Text string }
	if !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, map[string]string{"html": colour(language(req.Name), req.Text)})
}

// serveElement opisuje znacznik formularza pod kursorem: jego właściwości według słownika formatu.
func (s *studio) serveElement(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text   string
		Offset int
	}
	if !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, selectionAt(req.Text, req.Offset))
}

// serveAttribute zmienia jeden atrybut znacznika pod kursorem i zwraca nowy tekst samego znacznika; resztę
// pliku strona zostawia, jak była.
func (s *studio) serveAttribute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text        string
		Offset      int
		Name, Value string
	}
	if !readJSON(w, r, &req) {
		return
	}
	e, ok := elementAt(req.Text, toBytes(req.Text, req.Offset))
	if !ok || req.Name == "" || strings.ContainsAny(req.Name, " \t\n\"'<>=/") {
		fail(w, http.StatusBadRequest, errors.New("pod kursorem nie ma znacznika albo nazwa atrybutu jest zła"))
		return
	}
	writeJSON(w, map[string]any{
		"start": toUnits(req.Text, e.Start), "end": toUnits(req.Text, e.End),
		"tag": withAttribute(req.Text, e, req.Name, req.Value),
	})
}

// servePlace wylicza, gdzie w tekście stanie kontrolka upuszczona w podglądzie przy elemencie z podanego wiersza.
func (s *studio) servePlace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text    string
		Line    int
		Where   string
		Snippet string
	}
	if !readJSON(w, r, &req) {
		return
	}
	in, ok := place(req.Text, req.Line, req.Where, req.Snippet)
	if !ok {
		fail(w, http.StatusBadRequest, errors.New("w tym wierszu pliku nie zaczyna się żaden znacznik"))
		return
	}
	writeJSON(w, map[string]any{"offset": toUnits(req.Text, in.Offset), "text": in.Text, "caret": in.Caret})
}

type problem struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Warning bool   `json:"warning"`
}

type checkRequest struct {
	Drafts map[string]string `json:"drafts"` // teksty z edytora, których jeszcze nie ma na dysku
	Form   string            `json:"form"`   // plik formularza, którego podgląd strona chce odświeżyć
}

type checkResponse struct {
	Problems []problem `json:"problems"`
	Preview  string    `json:"preview,omitempty"` // adres nowego podglądu
	// PreviewError mówi, dlaczego formularza nie da się pokazać; pusty, gdy podgląd powstał albo nikt o niego
	// nie prosił.
	PreviewError string `json:"previewError,omitempty"`
	// Nodes łączy podgląd z plikiem: klucz elementu na stronie podglądu (data-sf-node) i wiersz jego znacznika.
	Nodes map[string]node `json:"nodes,omitempty"`
}

// node to element podglądu widziany od strony pliku: wiersz jego znacznika i to, czy przyjmuje inne elementy.
type node struct {
	Line      int  `json:"line"`
	Container bool `json:"container,omitempty"`
}

func (s *studio) serveCheck(w http.ResponseWriter, r *http.Request) {
	var req checkRequest
	if !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, s.check(req))
}

// check sprawdza program z nałożonymi szkicami tak samo jak slogic check, a na prośbę uruchamia podgląd formularza.
func (s *studio) check(req checkRequest) checkResponse {
	drafts := map[string]string{}
	for name, text := range req.Drafts {
		if editable(name) {
			drafts[name] = text
		}
	}
	fsys := overlay{base: os.DirFS(s.dir), drafts: drafts}
	resp := checkResponse{Problems: []problem{}}
	_, problems, err := check.Load(fsys, check.Options{Forms: sformbind.Read})
	if err != nil {
		resp.Problems = append(resp.Problems, problem{Message: err.Error()})
	}
	for _, p := range problems {
		// Sprawdzenie programu mówi o nieczytelnym formularzu jednym wpisem bez miejsca; czytnik formularzy zna
		// każdy błąd z wierszem, więc pytamy go wprost.
		if p.Code == check.ErrFormFile {
			if text, err := fsys.ReadFile(p.File); err == nil {
				if found := formProblems(p.File, text); len(found) > 0 {
					resp.Problems = append(resp.Problems, found...)
					continue
				}
			}
		}
		resp.Problems = append(resp.Problems, problem{p.File, p.Pos.Line, p.Pos.Col, p.Code, p.Msg, p.Warning})
	}
	sort.SliceStable(resp.Problems, func(i, j int) bool {
		a, b := resp.Problems[i], resp.Problems[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	if req.Form != "" && editable(req.Form) && strings.HasSuffix(req.Form, formSuffix) {
		text, err := fsys.ReadFile(req.Form)
		if err != nil {
			resp.PreviewError = err.Error()
			return resp
		}
		resp.Preview, resp.Nodes, resp.PreviewError = s.preview(text)
	}
	return resp
}

// formProblems zwraca błędy pliku formularza tak, jak zgłasza je biblioteka sform: z wierszem i kodem.
func formProblems(file string, text []byte) []problem {
	_, err := sform.Parse(bytes.NewReader(text))
	var list sform.Errors
	var one *sform.Error
	switch {
	case errors.As(err, &list):
	case errors.As(err, &one):
		list = sform.Errors{one}
	default:
		return nil
	}
	var out []problem
	for _, e := range list {
		out = append(out, problem{File: file, Line: e.Line, Col: 1, Code: e.Code, Message: e.Message})
	}
	return out
}

// preview uruchamia formularz bez programu (sform.Preview) i zwraca adres, pod którym działa.
func (s *studio) preview(text []byte) (address string, nodes map[string]node, problem string) {
	form, err := sform.Parse(bytes.NewReader(text))
	if err != nil {
		var list sform.Errors
		var one *sform.Error
		switch {
		case errors.As(err, &list) && len(list) > 0:
			return "", nil, fmt.Sprintf("wiersz %d: %s", list[0].Line, list[0].Message)
		case errors.As(err, &one):
			return "", nil, fmt.Sprintf("wiersz %d: %s", one.Line, one.Message)
		}
		return "", nil, err.Error()
	}
	rt, err := sform.Preview{}.Run(form)
	if err != nil {
		return "", nil, err.Error()
	}
	rt.Lang, rt.DatePicker = "pl", true
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastID++
	s.previews[s.lastID] = rt.Handler()
	delete(s.previews, s.lastID-4) // strona pokazuje jeden podgląd; starsze nie są już potrzebne
	containers := map[string]bool{}
	for _, e := range sform.Vocabulary() {
		containers[e.Name] = len(e.Children) > 0
	}
	nodes = map[string]node{}
	var walk func(n *sform.Node)
	walk = func(n *sform.Node) {
		if _, seen := nodes[n.Key]; !seen {
			nodes[n.Key] = node{n.Line, containers[n.Kind]}
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(form.Root)
	return "/preview/" + strconv.Itoa(s.lastID) + "/", nodes, ""
}

func (s *studio) servePreview(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	s.mu.Lock()
	h := s.previews[id]
	s.mu.Unlock()
	if h == nil {
		http.NotFound(w, r)
		return
	}
	http.StripPrefix("/preview/"+r.PathValue("id"), h).ServeHTTP(w, r)
}

// serveRun podaje działający program z plików na dysku, tak jak polecenie demo -watch -debug: po zapisie
// w edytorze program czyta się od nowa. Program z błędami dostaje stronę z ich listą zamiast okna.
func (s *studio) serveRun(w http.ResponseWriter, r *http.Request) {
	s.runMu.Lock()
	if s.watcher == nil {
		s.runLog = nil
		s.program = &program.Program{Dir: s.dir, Debug: true, Log: func(line string) { s.runLog = append(s.runLog, line) }}
		watcher, err := sformbind.NewWatcher(os.DirFS(s.dir), s.program.Build, func(string) {})
		if err != nil {
			lines := append([]string{err.Error()}, s.runLog...)
			s.program.Close()
			s.program = nil
			s.runMu.Unlock()
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusConflict)
			fmt.Fprintln(w, "Programu nie da się uruchomić:")
			fmt.Fprintln(w, strings.Join(lines, "\n"))
			return
		}
		s.watcher = watcher
		go watcher.Run(500 * time.Millisecond)
	}
	if r.URL.Path == "/run/" {
		s.watcher.Check() // wejście na program od razu widzi zapisane zmiany, bez czekania na zegar
	}
	current := s.watcher.Current()
	s.runMu.Unlock()
	http.StripPrefix("/run", current).ServeHTTP(w, r)
}

// palette to lista elementów formatu sform ze słownika biblioteki, każdy z najkrótszym poprawnym zapisem do
// wstawienia w plik: nazwa i atrybuty wymagane. Nowy element biblioteki pojawia się tu sam.
func palette() []paletteItem {
	var out []paletteItem
	for _, e := range sform.Vocabulary() {
		if e.Root {
			continue
		}
		var b strings.Builder
		b.WriteString("<" + e.Name)
		title := strings.ToUpper(e.Name[:1]) + e.Name[1:]
		for _, a := range e.Attributes {
			switch {
			case a.Name == "name":
				// strona zamienia 1 na pierwszy wolny numer w pliku
				b.WriteString(` name="` + title + `1"`)
			case a.Name == "caption":
				b.WriteString(` caption="` + title + `"`)
			case a.Required && len(a.Values) > 0:
				b.WriteString(" " + a.Name + `="` + a.Values[0] + `"`)
			case a.Required:
				b.WriteString(" " + a.Name + `=""`)
			}
		}
		if len(e.Children) > 0 || e.Text {
			b.WriteString("></" + e.Name + ">")
		} else {
			b.WriteString("/>")
		}
		out = append(out, paletteItem{e.Name, b.String(), len(e.Children) > 0})
	}
	rank := func(name string) int {
		if at := slices.Index(common, name); at >= 0 {
			return at
		}
		return len(common)
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i].Name) < rank(out[j].Name) })
	return out
}
