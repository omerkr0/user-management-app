package database

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"time"

	_ "github.com/tursodatabase/go-libsql"
)

// No client-supplied endpoint and no implicit fallback to an ephemeral file.
func tursoDSN(address, token string) (string, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "libsql" || u.User != nil || u.Host == "" || u.Host != u.Hostname() || !strings.HasSuffix(u.Hostname(), ".turso.io") || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || token == "" || strings.TrimSpace(token) != token || strings.ContainsAny(token, "\r\n\x00") {
		return "", errors.New("Turso requires a dedicated libsql://<database>.turso.io URL and a database-scoped token")
	}
	u.RawQuery = url.Values{"authToken": {token}}.Encode()
	return u.String(), nil
}

func OpenTurso(address, token string) (*PublicStore, error) {
	dsn, err := tursoDSN(address, token)
	if err != nil {
		return nil, err
	}
	s, err := openLibSQL(dsn)
	// Driver diagnostics can contain connection details; never emit them to startup logs.
	if err != nil {
		return nil, errors.New("Turso connection or dedicated demo schema initialization failed; check database, token and connectivity")
	}
	return s, nil
}

// Also used by offline contract tests with a temporary native libSQL file.
func openLibSQL(dsn string) (*PublicStore, error) {
	db, err := sql.Open("libsql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &PublicStore{db: db, now: time.Now}
	if err = s.migrateLibSQL(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Remote SQLite metadata is not portable (application_id, journal_mode and
// max_page_count). Instead, provision only an empty, dedicated DB and mark it
// in the same transaction as the schema. Existing unrelated databases fail closed.
func (s *PublicStore) migrateLibSQL() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'").Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		for _, q := range append(append([]string{}, publicSchema...),
			"CREATE TABLE directory_demo_schema (id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL CHECK(version=1))",
			"INSERT INTO directory_demo_schema(id,version) VALUES(1,1)") {
			if _, err = tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
	} else {
		var version int
		if err = tx.QueryRowContext(ctx, "SELECT version FROM directory_demo_schema WHERE id=1").Scan(&version); err != nil || version != publicSchemaVersion {
			return errors.New("incompatible dedicated demo schema")
		}
	}
	return tx.Commit()
}
