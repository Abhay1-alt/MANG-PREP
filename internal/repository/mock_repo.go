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

// MockRepository handles mock interview database operations.
type MockRepository struct {
	pool *pgxpool.Pool
}

// NewMockRepository creates a new MockRepository.
func NewMockRepository(pool *pgxpool.Pool) *MockRepository {
	return &MockRepository{pool: pool}
}

// ---- Queue Operations ----

// EnqueueUser adds a user to the mock interview queue.
func (r *MockRepository) EnqueueUser(ctx context.Context, entry *model.MockQueueEntry) error {
	// Cancel any existing waiting entries for this user
	_, _ = r.pool.Exec(ctx,
		`UPDATE mock_queue SET status = 'cancelled' WHERE user_id = $1 AND status = 'waiting'`,
		entry.UserID,
	)

	entry.ID = uuid.New()
	entry.Status = model.QueueStatusWaiting
	entry.QueuedAt = time.Now()

	query := `
		INSERT INTO mock_queue (id, user_id, preferred_role, difficulty_pref, topics, status, queued_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		entry.ID, entry.UserID, entry.PreferredRole, entry.DifficultyPref,
		entry.Topics, entry.Status, entry.QueuedAt,
	)
	if err != nil {
		return fmt.Errorf("enqueueing user: %w", err)
	}
	return nil
}

// DequeueUser removes a user from the mock queue.
func (r *MockRepository) DequeueUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE mock_queue SET status = 'cancelled' WHERE user_id = $1 AND status = 'waiting'`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("dequeuing user: %w", err)
	}
	return nil
}

// GetWaitingEntries retrieves all waiting queue entries (oldest first).
func (r *MockRepository) GetWaitingEntries(ctx context.Context) ([]model.MockQueueEntry, error) {
	query := `
		SELECT id, user_id, preferred_role, difficulty_pref, topics, status, queued_at, matched_at
		FROM mock_queue WHERE status = 'waiting'
		ORDER BY queued_at ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("getting waiting entries: %w", err)
	}
	defer rows.Close()

	var entries []model.MockQueueEntry
	for rows.Next() {
		var e model.MockQueueEntry
		if err := rows.Scan(
			&e.ID, &e.UserID, &e.PreferredRole, &e.DifficultyPref,
			&e.Topics, &e.Status, &e.QueuedAt, &e.MatchedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning queue entry: %w", err)
		}
		entries = append(entries, e)
	}

	return entries, nil
}

// MarkMatched updates queue entries as matched.
func (r *MockRepository) MarkMatched(ctx context.Context, entryIDs []uuid.UUID) error {
	now := time.Now()
	for _, id := range entryIDs {
		_, err := r.pool.Exec(ctx,
			`UPDATE mock_queue SET status = 'matched', matched_at = $2 WHERE id = $1`,
			id, now,
		)
		if err != nil {
			return fmt.Errorf("marking matched: %w", err)
		}
	}
	return nil
}

// GetUserQueueStatus gets the current queue entry for a user.
func (r *MockRepository) GetUserQueueStatus(ctx context.Context, userID uuid.UUID) (*model.MockQueueEntry, error) {
	query := `
		SELECT id, user_id, preferred_role, difficulty_pref, topics, status, queued_at, matched_at
		FROM mock_queue WHERE user_id = $1 AND status = 'waiting'
		ORDER BY queued_at DESC LIMIT 1`

	entry := &model.MockQueueEntry{}
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&entry.ID, &entry.UserID, &entry.PreferredRole, &entry.DifficultyPref,
		&entry.Topics, &entry.Status, &entry.QueuedAt, &entry.MatchedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting queue status: %w", err)
	}
	return entry, nil
}

// ---- Session Operations ----

// CreateSession creates a new mock interview session.
func (r *MockRepository) CreateSession(ctx context.Context, session *model.MockSession) error {
	session.ID = uuid.New()
	session.Status = model.MockStatusPending
	session.CreatedAt = time.Now()

	query := `
		INSERT INTO mock_sessions (id, interviewer_id, interviewee_id, problem_id, room_code, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		session.ID, session.InterviewerID, session.IntervieweeID,
		session.ProblemID, session.RoomCode, session.Status, session.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("creating mock session: %w", err)
	}
	return nil
}

// GetSession retrieves a mock session by ID.
func (r *MockRepository) GetSession(ctx context.Context, id uuid.UUID) (*model.MockSession, error) {
	query := `
		SELECT id, interviewer_id, interviewee_id, problem_id, room_code, status, scheduled_at, started_at, ended_at, created_at
		FROM mock_sessions WHERE id = $1`

	session := &model.MockSession{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&session.ID, &session.InterviewerID, &session.IntervieweeID,
		&session.ProblemID, &session.RoomCode, &session.Status,
		&session.ScheduledAt, &session.StartedAt, &session.EndedAt, &session.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting mock session: %w", err)
	}
	return session, nil
}

