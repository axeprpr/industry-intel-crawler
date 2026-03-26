package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"industry-intel-crawler/internal/model"
)

const sqliteSchemaSQL = `
CREATE TABLE IF NOT EXISTS intelligence_event (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_type TEXT NOT NULL,
    industry_code TEXT,
    industry_name TEXT,
    region_code TEXT,
    region_name TEXT,
    company_id TEXT,
    company_name TEXT,
    title TEXT NOT NULL,
    summary TEXT,
    content TEXT,
    importance TEXT,
    sentiment TEXT,
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    source_id TEXT,
    dedupe_key TEXT NOT NULL UNIQUE,
    published_at TEXT NOT NULL,
    collected_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS indicator_observation (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    indicator_code TEXT NOT NULL,
    indicator_name TEXT NOT NULL,
    industry_code TEXT,
    industry_name TEXT,
    region_code TEXT,
    region_name TEXT,
    period_type TEXT NOT NULL,
    period_value TEXT NOT NULL,
    value REAL NOT NULL,
    unit TEXT NOT NULL,
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    collected_at TEXT NOT NULL,
    UNIQUE(indicator_code, industry_code, region_code, period_type, period_value, source_name)
);

CREATE TABLE IF NOT EXISTS crawl_run (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    asset_code TEXT NOT NULL,
    status TEXT NOT NULL,
    records_count INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL,
    finished_at TEXT NOT NULL,
    message TEXT
);
`

const postgresSchemaSQL = `
CREATE TABLE IF NOT EXISTS intelligence_event (
    id BIGSERIAL PRIMARY KEY,
    event_type TEXT NOT NULL,
    industry_code TEXT,
    industry_name TEXT,
    region_code TEXT,
    region_name TEXT,
    company_id TEXT,
    company_name TEXT,
    title TEXT NOT NULL,
    summary TEXT,
    content TEXT,
    importance TEXT,
    sentiment TEXT,
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    source_id TEXT,
    dedupe_key TEXT NOT NULL UNIQUE,
    published_at TEXT NOT NULL,
    collected_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS indicator_observation (
    id BIGSERIAL PRIMARY KEY,
    indicator_code TEXT NOT NULL,
    indicator_name TEXT NOT NULL,
    industry_code TEXT,
    industry_name TEXT,
    region_code TEXT,
    region_name TEXT,
    period_type TEXT NOT NULL,
    period_value TEXT NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    unit TEXT NOT NULL,
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    collected_at TEXT NOT NULL,
    UNIQUE(indicator_code, industry_code, region_code, period_type, period_value, source_name)
);

CREATE TABLE IF NOT EXISTS crawl_run (
    id BIGSERIAL PRIMARY KEY,
    asset_code TEXT NOT NULL,
    status TEXT NOT NULL,
    records_count INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL,
    finished_at TEXT NOT NULL,
    message TEXT
);
`

type Store struct {
	db     *sql.DB
	driver string
}

func Open(databaseURL string) (*Store, error) {
	driver, dsn, err := driverAndDSN(databaseURL)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		// Keep sqlite single-writer behavior stable in local dev.
		db.SetMaxOpenConns(1)
	}
	return &Store{db: db, driver: driver}, nil
}

