// Package model defines the domain types for the Mango Prep platform.
package model

import (
	"time"

	"github.com/google/uuid"
)

// Difficulty represents problem difficulty levels.
type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

// SubmissionStatus represents the result of a code submission.
type SubmissionStatus string

const (
	StatusPending          SubmissionStatus = "pending"
	StatusRunning          SubmissionStatus = "running"
	StatusAccepted         SubmissionStatus = "accepted"
	StatusWrongAnswer      SubmissionStatus = "wrong_answer"
	StatusRuntimeError     SubmissionStatus = "runtime_error"
	StatusTimeLimitExceeded SubmissionStatus = "time_limit_exceeded"
	StatusMemoryLimitExceeded SubmissionStatus = "memory_limit_exceeded"
	StatusCompilationError SubmissionStatus = "compilation_error"
)

// OASessionStatus represents the state of an OA session.
type OASessionStatus string

const (
	OAStatusInProgress OASessionStatus = "in_progress"
	OAStatusCompleted  OASessionStatus = "completed"
	OAStatusExpired    OASessionStatus = "expired"
)

// MockSessionStatus represents the state of a mock interview session.
type MockSessionStatus string

const (
	MockStatusPending    MockSessionStatus = "pending"
	MockStatusActive     MockSessionStatus = "active"
	MockStatusCompleted  MockSessionStatus = "completed"
	MockStatusCancelled  MockSessionStatus = "cancelled"
)

// MockQueueStatus represents the state of a match queue entry.
type MockQueueStatus string

const (
	QueueStatusWaiting  MockQueueStatus = "waiting"
	QueueStatusMatched  MockQueueStatus = "matched"
	QueueStatusExpired  MockQueueStatus = "expired"
	QueueStatusCancelled MockQueueStatus = "cancelled"
)

// PreferredRole for mock interviews.
type PreferredRole string

const (
	RoleInterviewer  PreferredRole = "interviewer"
	RoleInterviewee  PreferredRole = "interviewee"
	RoleAny          PreferredRole = "any"
)

// Language represents a supported programming language.
type Language string

const (
	LangPython     Language = "python"
	LangJavaScript Language = "javascript"
	LangGo         Language = "go"
	LangCpp        Language = "cpp"
	LangJava       Language = "java"
)

// User represents a registered user.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	DisplayName  string    `json:"display_name"`
	AvatarURL    string    `json:"avatar_url,omitempty"`
	Bio          string    `json:"bio,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UserStats holds aggregated user statistics.
type UserStats struct {
	TotalSubmissions  int     `json:"total_submissions"`
	AcceptedCount     int     `json:"accepted_count"`
	EasyCount         int     `json:"easy_solved"`
	MediumCount       int     `json:"medium_solved"`
	HardCount         int     `json:"hard_solved"`
	MockSessionsCount int     `json:"mock_sessions_count"`
	AvgMockRating     float64 `json:"avg_mock_rating"`
}

// Problem represents a coding problem.
type Problem struct {
	ID          uuid.UUID         `json:"id"`
	Title       string            `json:"title"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	Difficulty  Difficulty        `json:"difficulty"`
	Tags        []string          `json:"tags"`
	Constraints string            `json:"constraints"`
	StarterCode map[Language]string `json:"starter_code"`
	Editorial   string            `json:"editorial,omitempty"`
	CreatedBy   uuid.UUID         `json:"created_by"`
	CreatedAt   time.Time         `json:"created_at"`
}

// TestCase represents a test case for a problem.
type TestCase struct {
	ID             uuid.UUID `json:"id"`
	ProblemID      uuid.UUID `json:"problem_id"`
	Input          string    `json:"input"`
	ExpectedOutput string    `json:"expected_output"`
	IsHidden       bool      `json:"is_hidden"`
	OrderIndex     int       `json:"order_index"`
}

// Submission represents a user's code submission.
type Submission struct {
	ID          uuid.UUID        `json:"id"`
	UserID      uuid.UUID        `json:"user_id"`
	ProblemID   uuid.UUID        `json:"problem_id"`
	Language    Language         `json:"language"`
	Code        string           `json:"code"`
	Status      SubmissionStatus `json:"status"`
	RuntimeMS   *int             `json:"runtime_ms,omitempty"`
	MemoryKB    *int             `json:"memory_kb,omitempty"`
	Stdout      string           `json:"stdout,omitempty"`
	Stderr      string           `json:"stderr,omitempty"`
	TestResults []TestResult     `json:"test_results,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
}

// TestResult represents the result of running code against a single test case.
type TestResult struct {
	TestCaseID uuid.UUID `json:"test_case_id"`
	Passed     bool      `json:"passed"`
	Input      string    `json:"input"`
	Expected   string    `json:"expected"`
	Actual     string    `json:"actual"`
	RuntimeMS  int       `json:"runtime_ms"`
}

// OASession represents a timed online assessment session.
type OASession struct {
	ID              uuid.UUID       `json:"id"`
	UserID          uuid.UUID       `json:"user_id"`
	Title           string          `json:"title"`
	DurationMinutes int             `json:"duration_minutes"`
	ProblemIDs      []uuid.UUID     `json:"problem_ids"`
	Status          OASessionStatus `json:"status"`
	StartedAt       time.Time       `json:"started_at"`
	EndedAt         *time.Time      `json:"ended_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// OAResult represents the result for one problem in an OA session.
type OAResult struct {
	ID           uuid.UUID  `json:"id"`
	SessionID    uuid.UUID  `json:"session_id"`
	ProblemID    uuid.UUID  `json:"problem_id"`
	SubmissionID *uuid.UUID `json:"submission_id,omitempty"`
	Score        int        `json:"score"`
	SolvedAt     *time.Time `json:"solved_at,omitempty"`
}

// MockQueueEntry represents a user waiting for a mock interview match.
type MockQueueEntry struct {
	ID             uuid.UUID       `json:"id"`
	UserID         uuid.UUID       `json:"user_id"`
	PreferredRole  PreferredRole   `json:"preferred_role"`
	DifficultyPref Difficulty      `json:"difficulty_pref"`
	Topics         []string        `json:"topics"`
	Status         MockQueueStatus `json:"status"`
	QueuedAt       time.Time       `json:"queued_at"`
	MatchedAt      *time.Time      `json:"matched_at,omitempty"`
}

// MockSession represents a mock interview session between two users.
type MockSession struct {
	ID             uuid.UUID         `json:"id"`
	InterviewerID  uuid.UUID         `json:"interviewer_id"`
	IntervieweeID  uuid.UUID         `json:"interviewee_id"`
	ProblemID      uuid.UUID         `json:"problem_id"`
	RoomCode       string            `json:"room_code"`
	Status         MockSessionStatus `json:"status"`
	ScheduledAt    *time.Time        `json:"scheduled_at,omitempty"`
	StartedAt      *time.Time        `json:"started_at,omitempty"`
	EndedAt        *time.Time        `json:"ended_at,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}

// MockFeedback represents feedback given after a mock interview.
type MockFeedback struct {
	ID                  uuid.UUID `json:"id"`
	SessionID           uuid.UUID `json:"session_id"`
	FromUserID          uuid.UUID `json:"from_user_id"`
	ToUserID            uuid.UUID `json:"to_user_id"`
	CommunicationScore  int       `json:"communication_score"`
	ProblemSolvingScore int       `json:"problem_solving_score"`
	CodeQualityScore    int       `json:"code_quality_score"`
	OverallScore        int       `json:"overall_score"`
	Comments            string    `json:"comments"`
	CreatedAt           time.Time `json:"created_at"`
}
