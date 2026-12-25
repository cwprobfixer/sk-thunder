package thunder

import (
    "database/sql"
    "time"

    _ "modernc.org/sqlite"
)

type RunRecord struct {
    ID        int64
    Command   string
    Dir       string
    ExitCode  int
    State     string
    StartedAt time.Time
    EndedAt   time.Time
    Artifacts int
}

type History struct {
    db *sql.DB
}

func OpenHistory(path string) (*History, error) {
    db, err := sql.Open("sqlite", path)
    if err != nil {
        return nil, err
    }
    _, err = db.Exec(`CREATE TABLE IF NOT EXISTS runs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        command TEXT NOT NULL,
        dir TEXT NOT NULL,
        exit_code INTEGER NOT NULL,
        state TEXT NOT NULL,
        started_at INTEGER NOT NULL,
        ended_at INTEGER NOT NULL,
        artifacts INTEGER NOT NULL DEFAULT 0
    )`)
    if err != nil {
        db.Close()
        return nil, err
    }
    return &History{db: db}, nil
}

func (h *History) Close() error { return h.db.Close() }

func (h *History) Add(r RunRecord) (int64, error) {
    res, err := h.db.Exec(`INSERT INTO runs (command, dir, exit_code, state, started_at, ended_at, artifacts) VALUES (?,?,?,?,?,?,?)`,
        r.Command, r.Dir, r.ExitCode, r.State, r.StartedAt.Unix(), r.EndedAt.Unix(), r.Artifacts)
    if err != nil {
        return 0, err
    }
    return res.LastInsertId()
}

func (h *History) Recent(limit int) ([]RunRecord, error) {
    if limit <= 0 {
        limit = 20
    }
    rows, err := h.db.Query(`SELECT id, command, dir, exit_code, state, started_at, ended_at, artifacts FROM runs ORDER BY id DESC LIMIT ?`, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []RunRecord
    for rows.Next() {
        var r RunRecord
        var s, e int64
        if err := rows.Scan(&r.ID, &r.Command, &r.Dir, &r.ExitCode, &r.State, &s, &e, &r.Artifacts); err != nil {
            return nil, err
        }
        r.StartedAt = time.Unix(s, 0)
        r.EndedAt = time.Unix(e, 0)
        out = append(out, r)
    }
    return out, rows.Err()
}
