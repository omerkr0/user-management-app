package publicapp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"backend/database"
	"backend/handlers"
)

const cookieName = "__Host-directory_demo"
const buildMarker = "directory-hosted-v1"

type Config struct{ Origin, Host, StaticDir string }

// ValidateConfig fails before database creation if the HTTPS origin or the
// explicit real-API-only frontend export are missing or invalid.
func ValidateConfig(origin, dir string) (Config, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || u.String() != origin {
		return Config{}, errors.New("PUBLIC_ORIGIN must be one exact HTTPS origin without a path")
	}
	if !filepath.IsAbs(dir) {
		return Config{}, errors.New("PUBLIC_STATIC_DIR must be an absolute hosted-build directory")
	}
	marker, err := os.ReadFile(filepath.Join(dir, ".directory-hosted"))
	if err != nil || strings.TrimSpace(string(marker)) != buildMarker {
		return Config{}, errors.New("PUBLIC_STATIC_DIR does not contain the hosted real-API build")
	}
	home, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil || !strings.Contains(string(home), "Server-backed demo workspace") {
		return Config{}, errors.New("hosted demo entry point not found")
	}
	return Config{Origin: origin, Host: u.Host, StaticDir: dir}, nil
}

type window struct {
	start time.Time
	count int
}

func (w *window) allow(now time.Time, period time.Duration, max int) bool {
	if w.start.IsZero() || now.Before(w.start) || now.Sub(w.start) >= period {
		w.start = now
		w.count = 0
	}
	if w.count >= max {
		return false
	}
	w.count++
	return true
}

type limits struct {
	mu                             sync.Mutex
	global, creation, creationHour window
	sessions                       map[string]*window
	lastCleanup                    time.Time
}

func (l *limits) globalOK(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.global.allow(now, time.Minute, 1200)
}
func (l *limits) creationOK(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.creation.allow(now, time.Minute, 12) && l.creationHour.allow(now, time.Hour, 60)
}
func (l *limits) sessionOK(now time.Time, id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, v := range l.sessions {
		if now.Sub(v.start) >= time.Minute {
			delete(l.sessions, key)
		}
	}
	w := l.sessions[id]
	if w == nil {
		if len(l.sessions) >= database.MaxPublicWorkspaces*2 {
			return false
		}
		w = &window{}
		l.sessions[id] = w
	}
	return w.allow(now, time.Minute, 120)
}
func (l *limits) shouldCleanup(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.lastCleanup.IsZero() && now.Sub(l.lastCleanup) < 5*time.Minute {
		return false
	}
	l.lastCleanup = now
	return true
}

type App struct {
	cfg   Config
	store *database.PublicStore
	api   http.Handler
	limit limits
	now   func() time.Time
	slots chan struct{}
}

