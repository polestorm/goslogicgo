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

// Polecenie embed uruchamia program dla edytora, który nie ma jego bibliotek (ADR 0001 pkt 176): edytor czyta
// standardowe wyjście, po jednym obiekcie JSON w wierszu, i przekazuje żądania pod podany adres. Opis dla
// czytelnika jest w docs/libraries.md.

// embedFormat rośnie, gdy starszy edytor źle zrozumiałby wiersze.
const embedFormat = 1

// embedStart to pierwszy wiersz: program działa ("ready") albo nie ruszył ("error").
type embedStart struct {
	Type     string       `json:"type"`
	Format   int          `json:"format"`
	URL      string       `json:"url,omitempty"`
	Error    string       `json:"error,omitempty"`
	Problems []string     `json:"problems,omitempty"`
	Schema   *embedSchema `json:"schema,omitempty"` // baza różni się od schematu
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

// lines pisze wiersze; wiele żądań naraz oddaje wpisy dziennika.
type lines struct {
	mu   sync.Mutex
	out  *json.Encoder
	held []any // wiersze sprzed pierwszego: pierwszy ma mówić, czy program działa
	open bool
}

func (l *lines) write(v any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.open {
		l.held = append(l.held, v)
		return
	}
	l.out.Encode(v) // edytor, który zniknął, zamknął też wejście, więc proces zaraz się skończy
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

// embed działa do końca wejścia i oddaje kod wyjścia. Koniec wejścia działa też na Windows, gdzie nie ma
// sygnałów, i gdy edytor padnie: osierocony proces nie zostaje.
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

	store := program.NewSessions(*base) // ciasteczko tylko dla programu, nie dla edytora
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
	// budowania idą po kolei: zegar i wejście na stronę mogą zobaczyć zmianę naraz, a Program buduje się w jednym wątku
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
			check() // wejście na program od razu widzi zapisane zmiany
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