// GetSessionByRoomCode retrieves a mock session by room code.
func (r *MockRepository) GetSessionByRoomCode(ctx context.Context, roomCode string) (*model.MockSession, error) {
	query := `
		SELECT id, interviewer_id, interviewee_id, problem_id, room_code, status, scheduled_at, started_at, ended_at, created_at
		FROM mock_sessions WHERE room_code = $1`

	session := &model.MockSession{}
	err := r.pool.QueryRow(ctx, query, roomCode).Scan(
		&session.ID, &session.InterviewerID, &session.IntervieweeID,
		&session.ProblemID, &session.RoomCode, &session.Status,
		&session.ScheduledAt, &session.StartedAt, &session.EndedAt, &session.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting mock session by room code: %w", err)
	}
	return session, nil
}

// UpdateSessionStatus updates the status of a mock session.
func (r *MockRepository) UpdateSessionStatus(ctx context.Context, id uuid.UUID, status model.MockSessionStatus) error {
	now := time.Now()
	var query string
	switch status {
	case model.MockStatusActive:
		query = `UPDATE mock_sessions SET status = $2, started_at = $3 WHERE id = $1`
	case model.MockStatusCompleted, model.MockStatusCancelled:
		query = `UPDATE mock_sessions SET status = $2, ended_at = $3 WHERE id = $1`
	default:
		query = `UPDATE mock_sessions SET status = $2 WHERE id = $1`
		_, err := r.pool.Exec(ctx, query, id, status)
		return err
	}

	_, err := r.pool.Exec(ctx, query, id, status, now)
	if err != nil {
		return fmt.Errorf("updating mock session status: %w", err)
	}
	return nil
}

// ListByUser retrieves mock sessions for a user.
func (r *MockRepository) ListByUser(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]model.MockSession, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM mock_sessions WHERE interviewer_id = $1 OR interviewee_id = $1`,
		userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting mock sessions: %w", err)
	}

	offset := (page - 1) * pageSize
	query := `
		SELECT id, interviewer_id, interviewee_id, problem_id, room_code, status, scheduled_at, started_at, ended_at, created_at
		FROM mock_sessions WHERE interviewer_id = $1 OR interviewee_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing mock sessions: %w", err)
	}
	defer rows.Close()

	var sessions []model.MockSession
	for rows.Next() {
		var s model.MockSession
		if err := rows.Scan(
			&s.ID, &s.InterviewerID, &s.IntervieweeID,
			&s.ProblemID, &s.RoomCode, &s.Status,
			&s.ScheduledAt, &s.StartedAt, &s.EndedAt, &s.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning mock session: %w", err)
		}
		sessions = append(sessions, s)
	}

	return sessions, total, nil
}

// ---- Feedback Operations ----

// CreateFeedback saves mock interview feedback.
func (r *MockRepository) CreateFeedback(ctx context.Context, feedback *model.MockFeedback) error {
	feedback.ID = uuid.New()
	feedback.CreatedAt = time.Now()

	query := `
		INSERT INTO mock_feedback (id, session_id, from_user_id, to_user_id, communication_score, problem_solving_score, code_quality_score, overall_score, comments, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.pool.Exec(ctx, query,
		feedback.ID, feedback.SessionID, feedback.FromUserID, feedback.ToUserID,
		feedback.CommunicationScore, feedback.ProblemSolvingScore,
		feedback.CodeQualityScore, feedback.OverallScore, feedback.Comments, feedback.CreatedAt,
	)
	if err != nil {
		if isDuplicateError(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("creating feedback: %w", err)
	}
	return nil
}

// GetFeedbackBySession retrieves all feedback for a mock session.
func (r *MockRepository) GetFeedbackBySession(ctx context.Context, sessionID uuid.UUID) ([]model.MockFeedback, error) {
	query := `
		SELECT id, session_id, from_user_id, to_user_id, communication_score, problem_solving_score, code_quality_score, overall_score, comments, created_at
		FROM mock_feedback WHERE session_id = $1`

	rows, err := r.pool.Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("getting feedback: %w", err)
	}
	defer rows.Close()

	var feedbacks []model.MockFeedback
	for rows.Next() {
		var f model.MockFeedback
		if err := rows.Scan(
			&f.ID, &f.SessionID, &f.FromUserID, &f.ToUserID,
			&f.CommunicationScore, &f.ProblemSolvingScore,
			&f.CodeQualityScore, &f.OverallScore, &f.Comments, &f.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning feedback: %w", err)
		}
		feedbacks = append(feedbacks, f)
	}

	return feedbacks, nil
}

// GetFeedbackForUser retrieves all feedback received by a user.
func (r *MockRepository) GetFeedbackForUser(ctx context.Context, userID uuid.UUID) ([]model.MockFeedback, error) {
	query := `
		SELECT id, session_id, from_user_id, to_user_id, communication_score, problem_solving_score, code_quality_score, overall_score, comments, created_at
		FROM mock_feedback WHERE to_user_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user feedback: %w", err)
	}
	defer rows.Close()

	var feedbacks []model.MockFeedback
	for rows.Next() {
		var f model.MockFeedback
		if err := rows.Scan(
			&f.ID, &f.SessionID, &f.FromUserID, &f.ToUserID,
			&f.CommunicationScore, &f.ProblemSolvingScore,
			&f.CodeQualityScore, &f.OverallScore, &f.Comments, &f.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning feedback: %w", err)
		}
		feedbacks = append(feedbacks, f)
	}

	return feedbacks, nil
}
