package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
	"github.com/mango-prep/mango-prep/internal/service"
	"github.com/mango-prep/mango-prep/internal/websocket"
)

// MockHandler handles mock interview endpoints.
type MockHandler struct {
	mockService *service.MockService
	mockRepo    *repository.MockRepository
	wsHub       *websocket.Hub
}

// NewMockHandler creates a new MockHandler.
func NewMockHandler(mockService *service.MockService, mockRepo *repository.MockRepository, wsHub *websocket.Hub) *MockHandler {
	return &MockHandler{
		mockService: mockService,
		mockRepo:    mockRepo,
		wsHub:       wsHub,
	}
}

// JoinQueue handles POST /api/mock/queue.
func (h *MockHandler) JoinQueue(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	var req model.JoinMockQueueRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	entry, session, err := h.mockService.JoinQueue(r.Context(), userID, &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to join queue: "+err.Error())
		return
	}

	response := map[string]interface{}{
		"queue_entry": entry,
		"matched":     session != nil,
	}
	if session != nil {
		response["session"] = session
	}

	writeJSON(w, http.StatusOK, response)
}

// LeaveQueue handles DELETE /api/mock/queue.
func (h *MockHandler) LeaveQueue(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if err := h.mockService.LeaveQueue(r.Context(), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to leave queue")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// QueueStatus handles GET /api/mock/queue/status.
func (h *MockHandler) QueueStatus(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	entry, err := h.mockService.GetQueueStatus(r.Context(), userID)
	if err != nil {
		if err == repository.ErrNotFound {
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"in_queue": false,
			})
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get queue status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"in_queue":    true,
		"queue_entry": entry,
	})
}

// GetSession handles GET /api/mock/sessions/{id}.
func (h *MockHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session ID")
		return
	}

	session, err := h.mockRepo.GetSession(r.Context(), id)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get session")
		return
	}

	// Get feedback
	feedback, _ := h.mockRepo.GetFeedbackBySession(r.Context(), id)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session":  session,
		"feedback": feedback,
		"clients":  h.wsHub.GetRoomClients(session.RoomCode),
	})
}

// ListSessions handles GET /api/mock/sessions.
func (h *MockHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	page, pageSize := getPagination(r)

	sessions, total, err := h.mockRepo.ListByUser(r.Context(), userID, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sessions")
		return
	}

	totalPages := (total + pageSize - 1) / pageSize
	writeJSON(w, http.StatusOK, model.PaginatedResponse{
		Data:       sessions,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// EndSession handles POST /api/mock/sessions/{id}/end.
func (h *MockHandler) EndSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session ID")
		return
	}

	if err := h.mockService.EndSession(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to end session")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "completed"})
}

// SubmitFeedback handles POST /api/mock/sessions/{id}/feedback.
func (h *MockHandler) SubmitFeedback(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session ID")
		return
	}

	var req model.SubmitMockFeedbackRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.mockService.SubmitFeedback(r.Context(), id, userID, &req); err != nil {
		if err == repository.ErrDuplicate {
			writeError(w, http.StatusConflict, "feedback already submitted")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"status": "submitted"})
}

// WebSocket handles GET /api/ws/mock/{roomCode}.
func (h *MockHandler) WebSocket(w http.ResponseWriter, r *http.Request) {
	roomCode := chi.URLParam(r, "roomCode")
	if roomCode == "" {
		writeError(w, http.StatusBadRequest, "room code is required")
		return
	}

	userID := getUserID(r)
	username := getUsername(r)

	// Verify the room exists and user is part of the session
	session, err := h.mockRepo.GetSessionByRoomCode(r.Context(), roomCode)
	if err != nil {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}

	if session.InterviewerID != userID && session.IntervieweeID != userID {
		writeError(w, http.StatusForbidden, "not part of this session")
		return
	}

	h.wsHub.HandleWebSocket(w, r, roomCode, userID, username)
}
