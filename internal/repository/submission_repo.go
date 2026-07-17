package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mango-prep/mango-prep/internal/model"
)

// SubmissionRepository handles submission database operations.
type SubmissionRepository struct {
	pool *pgxpool.Pool
}

// NewSubmissionRepository creates a new SubmissionRepository.
func NewSubmissionRepository(pool *pgxpool.Pool) *SubmissionRepository {
	return &SubmissionRepository{pool: pool}
}

// Create inserts a new submission.
func (r *SubmissionRepository) Create(ctx context.Context, sub *model.Submission) error {
	testResultsJSON, err := json.Marshal(sub.TestResults)
	if err != nil {
		testResultsJSON = []byte("[]")
	}

	query := `
		INSERT INTO submissions (id, user_id, problem_id, language, code, status, test_results)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at`

	sub.ID = uuid.New()
	err = r.pool.QueryRow(ctx, query,
		sub.ID, sub.UserID, sub.ProblemID, sub.Language, sub.Code, sub.Status, testResultsJSON,
	).Scan(&sub.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating submission: %w", err)
	}
	return nil
}

// UpdateResult updates the submission with execution results.
func (r *SubmissionRepository) UpdateResult(ctx context.Context, id uuid.UUID, status model.SubmissionStatus, runtimeMS, memoryKB *int, stdout, stderr string, testResults []model.TestResult) error {
	testResultsJSON, err := json.Marshal(testResults)
	if err != nil {
		testResultsJSON = []byte("[]")
	}

	query := `
		UPDATE submissions
		SET status = $2, runtime_ms = $3, memory_kb = $4, stdout = $5, stderr = $6, test_results = $7
		WHERE id = $1`

	_, err = r.pool.Exec(ctx, query, id, status, runtimeMS, memoryKB, stdout, stderr, testResultsJSON)
	if err != nil {
		return fmt.Errorf("updating submission result: %w", err)
	}
	return nil
}

// GetByID retrieves a submission by ID.
func (r *SubmissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Submission, error) {
	query := `
		SELECT id, user_id, problem_id, language, code, status, runtime_ms, memory_kb, stdout, stderr, test_results, created_at
		FROM submissions WHERE id = $1`

	sub := &model.Submission{}
	var testResultsJSON []byte
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&sub.ID, &sub.UserID, &sub.ProblemID, &sub.Language, &sub.Code,
		&sub.Status, &sub.RuntimeMS, &sub.MemoryKB, &sub.Stdout, &sub.Stderr,
		&testResultsJSON, &sub.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting submission: %w", err)
	}

	if err := json.Unmarshal(testResultsJSON, &sub.TestResults); err != nil {
		sub.TestResults = []model.TestResult{}
	}

	return sub, nil
}

// ListByUser retrieves submissions for a user with pagination.
func (r *SubmissionRepository) ListByUser(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]model.Submission, int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM submissions WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting submissions: %w", err)
	}

	offset := (page - 1) * pageSize
	query := `
		SELECT id, user_id, problem_id, language, code, status, runtime_ms, memory_kb, stdout, stderr, test_results, created_at
		FROM submissions WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing submissions: %w", err)
	}
	defer rows.Close()

	var submissions []model.Submission
	for rows.Next() {
		var sub model.Submission
		var testResultsJSON []byte
		if err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.ProblemID, &sub.Language, &sub.Code,
			&sub.Status, &sub.RuntimeMS, &sub.MemoryKB, &sub.Stdout, &sub.Stderr,
			&testResultsJSON, &sub.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning submission: %w", err)
		}
		if err := json.Unmarshal(testResultsJSON, &sub.TestResults); err != nil {
			sub.TestResults = []model.TestResult{}
		}
		submissions = append(submissions, sub)
	}

	return submissions, total, nil
}

// ListByProblem retrieves submissions for a problem by a specific user.
func (r *SubmissionRepository) ListByProblem(ctx context.Context, userID, problemID uuid.UUID) ([]model.Submission, error) {
	query := `
		SELECT id, user_id, problem_id, language, code, status, runtime_ms, memory_kb, stdout, stderr, test_results, created_at
		FROM submissions WHERE user_id = $1 AND problem_id = $2
		ORDER BY created_at DESC
		LIMIT 20`

	rows, err := r.pool.Query(ctx, query, userID, problemID)
	if err != nil {
		return nil, fmt.Errorf("listing submissions by problem: %w", err)
	}
	defer rows.Close()

	var submissions []model.Submission
	for rows.Next() {
		var sub model.Submission
		var testResultsJSON []byte
		if err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.ProblemID, &sub.Language, &sub.Code,
			&sub.Status, &sub.RuntimeMS, &sub.MemoryKB, &sub.Stdout, &sub.Stderr,
			&testResultsJSON, &sub.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning submission: %w", err)
		}
		if err := json.Unmarshal(testResultsJSON, &sub.TestResults); err != nil {
			sub.TestResults = []model.TestResult{}
		}
		submissions = append(submissions, sub)
	}

	return submissions, nil
}
