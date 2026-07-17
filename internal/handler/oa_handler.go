package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
	"github.com/mango-prep/mango-prep/internal/service"
)

// OAHandler handles Online Assessment session endpoints.
type OAHandler struct {
	oaService *service.OAService
	oaRepo    *repository.OARepository
}

// NewOAHandler creates a new OAHandler.
func NewOAHandler(oaService *service.OAService, oaRepo *repository.OARepository) *OAHandler {
	return &OAHandler{
		oaService: oaService,
		oaRepo:    oaRepo,
	}
}

// CreateSession handles POST /api/oa/sessions.
func (h *OAHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	var req model.CreateOASessionRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := h.oaService.CreateSession(r.Context(), userID, &req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, session)
}

// GetSession handles GET /api/oa/sessions/{id}.
func (h *OAHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session ID")
		return
	}

	session, err := h.oaService.GetSession(r.Context(), id)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get session")
		return
	}

	// Get results
	results, err := h.oaService.GetResults(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get results")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session": session,
		"results": results,
	})
}

// EndSession handles POST /api/oa/sessions/{id}/end.
func (h *OAHandler) EndSession(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session ID")
		return
	}

	if err := h.oaService.EndSession(r.Context(), id, userID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "completed"})
}

// ListSessions handles GET /api/oa/sessions.
func (h *OAHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	page, pageSize := getPagination(r)

	sessions, total, err := h.oaRepo.ListByUser(r.Context(), userID, page, pageSize)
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
