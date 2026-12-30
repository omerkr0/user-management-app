package database

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func demoInput(name string) Input {
	return Input{Username: name, Fullname: "Fictional " + name, Email: name + "@example.test", Role: "Member", Status: "Active"}
}
func publicQuery() Query { return Query{Page: 1, PageSize: 50, Sort: "newest"} }

func TestPublicWorkspaceIsolationCapResetAndRestart(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) { publicWorkspaceContract(t, OpenPublic) })
	t.Run("libsql", func(t *testing.T) {
		publicWorkspaceContract(t, func(path string) (*PublicStore, error) { return openLibSQL("file:" + path) })
	})
}
func publicWorkspaceContract(t *testing.T, open func(string) (*PublicStore, error)) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "public-demo.db")
	s, err := open(path)
	if err != nil {
		t.Fatal(err)
	}
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	if _, err = s.CreateWorkspace(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateWorkspace(ctx, b); err != nil {
		t.Fatal(err)
	}
	ca, err := s.Authorize(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := s.Authorize(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.List(ctx, publicQuery()); !errors.Is(err, ErrWorkspace) {
		t.Fatalf("unscoped query: %v", err)
	}
	ua, err := s.Create(ca, demoInput("newperson"))
	if err != nil {
		t.Fatal(err)
	}
	ub, err := s.Create(cb, demoInput("newperson"))
	if err != nil {
		t.Fatal(err)
	}
	if ua.ID == ub.ID {
		t.Fatal("workspace IDs should be globally distinct")
	}
	if _, err = s.Get(cb, ua.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross get: %v", err)
	}
	if _, err = s.Update(cb, ua.ID, demoInput("crossedit")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross update: %v", err)
	}
	if err = s.Delete(cb, ua.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross delete: %v", err)
	}
	if _, err = s.Create(ca, demoInput("newperson")); !errors.Is(err, ErrConflict) {
		t.Fatalf("same workspace duplicate: %v", err)
	}
	bad := demoInput("bad")
	bad.Email = "not-fictional@example.com"
	if _, err = s.Create(ca, bad); !errors.Is(err, ErrPublicEmail) {
		t.Fatalf("real domain: %v", err)
	}
	bad = demoInput("bad")
	bad.Birthdate = "2000-01-01"
	if _, err = s.Create(ca, bad); !errors.Is(err, ErrPublicBirthdate) {
		t.Fatalf("birth date: %v", err)
	}
	q := publicQuery()
	q.Search = "newperson"
	p, err := s.List(cb, q)
	if err != nil || p.Total != 1 || len(p.Items) != 1 || p.Items[0].ID != ub.ID {
		t.Fatalf("tenant search: %+v %v", p, err)
	}
	for i := 13; i < MaxPublicRecords; i++ {
		if _, err = s.Create(ca, demoInput(fmt.Sprintf("person.%03d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.Create(ca, demoInput("one.extra")); !errors.Is(err, ErrPublicLimit) {
		t.Fatalf("record cap: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = open(path)
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	defer s.Close()
	ca, err = s.Authorize(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err = s.Authorize(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	stats, err := s.Stats(ca)
	if err != nil || stats.Total != MaxPublicRecords {
		t.Fatalf("restart stats: %+v %v", stats, err)
	}
	if _, err = s.Get(ca, ua.ID); err != nil {
		t.Fatalf("restart row: %v", err)
	}
	if err = s.Reset(ca); err != nil {
		t.Fatal(err)
	}
	stats, err = s.Stats(ca)
	if err != nil || stats.Total != 12 {
		t.Fatalf("reset A: %+v %v", stats, err)
	}
	stats, err = s.Stats(cb)
	if err != nil || stats.Total != 13 {
		t.Fatalf("reset should preserve B: %+v %v", stats, err)
	}
	if _, err = s.Get(cb, ub.ID); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(WorkspaceTTL + time.Minute)
	s.now = func() time.Time { return future }
	if _, err = s.Authorize(ctx, a); !errors.Is(err, ErrWorkspace) {
		t.Fatalf("expired workspace approved: %v", err)
	}
	if err = s.CleanupExpired(ctx); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err = s.db.QueryRow("SELECT count(*) FROM demo_users").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("cleanup did not cascade: %d %v", remaining, err)
	}
}
func TestPublicWorkspaceCapacity(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) { publicCapacityContract(t, OpenPublic) })
	t.Run("libsql", func(t *testing.T) {
		publicCapacityContract(t, func(path string) (*PublicStore, error) { return openLibSQL("file:" + path) })
	})
}
func publicCapacityContract(t *testing.T, open func(string) (*PublicStore, error)) {
	ctx := context.Background()
	s, err := open(filepath.Join(t.TempDir(), "public-demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := 0; i < MaxPublicWorkspaces; i++ {
		if _, err = s.CreateWorkspace(ctx, fmt.Sprintf("%064x", i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.CreateWorkspace(ctx, strings.Repeat("f", 64)); !errors.Is(err, ErrWorkspaceLimit) {
		t.Fatalf("workspace cap: %v", err)
	}
}
func TestPublicRefusesUnrelatedDatabaseBeforeWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "public-demo.db")
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = other.Create(context.Background(), demoInput("existing")); err != nil {
		t.Fatal(err)
	}
	other.Close()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if public, err := OpenPublic(path); err == nil {
		public.Close()
		t.Fatal("unrelated DB was accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("unrelated DB changed")
	}
	if public, err := OpenPublic(filepath.Join(t.TempDir(), "users.db")); err == nil {
		public.Close()
		t.Fatal("normal DB filename allowed")
	}
}
