package runner

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// The command embed runs a program for an editor that does not have its libraries (ADR 0001 point 176): the editor
// reads the standard output, one JSON object per line, and passes requests to the given address. The description for
// the reader is in docs/libraries.md.

// embedFormat grows when an older editor would misunderstand the lines.
const embedFormat = 1

// embedStart is the first line: the program runs ("ready") or did not start ("error").
type embedStart struct {
	Type     string       `json:"type"`
	Format   int          `json:"format"`
	URL      string       `json:"url,omitempty"`
	Error    string       `json:"error,omitempty"`
	Problems []string     `json:"problems,omitempty"`
	Schema   *embedSchema `json:"schema,omitempty"` // the database differs from the schema
}

type embedSchema struct {
	Database string `json:"database"`
	File     string `json:"file"`
	Steps    int    `json:"steps"`
}

type embedLog struct {
	Type string `json:"type"` // "log"
	Text string `json:"text"`
}

type embedTrace struct {
	Type      string       `json:"type"` // "trace"
	Time      string       `json:"time"`
	Kind      string       `json:"kind"`
	Window    string       `json:"window,omitempty"`
	Element   string       `json:"element,omitempty"`
	Event     string       `json:"event,omitempty"`
	Text      string       `json:"text"`
	File      string       `json:"file,omitempty"`
	Line      int          `json:"line,omitempty"`
	Blocks    []embedBlock `json:"blocks,omitempty"`
	Error     string       `json:"error,omitempty"`
	Refused   bool         `json:"refused,omitempty"`
	ErrorFile string       `json:"error_file,omitempty"`
	ErrorLine int          `json:"error_line,omitempty"`
}

type embedBlock struct {
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// lines writes the lines; many requests at once deliver entries of the log.
type lines struct {
	mu   sync.Mutex
	out  *json.Encoder
	held []any // lines from before the first one: the first one is to say whether the program runs
	open bool
}

func (l *lines) write(v any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.open {
		l.held = append(l.held, v)
		return
	}
	l.out.Encode(v) // an editor that disappeared has also closed the input, so the process will end in a moment
}

func (l *lines) start(v embedStart) {
	l.mu.Lock()
	defer l.mu.Unlock()
	v.Format = embedFormat
	if v.Type == "error" {
		for _, h := range l.held {
			if h, ok := h.(embedLog); ok {
				v.Problems = append(v.Problems, h.Text)
			}
		}
		l.held = nil
	}
	l.out.Encode(v)
	for _, h := range l.held {
		l.out.Encode(h)
	}
	l.held, l.open = nil, true
}

func (l *lines) log(text string) { l.write(embedLog{"log", text}) }

func (l *lines) trace(e sformbind.DebugEvent) {
	t := embedTrace{Type: "trace", Time: e.Time.Format("2006-01-02T15:04:05.000Z07:00"), Kind: e.Kind, Window: e.Window, Element: e.Element, Event: e.Event,
		Text: e.Text, File: e.File, Line: e.Line, Error: e.Error, Refused: e.Refused, ErrorFile: e.ErrorFile, ErrorLine: e.ErrorLine}
	for _, b := range e.Blocks {
		t.Blocks = append(t.Blocks, embedBlock(b))
	}
	l.write(t)
}

// embed works until the end of the input and returns the exit code. The end of the input also works on Windows, which
// has no signals, and when the editor crashes: no orphaned process is left.
func embed(args []string, set *library.Set, in io.Reader, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("embed", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "/", "the path under which the editor shows the program; it starts and ends with a slash")
	debug := flags.Bool("debug", false, "write the debugging log")
	lang := flags.String("lang", "", "language of the texts of the form library and the machine, such as en; app.slogic says it otherwise")
	if flags.Parse(args) != nil {
		return 2
	}
	if flags.NArg() != 1 || !strings.HasPrefix(*base, "/") || !strings.HasSuffix(*base, "/") {
		io.WriteString(stderr, "usage: slrun embed [-base /PATH/] [-debug] [-lang en] DIR\n")
		return 2
	}
	dir := flags.Arg(0)
	l := &lines{out: json.NewEncoder(out)}
	fail := func(err error) int {
		start := embedStart{Type: "error", Error: err.Error()}
		var differs *program.SchemaError
		if errors.As(err, &differs) {
			start.Schema = &embedSchema{Database: differs.Database, File: differs.File, Steps: len(differs.Found.Steps)}
		}
		l.start(start)
		return 1
	}

	store := program.NewSessions(*base) // the cookie is only for the program, not for the editor
	store.For(programKey(dir))
	p := &program.Program{Dir: dir, Lang: *lang, Debug: *debug, Log: l.log, Servers: true, Libraries: set, Owner: store.Owner, Sessions: store.Use}
	if *debug {
		p.Trace = l.trace
	}
	watcher, err := sformbind.NewWatcher(os.DirFS(dir), p.Build, l.log)
	if err != nil {
		p.Close()
		return fail(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		p.Close()
		return fail(err)
	}
	// builds go one after another: the clock and a visit to the page can see a change at once, and Program builds in one goroutine
	var building sync.Mutex
	check := func() {
		building.Lock()
		defer building.Unlock()
		watcher.Check()
	}
	app := http.StripPrefix(strings.TrimSuffix(*base, "/"), store.Wrap(program.WithFonts(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		watcher.Current().ServeHTTP(w, r)
	}))))
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == *base {
			check() // a visit to the program sees saved changes at once
		}
		app.ServeHTTP(w, r)
	})}
	ended := make(chan int, 2)
	go func() {
		io.Copy(io.Discard, in)
		ended <- 0
	}()
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			l.log(err.Error())
			ended <- 1
		}
	}()
	l.start(embedStart{Type: "ready", URL: "http://" + listener.Addr().String() + *base})
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case code := <-ended:
			server.Close()
			building.Lock()
			defer building.Unlock()
			p.Close()
			return code
		case <-tick.C:
			check()
		}
	}
}
