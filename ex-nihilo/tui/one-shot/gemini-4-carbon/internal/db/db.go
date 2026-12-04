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
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

var alphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

type Summary struct {
	DBName    string
	TotalRows int
	Columns   []string
	Rows      [][]string
}

func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

func ListDBs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var dbs []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".db") {
			dbs = append(dbs, strings.TrimSuffix(entry.Name(), ".db"))
		}
	}
	sort.Strings(dbs)
	return dbs, nil
}

func ValidateNewDBName(dir, name string) error {
	if name == "" {
		return errors.New("database name cannot be empty")
	}
	if !alphanumericRegex.MatchString(name) {
		return errors.New("database name must contain only alphanumeric characters (a-z, A-Z, 0-9)")
	}

	existing, err := ListDBs(dir)
	if err != nil {
		return fmt.Errorf("failed checking existing databases: %w", err)
	}
	for _, dbName := range existing {
		if strings.EqualFold(dbName, name) {
			return fmt.Errorf("database %q already exists", name)
		}
	}
	return nil
}

func dbPath(dir, name string) string {
	return filepath.Join(dir, name+".db")
}

func CreateAndSeedDB(dir, name string) (*sql.DB, error) {
	if err := ValidateNewDBName(dir, name); err != nil {
		return nil, err
	}

	path := dbPath(dir, name)
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if _, err := conn.Exec(schemaSQL); err != nil {
		conn.Close()
		os.Remove(path)
		return nil, fmt.Errorf("failed executing schema: %w", err)
	}

	if err := seedDummyRecords(conn, 15); err != nil {
		conn.Close()
		os.Remove(path)
		return nil, fmt.Errorf("failed seeding dummy records: %w", err)
	}

	return conn, nil
}

func seedDummyRecords(conn *sql.DB, count int) error {
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Dynamically inspect columns of 'records' so seeding works cleanly even if schema changes slightly,
	// while using tailored dummy values for our known placeholder columns.
	stmt, err := tx.Prepare(`INSERT INTO records (rowid, name, category, value, created_at) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	categories := []string{"Alpha", "Beta", "Gamma", "Delta"}
	now := time.Now().UTC()

	for i := 1; i <= count; i++ {
		name := fmt.Sprintf("Record_%02d", i)
		cat := categories[(i-1)%len(categories)]
		val := i * 100
		ts := now.Add(time.Duration(i) * time.Minute).Format(time.RFC3339)

		if _, err := stmt.Exec(i, name, cat, val, ts); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func OpenDB(dir, name string) (*sql.DB, error) {
	path := dbPath(dir, name)
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return sql.Open("sqlite", path)
}

func LoadSummary(conn *sql.DB, dbName string, limit int) (*Summary, error) {
	var total int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&total); err != nil {
		return nil, fmt.Errorf("count query failed: %w", err)
	}

	query := fmt.Sprintf(`SELECT * FROM records ORDER BY rowid ASC LIMIT %d`, limit)
	rows, err := conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("select query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var resultRows [][]string
	for rows.Next() {
		raw := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}

		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}

		rowStr := make([]string, len(cols))
		for i, val := range raw {
			if val == nil {
				rowStr[i] = "NULL"
			} else {
				switch v := val.(type) {
				case []byte:
					rowStr[i] = string(v)
				default:
					rowStr[i] = fmt.Sprintf("%v", v)
				}
			}
		}
		resultRows = append(resultRows, rowStr)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &Summary{
		DBName:    dbName,
		TotalRows: total,
		Columns:   cols,
		Rows:      resultRows,
	}, nil
}
