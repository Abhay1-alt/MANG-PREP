package model

import "github.com/google/uuid"

// ---- Auth DTOs ----

// RegisterRequest is the payload for user registration.
type RegisterRequest struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// LoginRequest is the payload for user login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RefreshRequest is the payload for token refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// ---- User DTOs ----

// UpdateProfileRequest is the payload for updating user profile.
type UpdateProfileRequest struct {
	DisplayName string `json:"display_name"`
	Bio         string `json:"bio"`
	AvatarURL   string `json:"avatar_url"`
}

// ---- Submission DTOs ----

// SubmitCodeRequest is the payload for submitting code.
type SubmitCodeRequest struct {
	ProblemID uuid.UUID `json:"problem_id"`
	Language  Language  `json:"language"`
	Code      string    `json:"code"`
}

// RunCodeRequest is the payload for running code without submitting (test run).
type RunCodeRequest struct {
	Language Language `json:"language"`
	Code     string   `json:"code"`
	Stdin    string   `json:"stdin"`
}

// RunCodeResponse is the result of a test run.
type RunCodeResponse struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	RuntimeMS int    `json:"runtime_ms"`
	MemoryKB  int    `json:"memory_kb"`
}

// ---- OA DTOs ----

// CreateOASessionRequest is the payload for creating an OA session.
type CreateOASessionRequest struct {
	Title           string     `json:"title"`
	DurationMinutes int        `json:"duration_minutes"`
	Difficulty      Difficulty `json:"difficulty"`
	NumProblems     int        `json:"num_problems"`
}

// ---- Mock DTOs ----

// JoinMockQueueRequest is the payload for joining the mock match queue.
type JoinMockQueueRequest struct {
	PreferredRole  PreferredRole `json:"preferred_role"`
	DifficultyPref Difficulty    `json:"difficulty_pref"`
	Topics         []string      `json:"topics"`
}

// SubmitMockFeedbackRequest is the payload for submitting mock interview feedback.
type SubmitMockFeedbackRequest struct {
	CommunicationScore  int    `json:"communication_score"`
	ProblemSolvingScore int    `json:"problem_solving_score"`
	CodeQualityScore    int    `json:"code_quality_score"`
	OverallScore        int    `json:"overall_score"`
	Comments            string `json:"comments"`
}

// ---- Common DTOs ----

// PaginationParams holds pagination parameters.
type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// PaginatedResponse wraps a list response with pagination metadata.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// ErrorResponse is the standard API error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// HealthResponse is returned by the health check endpoint.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}
