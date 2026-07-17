package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mango-prep/mango-prep/internal/model"
)

// OARepository handles OA session database operations.
type OARepository struct {
	pool *pgxpool.Pool
}

// NewOARepository creates a new OARepository.
func NewOARepository(pool *pgxpool.Pool) *OARepository {
	return &OARepository{pool: pool}
}

// CreateSession creates a new OA session.
func (r *OARepository) CreateSession(ctx context.Context, session *model.OASession) error {
	query := `
		INSERT INTO oa_sessions (id, user_id, title, duration_minutes, problem_ids, status, started_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at`

	session.ID = uuid.New()
	session.Status = model.OAStatusInProgress
	session.StartedAt = time.Now()

	err := r.pool.QueryRow(ctx, query,
		session.ID, session.UserID, session.Title, session.DurationMinutes,
		session.ProblemIDs, session.Status, session.StartedAt,
	).Scan(&session.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating OA session: %w", err)
	}
	return nil
}

// GetSession retrieves an OA session by ID.
func (r *OARepository) GetSession(ctx context.Context, id uuid.UUID) (*model.OASession, error) {
	query := `
		SELECT id, user_id, title, duration_minutes, problem_ids, status, started_at, ended_at, created_at
		FROM oa_sessions WHERE id = $1`

	session := &model.OASession{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&session.ID, &session.UserID, &session.Title, &session.DurationMinutes,
		&session.ProblemIDs, &session.Status, &session.StartedAt,
		&session.EndedAt, &session.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting OA session: %w", err)
	}
	return session, nil
}

// EndSession marks an OA session as completed or expired.
func (r *OARepository) EndSession(ctx context.Context, id uuid.UUID, status model.OASessionStatus) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE oa_sessions SET status = $2, ended_at = $3 WHERE id = $1`,
		id, status, now,
	)
	if err != nil {
		return fmt.Errorf("ending OA session: %w", err)
	}
	return nil
}

// ListByUser retrieves OA sessions for a user.
func (r *OARepository) ListByUser(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]model.OASession, int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM oa_sessions WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting OA sessions: %w", err)
	}

	offset := (page - 1) * pageSize
	query := `
		SELECT id, user_id, title, duration_minutes, problem_ids, status, started_at, ended_at, created_at
		FROM oa_sessions WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing OA sessions: %w", err)
	}
	defer rows.Close()

	var sessions []model.OASession
	for rows.Next() {
		var s model.OASession
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Title, &s.DurationMinutes,
			&s.ProblemIDs, &s.Status, &s.StartedAt, &s.EndedAt, &s.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning OA session: %w", err)
		}
		sessions = append(sessions, s)
	}

	return sessions, total, nil
}

// CreateResult creates an OA result entry.
func (r *OARepository) CreateResult(ctx context.Context, result *model.OAResult) error {
	result.ID = uuid.New()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO oa_results (id, session_id, problem_id, submission_id, score, solved_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		result.ID, result.SessionID, result.ProblemID, result.SubmissionID, result.Score, result.SolvedAt,
	)
	if err != nil {
		return fmt.Errorf("creating OA result: %w", err)
	}
	return nil
}

// UpdateResult updates an OA result with a new submission.
func (r *OARepository) UpdateResult(ctx context.Context, sessionID, problemID uuid.UUID, submissionID uuid.UUID, score int) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE oa_results SET submission_id = $3, score = $4, solved_at = $5
		 WHERE session_id = $1 AND problem_id = $2`,
		sessionID, problemID, submissionID, score, now,
	)
	if err != nil {
		return fmt.Errorf("updating OA result: %w", err)
	}
	return nil
}

// GetResults retrieves all results for an OA session.
func (r *OARepository) GetResults(ctx context.Context, sessionID uuid.UUID) ([]model.OAResult, error) {
	query := `
		SELECT id, session_id, problem_id, submission_id, score, solved_at
		FROM oa_results WHERE session_id = $1`

	rows, err := r.pool.Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("getting OA results: %w", err)
	}
	defer rows.Close()

	var results []model.OAResult
	for rows.Next() {
		var result model.OAResult
		if err := rows.Scan(
			&result.ID, &result.SessionID, &result.ProblemID,
			&result.SubmissionID, &result.Score, &result.SolvedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning OA result: %w", err)
		}
		results = append(results, result)
	}

	return results, nil
}