func driverAndDSN(databaseURL string) (string, string, error) {
	const prefix = "sqlite:///"
	if strings.HasPrefix(databaseURL, prefix) {
		return "sqlite", filepath.Clean(strings.TrimPrefix(databaseURL, prefix)), nil
	}
	if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
		return "pgx", databaseURL, nil
	}
	return "", "", errors.New("DATABASE_URL must use sqlite:/// or postgres://")
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) InitDB() error {
	schema := sqliteSchemaSQL
	if s.driver == "pgx" {
		schema = postgresSchemaSQL
	}
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) Persist(result model.CrawlResult) (int, error) {
	total := 0
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}

	eventInsertSQL := s.rebind(`
INSERT INTO intelligence_event (
event_type, industry_code, industry_name, region_code, region_name,
	company_id, company_name, title, summary, content, importance, sentiment,
	source_name, source_url, source_id, dedupe_key, published_at, collected_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (dedupe_key) DO UPDATE SET
	event_type = EXCLUDED.event_type,
	industry_code = EXCLUDED.industry_code,
	industry_name = EXCLUDED.industry_name,
	region_code = EXCLUDED.region_code,
	region_name = EXCLUDED.region_name,
	company_id = EXCLUDED.company_id,
	company_name = EXCLUDED.company_name,
	title = EXCLUDED.title,
	summary = EXCLUDED.summary,
	content = CASE
		WHEN EXCLUDED.content IS NOT NULL AND EXCLUDED.content <> '' THEN EXCLUDED.content
		ELSE intelligence_event.content
	END,
	importance = EXCLUDED.importance,
	sentiment = EXCLUDED.sentiment,
	source_name = EXCLUDED.source_name,
	source_url = EXCLUDED.source_url,
	source_id = EXCLUDED.source_id,
	published_at = EXCLUDED.published_at,
	collected_at = EXCLUDED.collected_at`)

	for _, item := range result.Events {
		_, execErr := tx.Exec(eventInsertSQL,
			item.EventType, item.IndustryCode, item.IndustryName, item.RegionCode, item.RegionName,
			item.CompanyID, item.CompanyName, item.Title, item.Summary, item.Content, item.Importance, item.Sentiment,
			item.SourceName, item.SourceURL, item.SourceID, item.DedupeKey, item.PublishedAt.Format(timeFmt), item.CollectedAt.Format(timeFmt),
		)
		if execErr != nil {
			_ = tx.Rollback()
			return 0, execErr
		}
		total++
	}

	indicatorInsertSQL := s.rebind(`
INSERT INTO indicator_observation (
	indicator_code, indicator_name, industry_code, industry_name,
	region_code, region_name, period_type, period_value, value, unit,
	source_name, source_url, collected_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (indicator_code, industry_code, region_code, period_type, period_value, source_name) DO NOTHING`)

	for _, item := range result.Indicators {
		_, execErr := tx.Exec(indicatorInsertSQL,
			item.IndicatorCode, item.IndicatorName, item.IndustryCode, item.IndustryName,
			item.RegionCode, item.RegionName, item.PeriodType, item.PeriodValue, item.Value, item.Unit,
			item.SourceName, item.SourceURL, item.CollectedAt.Format(timeFmt),
		)
		if execErr != nil {
			_ = tx.Rollback()
			return 0, execErr
		}
		total++
	}

	now := time.Now().UTC().Format(timeFmt)
	_, err = tx.Exec(s.rebind(`
INSERT INTO crawl_run (asset_code, status, records_count, started_at, finished_at, message)
VALUES (?, ?, ?, ?, ?, ?)`),
		result.AssetCode, "success", total, now, now, "run completed",
	)
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}

	return total, tx.Commit()
}

func (s *Store) RecordRun(assetCode, status string, records int, message string) error {
	now := time.Now().UTC().Format(timeFmt)
	_, err := s.db.Exec(s.rebind(`
INSERT INTO crawl_run (asset_code, status, records_count, started_at, finished_at, message)
VALUES (?, ?, ?, ?, ?, ?)`),
		assetCode, status, records, now, now, message,
	)
	return err
}

const timeFmt = "2006-01-02T15:04:05Z07:00"

func (s *Store) CountEvents() (int, error) {
	return scalarInt(s.db, `SELECT COUNT(1) FROM intelligence_event`)
}

func (s *Store) CountIndicators() (int, error) {
	return scalarInt(s.db, `SELECT COUNT(1) FROM indicator_observation`)
}

func (s *Store) CountSuccessfulRuns() (int, error) {
	return scalarInt(s.db, `SELECT COUNT(1) FROM crawl_run WHERE status = 'success'`)
}

