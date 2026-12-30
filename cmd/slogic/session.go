//go:build sform

package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/polestorm/goslogicgo/sformbind"
)

// sessionCookie is the name of the cookie with the identifier of the browser session; sessionIdle is the time after
// which a session without requests is lost (the person then signs in again).
const (
	sessionCookie = "slogic-session"
	sessionIdle   = 12 * time.Hour
)

// Sessions keeps the browser sessions of a program that signs people in (ADR 0001 point 150): every browser has
// one of its own, known by a cookie. They live in memory, so they end with the process.
type Sessions struct {
	// on: the program signs people in; without it wrap passes requests through with no cookie (a program may start to
	// sign people in after its files change under -watch)
	on   atomic.Bool
	mu   sync.Mutex
	byID map[string]*browser
	now  func() time.Time
	path string
	name string
}

type browser struct {
	session *sformbind.Session
	seen    time.Time
}

// NewSessions makes an empty store. path is the path of the cookie: "/" for a program served at the root, or
// the prefix it is served under, so that its sessions do not mix with the cookies of whatever serves it.
func NewSessions(path string) *Sessions {
	if path == "" {
		path = "/"
	}
	return &Sessions{byID: map[string]*browser{}, now: time.Now, path: path, name: sessionCookie}
}

// For gives the cookie a name of its own, made with key (letters and digits; anything else is left out), so
// that programs a browser reaches under one host name, also on different ports, do not replace each other's
// sessions. Call it before the store serves requests. With an empty key the name stays as it was.
func (s *Sessions) For(key string) {
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, key)
	if clean != "" {
		s.name = sessionCookie + "-" + clean
	}
}

// Use says whether the program signs people in; without it Wrap passes requests through and sets no cookie. A
// program may start to sign people in when its files change, so the tool says it after every build.
func (s *Sessions) Use(used bool) { s.on.Store(used) }

// Owner is the function for sform.App.Owner: the key is the identifier of the session, the value is the
// *sformbind.Session. A request without a known session has no owner; Wrap gives every request one first.
func (s *Sessions) Owner(r *http.Request) (string, any, bool) {
	c, err := r.Cookie(s.name)
	if err != nil {
		return "", nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.byID[c.Value]
	if b == nil {
		return "", nil, false
	}
	return c.Value, b.session, true
}

// Wrap gives the browser a session before the request reaches the application, and a new identifier after a
// person signed in or out: a cookie planted before signing in is worth nothing after it.
func (s *Sessions) Wrap(app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.on.Load() {
			app.ServeHTTP(w, r)
			return
		}
		id := ""
		if c, err := r.Cookie(s.name); err == nil {
			id = c.Value
		}
		s.mu.Lock()
		now := s.now()
		b := s.byID[id]
		if b != nil && now.Sub(b.seen) > sessionIdle {
			delete(s.byID, id)
			b = nil
		}
		fresh := b == nil
		if fresh {
			for old, o := range s.byID { // clean up on the occasion of a new session
				if now.Sub(o.seen) > sessionIdle {
					delete(s.byID, old)
				}
			}
			id = newSessionID()
			b = &browser{session: &sformbind.Session{}}
			s.byID[id] = b
		}
		b.seen = now
		s.mu.Unlock()
		if fresh {
			// the request already carries the new cookie, so that the application sees the owner from the first page
			others := r.Cookies()
			r = r.Clone(r.Context())
			r.Header.Del("Cookie")
			r.AddCookie(&http.Cookie{Name: s.name, Value: id})
			for _, c := range others { // cookies of others stay, an unknown one of ours disappears
				if c.Name != s.name {
					r.AddCookie(c)
				}
			}
			s.setCookie(w, id, secure(r))
		}
		app.ServeHTTP(&rotating{ResponseWriter: w, s: s, id: id, b: b, secure: secure(r)}, r)
	})
}

// rotating replaces the identifier of the session in the answer to the request in which a person signed in or
// out: the headers of the answer have not gone out yet, so the cookie can be set.
type rotating struct {
	http.ResponseWriter
	s    *Sessions
	id   string
	b    *browser
	done bool
	// secure: the request came over HTTPS, so the new cookie must also come back only over HTTPS
	secure bool
}

func (w *rotating) rotate() {
	if w.done {
		return
	}
	w.done = true
	if !w.b.session.Changed() {
		return
	}
	id := newSessionID()
	w.s.mu.Lock()
	delete(w.s.byID, w.id)
	w.s.byID[id] = w.b
	w.s.mu.Unlock()
	w.s.setCookie(w.ResponseWriter, id, w.secure)
}

func (w *rotating) WriteHeader(code int) {
	w.rotate()
	w.ResponseWriter.WriteHeader(code)
}

func (w *rotating) Write(p []byte) (int, error) {
	w.rotate()
	return w.ResponseWriter.Write(p)
}

// Flush and Unwrap: the event streams of the application need the real writer underneath.
func (w *rotating) Flush() {
	w.rotate()
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *rotating) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Sessions) setCookie(w http.ResponseWriter, id string, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: s.name, Value: id, Path: s.path, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

// secure says whether the browser talks over HTTPS: directly or through a proxy server that wrote it in the header
// X-Forwarded-Proto. The session cookie then gets the mark Secure and will not go out over plain HTTP.
// Over plain HTTP (a program on one's own machine) there is no mark, because the browser would not send the cookie
// back. Whoever adds the header themselves harms only themselves: their browser will not give the cookie over HTTP.
func secure(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func newSessionID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err) // without randomness there is no safe session
	}
	return hex.EncodeToString(raw[:])
}
