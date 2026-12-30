package database

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	publicAppID         = 0x4452444D
	publicSchemaVersion = 1
	MaxPublicWorkspaces = 80
	MaxPublicRecords    = 100
	WorkspaceTTL        = 24 * time.Hour
)

var (
	ErrWorkspace       = errors.New("invalid or expired workspace")
	ErrWorkspaceLimit  = errors.New("public workspace capacity reached")
	ErrPublicLimit     = errors.New("public record limit reached")
	ErrPublicEmail     = errors.New("public demo email must be fictional")
	ErrPublicBirthdate = errors.New("public demo does not collect birthdates")
)

type workspaceKey struct{}
type PublicStore struct {
	db  *sql.DB
	now func() time.Time
}

// OpenPublic accepts only a dedicated file; it rejects any existing unrelated
// SQLite database BEFORE opening it for writes.
func OpenPublic(path string) (*PublicStore, error) {
	if !filepath.IsAbs(path) || filepath.Base(path) != "public-demo.db" {
		return nil, errors.New("PUBLIC_DATA_DIR must contain a dedicated public-demo.db file")
	}
	parent, err := os.Stat(filepath.Dir(path))
	if err != nil || !parent.IsDir() {
		return nil, errors.New("public data directory does not exist")
	}
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return nil, errors.New("public database must be a regular, non-symlink file")
		}
		if info.Size() > 0 {
			f, e := os.Open(path)
			if e != nil {
				return nil, e
			}
			var header [100]byte
			_, e = io.ReadFull(f, header[:])
			f.Close()
			if e != nil || string(header[:16]) != "SQLite format 3\x00" || binary.BigEndian.Uint32(header[68:72]) != publicAppID {
				return nil, errors.New("refusing to open a non-demo database")
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &PublicStore{db: db, now: time.Now}
	if err = s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}
func (s *PublicStore) Close() error { return s.db.Close() }

var publicSchema = []string{
	"CREATE TABLE workspaces(id TEXT PRIMARY KEY CHECK(length(id)=64), expires_at INTEGER NOT NULL)",
	`CREATE TABLE demo_users(
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
                username TEXT NOT NULL COLLATE NOCASE,
                fullname TEXT NOT NULL,
                email TEXT NOT NULL COLLATE NOCASE CHECK(email LIKE '%@example.test'),
                birthdate TEXT NOT NULL DEFAULT '' CHECK(birthdate=''),
                role TEXT NOT NULL CHECK(role IN ('Admin','Member','Viewer')),
                status TEXT NOT NULL CHECK(status IN ('Active','Inactive','Invited')),
                created_at TEXT NOT NULL,updated_at TEXT NOT NULL,
                UNIQUE(workspace_id,username), UNIQUE(workspace_id,email)
              )`,
	"CREATE INDEX demo_users_workspace ON demo_users(workspace_id,role,status)",
	"CREATE INDEX workspaces_expires ON workspaces(expires_at)",
}

func (s *PublicStore) migrate() error {
	var marker, version int
	if err := s.db.QueryRow("PRAGMA application_id").Scan(&marker); err != nil {
		return err
	}
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if marker == 0 {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'").Scan(&n); err != nil {
			return err
		}
		if n != 0 || version != 0 {
			return errors.New("refusing unrelated database schema")
		}
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, q := range append(append([]string{}, publicSchema...),
			fmt.Sprintf("PRAGMA application_id=%d", publicAppID),
			fmt.Sprintf("PRAGMA user_version=%d", publicSchemaVersion),
		) {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	} else if marker != publicAppID || version != publicSchemaVersion {
		return errors.New("incompatible public demo schema")
	}
	// Journal is local and bounded. Deleted fictional records are cleared from
	// SQLite free pages; caps avoid indefinite growth under a single replica.
	for _, q := range []string{"PRAGMA secure_delete=ON", "PRAGMA journal_mode=DELETE", "PRAGMA max_page_count=8192"} {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	var foreign int
	if err := s.db.QueryRow("PRAGMA foreign_keys").Scan(&foreign); err != nil || foreign != 1 {
		return errors.New("foreign keys not enabled")
	}
	return nil
}
func (s *PublicStore) CleanupExpired(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = cleanupExpired(ctx, tx, s.now().Unix()); err != nil {
		return err
	}
	return tx.Commit()
}
func cleanupExpired(ctx context.Context, tx *sql.Tx, now int64) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM demo_users WHERE workspace_id IN (SELECT id FROM workspaces WHERE expires_at<=?)", now); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM workspaces WHERE expires_at<=?", now)
	return err
}
func seedWorkspace(ctx context.Context, tx *sql.Tx, owner string) error {
	var values []string
	var args []any
	for _, d := range demoRecords {
		values = append(values, "(?,?,?,?,'',?,?,datetime('now'),datetime('now'))")
		args = append(args, owner, d.username, d.name, d.username+"@example.test", d.role, d.status)
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO demo_users(workspace_id,username,fullname,email,birthdate,role,status,created_at,updated_at) VALUES "+strings.Join(values, ","), args...)
	return err
}
func (s *PublicStore) CreateWorkspace(ctx context.Context, owner string) (time.Time, error) {
	if len(owner) != 64 {
		return time.Time{}, ErrWorkspace
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback()
	now := s.now()
	if err = cleanupExpired(ctx, tx, now.Unix()); err != nil {
		return time.Time{}, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM workspaces").Scan(&count); err != nil {
		return time.Time{}, err
	}
	if count >= MaxPublicWorkspaces {
		return time.Time{}, ErrWorkspaceLimit
	}
	expires := now.Add(WorkspaceTTL)
	if _, err = tx.ExecContext(ctx, "INSERT INTO workspaces(id,expires_at) VALUES(?,?)", owner, expires.Unix()); err != nil {
		return time.Time{}, err
	}
	if err = seedWorkspace(ctx, tx, owner); err != nil {
		return time.Time{}, err
	}
	if err = tx.Commit(); err != nil {
		return time.Time{}, err
	}
	return expires, nil
}

// Only the authenticated middleware may supply this context; no request
// parameter or client-supplied user ID is ever accepted as a workspace ID.
func (s *PublicStore) Authorize(ctx context.Context, owner string) (context.Context, error) {
	if len(owner) != 64 {
		return nil, ErrWorkspace
	}
	var expires int64
	err := s.db.QueryRowContext(ctx, "SELECT expires_at FROM workspaces WHERE id=? AND expires_at>?", owner, s.now().Unix()).Scan(&expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspace
	}
	if err != nil {
		return nil, err
	}
	return context.WithValue(ctx, workspaceKey{}, owner), nil
}
func workspace(ctx context.Context) (string, error) {
	owner, ok := ctx.Value(workspaceKey{}).(string)
	if !ok || len(owner) != 64 {
		return "", ErrWorkspace
	}
	return owner, nil
}
func publicInput(in Input) error {
	if !strings.HasSuffix(in.Email, "@example.test") {
		return ErrPublicEmail
	}
	if in.Birthdate != "" {
		return ErrPublicBirthdate
	}
	return nil
}
func (s *PublicStore) Get(ctx context.Context, id int64) (User, error) {
	owner, err := workspace(ctx)
	if err != nil {
		return User{}, err
	}
	return scan(s.db.QueryRowContext(ctx, "SELECT "+columns+" FROM demo_users WHERE workspace_id=? AND id=?", owner, id))
}
func activeWorkspace(ctx context.Context, tx *sql.Tx, owner string, now int64) error {
	var n int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM workspaces WHERE id=? AND expires_at>?", owner, now).Scan(&n); err != nil {
		return err
	}
	if n != 1 {
		return ErrWorkspace
	}
	return nil
}
func publicDuplicate(ctx context.Context, tx *sql.Tx, owner string, id int64, in Input) error {
	var n int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM demo_users WHERE workspace_id=? AND id<>? AND (username=? COLLATE NOCASE OR email=? COLLATE NOCASE)", owner, id, in.Username, in.Email).Scan(&n)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrConflict
	}
	return nil
}
func (s *PublicStore) Create(ctx context.Context, in Input) (User, error) {
	owner, err := workspace(ctx)
	if err != nil {
		return User{}, err
	}
	if err = publicInput(in); err != nil {
		return User{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	if err = activeWorkspace(ctx, tx, owner, s.now().Unix()); err != nil {
		return User{}, err
	}
	var n int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM demo_users WHERE workspace_id=?", owner).Scan(&n); err != nil {
		return User{}, err
	}
	if n >= MaxPublicRecords {
		return User{}, ErrPublicLimit
	}
	if err = publicDuplicate(ctx, tx, owner, 0, in); err != nil {
		return User{}, err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO demo_users(workspace_id,username,fullname,email,birthdate,role,status,created_at,updated_at)
      VALUES(?,?,?,?,'',?,?,datetime('now'),datetime('now'))`, owner, in.Username, in.Fullname, in.Email, in.Role, in.Status)
	if err != nil {
		return User{}, duplicate(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}
	u, err := scan(tx.QueryRowContext(ctx, "SELECT "+columns+" FROM demo_users WHERE workspace_id=? AND id=?", owner, id))
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}
func (s *PublicStore) Update(ctx context.Context, id int64, in Input) (User, error) {
	owner, err := workspace(ctx)
	if err != nil {
		return User{}, err
	}
	if err = publicInput(in); err != nil {
		return User{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	if err = activeWorkspace(ctx, tx, owner, s.now().Unix()); err != nil {
		return User{}, err
	}
	if _, err = scan(tx.QueryRowContext(ctx, "SELECT "+columns+" FROM demo_users WHERE workspace_id=? AND id=?", owner, id)); err != nil {
		return User{}, err
	}
	if err = publicDuplicate(ctx, tx, owner, id, in); err != nil {
		return User{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE demo_users SET username=?,fullname=?,email=?,role=?,status=?,updated_at=datetime('now') WHERE workspace_id=? AND id=?`, in.Username, in.Fullname, in.Email, in.Role, in.Status, owner, id)
	if err != nil {
		return User{}, duplicate(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return User{}, err
	}
	if n == 0 {
		return User{}, ErrNotFound
	}
	u, err := scan(tx.QueryRowContext(ctx, "SELECT "+columns+" FROM demo_users WHERE workspace_id=? AND id=?", owner, id))
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}
func (s *PublicStore) Delete(ctx context.Context, id int64) error {
	owner, err := workspace(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, "DELETE FROM demo_users WHERE workspace_id=? AND id=?", owner, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
func (s *PublicStore) List(ctx context.Context, q Query) (Page, error) {
	page := Page{Items: []User{}, Page: q.Page, PageSize: q.PageSize}
	owner, err := workspace(ctx)
	if err != nil {
		return page, err
	}
	where := []string{"workspace_id=?"}
	args := []any{owner}

	if q.Role != "" {
		where = append(where, "role=?")
		args = append(args, q.Role)
	}
	if q.Status != "" {
		where = append(where, "status=?")
		args = append(args, q.Status)
	}
	filter := " FROM demo_users WHERE " + strings.Join(where, " AND ")
	order := map[string]string{"name": "fullname COLLATE NOCASE ASC,id ASC", "name-desc": "fullname COLLATE NOCASE DESC,id DESC", "oldest": "id ASC", "newest": "id DESC"}[q.Sort]
	if order == "" {
		order = "id DESC"
	}
	// A workspace contains at most 100 records. Filter the bounded tenant-only
	// result in Go for Unicode parity across SQLite and libSQL (no remote UDF).
	args = append(args, MaxPublicRecords+1)
	rows, err := s.db.QueryContext(ctx, "SELECT "+columns+filter+" ORDER BY "+order+" LIMIT ?", args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	term := searchFold(q.Search)
	matches := make([]User, 0, MaxPublicRecords)
	for rows.Next() {
		u, err := scan(rows)
		if err != nil {
			return page, err
		}
		if term == "" || strings.Contains(searchFold(u.Username), term) || strings.Contains(searchFold(u.Fullname), term) || strings.Contains(searchFold(u.Email), term) {
			matches = append(matches, u)
		}
	}
	if err = rows.Err(); err != nil {
		return page, err
	}
	page.Total = len(matches)
	offset := (q.Page - 1) * q.PageSize
	if offset >= 0 && offset < len(matches) {
		end := offset + q.PageSize
		if end > len(matches) {
			end = len(matches)
		}
		page.Items = matches[offset:end]
	}
	return page, nil
}
func (s *PublicStore) Stats(ctx context.Context) (Stats, error) {
	var out Stats
	owner, err := workspace(ctx)
	if err != nil {
		return out, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT count(*),count(CASE WHEN status='Active' THEN 1 END),count(CASE WHEN status='Invited' THEN 1 END),
       count(CASE WHEN status='Inactive' THEN 1 END),count(CASE WHEN role='Admin' THEN 1 END),count(CASE WHEN role='Member' THEN 1 END),
       count(CASE WHEN role='Viewer' THEN 1 END) FROM demo_users WHERE workspace_id=?`, owner).
		Scan(&out.Total, &out.Active, &out.Invited, &out.Inactive, &out.Admin, &out.Member, &out.Viewer)
	return out, err
}
func (s *PublicStore) Reset(ctx context.Context) error {
	owner, err := workspace(ctx)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = activeWorkspace(ctx, tx, owner, s.now().Unix()); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM demo_users WHERE workspace_id=?", owner); err != nil {
		return err
	}
	if err = seedWorkspace(ctx, tx, owner); err != nil {
		return err
	}
	return tx.Commit()
}
