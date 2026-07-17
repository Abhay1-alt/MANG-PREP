package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
)

// MockService handles mock interview matching and session logic.
type MockService struct {
	mockRepo    *repository.MockRepository
	problemRepo *repository.ProblemRepository
	logger      *slog.Logger
}

// NewMockService creates a new MockService.
func NewMockService(mockRepo *repository.MockRepository, problemRepo *repository.ProblemRepository, logger *slog.Logger) *MockService {
	return &MockService{
		mockRepo:    mockRepo,
		problemRepo: problemRepo,
		logger:      logger,
	}
}

// JoinQueue adds a user to the mock interview queue and tries to match.
func (s *MockService) JoinQueue(ctx context.Context, userID uuid.UUID, req *model.JoinMockQueueRequest) (*model.MockQueueEntry, *model.MockSession, error) {
	entry := &model.MockQueueEntry{
		UserID:         userID,
		PreferredRole:  req.PreferredRole,
		DifficultyPref: req.DifficultyPref,
		Topics:         req.Topics,
	}

	if err := s.mockRepo.EnqueueUser(ctx, entry); err != nil {
		return nil, nil, fmt.Errorf("joining queue: %w", err)
	}

	// Try to find a match
	session, err := s.tryMatch(ctx, entry)
	if err != nil {
		s.logger.Error("matching failed", "error", err)
		// Don't fail the enqueue — user stays in queue
		return entry, nil, nil
	}

	return entry, session, nil
}

// LeaveQueue removes a user from the mock queue.
func (s *MockService) LeaveQueue(ctx context.Context, userID uuid.UUID) error {
	return s.mockRepo.DequeueUser(ctx, userID)
}

// GetQueueStatus returns the user's current queue position.
func (s *MockService) GetQueueStatus(ctx context.Context, userID uuid.UUID) (*model.MockQueueEntry, error) {
	return s.mockRepo.GetUserQueueStatus(ctx, userID)
}

// tryMatch attempts to match the new entry with a waiting user.
func (s *MockService) tryMatch(ctx context.Context, newEntry *model.MockQueueEntry) (*model.MockSession, error) {
	entries, err := s.mockRepo.GetWaitingEntries(ctx)
	if err != nil {
		return nil, err
	}

	for _, candidate := range entries {
		// Don't match with self
		if candidate.UserID == newEntry.UserID {
			continue
		}

		// Check role compatibility
		if !rolesCompatible(newEntry.PreferredRole, candidate.PreferredRole) {
			continue
		}

		// Match found — assign roles
		var interviewerID, intervieweeID uuid.UUID
		if newEntry.PreferredRole == model.RoleInterviewer {
			interviewerID = newEntry.UserID
			intervieweeID = candidate.UserID
		} else if candidate.PreferredRole == model.RoleInterviewer {
			interviewerID = candidate.UserID
			intervieweeID = newEntry.UserID
		} else {
			// Both are "any" — randomly assign
			interviewerID = newEntry.UserID
			intervieweeID = candidate.UserID
		}

		// Select a problem based on difficulty preference
		difficulty := newEntry.DifficultyPref
		problems, err := s.problemRepo.GetRandomByDifficulty(ctx, difficulty, 1)
		if err != nil || len(problems) == 0 {
			// Fallback to medium
			problems, err = s.problemRepo.GetRandomByDifficulty(ctx, model.DifficultyMedium, 1)
			if err != nil || len(problems) == 0 {
				return nil, fmt.Errorf("no problems available")
			}
		}

		// Generate unique room code
		roomCode := generateRoomCode()

		session := &model.MockSession{
			InterviewerID: interviewerID,
			IntervieweeID: intervieweeID,
			ProblemID:     problems[0].ID,
			RoomCode:      roomCode,
		}

		if err := s.mockRepo.CreateSession(ctx, session); err != nil {
			return nil, fmt.Errorf("creating session: %w", err)
		}

		// Mark both queue entries as matched
		if err := s.mockRepo.MarkMatched(ctx, []uuid.UUID{newEntry.ID, candidate.ID}); err != nil {
			s.logger.Error("failed to mark matched", "error", err)
		}

		s.logger.Info("match created",
			"room_code", roomCode,
			"interviewer", interviewerID,
			"interviewee", intervieweeID,
		)

		return session, nil
	}

	return nil, nil // No match found
}

// StartSession marks a mock session as active.
func (s *MockService) StartSession(ctx context.Context, sessionID uuid.UUID) error {
	return s.mockRepo.UpdateSessionStatus(ctx, sessionID, model.MockStatusActive)
}

// EndSession marks a mock session as completed.
func (s *MockService) EndSession(ctx context.Context, sessionID uuid.UUID) error {
	return s.mockRepo.UpdateSessionStatus(ctx, sessionID, model.MockStatusCompleted)
}

// SubmitFeedback saves feedback for a mock session.
func (s *MockService) SubmitFeedback(ctx context.Context, sessionID uuid.UUID, fromUserID uuid.UUID, req *model.SubmitMockFeedbackRequest) error {
	session, err := s.mockRepo.GetSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	// Determine the recipient
	var toUserID uuid.UUID
	if fromUserID == session.InterviewerID {
		toUserID = session.IntervieweeID
	} else if fromUserID == session.IntervieweeID {
		toUserID = session.InterviewerID
	} else {
		return fmt.Errorf("user is not part of this session")
	}

	// Validate scores
	if req.CommunicationScore < 1 || req.CommunicationScore > 5 ||
		req.ProblemSolvingScore < 1 || req.ProblemSolvingScore > 5 ||
		req.CodeQualityScore < 1 || req.CodeQualityScore > 5 ||
		req.OverallScore < 1 || req.OverallScore > 5 {
		return fmt.Errorf("scores must be between 1 and 5")
	}

	feedback := &model.MockFeedback{
		SessionID:           sessionID,
		FromUserID:          fromUserID,
		ToUserID:            toUserID,
		CommunicationScore:  req.CommunicationScore,
		ProblemSolvingScore: req.ProblemSolvingScore,
		CodeQualityScore:    req.CodeQualityScore,
		OverallScore:        req.OverallScore,
		Comments:            req.Comments,
	}

	return s.mockRepo.CreateFeedback(ctx, feedback)
}

// rolesCompatible checks if two roles can be matched.
func rolesCompatible(a, b model.PreferredRole) bool {
	if a == model.RoleAny || b == model.RoleAny {
		return true
	}
	return a != b // Interviewer matches with interviewee
}

// generateRoomCode creates a unique 8-character room code.
func generateRoomCode() string {
	bytes := make([]byte, 4)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
