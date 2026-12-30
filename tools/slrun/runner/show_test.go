package runner

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// TestListenSpare: when the port is taken, the mode window takes the next one, and the other modes report an error.
func TestListenSpare(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	addr := taken.Addr().String()
	if l, err := listen(addr, false); err == nil {
		l.Close()
		t.Error("an exact address that is taken must fail")
	}
	l, err := listen(addr, true)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if l.Addr().String() == addr {
		t.Error("the spare port is the taken one")
	}
}

// TestInstance: the instance file counts only when the saved address answers with the saved token.
func TestInstance(t *testing.T) {
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("app")) })
	server := httptest.NewServer(withInstance(app, "secret"))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "sub", "instance.json")
	if _, ok := runningInstance(file); ok {
		t.Error("no file, and an instance is reported")
	}
	if err := writeInstance(file, instance{URL: server.URL + "/", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	if in, ok := runningInstance(file); !ok || in.URL != server.URL+"/" {
		t.Errorf("running instance not found: %v %v", in, ok)
	}
	writeInstance(file, instance{URL: server.URL + "/", Token: "other"})
	if _, ok := runningInstance(file); ok {
		t.Error("another program at the address counts as the instance")
	}
	server.Close()
	writeInstance(file, instance{URL: server.URL + "/", Token: "secret"})
	if _, ok := runningInstance(file); ok {
		t.Error("a stopped program counts as running")
	}
	if a, b := instanceFile("."), instanceFile(t.TempDir()); a == "" || a == b {
		t.Errorf("instance files: %q %q", a, b)
	}
	if a, b := settingsDir("."), settingsDir(t.TempDir()); a == "" || a == b {
		t.Errorf("settings directories: %q %q", a, b)
	}
}
