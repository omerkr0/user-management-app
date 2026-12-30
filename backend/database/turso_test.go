package database

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestTursoConfig(t *testing.T) {
	for _, address := range []string{"", "http://a.turso.io", "libsql://localhost", "libsql://a.turso.io:80", "libsql://a.turso.io?q=1", "libsql://a.turso.io/path", "libsql://a.turso.io.evil.test", "libsql://u:p@a.turso.io"} {
		if _, err := tursoDSN(address, "synthetic"); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	if _, err := tursoDSN("libsql://demo.turso.io", ""); err == nil {
		t.Fatal("missing token accepted")
	}
	dsn, err := tursoDSN("libsql://demo.turso.io", "synthetic+token")
	if err != nil || !strings.Contains(dsn, "authToken=synthetic%2Btoken") {
		t.Fatal("encoded DSN invalid")
	}
}
func TestLibSQLRejectsUnrelatedSchema(t *testing.T) {
	path := "file:" + filepath.Join(t.TempDir(), "other.db")
	db, err := sql.Open("libsql", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE unrelated(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if s, err := openLibSQL(path); err == nil {
		s.Close()
		t.Fatal("unrelated DB accepted")
	}
	db, err = sql.Open("libsql", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("unrelated schema modified: %d %v", n, err)
	}
}
