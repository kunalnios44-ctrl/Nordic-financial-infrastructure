package idempotency

import (
    "context"
    "database/sql"
    "errors"
    "strings"
    "time"
)

var ErrNilDatabase = errors.New("idempotency database is nil")

// PostgresStore persists request keys and replay responses across restarts.
type PostgresStore struct { db *sql.DB }

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
    if db == nil { return nil, ErrNilDatabase }
    return &PostgresStore{db: db}, nil
}

// Reserve atomically creates a reservation or returns the existing matching
// request. A key reused for different request content is rejected.
func (s *PostgresStore) Reserve(ctx context.Context, key, requestKey string) (Record, bool, error) {
    key, requestKey = strings.TrimSpace(key), strings.TrimSpace(requestKey)
    if key == "" { return Record{}, false, ErrMissingKey }
    var rec Record
    var state string
    err := s.db.QueryRowContext(ctx, `INSERT INTO idempotency_records
        (idempotency_key, request_key) VALUES ($1, $2)
        ON CONFLICT (idempotency_key) DO UPDATE
        SET updated_at = idempotency_records.updated_at
        RETURNING idempotency_key, request_key, response, state`,
        key, requestKey).Scan(&rec.Key, &rec.RequestKey, &rec.Response, &state)
    if err != nil { return Record{}, false, err }
    if rec.RequestKey != requestKey { return Record{}, false, ErrKeyConflict }
    return rec, state == "COMPLETED" || rec.Response != "", nil
}

// Complete stores the response once. Repeating the same completion is safe;
// trying to replace an already completed response is rejected as a conflict.
func (s *PostgresStore) Complete(ctx context.Context, key, response string) (Record, error) {
    key = strings.TrimSpace(key)
    if key == "" { return Record{}, ErrMissingKey }
    var rec Record
    err := s.db.QueryRowContext(ctx, `UPDATE idempotency_records
        SET response = $2, state = 'COMPLETED', updated_at = $3
        WHERE idempotency_key = $1 AND state = 'IN_PROGRESS'
        RETURNING idempotency_key, request_key, response`,
        key, response, time.Now().UTC()).Scan(&rec.Key, &rec.RequestKey, &rec.Response)
    if err == nil { return rec, nil }
    if !errors.Is(err, sql.ErrNoRows) { return Record{}, err }
    err = s.db.QueryRowContext(ctx, `SELECT idempotency_key, request_key, response
        FROM idempotency_records WHERE idempotency_key = $1`, key).
        Scan(&rec.Key, &rec.RequestKey, &rec.Response)
    if errors.Is(err, sql.ErrNoRows) { return Record{}, ErrRecordNotFound }
    if err != nil { return Record{}, err }
    if rec.Response != response { return Record{}, ErrKeyConflict }
    return rec, nil
}
