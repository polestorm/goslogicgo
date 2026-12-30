//go:build sform

package sformbind

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

// Watcher: a change of a file of the program gives a new build; a build with an error leaves the old one; a file that does
// not belong to the program changes nothing.
// REQ: RUN-028
func TestWatcher(t *testing.T) {
	dir := fstest.MapFS{"W.slogic": {Data: []byte("a"), ModTime: time.Unix(1, 0)}, "notes.txt": {Data: []byte("x")}}
	version, fail := 0, false
	var lines []string
	build := func() (http.Handler, error) {
		if fail {
			return nil, errors.New("broken")
		}
		version++
		v := version
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200 + v) }), nil
	}
	w, err := NewWatcher(dir, build, func(s string) { lines = append(lines, s) })
	if err != nil {
		t.Fatal(err)
	}
	served := func() int {
		rec := httptest.NewRecorder()
		w.Current().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		return rec.Code
	}
	dir["notes.txt"] = &fstest.MapFile{Data: []byte("other"), ModTime: time.Unix(5, 0)}
	if w.Check() || served() != 201 {
		t.Errorf("a file outside the program rebuilt it: %d", served())
	}
	dir["W.slogic"] = &fstest.MapFile{Data: []byte("b"), ModTime: time.Unix(2, 0)}
	if !w.Check() || served() != 202 {
		t.Errorf("a changed script: %d", served())
	}
	fail = true
	dir["W.sform.xml"] = &fstest.MapFile{Data: []byte("c"), ModTime: time.Unix(3, 0)}
	if w.Check() || served() != 202 || len(lines) != 2 {
		t.Errorf("a broken program replaced the running one: %d %v", served(), lines)
	}
	fail = false
	if w.Check() {
		t.Error("the same files were built twice")
	}
	dir["schema.sql"] = &fstest.MapFile{Data: []byte("d"), ModTime: time.Unix(4, 0)}
	if !w.Check() || served() != 203 {
		t.Errorf("after the repair: %d", served())
	}
}

// TestWatcherStop: Run ends after Stop, and the last program built is still served.
func TestWatcherStop(t *testing.T) {
	dir := fstest.MapFS{"W.slogic": {Data: []byte("a"), ModTime: time.Unix(1, 0)}}
	w, err := NewWatcher(dir, func() (int, error) { return 7, nil }, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { w.Run(time.Millisecond); close(done) }()
	w.Stop()
	w.Stop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after Stop")
	}
	if w.Current() != 7 {
		t.Errorf("Current = %d", w.Current())
	}
}
