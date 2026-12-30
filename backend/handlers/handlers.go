package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"backend/database"
	"github.com/gorilla/mux"
)

type Repository interface {
	Get(context.Context, int64) (database.User, error)
	Create(context.Context, database.Input) (database.User, error)
	Update(context.Context, int64, database.Input) (database.User, error)
	Delete(context.Context, int64) error
	List(context.Context, database.Query) (database.Page, error)
	Stats(context.Context) (database.Stats, error)
}
type API struct{ store Repository }
type apiError struct {
	Error  string            `json:"error"`
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
}

// NewRouter is shared by the live local entry point and HTTP integration tests.
func NewRouter(store Repository) http.Handler {
	a := &API{store}
	r := mux.NewRouter()
	// Same-origin Next.js proxy; reject cross-origin mutation requests, including
	// local-browser CSRF. This does not turn the demo into an authenticated app.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if r.Method != http.MethodGet && r.Method != http.MethodHead &&
				r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				respond(w, http.StatusForbidden, apiError{Code: "cross_site", Error: "Cross-site mutations are not allowed."})
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.HandleFunc("/api/users", a.list).Methods(http.MethodGet)
	r.HandleFunc("/api/users", a.create).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", a.get).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", a.update).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", a.remove).Methods(http.MethodDelete)
	r.HandleFunc("/api/stats", a.stats).Methods(http.MethodGet)
	r.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) }).Methods(http.MethodGet)
	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respond(w, 404, apiError{Code: "route_not_found", Error: "Route not found."})
	})
	r.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respond(w, 405, apiError{Code: "method_not_allowed", Error: "Method not allowed."})
	})
	return r
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, database.ErrNotFound):
		respond(w, 404, apiError{Code: "not_found", Error: "User not found. Refresh the directory."})
	case errors.Is(err, database.ErrPublicEmail):
		respond(w, 422, apiError{Code: "demo_email", Error: "Use an @example.test email address in the public workspace."})
	case errors.Is(err, database.ErrPublicBirthdate):
		respond(w, 422, apiError{Code: "demo_birthdate", Error: "Birth dates are not accepted in the public demo."})
	case errors.Is(err, database.ErrPublicLimit):
		respond(w, 422, apiError{Code: "demo_limit", Error: "The public workspace record limit has been reached."})
	case errors.Is(err, database.ErrWorkspace):
		respond(w, 401, apiError{Code: "invalid_session", Error: "The demo workspace is unavailable or expired."})
	case errors.Is(err, database.ErrConflict):
		respond(w, 409, apiError{Code: "conflict", Error: "This username or email is already in use."})
	default:
		log.Printf("Directory database operation failed: %T", err)
		respond(w, 500, apiError{Code: "server_error", Error: "The directory service could not complete the request."})
	}
}
func id(w http.ResponseWriter, r *http.Request) (int64, bool) {
	value, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || value < 1 {
		respond(w, 400, apiError{Code: "invalid_id", Error: "Invalid user ID."})
		return 0, false
	}
	return value, true
}
func validRole(s string) bool   { return s == "Admin" || s == "Member" || s == "Viewer" }
func validStatus(s string) bool { return s == "Active" || s == "Invited" || s == "Inactive" }

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,32}$`)

func readInput(w http.ResponseWriter, r *http.Request) (database.Input, bool) {
	var input database.Input
	ct, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || ct != "application/json" {
		respond(w, 415, apiError{Code: "unsupported_media", Error: "JSON request body required."})
		return input, false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			respond(w, 413, apiError{Code: "body_too_large", Error: "Request body is too large."})
		} else {
			respond(w, 400, apiError{Code: "bad_json", Error: "Invalid JSON request."})
		}
		return input, false
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		respond(w, 400, apiError{Code: "one_object", Error: "Only one JSON object is allowed."})
		return input, false
	}
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Fullname = strings.TrimSpace(input.Fullname)
	fields := map[string]string{}
	if !usernamePattern.MatchString(input.Username) {
		fields["username"] = "Use 3–32 letters, numbers, dots, underscores or hyphens."
	}
	if n := utf8.RuneCountInString(input.Fullname); n < 2 || n > 80 {
		fields["fullname"] = "Enter a name between 2 and 80 characters."
	}
	addr, err := mail.ParseAddress(input.Email)
	if err != nil || addr.Address != input.Email || len(input.Email) > 254 {
		fields["email"] = "Enter a valid email address."
	}
	if input.Birthdate != "" {
		d, err := time.Parse("2006-01-02", input.Birthdate)
		if err != nil || d.Year() < 1900 || d.After(time.Now().UTC()) {
			fields["birthdate"] = "Enter a valid past date (1900 or later)."
		}
	}
	if !validRole(input.Role) {
		fields["role"] = "Select a supported role."
	}
	if !validStatus(input.Status) {
		fields["status"] = "Select a supported status."
	}
	if len(fields) > 0 {
		respond(w, 422, apiError{Code: "validation", Error: "Please correct the highlighted fields.", Fields: fields})
		return input, false
	}
	return input, true
}
func (a *API) list(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	q := database.Query{Search: strings.TrimSpace(values.Get("q")), Role: values.Get("role"), Status: values.Get("status"), Sort: values.Get("sort"), Page: 1, PageSize: 10}
	if q.Sort == "" {
		q.Sort = "newest"
	}
	for key, target := range map[string]*int{"page": &q.Page, "pageSize": &q.PageSize} {
		if raw := values.Get(key); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || (key == "pageSize" && n > 50) || (key == "page" && n > 1000000) {
				respond(w, 400, apiError{Code: "invalid_pagination", Error: "Invalid pagination parameters."})
				return
			}
			*target = n
		}
	}
	if len(q.Search) > 160 || (q.Role != "" && !validRole(q.Role)) || (q.Status != "" && !validStatus(q.Status)) ||
		(q.Sort != "newest" && q.Sort != "oldest" && q.Sort != "name" && q.Sort != "name-desc") {
		respond(w, 400, apiError{Code: "invalid_filter", Error: "Invalid search, filter or sort."})
		return
	}
	page, err := a.store.List(r.Context(), q)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, page)
}
func (a *API) create(w http.ResponseWriter, r *http.Request) {
	in, ok := readInput(w, r)
	if !ok {
		return
	}
	user, err := a.store.Create(r.Context(), in)
	if err != nil {
		handleError(w, err)
		return
	}
	w.Header().Set("Location", "/api/users/"+strconv.FormatInt(user.ID, 10))
	respond(w, 201, user)
}
func (a *API) get(w http.ResponseWriter, r *http.Request) {
	key, ok := id(w, r)
	if !ok {
		return
	}
	user, err := a.store.Get(r.Context(), key)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, user)
}
func (a *API) update(w http.ResponseWriter, r *http.Request) {
	key, ok := id(w, r)
	if !ok {
		return
	}
	in, ok := readInput(w, r)
	if !ok {
		return
	}
	user, err := a.store.Update(r.Context(), key, in)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, user)
}
func (a *API) remove(w http.ResponseWriter, r *http.Request) {
	key, ok := id(w, r)
	if !ok {
		return
	}
	if err := a.store.Delete(r.Context(), key); err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(204)
}
func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.store.Stats(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, stats)
}
