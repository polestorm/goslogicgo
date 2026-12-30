package runner

import (
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/sformbind"
)

// appFile is the file by which we recognise the directory of a program.
const appFile = "app.slogic"

// listIdle: after this many seconds without a sign of life from the page with the list, the process of the list ends
// (the window was closed).
const listIdle = 15 * time.Second

// found is a program found next to slrun: the directory and the name to show.
type found struct {
	Dir, Name string
}

// programs looks for programs for an slrun started without a directory (ADR 0001 point 170). When base itself is a
// program, it returns only that one; otherwise its subdirectories with a file app.slogic, in the order of directory
// names. The name is the one from the line program "…"; without it, or when the program has errors, it is the name of
// the directory.
func programs(base string) []found {
	if isProgram(base) {
		return []found{{Dir: base, Name: title(base)}}
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	var out []found
	for _, e := range entries {
		dir := filepath.Join(base, e.Name())
		if strings.HasPrefix(e.Name(), ".") || !isProgram(dir) {
			continue
		}
		out = append(out, found{Dir: dir, Name: title(dir)})
	}
	sort.SliceStable(out, func(i, j int) bool { return filepath.Base(out[i].Dir) < filepath.Base(out[j].Dir) })
	return out
}

func isProgram(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, appFile))
	return err == nil && info.Mode().IsRegular()
}

func title(dir string) string {
	loaded, _, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read, Libraries: libraries})
	if err != nil || loaded == nil || loaded.Name == "" {
		return filepath.Base(dir)
	}
	return loaded.Name
}

// choose decides what to run when no directory was given. It returns the directory of the only program. With several it
// shows the list, runs the chosen one in a process of its own (with the same flags) and returns an empty text.
func choose(args []string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	base := filepath.Dir(exe)
	list := programs(base)
	switch len(list) {
	case 0:
		return "", fmt.Errorf("slrun: no program in %s or in the directories inside it; give the directory of a program", base)
	case 1:
		return list[0].Dir, nil
	}
	start := func(dir string) error {
		cmd := exec.Command(exe, append(append([]string{}, args...), dir)...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Start()
	}
	return "", serveList(list, start)
}

// serveList shows the list in a window and ends after the chosen program has started, or when the page of the list
// has stopped giving a sign of life.
func serveList(list []found, start func(dir string) error) error {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	var mu sync.Mutex
	seen := time.Now()
	go func() {
		for range time.Tick(time.Second) {
			mu.Lock()
			idle := time.Since(seen)
			mu.Unlock()
			if idle > listIdle {
				done <- nil
			}
		}
	}()
	handler := listHandler(list, start, func() {
		mu.Lock()
		seen = time.Now()
		mu.Unlock()
	}, func(err error) {
		// the answer must get out before the process ends
		go func() { time.Sleep(300 * time.Millisecond); done <- err }()
	})
	go http.Serve(l, handler)
	url := "http://" + l.Addr().String() + "/"
	fmt.Println(url)
	if os.Getenv(openedEnv) == "" {
		if err := show(url, true); err != nil {
			fmt.Fprintln(os.Stderr, "cannot open the browser:", err)
		}
	}
	return <-done
}

// listHandler: the page of the list at "/", the sign of life at "/alive", and a POST to "/start/N" starts program N.
func listHandler(list []found, start func(dir string) error, alive func(), finish func(error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, listPage(list))
	})
	mux.HandleFunc("GET /alive", func(w http.ResponseWriter, r *http.Request) {
		alive()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /start/{n}", func(w http.ResponseWriter, r *http.Request) {
		// the page of the list is at the same address: a request from another page does not start a program
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 0 || n >= len(list) {
			http.NotFound(w, r)
			return
		}
		if err := start(list[n].Dir); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			finish(err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		finish(nil)
	})
	return mux
}

func listPage(list []found) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>slrun</title><style>
:root{color-scheme:light dark}
body{font:16px/1.4 system-ui,sans-serif;margin:0;padding:32px;display:flex;justify-content:center}
main{width:100%;max-width:420px}
h1{font-size:20px;font-weight:600;margin:0 0 16px}
button{display:block;width:100%;text-align:left;font:inherit;padding:12px 16px;margin:0 0 8px;border:1px solid color-mix(in srgb,currentColor 25%,transparent);border-radius:8px;background:transparent;color:inherit;cursor:pointer}
button:hover,button:focus-visible{background:color-mix(in srgb,currentColor 8%,transparent)}
small{display:block;opacity:.6}
</style></head><body><main><h1>Programs</h1>`)
	for i, p := range list {
		fmt.Fprintf(&b, `<button data-n="%d">%s<small>%s</small></button>`, i, html.EscapeString(p.Name), html.EscapeString(filepath.Base(p.Dir)))
	}
	b.WriteString(`</main><script>
setInterval(function(){fetch("alive").catch(function(){})},3000);
document.querySelectorAll("button").forEach(function(b){b.addEventListener("click",function(){
  fetch("start/"+b.dataset.n,{method:"POST"}).then(function(r){if(r.ok){window.close();document.querySelector("main").textContent="";}});
});});
</script></body></html>`)
	return b.String()
}
