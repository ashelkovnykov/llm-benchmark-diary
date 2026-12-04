-- Placeholder schema. Replace with the real one.
CREATE TABLE IF NOT EXISTS records (
    rowid      INTEGER PRIMARY KEY AUTOINCREMENT,
    label      TEXT    NOT NULL,
    value      REAL    NOT NULL DEFAULT 0,
    created_at TEXT    NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_records_label ON records (label);
