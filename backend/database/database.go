package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"unicode"

	"modernc.org/sqlite"
)

// Store owns the SQLite connection. A single connection serializes local demo writes.
type Store struct{ db *sql.DB }

// Fold only search keys, not stored user values. Treat the four Turkish
// dotted/dotless I variants as equivalent for tolerant cross-language search.
func searchFold(value string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case 'I', 'İ', 'ı', 'i':
			return 'i'
		default:
			return unicode.ToLower(r)
		}
	}, value)
}

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("directory_fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if value, ok := args[0].(string); ok {
			return searchFold(value), nil
		}
		return "", nil
	})
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	store := &Store{db: db}
	if err = store.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

// migrate preserves pre-existing records. It never resolves duplicate legacy
// identifiers by deleting users; migration fails and rolls back instead.
func (s *Store) migrate() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        username TEXT NOT NULL COLLATE NOCASE,
        fullname TEXT NOT NULL,
        email TEXT NOT NULL COLLATE NOCASE,
        birthdate TEXT NOT NULL DEFAULT '',
        role TEXT NOT NULL DEFAULT 'Member' CHECK(role IN ('Admin','Member','Viewer')),
        status TEXT NOT NULL DEFAULT 'Active' CHECK(status IN ('Active','Inactive','Invited')),
        created_at TEXT NOT NULL DEFAULT '',
        updated_at TEXT NOT NULL DEFAULT ''
    )`); err != nil {
		return err
	}
	rows, err := tx.Query("PRAGMA table_info(users)")
	if err != nil {
		return err
	}
	columns := map[string]bool{}
	for rows.Next() {
		var n, notnull, pk int
		var name, typ string
		var def sql.NullString
		if err = rows.Scan(&n, &name, &typ, &notnull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		columns[name] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	migrations := []struct{ name, ddl string }{
		{"role", "ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'Member' CHECK(role IN ('Admin','Member','Viewer'))"},
		{"status", "ALTER TABLE users ADD COLUMN status TEXT NOT NULL DEFAULT 'Active' CHECK(status IN ('Active','Inactive','Invited'))"},
		{"created_at", "ALTER TABLE users ADD COLUMN created_at TEXT NOT NULL DEFAULT ''"},
		{"updated_at", "ALTER TABLE users ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''"},
	}
	for _, m := range migrations {
		if !columns[m.name] {
			if _, err = tx.Exec(m.ddl); err != nil {
				return err
			}
		}
	}
	for _, ddl := range []string{
		"CREATE UNIQUE INDEX IF NOT EXISTS users_unique_username ON users(username COLLATE NOCASE)",
		"CREATE UNIQUE INDEX IF NOT EXISTS users_unique_email ON users(email COLLATE NOCASE)",
		"CREATE INDEX IF NOT EXISTS users_role_status ON users(role,status)",
	} {
		if _, err = tx.Exec(ddl); err != nil {
			return fmt.Errorf("schema migration could not create indexes; check legacy duplicates: %w", err)
		}
	}
	return tx.Commit()
}

func (s *Store) Seed(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return nil
	}

	for _, d := range demoRecords {
		if _, err := tx.ExecContext(ctx, `INSERT INTO users(username,fullname,email,birthdate,role,status,created_at,updated_at)
          VALUES(?,?,?,'',?,?,datetime('now'),datetime('now'))`, d.username, d.name, d.username+"@example.test", d.role, d.status); err != nil {
			return err
		}
	}
	return tx.Commit()
}

var demoRecords = []struct{ name, username, role, status string }{
	{"Ada Brooks", "ada.brooks", "Admin", "Active"}, {"Maya Chen", "maya.chen", "Member", "Active"},
	{"Leo Martins", "leo.martins", "Viewer", "Active"}, {"Deniz Kaya", "deniz.kaya", "Member", "Invited"},
	{"Noah Reed", "noah.reed", "Member", "Active"}, {"Ece Aras", "ece.aras", "Viewer", "Inactive"},
	{"Lina Park", "lina.park", "Admin", "Active"}, {"Amir Patel", "amir.patel", "Member", "Active"},
	{"Sofia Ruiz", "sofia.ruiz", "Viewer", "Invited"}, {"Alex Morgan", "alex.morgan", "Member", "Inactive"},
	{"Avery Cook", "avery.cook", "Member", "Active"}, {"Sam Rivera", "sam.rivera", "Viewer", "Active"},
}
