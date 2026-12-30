package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var ErrNotFound = errors.New("user not found")
var ErrConflict = errors.New("username or email already exists")

type Input struct {
	Username  string `json:"username"`
	Fullname  string `json:"fullname"`
	Email     string `json:"email"`
	Birthdate string `json:"birthdate"`
	Role      string `json:"role"`
	Status    string `json:"status"`
}

type User struct {
	ID int64 `json:"id"`
	Input
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Query struct {
	Search, Role, Status, Sort string
	Page, PageSize             int
}

type Page struct {
	Items    []User `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type Stats struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Invited  int `json:"invited"`
	Inactive int `json:"inactive"`
	Admin    int `json:"admin"`
	Member   int `json:"member"`
	Viewer   int `json:"viewer"`
}

const columns = "id, coalesce(username,''), coalesce(fullname,''), coalesce(email,''), coalesce(birthdate,''), role, status, created_at, updated_at"

type scanner interface{ Scan(...any) error }

func scan(s scanner) (User, error) {
	var u User
	err := s.Scan(&u.ID, &u.Username, &u.Fullname, &u.Email, &u.Birthdate, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return u, err
}

func (s *Store) Get(ctx context.Context, id int64) (User, error) {
	return scan(s.db.QueryRowContext(ctx, "SELECT "+columns+" FROM users WHERE id=?", id))
}

func duplicate(err error) error {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return ErrConflict
	}
	return err
}

func (s *Store) Create(ctx context.Context, in Input) (User, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO users(username,fullname,email,birthdate,role,status,created_at,updated_at)
      VALUES(?,?,?,?,?,?,datetime('now'),datetime('now'))`, in.Username, in.Fullname, in.Email, in.Birthdate, in.Role, in.Status)
	if err != nil {
		return User{}, duplicate(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return User{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) Update(ctx context.Context, id int64, in Input) (User, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET username=?,fullname=?,email=?,birthdate=?,role=?,status=?,updated_at=datetime('now') WHERE id=?`, in.Username, in.Fullname, in.Email, in.Birthdate, in.Role, in.Status, id)
	if err != nil {
		return User{}, duplicate(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return User{}, err
	}
	if n == 0 {
		return User{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) List(ctx context.Context, q Query) (Page, error) {
	where := []string{"1=1"}
	args := []any{}
	if q.Search != "" {
		term := searchFold(q.Search)
		where = append(where, `(instr(directory_fold(coalesce(username,'')),?)>0 OR instr(directory_fold(coalesce(fullname,'')),?)>0 OR instr(directory_fold(coalesce(email,'')),?)>0)`)
		args = append(args, term, term, term)
	}
	if q.Role != "" {
		where = append(where, "role=?")
		args = append(args, q.Role)
	}
	if q.Status != "" {
		where = append(where, "status=?")
		args = append(args, q.Status)
	}
	filter := " FROM users WHERE " + strings.Join(where, " AND ")
	order := map[string]string{"name": "fullname COLLATE NOCASE ASC,id ASC", "name-desc": "fullname COLLATE NOCASE DESC,id DESC", "oldest": "id ASC", "newest": "id DESC"}[q.Sort]
	if order == "" {
		order = "id DESC"
	}
	page := Page{Items: []User{}, Page: q.Page, PageSize: q.PageSize}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT count(*)"+filter, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	args = append(args, q.PageSize, (q.Page-1)*q.PageSize)
	rows, err := tx.QueryContext(ctx, "SELECT "+columns+filter+" ORDER BY "+order+" LIMIT ? OFFSET ?", args...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		u, err := scan(rows)
		if err != nil {
			rows.Close()
			return page, err
		}
		page.Items = append(page.Items, u)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	return page, tx.Commit()
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var out Stats
	err := s.db.QueryRowContext(ctx, `SELECT count(*),
       count(CASE WHEN status='Active' THEN 1 END),
       count(CASE WHEN status='Invited' THEN 1 END),
       count(CASE WHEN status='Inactive' THEN 1 END),
       count(CASE WHEN role='Admin' THEN 1 END),
       count(CASE WHEN role='Member' THEN 1 END),
       count(CASE WHEN role='Viewer' THEN 1 END)
       FROM users`).Scan(&out.Total, &out.Active, &out.Invited, &out.Inactive, &out.Admin, &out.Member, &out.Viewer)
	return out, err
}
