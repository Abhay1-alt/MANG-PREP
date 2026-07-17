package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
)

// OAService handles Online Assessment session logic.
type OAService struct {
	oaRepo      *repository.OARepository
	problemRepo *repository.ProblemRepository
}

// NewOAService creates a new OAService.
func NewOAService(oaRepo *repository.OARepository, problemRepo *repository.ProblemRepository) *OAService {
	return &OAService{
		oaRepo:      oaRepo,
		problemRepo: problemRepo,
	}
}

// CreateSession creates a new OA session with randomly selected problems.
func (s *OAService) CreateSession(ctx context.Context, userID uuid.UUID, req *model.CreateOASessionRequest) (*model.OASession, error) {
	// Validate duration
	if req.DurationMinutes < 15 || req.DurationMinutes > 180 {
		return nil, fmt.Errorf("duration must be between 15 and 180 minutes")
	}

	if req.NumProblems < 1 || req.NumProblems > 5 {
		return nil, fmt.Errorf("number of problems must be between 1 and 5")
	}

	// Select random problems of the requested difficulty
	problems, err := s.problemRepo.GetRandomByDifficulty(ctx, req.Difficulty, req.NumProblems)
	if err != nil {
		return nil, fmt.Errorf("selecting problems: %w", err)
	}

	if len(problems) < req.NumProblems {
		return nil, fmt.Errorf("not enough problems available for difficulty %s", req.Difficulty)
	}

	// Build problem ID list
	problemIDs := make([]uuid.UUID, len(problems))
	for i, p := range problems {
		problemIDs[i] = p.ID
	}

	title := req.Title
	if title == "" {
		title = fmt.Sprintf("%s OA Practice (%d min)", string(req.Difficulty), req.DurationMinutes)
	}

	session := &model.OASession{
		UserID:          userID,
		Title:           title,
		DurationMinutes: req.DurationMinutes,
		ProblemIDs:      problemIDs,
	}

	if err := s.oaRepo.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("creating session: %w", err)
	}

	// Create OA result entries for each problem
	for _, pid := range problemIDs {
		result := &model.OAResult{
			SessionID: session.ID,
			ProblemID: pid,
			Score:     0,
		}
		if err := s.oaRepo.CreateResult(ctx, result); err != nil {
			return nil, fmt.Errorf("creating result entry: %w", err)
		}
	}

	return session, nil
}

// GetSession retrieves an OA session and checks for expiry.
func (s *OAService) GetSession(ctx context.Context, sessionID uuid.UUID) (*model.OASession, error) {
	session, err := s.oaRepo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Auto-expire sessions that have exceeded their duration
	if session.Status == model.OAStatusInProgress {
		elapsed := session.StartedAt.Add(
			java_minutesToDuration(session.DurationMinutes),
		)
		if elapsed.Before(now()) {
			_ = s.oaRepo.EndSession(ctx, sessionID, model.OAStatusExpired)
			session.Status = model.OAStatusExpired
		}
	}

	return session, nil
}

// EndSession manually ends an OA session.
func (s *OAService) EndSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) error {
	session, err := s.oaRepo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	if session.UserID != userID {
		return fmt.Errorf("unauthorized")
	}

	if session.Status != model.OAStatusInProgress {
		return fmt.Errorf("session is not in progress")
	}

	return s.oaRepo.EndSession(ctx, sessionID, model.OAStatusCompleted)
}

// RecordSubmission records a submission result in the OA session.
func (s *OAService) RecordSubmission(ctx context.Context, sessionID, problemID, submissionID uuid.UUID, accepted bool) error {
	score := 0
	if accepted {
		score = 100
	}
	return s.oaRepo.UpdateResult(ctx, sessionID, problemID, submissionID, score)
}

// GetResults retrieves all results for an OA session.
func (s *OAService) GetResults(ctx context.Context, sessionID uuid.UUID) ([]model.OAResult, error) {
	return s.oaRepo.GetResults(ctx, sessionID)
}
