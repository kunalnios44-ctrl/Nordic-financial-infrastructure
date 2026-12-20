package outbox

import (
    "context"
    "database/sql"
    "errors"
    "strings"
    "time"
)

var ErrNilDatabase = errors.New("outbox database is nil")

type PostgresStore struct { db *sql.DB }

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
    if db == nil { return nil, ErrNilDatabase }
    return &PostgresStore{db: db}, nil
}

// EnqueueTx inserts through a caller-owned transaction so domain writes and
// event creation can commit or roll back together.
func (s *PostgresStore) EnqueueTx(ctx context.Context, tx *sql.Tx, id, topic, payload string, createdAt time.Time) (Event, error) {
    id, topic = strings.TrimSpace(id), strings.TrimSpace(topic)
    if id == "" { return Event{}, ErrEmptyEventID }
    if topic == "" { return Event{}, ErrEmptyTopic }
    if strings.TrimSpace(payload) == "" { return Event{}, ErrEmptyPayload }
    if tx == nil { return Event{}, errors.New("outbox transaction is nil") }
    if createdAt.IsZero() { createdAt = time.Now().UTC() }
    ev := Event{ID:id, Topic:topic, Payload:payload, CreatedAt:createdAt.UTC(), Status:StatusPending}
    _, err := tx.ExecContext(ctx, `INSERT INTO outbox_events
        (id, topic, payload, status, created_at) VALUES ($1, $2, $3, 'PENDING', $4)`,
        ev.ID, ev.Topic, ev.Payload, ev.CreatedAt)
    return ev, err
}

// ClaimBatch leases pending (or expired) events to one worker. SKIP LOCKED
// lets concurrent workers claim disjoint batches without blocking each other.
func (s *PostgresStore) ClaimBatch(ctx context.Context, worker string, limit int, lease time.Duration) ([]Event, error) {
    worker = strings.TrimSpace(worker)
    if worker == "" { return nil, errors.New("outbox worker id is required") }
    if limit <= 0 { return nil, errors.New("outbox batch limit must be positive") }
    if lease <= 0 { return nil, errors.New("outbox lease must be positive") }
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil { return nil, err }
    defer func(){ _ = tx.Rollback() }()
    rows, err := tx.QueryContext(ctx, `WITH candidates AS (
        SELECT id FROM outbox_events
        WHERE (status = 'PENDING' AND available_at <= NOW())
           OR (status = 'PROCESSING' AND locked_until <= NOW())
        ORDER BY created_at, id
        FOR UPDATE SKIP LOCKED LIMIT $1
    )
    UPDATE outbox_events e SET status = 'PROCESSING', attempts = attempts + 1,
        locked_by = $2, locked_until = NOW() + ($3 * INTERVAL '1 microsecond')
    FROM candidates c WHERE e.id = c.id
    RETURNING e.id, e.topic, e.payload, e.created_at, e.status, e.attempts`,
        limit, worker, lease.Microseconds())
    if err != nil { return nil, err }
    events := make([]Event, 0)
    for rows.Next() {
        var ev Event
        var status string
        var attempts int
        if err := rows.Scan(&ev.ID, &ev.Topic, &ev.Payload, &ev.CreatedAt, &status, &attempts); err != nil {
            _ = rows.Close()
            return nil, err
        }
        ev.Status = Status(status)
        events = append(events, ev)
    }
    if err := rows.Err(); err != nil { _ = rows.Close(); return nil, err }
    if err := rows.Close(); err != nil { return nil, err }
    if err := tx.Commit(); err != nil { return nil, err }
    return events, nil
}

// MarkPublished acknowledges only the worker holding the active lease.
func (s *PostgresStore) MarkPublished(ctx context.Context, id, worker string, publishedAt time.Time) error {
    result, err := s.db.ExecContext(ctx, `UPDATE outbox_events
        SET status = 'PUBLISHED', published_at = $3, locked_by = '', locked_until = NULL, last_error = ''
        WHERE id = $1 AND status = 'PROCESSING' AND locked_by = $2 AND locked_until > NOW()`,
        strings.TrimSpace(id), strings.TrimSpace(worker), publishedAt.UTC())
    if err != nil { return err }
    n, err := result.RowsAffected()
    if err != nil { return err }
    if n == 0 { return ErrEventNotFound }
    return nil
}

// Retry releases a worker's lease and schedules another delivery attempt.
func (s *PostgresStore) Retry(ctx context.Context, id, worker, cause string, nextAttempt time.Time) error {
    result, err := s.db.ExecContext(ctx, `UPDATE outbox_events
        SET status = 'PENDING', available_at = $4, locked_by = '', locked_until = NULL, last_error = $3
        WHERE id = $1 AND status = 'PROCESSING' AND locked_by = $2`,
        strings.TrimSpace(id), strings.TrimSpace(worker), cause, nextAttempt.UTC())
    if err != nil { return err }
    n, err := result.RowsAffected()
    if err != nil { return err }
    if n == 0 { return ErrEventNotFound }
    return nil
}
