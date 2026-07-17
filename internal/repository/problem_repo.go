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

// ProblemRepository handles problem database operations.
type ProblemRepository struct {
	pool *pgxpool.Pool
}

// NewProblemRepository creates a new ProblemRepository.
func NewProblemRepository(pool *pgxpool.Pool) *ProblemRepository {
	return &ProblemRepository{pool: pool}
}

// Create inserts a new problem.
func (r *ProblemRepository) Create(ctx context.Context, problem *model.Problem) error {
	starterCodeJSON, err := json.Marshal(problem.StarterCode)
	if err != nil {
		return fmt.Errorf("marshaling starter code: %w", err)
	}

	query := `
		INSERT INTO problems (id, title, slug, description, difficulty, tags, constraints, starter_code, editorial, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at`

	problem.ID = uuid.New()
	err = r.pool.QueryRow(ctx, query,
		problem.ID, problem.Title, problem.Slug, problem.Description,
		problem.Difficulty, problem.Tags, problem.Constraints,
		starterCodeJSON, problem.Editorial, problem.CreatedBy,
	).Scan(&problem.CreatedAt)

	if err != nil {
		if isDuplicateError(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("creating problem: %w", err)
	}
	return nil
}

// GetBySlug retrieves a problem by its URL slug.
func (r *ProblemRepository) GetBySlug(ctx context.Context, slug string) (*model.Problem, error) {
	query := `
		SELECT id, title, slug, description, difficulty, tags, constraints, starter_code, editorial, created_by, created_at
		FROM problems WHERE slug = $1`

	problem := &model.Problem{}
	var starterCodeJSON []byte
	err := r.pool.QueryRow(ctx, query, slug).Scan(
		&problem.ID, &problem.Title, &problem.Slug, &problem.Description,
		&problem.Difficulty, &problem.Tags, &problem.Constraints,
		&starterCodeJSON, &problem.Editorial, &problem.CreatedBy, &problem.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting problem by slug: %w", err)
	}

	if err := json.Unmarshal(starterCodeJSON, &problem.StarterCode); err != nil {
		problem.StarterCode = make(map[model.Language]string)
	}

	return problem, nil
}

// GetByID retrieves a problem by ID.
func (r *ProblemRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Problem, error) {
	query := `
		SELECT id, title, slug, description, difficulty, tags, constraints, starter_code, editorial, created_by, created_at
		FROM problems WHERE id = $1`

	problem := &model.Problem{}
	var starterCodeJSON []byte
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&problem.ID, &problem.Title, &problem.Slug, &problem.Description,
		&problem.Difficulty, &problem.Tags, &problem.Constraints,
		&starterCodeJSON, &problem.Editorial, &problem.CreatedBy, &problem.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting problem by id: %w", err)
	}

	if err := json.Unmarshal(starterCodeJSON, &problem.StarterCode); err != nil {
		problem.StarterCode = make(map[model.Language]string)
	}

	return problem, nil
}

