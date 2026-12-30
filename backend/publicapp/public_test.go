package publicapp

import (
	"backend/database"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testOrigin = "https://demo.example.test"

func setup(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	static := filepath.Join(dir, "static")
	if err := os.Mkdir(static, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(static, ".directory-hosted"), []byte(buildMarker), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte("<html>Server-backed demo workspace</html>"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := ValidateConfig(testOrigin, static)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "public-demo.db")
	store, err := database.OpenPublic(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return New(cfg, store), path
}
func send(a *App, method, route, origin, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, testOrigin+route, strings.NewReader(body))
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func code(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("want status %d got %d: %s", want, w.Code, w.Body.String())
	}
}
func session(t *testing.T, a *App) *http.Cookie {
	t.Helper()
	r := send(a, "POST", "/api/session", testOrigin, "")
	code(t, r, 204)
	cookies := r.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies: %v", cookies)
	}
	c := cookies[0]
	if c.Name != cookieName || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" || c.MaxAge < 86000 {
		t.Fatalf("bad session cookie: %v", c)
	}
	if _, valid := tokenHash(c.Value); !valid {
		t.Fatal("invalid generated token")
	}
	return c
}
func input(username, email, birth string) string {
	b, _ := json.Marshal(database.Input{Username: username, Fullname: "Fictional person", Email: email, Birthdate: birth, Role: "Viewer", Status: "Active"})
	return string(b)
}
func TestPublicSessionBoundaryAndCookie(t *testing.T) {
	a, file := setup(t)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest("GET", "http://railway-healthcheck/health", nil)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		code(t, w, 200)
		if len(w.Result().Cookies()) != 0 {
			t.Fatal("health allocated cookie")
		}
	}
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("health wrote database")
	}
	code(t, send(a, "GET", "/api/users", "", ""), 401)
	code(t, send(a, "POST", "/api/session", "https://other.example.test", ""), 403)
	code(t, send(a, "POST", "/api/session", "", ""), 403)
	code(t, send(a, "POST", "/api/session", testOrigin, "{}"), 400)
	req := httptest.NewRequest("POST", testOrigin+"/api/session", nil)
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Sec-Fetch-Site", "same-site")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, req)
	code(t, w, 403)
	req = httptest.NewRequest("GET", "https://other.example.test/", nil)
	w = httptest.NewRecorder()
	a.ServeHTTP(w, req)
	code(t, w, 421)
	malformed := &http.Cookie{Name: cookieName, Value: "invalid"}
	code(t, send(a, "GET", "/api/users", "", "", malformed), 401)
	r := send(a, "POST", "/api/session", testOrigin, "", malformed)
	code(t, r, 401)
	if len(r.Result().Cookies()) != 1 || r.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("malformed cookie was not cleared")
	}
	c := session(t, a)
	r = send(a, "POST", "/api/session", testOrigin, "", c)
	code(t, r, 204)
	if len(r.Result().Cookies()) != 0 {
		t.Fatal("existing session renewed unexpectedly")
	}
	code(t, send(a, "GET", "/api/users", "", "", c, c), 401)
	raw, err := os.ReadFile(file)
	if err != nil || bytes.Contains(raw, []byte(c.Value)) {
		t.Fatal("raw cookie persisted instead of hash")
	}
	r = send(a, "GET", "/", "", "")
	code(t, r, 200)
	if !strings.Contains(r.Header().Get("Content-Security-Policy"), "script-src 'self'") || r.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("security headers missing")
	}
	code(t, send(a, "GET", "/.directory-hosted", "", ""), 404)
	code(t, send(a, "GET", "/backend/users.db", "", ""), 404)
}
func TestPublicAPIIsolationValidationReset(t *testing.T) {
	a, _ := setup(t)
	ca, cb := session(t, a), session(t, a)
	r := send(a, "POST", "/api/users", testOrigin, input("own.sample", "own@example.test", ""), ca)
	code(t, r, 201)
	var u database.User
	if err := json.Unmarshal(r.Body.Bytes(), &u); err != nil {
		t.Fatal(err)
	}
	route := fmt.Sprintf("/api/users/%d", u.ID)
	code(t, send(a, "GET", route, "", "", cb), 404)
	code(t, send(a, "PUT", route, testOrigin, input("changed", "changed@example.test", ""), cb), 404)
	code(t, send(a, "DELETE", route, testOrigin, "", cb), 404)
	code(t, send(a, "PUT", route, "https://attacker.example.test", input("changed", "changed@example.test", ""), ca), 403)
	code(t, send(a, "POST", "/api/users", testOrigin, input("actual", "actual@example.com", ""), ca), 422)
	code(t, send(a, "POST", "/api/users", testOrigin, input("birth", "birth@example.test", "2000-01-01"), ca), 422)
	code(t, send(a, "POST", "/api/users", testOrigin, strings.Repeat("x", 17000), ca), 413)
	code(t, send(a, "POST", "/api/users", testOrigin, "{", ca), 400)
	code(t, send(a, "POST", "/api/reset", testOrigin, "{}", ca), 400)
	code(t, send(a, "POST", "/api/reset", "https://attacker.example.test", "", ca), 403)
	code(t, send(a, "POST", "/api/reset", testOrigin, "", ca), 204)
	code(t, send(a, "GET", route, "", "", ca), 404)
	r = send(a, "GET", "/api/stats", "", "", cb)
	code(t, r, 200)
	var stats database.Stats
	if err := json.Unmarshal(r.Body.Bytes(), &stats); err != nil || stats.Total != 12 {
		t.Fatalf("reset affected second workspace: %s", r.Body)
	}
}
func TestPublicRateBoundariesAndConfig(t *testing.T) {
	l := limits{sessions: map[string]*window{}}
	now := time.Now()
	for i := 0; i < 12; i++ {
		if !l.creationOK(now) {
			t.Fatalf("creation denied too early %d", i)
		}
	}
	if l.creationOK(now) {
		t.Fatal("creation burst not limited")
	}
	for i := 0; i < 120; i++ {
		if !l.sessionOK(now, "a") {
			t.Fatalf("session denied too early %d", i)
		}
	}
	if l.sessionOK(now, "a") {
		t.Fatal("session rate not limited")
	}
	if !l.sessionOK(now, "b") || !l.sessionOK(now.Add(time.Minute), "a") {
		t.Fatal("rate did not isolate or reset")
	}
	for i := 0; i < 1200; i++ {
		if !l.globalOK(now) {
			t.Fatalf("global denied too early %d", i)
		}
	}
	if l.globalOK(now) {
		t.Fatal("global rate not limited")
	}
	if _, err := ValidateConfig("http://demo.example.test", t.TempDir()); err == nil {
		t.Fatal("insecure origin accepted")
	}
	if _, err := ValidateConfig(testOrigin, t.TempDir()); err == nil {
		t.Fatal("missing hosted frontend accepted")
	}
}
