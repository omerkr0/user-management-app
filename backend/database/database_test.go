package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestSeedOnlyEmptyAndLegacyMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE users(id INTEGER PRIMARY KEY,username TEXT,fullname TEXT,email TEXT,birthdate TEXT);
      INSERT INTO users VALUES(1,'old','Legacy Record','legacy@example.test','')`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.Get(ctx, 1)
	if err != nil || u.Role != "Member" || u.Status != "Active" || u.Username != "old" {
		t.Fatalf("legacy record changed: %+v %v", u, err)
	}
	if err = s.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	count, err := s.Stats(ctx)
	if err != nil || count.Total != 1 {
		t.Fatalf("nonempty database seeded: %+v %v", count, err)
	}

	fresh, err := Open(filepath.Join(t.TempDir(), "new.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	for i := 0; i < 2; i++ {
		if err = fresh.Seed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	count, err = fresh.Stats(ctx)
	if err != nil || count.Total != 12 {
		t.Fatalf("seed count incorrect: %+v %v", count, err)
	}
}
func TestLegacyDuplicateMigrationIsNonDestructive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE users(id INTEGER PRIMARY KEY,username TEXT,fullname TEXT,email TEXT,birthdate TEXT);
      INSERT INTO users VALUES(1,'same','First Record','first@example.test',''),(2,'SAME','Second Record','second@example.test','')`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err == nil {
		s.Close()
		t.Fatal("duplicate migration should fail")
	}
	check, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var count int
	if err = check.QueryRow("SELECT count(*) FROM users").Scan(&count); err != nil || count != 2 {
		t.Fatalf("original records lost: %d %v", count, err)
	}
	if err = check.QueryRow("SELECT count(*) FROM pragma_table_info('users') WHERE name='role'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("migration was not rolled back: %d %v", count, err)
	}
}
