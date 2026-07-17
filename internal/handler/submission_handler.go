package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
	"github.com/mango-prep/mango-prep/internal/service"
)

// SubmissionHandler handles code submission endpoints.
type SubmissionHandler struct {
	submissionService *service.SubmissionService
	submissionRepo    *repository.SubmissionRepository
}

// NewSubmissionHandler creates a new SubmissionHandler.
func NewSubmissionHandler(submissionService *service.SubmissionService, submissionRepo *repository.SubmissionRepository) *SubmissionHandler {
	return &SubmissionHandler{
		submissionService: submissionService,
		submissionRepo:    submissionRepo,
	}
}

// Submit handles POST /api/submissions.
func (h *SubmissionHandler) Submit(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	var req model.SubmitCodeRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	sub, err := h.submissionService.Submit(r.Context(), userID, &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "submission failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, sub)
}

// RunCode handles POST /api/run — test run without saving.
func (h *SubmissionHandler) RunCode(w http.ResponseWriter, r *http.Request) {
	var req model.RunCodeRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	result, err := h.submissionService.RunCode(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "execution failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GetByID handles GET /api/submissions/{id}.
func (h *SubmissionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid submission ID")
		return
	}

	sub, err := h.submissionRepo.GetByID(r.Context(), id)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "submission not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get submission")
		return
	}

	// Verify ownership
	userID := getUserID(r)
	if sub.UserID != userID {
		writeError(w, http.StatusForbidden, "not your submission")
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

// ListMine handles GET /api/submissions — list user's submissions.
func (h *SubmissionHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	page, pageSize := getPagination(r)

	submissions, total, err := h.submissionRepo.ListByUser(r.Context(), userID, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list submissions")
		return
	}

	totalPages := (total + pageSize - 1) / pageSize
	writeJSON(w, http.StatusOK, model.PaginatedResponse{
		Data:       submissions,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}
