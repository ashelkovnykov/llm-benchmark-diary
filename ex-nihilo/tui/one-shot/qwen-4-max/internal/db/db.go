package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Ext is the file extension used for database files.
const Ext = ".db"

// SeedCount is the number of dummy records inserted into a new database.
const SeedCount = 15

var nameRe = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// DB is an open SQLite database.
type DB struct {
	Name string
	Path string
	conn *sql.DB
}

// EnsureDir creates dir if it does not exist.
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

// List returns the names of the databases found in dir.
func List(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), Ext) {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
	}
	sort.Strings(names)
	return names, nil
}

// ValidateName reports why name is unusable, or nil if it is valid.
func ValidateName(name string, existing []string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name cannot be empty")
	}
	if !nameRe.MatchString(name) {
		return errors.New("name may only contain alphanumeric characters (a-z, A-Z, 0-9)")
	}
	for _, e := range existing {
		if strings.EqualFold(e, name) {
			return fmt.Errorf("a database named %q already exists", e)
		}
	}
	return nil
}

// Open opens an existing database.
func Open(dir, name string) (*DB, error) {
	path := filepath.Join(dir, name+Ext)
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}

	var table string
	err = conn.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'records'`,
	).Scan(&table)
	if errors.Is(err, sql.ErrNoRows) {
		conn.Close()
		return nil, fmt.Errorf("%q has no \"records\" table", name)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &DB{Name: name, Path: path, conn: conn}, nil
}

// Create validates name, creates the database, applies the schema and seeds it.
func Create(dir, name string) (*DB, error) {
	existing, err := List(dir)
	if err != nil {
		return nil, err
	}
	if err := ValidateName(name, existing); err != nil {
		return nil, err
	}
	if err := EnsureDir(dir); err != nil {
		return nil, err
	}

	path := filepath.Join(dir, name+Ext)
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("a database named %q already exists", name)
	}

	d, err := Open(dir, name)
	if err != nil {
		return nil, err
	}
	if _, err := d.conn.Exec(schema); err != nil {
		d.Close()
		os.Remove(path)
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := d.Seed(SeedCount); err != nil {
		d.Close()
		os.Remove(path)
		return nil, fmt.Errorf("seed records: %w", err)
	}
	return d, nil
}

// Close closes the underlying connection.
func (d *DB) Close() error {
	if d == nil || d.conn == nil {
		return nil
	}
	return d.conn.Close()
}

// Seed inserts n dummy records.
func (d *DB) Seed(n int) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO records (label, value) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i := 1; i <= n; i++ {
		if _, err := stmt.Exec(fmt.Sprintf("record-%02d", i), float64(i)*1.5); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Count returns the total number of records.
func (d *DB) Count() (int, error) {
	var n int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&n)
	return n, err
}

// Preview returns the column names and up to limit rows, ordered by rowid.
func (d *DB) Preview(limit int) ([]string, [][]string, error) {
	rows, err := d.conn.Query(`SELECT * FROM records ORDER BY rowid LIMIT ?`, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}

	var out [][]string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		rec := make([]string, len(cols))
		for i, v := range vals {
			rec[i] = format(v)
		}
		out = append(out, rec)
	}
	return cols, out, rows.Err()
}

func format(v any) string {
	switch t := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return string(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case time.Time:
		return t.Format(time.RFC3339)
	default:
		return fmt.Sprint(t)
	}
}