func New(cfg Config, store *database.PublicStore) *App {
	return &App{cfg: cfg, store: store, api: handlers.NewRouter(store), limit: limits{sessions: map[string]*window{}}, now: time.Now, slots: make(chan struct{}, 8)}
}
func failure(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "error": msg})
}
func limited(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "60")
	failure(w, 429, "rate_limited", "Demo rate limit reached. Please retry later.")
}
func invalid(w http.ResponseWriter) {
	failure(w, 401, "invalid_session", "Demo workspace is unavailable or expired.")
}
func cookie(w http.ResponseWriter, token string, expires time.Time, now time.Time) {
	age := int(expires.Sub(now).Seconds())
	if age < 1 {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", Expires: expires, MaxAge: age, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}
func clearCookie(w http.ResponseWriter) { cookie(w, "", time.Unix(1, 0), time.Now()) }
func tokenHash(token string) (string, bool) {
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(data) != 32 || base64.RawURLEncoding.EncodeToString(data) != token {
		return "", false
	}
	hashed := sha256.Sum256(data)
	return hex.EncodeToString(hashed[:]), true
}
func incomingToken(r *http.Request) (token string, present, valid bool) {
	for _, c := range r.Cookies() {
		if c.Name != cookieName {
			continue
		}
		if present {
			return "", true, false
		}
		token = c.Value
		present = true
	}
	if !present {
		return "", false, false
	}
	_, valid = tokenHash(token)
	return
}
func newToken() (string, string, error) {
	var entropy [32]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return "", "", err
	}
	token := base64.RawURLEncoding.EncodeToString(entropy[:])
	owner, _ := tokenHash(token)
	return token, owner, nil
}
func securityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
}
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	// The hosting health check is deliberately before host/cookie/rate checks,
	// has no persistent state side effects and works while visitors are absent.
	if r.URL.Path == "/health" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}"))
		return
	}
	// We do not trust forwarded host or scheme headers. The configured public
	// HTTPS origin is authoritative, even behind a TLS-terminating proxy.
	if !strings.EqualFold(r.Host, a.cfg.Host) {
		failure(w, 421, "invalid_host", "Unexpected request host.")
		return
	}
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		a.serveAPI(w, r)
		return
	}
	a.serveStatic(w, r)
}
func (a *App) serveAPI(w http.ResponseWriter, r *http.Request) {
	// Bound in-flight DB work even when a remote native driver or network stalls.
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		limited(w)
		return
	}

	now := a.now()
	if !a.limit.globalOK(now) {
		limited(w)
		return
	}
	fetchSite := r.Header.Get("Sec-Fetch-Site")
	if fetchSite != "" && fetchSite != "same-origin" {
		failure(w, 403, "cross_site", "Cross-origin API requests are not allowed.")
		return
	}
	safe := r.Method == http.MethodGet || r.Method == http.MethodHead
	origins := r.Header.Values("Origin")
	if (!safe && (len(origins) != 1 || origins[0] != a.cfg.Origin)) || (safe && len(origins) > 0 && (len(origins) != 1 || origins[0] != a.cfg.Origin)) {
		failure(w, 403, "cross_site", "Cross-origin API requests are not allowed.")
		return
	}
	if r.ContentLength > 16*1024 {
		failure(w, 413, "body_too_large", "Request body is too large.")
		return
	}
	if a.limit.shouldCleanup(now) {
		if err := a.store.CleanupExpired(r.Context()); err != nil {
			failure(w, 503, "server_error", "Demo workspace maintenance failed.")
			return
		}
	}
	if r.URL.Path == "/api/session" {
		a.bootstrap(w, r, now)
		return
	}
	token, present, valid := incomingToken(r)
	if !present || !valid {
		if present {
			clearCookie(w)
		}
		invalid(w)
		return
	}
	owner, _ := tokenHash(token)
	ctx, err := a.store.Authorize(r.Context(), owner)
	if errors.Is(err, database.ErrWorkspace) {
		clearCookie(w)
		invalid(w)
		return
	}
	if err != nil {
		failure(w, 503, "server_error", "Demo workspace service unavailable.")
		return
	}
	if !a.limit.sessionOK(now, owner) {
		limited(w)
		return
	}
	if r.URL.Path == "/api/reset" {
		if r.Method != http.MethodPost {
			failure(w, 405, "method_not_allowed", "Method not allowed.")
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			failure(w, 400, "bad_json", "Reset does not accept a request body.")
			return
		}
		if err := a.store.Reset(ctx); err != nil {
			failure(w, 503, "server_error", "Demo reset failed.")
			return
		}
		w.WriteHeader(204)
		return
	}
	a.api.ServeHTTP(w, r.WithContext(ctx))
}
func (a *App) bootstrap(w http.ResponseWriter, r *http.Request, now time.Time) {
	if r.Method != http.MethodPost {
		failure(w, 405, "method_not_allowed", "Method not allowed.")
		return
	}
	if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
		failure(w, 400, "bad_json", "Session bootstrap does not accept a request body.")
		return
	}
	token, present, valid := incomingToken(r)
	if present {
		if !valid {
			clearCookie(w)
			invalid(w)
			return
		}
		owner, _ := tokenHash(token)
		_, err := a.store.Authorize(r.Context(), owner)
		if errors.Is(err, database.ErrWorkspace) {
			clearCookie(w)
			invalid(w)
			return
		}
		if err != nil {
			failure(w, 503, "server_error", "Demo workspace service unavailable.")
			return
		}
		w.WriteHeader(204)
		return
	}
	if !a.limit.creationOK(now) {
		limited(w)
		return
	}
	token, owner, err := newToken()
	if err != nil {
		failure(w, 503, "server_error", "Demo workspace service unavailable.")
		return
	}
	expires, err := a.store.CreateWorkspace(r.Context(), owner)
	if errors.Is(err, database.ErrWorkspaceLimit) {
		w.Header().Set("Retry-After", "3600")
		failure(w, 429, "workspace_limit", "Public demo is full. Please retry later.")
		return
	}
	if err != nil {
		failure(w, 503, "server_error", "Demo workspace service unavailable.")
		return
	}
	cookie(w, token, expires, now)
	w.WriteHeader(204)
}
func (a *App) serveStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		failure(w, 405, "method_not_allowed", "Method not allowed.")
		return
	}
	requested := r.URL.Path
	if requested == "/" {
		requested = "/index.html"
	}
	if path.Clean(requested) != requested || strings.Contains(requested, "\\") {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(requested, "/_next/static/") && requested != "/index.html" && requested != "/directory.svg" && requested != "/favicon.ico" && requested != "/next.svg" && requested != "/vercel.svg" {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(a.cfg.StaticDir, strings.TrimPrefix(requested, "/")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(requested, "/_next/static/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