// List retrieves problems with filtering and pagination.
func (r *ProblemRepository) List(ctx context.Context, difficulty string, tag string, search string, page, pageSize int) ([]model.Problem, int, error) {
	// Build dynamic query
	baseQuery := `FROM problems WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if difficulty != "" {
		baseQuery += fmt.Sprintf(` AND difficulty = $%d`, argIdx)
		args = append(args, difficulty)
		argIdx++
	}
	if tag != "" {
		baseQuery += fmt.Sprintf(` AND $%d = ANY(tags)`, argIdx)
		args = append(args, tag)
		argIdx++
	}
	if search != "" {
		baseQuery += fmt.Sprintf(` AND (title ILIKE $%d OR description ILIKE $%d)`, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	// Count total
	var total int
	countQuery := `SELECT COUNT(*) ` + baseQuery
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting problems: %w", err)
	}

	// Fetch page
	offset := (page - 1) * pageSize
	listQuery := `SELECT id, title, slug, description, difficulty, tags, constraints, starter_code, editorial, created_by, created_at ` +
		baseQuery + fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing problems: %w", err)
	}
	defer rows.Close()

	var problems []model.Problem
	for rows.Next() {
		var p model.Problem
		var starterCodeJSON []byte
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.Description,
			&p.Difficulty, &p.Tags, &p.Constraints,
			&starterCodeJSON, &p.Editorial, &p.CreatedBy, &p.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning problem: %w", err)
		}
		if err := json.Unmarshal(starterCodeJSON, &p.StarterCode); err != nil {
			p.StarterCode = make(map[model.Language]string)
		}
		problems = append(problems, p)
	}

	return problems, total, nil
}

// GetRandomByDifficulty retrieves N random problems of a given difficulty.
func (r *ProblemRepository) GetRandomByDifficulty(ctx context.Context, difficulty model.Difficulty, count int) ([]model.Problem, error) {
	query := `
		SELECT id, title, slug, description, difficulty, tags, constraints, starter_code, editorial, created_by, created_at
		FROM problems WHERE difficulty = $1
		ORDER BY RANDOM() LIMIT $2`

	rows, err := r.pool.Query(ctx, query, difficulty, count)
	if err != nil {
		return nil, fmt.Errorf("getting random problems: %w", err)
	}
	defer rows.Close()

	var problems []model.Problem
	for rows.Next() {
		var p model.Problem
		var starterCodeJSON []byte
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.Description,
			&p.Difficulty, &p.Tags, &p.Constraints,
			&starterCodeJSON, &p.Editorial, &p.CreatedBy, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning problem: %w", err)
		}
		if err := json.Unmarshal(starterCodeJSON, &p.StarterCode); err != nil {
			p.StarterCode = make(map[model.Language]string)
		}
		problems = append(problems, p)
	}

	return problems, nil
}

// TestCaseRepository handles test case database operations.
type TestCaseRepository struct {
	pool *pgxpool.Pool
}

// NewTestCaseRepository creates a new TestCaseRepository.
func NewTestCaseRepository(pool *pgxpool.Pool) *TestCaseRepository {
	return &TestCaseRepository{pool: pool}
}

// GetByProblemID retrieves all test cases for a problem.
func (r *TestCaseRepository) GetByProblemID(ctx context.Context, problemID uuid.UUID, includeHidden bool) ([]model.TestCase, error) {
	query := `
		SELECT id, problem_id, input, expected_output, is_hidden, order_index
		FROM test_cases WHERE problem_id = $1`
	if !includeHidden {
		query += ` AND is_hidden = false`
	}
	query += ` ORDER BY order_index`

	rows, err := r.pool.Query(ctx, query, problemID)
	if err != nil {
		return nil, fmt.Errorf("getting test cases: %w", err)
	}
	defer rows.Close()

	var testCases []model.TestCase
	for rows.Next() {
		var tc model.TestCase
		if err := rows.Scan(&tc.ID, &tc.ProblemID, &tc.Input, &tc.ExpectedOutput, &tc.IsHidden, &tc.OrderIndex); err != nil {
			return nil, fmt.Errorf("scanning test case: %w", err)
		}
		testCases = append(testCases, tc)
	}

	return testCases, nil
}

// CreateBatch inserts multiple test cases for a problem.
func (r *TestCaseRepository) CreateBatch(ctx context.Context, testCases []model.TestCase) error {
	for i := range testCases {
		testCases[i].ID = uuid.New()
		_, err := r.pool.Exec(ctx,
			`INSERT INTO test_cases (id, problem_id, input, expected_output, is_hidden, order_index)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			testCases[i].ID, testCases[i].ProblemID, testCases[i].Input,
			testCases[i].ExpectedOutput, testCases[i].IsHidden, testCases[i].OrderIndex,
		)
		if err != nil {
			return fmt.Errorf("creating test case %d: %w", i, err)
		}
	}
	return nil
}
