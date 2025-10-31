package main

import (
    "database/sql"
    "encoding/json"
    "errors"
    "time"

    _ "modernc.org/sqlite"
)

var db *sql.DB

func initDB(path string) error {
    d, err := sql.Open("sqlite", path)
    if err != nil {
        return err
    }
    d.SetMaxOpenConns(1)
    if _, err := d.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
        return err
    }

    // card_cache holds the most recent aggregate response per query key
    if _, err := d.Exec(`
CREATE TABLE IF NOT EXISTS card_cache (
  card_key TEXT PRIMARY KEY,
  card_name TEXT NOT NULL,
  grade TEXT,
  language TEXT,
  set_code TEXT,
  result_json TEXT NOT NULL,
  updated_at DATETIME NOT NULL
);
`); err != nil {
        return err
    }
    if _, err := d.Exec(`CREATE INDEX IF NOT EXISTS idx_card_cache_updated ON card_cache(updated_at);`); err != nil {
        return err
    }

    // historical_sales accumulates sales for graphing and analysis
    if _, err := d.Exec(`
CREATE TABLE IF NOT EXISTS historical_sales (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  card_key TEXT NOT NULL,
  source TEXT NOT NULL,
  condition TEXT,
  price REAL NOT NULL,
  url TEXT NOT NULL UNIQUE,
  sale_date TEXT,
  type TEXT,
  grade_company TEXT,
  grade TEXT,
  language TEXT,
  inserted_at DATETIME NOT NULL
);
`); err != nil {
        return err
    }
    if _, err := d.Exec(`CREATE INDEX IF NOT EXISTS idx_hist_card_key_date ON historical_sales(card_key, sale_date);`); err != nil {
        return err
    }

    db = d
    return nil
}

func storeCache(key string, result CardResult) error {
    if db == nil {
        return errors.New("db not initialized")
    }
    b, err := json.Marshal(result)
    if err != nil {
        return err
    }
    _, err = db.Exec(`
INSERT INTO card_cache(card_key, card_name, grade, language, set_code, result_json, updated_at)
VALUES(?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(card_key) DO UPDATE SET
  card_name=excluded.card_name,
  grade=excluded.grade,
  language=excluded.language,
  set_code=excluded.set_code,
  result_json=excluded.result_json,
  updated_at=excluded.updated_at
`, key, result.CardName, result.Grade, result.Language, result.Set, string(b), time.Now().UTC().Format(time.RFC3339))
    return err
}

func getCache(key string, ttl time.Duration) (CardResult, bool, error) {
    var res CardResult
    if db == nil {
        return res, false, errors.New("db not initialized")
    }
    row := db.QueryRow(`SELECT result_json, updated_at FROM card_cache WHERE card_key = ?`, key)
    var jsonStr string
    var updatedAtStr string
    if err := row.Scan(&jsonStr, &updatedAtStr); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return res, false, nil
        }
        return res, false, err
    }
    var updatedAt time.Time
    if t, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
        updatedAt = t
    }
    if ttl > 0 && time.Since(updatedAt) > ttl {
        return res, false, nil
    }
    if err := json.Unmarshal([]byte(jsonStr), &res); err != nil {
        return res, false, err
    }
    return res, true, nil
}

func insertHistoricalSales(key string, items []CardPriceData) {
    if db == nil || len(items) == 0 {
        return
    }
    tx, err := db.Begin()
    if err != nil {
        return
    }
    stmt, err := tx.Prepare(`
INSERT OR IGNORE INTO historical_sales(
  card_key, source, condition, price, url, sale_date, type, grade_company, grade, language, inserted_at
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
    if err != nil {
        _ = tx.Rollback()
        return
    }
    now := time.Now().UTC().Format(time.RFC3339)
    for _, it := range items {
        _, _ = stmt.Exec(key, it.Source, it.Condition, it.Price, it.URL, it.SaleDate, it.Type, it.GradeCompany, it.Grade, it.Language, now)
    }
    _ = stmt.Close()
    _ = tx.Commit()
}

func queryHistoricalSales(key string, since *time.Time, limit int) ([]CardPriceData, error) {
    if db == nil {
        return nil, errors.New("db not initialized")
    }
    var rows *sql.Rows
    var err error
    if since != nil {
        rows, err = db.Query(`SELECT source, condition, price, url, sale_date, type, grade_company, grade, language FROM historical_sales WHERE card_key=? AND sale_date>=? ORDER BY sale_date DESC LIMIT ?`, key, since.UTC().Format(time.RFC3339), limit)
    } else {
        rows, err = db.Query(`SELECT source, condition, price, url, sale_date, type, grade_company, grade, language FROM historical_sales WHERE card_key=? ORDER BY sale_date DESC LIMIT ?`, key, limit)
    }
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []CardPriceData
    for rows.Next() {
        var it CardPriceData
        if err := rows.Scan(&it.Source, &it.Condition, &it.Price, &it.URL, &it.SaleDate, &it.Type, &it.GradeCompany, &it.Grade, &it.Language); err != nil {
            return nil, err
        }
        out = append(out, it)
    }
    return out, nil
}