func (s *Store) EventTypeBreakdown() (map[string]int, error) {
	rows, err := s.db.Query(`
SELECT event_type, COUNT(1)
FROM intelligence_event
GROUP BY event_type
ORDER BY COUNT(1) DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	breakdown := map[string]int{}
	for rows.Next() {
		var eventType string
		var count int
		if err := rows.Scan(&eventType, &count); err != nil {
			return nil, err
		}
		breakdown[eventType] = count
	}
	return breakdown, rows.Err()
}

func (s *Store) LatestRunAt() (string, error) {
	var latest sql.NullString
	err := s.db.QueryRow(`SELECT MAX(finished_at) FROM crawl_run`).Scan(&latest)
	if err != nil {
		return "", err
	}
	if !latest.Valid {
		return "", nil
	}
	return latest.String, nil
}

func (s *Store) LatestFeed(limit, offset int) ([]model.FeedItem, error) {
	rows, err := s.db.Query(s.rebind(`
SELECT event_type, COALESCE(industry_name, ''), COALESCE(region_name, ''), COALESCE(company_name, ''),
       title, COALESCE(summary, ''), COALESCE(content, ''), source_name, source_url, published_at
FROM intelligence_event
ORDER BY published_at DESC
LIMIT ?
OFFSET ?
`), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.FeedItem, 0, limit)
	for rows.Next() {
		var item model.FeedItem
		if err := rows.Scan(
			&item.EventType,
			&item.IndustryName,
			&item.RegionName,
			&item.CompanyName,
			&item.Title,
			&item.Summary,
			&item.Content,
			&item.SourceName,
			&item.SourceURL,
			&item.PublishedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) LatestRunsByAsset() (map[string]model.AssetStatus, error) {
	rows, err := s.db.Query(`
SELECT cr.asset_code, cr.status, cr.records_count, cr.finished_at
FROM crawl_run cr
JOIN (
	SELECT asset_code, MAX(id) AS max_id
	FROM crawl_run
	GROUP BY asset_code
) latest ON latest.max_id = cr.id
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	statuses := map[string]model.AssetStatus{}
	for rows.Next() {
		var code string
		var status string
		var records int
		var finishedAt string
		if err := rows.Scan(&code, &status, &records, &finishedAt); err != nil {
			return nil, err
		}
		statuses[code] = model.AssetStatus{
			Code:            code,
			LastStatus:      status,
			LastRecordCount: records,
			LastFinishedAt:  finishedAt,
		}
	}
	return statuses, rows.Err()
}

func (s *Store) LatestPPISnapshot() (model.PPISnapshot, error) {
	var snapshot model.PPISnapshot
	rows, err := s.db.Query(`
SELECT indicator_code, period_value, value, source_url, collected_at
FROM indicator_observation
WHERE indicator_code IN ('industry_ppi_yoy', 'industry_ppi_mom', 'ppi_purchase_yoy', 'ppi_purchase_mom')
ORDER BY period_value DESC
`)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()

	seenLatest := false
	for rows.Next() {
		var code string
		var periodValue string
		var value float64
		var sourceURL string
		var collectedAt string
		if err := rows.Scan(&code, &periodValue, &value, &sourceURL, &collectedAt); err != nil {
			return snapshot, err
		}
		if !seenLatest {
			snapshot.PeriodValue = periodValue
			snapshot.PublishedAt = collectedAt
			seenLatest = true
		}
		if periodValue != snapshot.PeriodValue {
			continue
		}
		switch code {
		case "industry_ppi_yoy":
			snapshot.YoY = floatPtr(value)
		case "industry_ppi_mom":
			snapshot.MoM = floatPtr(value)
		case "ppi_purchase_yoy":
			snapshot.PurchaseYoY = floatPtr(value)
		case "ppi_purchase_mom":
			snapshot.PurchaseMoM = floatPtr(value)
		}
		_ = sourceURL
	}
	if err := rows.Err(); err != nil {
		return snapshot, err
	}

	yoySeries, err := s.indicatorSeries("industry_ppi_yoy", 12)
	if err != nil {
		return snapshot, err
	}
	momSeries, err := s.indicatorSeries("industry_ppi_mom", 12)
	if err != nil {
		return snapshot, err
	}
	snapshot.YoYSeries = yoySeries
	snapshot.MoMSeries = momSeries
	return snapshot, nil
}

func (s *Store) indicatorSeries(indicatorCode string, limit int) ([]model.PPIPoint, error) {
	rows, err := s.db.Query(s.rebind(`
SELECT period_value, value
FROM indicator_observation
WHERE indicator_code = ?
ORDER BY period_value DESC
LIMIT ?
`), indicatorCode, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]model.PPIPoint, 0, limit)
	for rows.Next() {
		var point model.PPIPoint
		if err := rows.Scan(&point.PeriodValue, &point.Value); err != nil {
			return nil, err
		}
		points = append([]model.PPIPoint{point}, points...)
	}
	return points, rows.Err()
}

func scalarInt(db *sql.DB, query string) (int, error) {
	var count int
	err := db.QueryRow(query).Scan(&count)
	return count, err
}

func floatPtr(value float64) *float64 {
	return &value
}

func (s *Store) rebind(query string) string {
	if s.driver != "pgx" {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	index := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteString(fmt.Sprintf("$%d", index))
			index++
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}
