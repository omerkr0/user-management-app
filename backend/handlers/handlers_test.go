package handlers

import (
	"backend/database"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func setup(t *testing.T) http.Handler {
	t.Helper()
	store, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return NewRouter(store)
}
func send(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}
func expect(t *testing.T, res *httptest.ResponseRecorder, want int) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("want %d, got %d: %s", want, res.Code, res.Body.String())
	}
}
func body(username, name, email, role, status string) string {
	b, err := json.Marshal(database.Input{Username: username, Fullname: name, Email: email, Role: role, Status: status})
	if err != nil {
		panic(err)
	}
	return string(b)
}
func TestCRUDAndStats(t *testing.T) {
	h := setup(t)
	expect(t, send(h, "GET", "/api/health", ""), 200)
	empty := send(h, "GET", "/api/users", "")
	expect(t, empty, 200)
	if !strings.Contains(empty.Body.String(), `"items":[]`) {
		t.Fatalf("empty array is required: %s", empty.Body)
	}
	r := send(h, "POST", "/api/users", body("  Ada.dev  ", "Ada Brooks", " ADA@EXAMPLE.TEST ", "Admin", "Active"))
	expect(t, r, 201)
	var ada database.User
	if err := json.Unmarshal(r.Body.Bytes(), &ada); err != nil {
		t.Fatal(err)
	}
	if ada.ID == 0 || ada.Username != "Ada.dev" || ada.Email != "ada@example.test" || ada.CreatedAt == "" {
		t.Fatalf("unexpected record: %+v", ada)
	}
	path := fmt.Sprintf("/api/users/%d", ada.ID)
	if r.Header().Get("Location") != path {
		t.Fatal("bad Location")
	}
	expect(t, send(h, "GET", path, ""), 200)
	expect(t, send(h, "PUT", path, body("Ada.dev", "Ada Updated", "ada@example.test", "Viewer", "Invited")), 200)
	expect(t, send(h, "POST", "/api/users", body("leo.dev", "Leo Reed", "leo@example.test", "Member", "Active")), 201)
	summary := send(h, "GET", "/api/stats", "")
	expect(t, summary, 200)
	var counts database.Stats
	if err := json.Unmarshal(summary.Body.Bytes(), &counts); err != nil {
		t.Fatal(err)
	}
	if counts.Total != 2 || counts.Active != 1 || counts.Invited != 1 || counts.Admin != 0 || counts.Viewer != 1 || counts.Member != 1 {
		t.Fatalf("unexpected stats %+v", counts)
	}
	expect(t, send(h, "DELETE", path, ""), 204)
	expect(t, send(h, "GET", path, ""), 404)
	expect(t, send(h, "PUT", path, body("Ada.dev", "Ada Updated", "ada@example.test", "Viewer", "Invited")), 404)
	expect(t, send(h, "DELETE", path, ""), 404)
	expect(t, send(h, "GET", "/api/users/0", ""), 400)
}
func TestSearchFilterPaginationAndSort(t *testing.T) {
	h := setup(t)
	for _, x := range []struct{ u, n, r, s string }{
		{"ada", "Ada Test", "Admin", "Active"}, {"bea", "Bea Test", "Viewer", "Invited"}, {"cal", "Cal Test", "Member", "Inactive"}, {"underscore_", "Delta Test", "Viewer", "Active"},
	} {
		expect(t, send(h, "POST", "/api/users", body(x.u, x.n, x.u+"@example.test", x.r, x.s)), 201)
	}
	check := func(path string, total int, names ...string) {
		t.Helper()
		r := send(h, "GET", path, "")
		expect(t, r, 200)
		var p database.Page
		if err := json.Unmarshal(r.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		if p.Total != total || len(p.Items) != len(names) {
			t.Fatalf("wanted %d and %v, got %+v", total, names, p)
		}
		for i, name := range names {
			if p.Items[i].Username != name {
				t.Fatalf("unexpected sort/result %+v", p)
			}
		}
	}
	check("/api/users?page=2&pageSize=2&sort=name", 4, "cal", "underscore_")
	check("/api/users?role=Viewer&status=Active", 1, "underscore_")
	check("/api/users?q=BEA", 1, "bea")
	check("/api/users?q=%25", 0)
	check("/api/users?q=_", 1, "underscore_")
	check("/api/users?q=%27%20OR%201%3D1", 0)
	check("/api/users?sort=name-desc&pageSize=2", 4, "underscore_", "cal")
	for _, path := range []string{"/api/users?page=-1", "/api/users?pageSize=51", "/api/users?sort=id%20DESC", "/api/users?role=Owner"} {
		expect(t, send(h, "GET", path, ""), 400)
	}
}
func TestValidationConflictAndMediaType(t *testing.T) {
	h := setup(t)
	r := send(h, "POST", "/api/users", body("a", "", "not-email", "Owner", "Pending"))
	expect(t, r, 422)
	var e apiError
	if err := json.Unmarshal(r.Body.Bytes(), &e); err != nil || len(e.Fields) != 5 {
		t.Fatalf("missing field errors: %s", r.Body)
	}
	for _, value := range []string{`{"username":`, `{"isAdmin":true}`, `{} {}`} {
		expect(t, send(h, "POST", "/api/users", value), 400)
	}
	expect(t, send(h, "POST", "/api/users", `{"username":"alice","fullname":"Alice","email":"alice@example.test","birthdate":"2999-01-01","role":"Member","status":"Active"}`), 422)
	expect(t, send(h, "POST", "/api/users", `{"username":"`+strings.Repeat("a", 17000)+`"}`), 413)
	req := httptest.NewRequest("POST", "/api/users", strings.NewReader("not json"))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	expect(t, res, 415)
	expect(t, send(h, "POST", "/api/users", body("alice", "Alice Example", "alice@example.test", "Member", "Active")), 201)
	expect(t, send(h, "POST", "/api/users", body("ALICE", "Other Alice", "other@example.test", "Member", "Active")), 409)
	expect(t, send(h, "POST", "/api/users", body("other", "Other Alice", "ALICE@EXAMPLE.TEST", "Member", "Active")), 409)
	req = httptest.NewRequest("POST", "/api/users", strings.NewReader(body("xander", "Xander Demo", "xander@example.test", "Member", "Active")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	expect(t, res, 403)
}
func TestConcurrentDuplicateRequests(t *testing.T) {
	h := setup(t)
	var group sync.WaitGroup
	codes := make(chan int, 8)
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			codes <- send(h, "POST", "/api/users", body("same", "Same User", "same@example.test", "Member", "Active")).Code
		}()
	}
	group.Wait()
	close(codes)
	created, conflict := 0, 0
	for code := range codes {
		switch code {
		case 201:
			created++
		case 409:
			conflict++
		default:
			t.Fatalf("unexpected code %d", code)
		}
	}
	if created != 1 || conflict != 7 {
		t.Fatalf("created=%d conflicts=%d", created, conflict)
	}
}

func TestStableErrorCodesAndTurkishSearch(t *testing.T) {
	h := setup(t)
	r := send(h, "POST", "/api/users", body("isil.kaya", "Işıl Özçelik", "isil@example.test", "Member", "Active"))
	expect(t, r, 201)
	for _, q := range []string{"ışıl", "IŞIL", "İŞIL", "ÖZÇELİK", "özçelik"} {
		r = send(h, "GET", "/api/users?q="+url.QueryEscape(q), "")
		expect(t, r, 200)
		var p database.Page
		if err := json.Unmarshal(r.Body.Bytes(), &p); err != nil || p.Total != 1 || len(p.Items) != 1 || p.Items[0].Fullname != "Işıl Özçelik" {
			t.Fatalf("search %q should find the original unmodified name: %s", q, r.Body)
		}
	}
	cases := []struct {
		method, path, body, code string
		status                   int
	}{
		{"POST", "/api/users", body("ISIL.KAYA", "Duplicate", "dup@example.test", "Member", "Active"), "conflict", 409},
		{"POST", "/api/users", body("x", "", "not-email", "Owner", "Pending"), "validation", 422},
		{"GET", "/api/users?sort=invalid", "", "invalid_filter", 400},
		{"GET", "/api/users?page=-1", "", "invalid_pagination", 400},
		{"GET", "/api/users/999", "", "not_found", 404},
		{"GET", "/api/users/0", "", "invalid_id", 400},
	}
	for _, tc := range cases {
		r = send(h, tc.method, tc.path, tc.body)
		expect(t, r, tc.status)
		var response apiError
		if err := json.Unmarshal(r.Body.Bytes(), &response); err != nil || response.Code != tc.code || response.Error == "" {
			t.Fatalf("%s %s: expected stable code %s and compatible error string; got %s", tc.method, tc.path, tc.code, r.Body)
		}
		if tc.code == "validation" && len(response.Fields) != 5 {
			t.Fatalf("field keys not preserved: %s", r.Body)
		}
	}
}
