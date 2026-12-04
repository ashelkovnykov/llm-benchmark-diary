package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	Directory = "db"
	extension = ".db"
)

var (
	ErrEmptyName   = errors.New("database name cannot be empty")
	ErrInvalidName = errors.New("database name must contain only alphanumeric characters")
	ErrNameExists  = errors.New("a database with that name already exists")
)

//go:embed schema.sql
var schemaSQL string

type Database struct {
	Name string
	Path string
}

type Summary struct {
	RecordCount int64
	Columns     []string
	Rows        [][]string
}

func List() ([]Database, error) {
	if err := os.MkdirAll(Directory, 0o755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(Directory)
	if err != nil {
		return nil, err
	}

	databases := make([]Database, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}

		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}

		databases = append(databases, Database{
			Name: name,
			Path: filepath.Join(Directory, name),
		})
	}

	return databases, nil
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrEmptyName
	}

	for i := 0; i < len(name); i++ {
		c := name[i]
		if !((c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9')) {
			return ErrInvalidName
		}
	}

	databases, err := List()
	if err != nil {
		return err
	}

	for _, database := range databases {
		base := strings.TrimSuffix(database.Name, filepath.Ext(database.Name))
		if strings.EqualFold(name, database.Name) || strings.EqualFold(name, base) {
			return ErrNameExists
		}
	}

	return nil
}

func Create(name string) (Database, error) {
	if err := ValidateName(name); err != nil {
		return Database{}, err
	}

	if err := os.MkdirAll(Directory, 0o755); err != nil {
		return Database{}, err
	}

	target := filepath.Join(Directory, name+extension)

	exists, err := fileExists(target)
	if err != nil {
		return Database{}, err
	}
	if exists {
		return Database{}, ErrNameExists
	}

	temp, err := os.CreateTemp(Directory, ".new-*"+extension)
	if err != nil {
		return Database{}, err
	}

	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Close(); err != nil {
		return Database{}, err
	}

	if err := initialize(tempPath); err != nil {
		return Database{}, err
	}

	exists, err = fileExists(target)
	if err != nil {
		return Database{}, err
	}
	if exists {
		return Database{}, ErrNameExists
	}

	if err := os.Rename(tempPath, target); err != nil {
		return Database{}, err
	}

	return Database{
		Name: name + extension,
		Path: target,
	}, nil
}

func Load(database Database) (*Summary, error) {
	if _, err := os.Stat(database.Path); err != nil {
		return nil, err
	}

	conn, err := sql.Open("sqlite", database.Path)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		return nil, err
	}

	summary := &Summary{}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&summary.RecordCount); err != nil {
		return nil, err
	}

	rows, err := conn.Query(`SELECT * FROM records ORDER BY rowid LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary.Columns, err = rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		values := make([]any, len(summary.Columns))
		destinations := make([]any, len(summary.Columns))
		for i := range values {
			destinations[i] = &values[i]
		}

		if err := rows.Scan(destinations...); err != nil {
			return nil, err
		}

		row := make([]string, len(values))
		for i, value := range values {
			row[i] = formatValue(value)
		}
		summary.Rows = append(summary.Rows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return summary, nil
}

func initialize(path string) error {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer conn.Close()

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}

	for i := 1; i <= 15; i++ {
		if _, err := tx.Exec(
			`INSERT INTO records (name, value) VALUES (?, ?)`,
			fmt.Sprintf("Record %02d", i),
			fmt.Sprintf("Dummy value %02d", i),
		); err != nil {
			return fmt.Errorf("insert dummy record %d: %w", i, err)
		}
	}

	return tx.Commit()
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func formatValue(value any) string {
	switch value := value.(type) {
	case nil:
		return "NULL"
	case []byte:
		return string(value)
	default:
		return fmt.Sprint(value)
	}
}
