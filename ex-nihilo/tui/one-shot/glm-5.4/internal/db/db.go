package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

const dir = "db"

// List returns the names (without extension) of existing databases.
func List() ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.db"))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, strings.TrimSuffix(filepath.Base(m), ".db"))
	}
	return names, nil
}

func path(name string) string {
	return filepath.Join(dir, name+".db")
}

func Exists(name string) bool {
	_, err := os.Stat(path(name))
	return err == nil
}

// ValidateName checks a candidate database name.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return fmt.Errorf("name may only contain alphanumeric characters")
		}
	}
	if Exists(name) {
		return fmt.Errorf("a database named %q already exists", name)
	}
	return nil
}

// Create creates a new database from schema.sql and populates it with dummy records.
func Create(name string) error {
	d, err := sql.Open("sqlite", path(name))
	if err != nil {
		return err
	}
	defer d.Close()

	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	if _, err := d.Exec(string(schema)); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	if err := seed(d); err != nil {
		return err
	}
	return d.Close()
}

func seed(d *sql.DB) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := 1; i <= 15; i++ {
		_, err := tx.Exec(
			`INSERT INTO records (name, value, created_at) VALUES (?, ?, ?)`,
			fmt.Sprintf("record-%02d", i),
			float64(i)*1.5,
			time.Now().UTC().Format(time.RFC3339),
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Load opens a database and returns its record count and first rows.
func Load(name string) (count int64, columns []string, rows [][]string, err error) {
	d, err := sql.Open("sqlite", path(name))
	if err != nil {
		return 0, nil, nil, err
	}
	defer d.Close()

	if err := d.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&count); err != nil {
		return 0, nil, nil, err
	}

	rs, err := d.Query(`SELECT * FROM records ORDER BY rowid LIMIT 10`)
	if err != nil {
		return 0, nil, nil, err
	}
	defer rs.Close()

	columns, err = rs.Columns()
	if err != nil {
		return 0, nil, nil, err
	}
	for rs.Next() {
		vals := make([]any, len(columns))
		ptrs := make([]any, len(columns))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rs.Scan(ptrs...); err != nil {
			return 0, nil, nil, err
		}
		row := make([]string, len(columns))
		for i, v := range vals {
			row[i] = fmt.Sprintf("%v", v)
		}
		rows = append(rows, row)
	}
	return count, columns, rows, rs.Err()
}
