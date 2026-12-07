CREATE TABLE records (
	rowid    INTEGER PRIMARY KEY,
	name     TEXT    NOT NULL,
	value    REAL    NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
