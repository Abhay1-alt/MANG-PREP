package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
)

// ProblemHandler handles problem CRUD endpoints.
type ProblemHandler struct {
	problemRepo  *repository.ProblemRepository
	testCaseRepo *repository.TestCaseRepository
}

// NewProblemHandler creates a new ProblemHandler.
func NewProblemHandler(problemRepo *repository.ProblemRepository, testCaseRepo *repository.TestCaseRepository) *ProblemHandler {
	return &ProblemHandler{
		problemRepo:  problemRepo,
		testCaseRepo: testCaseRepo,
	}
}

// List handles GET /api/problems.
func (h *ProblemHandler) List(w http.ResponseWriter, r *http.Request) {
	page, pageSize := getPagination(r)
	difficulty := r.URL.Query().Get("difficulty")
	tag := r.URL.Query().Get("tag")
	search := r.URL.Query().Get("search")

	problems, total, err := h.problemRepo.List(r.Context(), difficulty, tag, search, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list problems")
		return
	}

	totalPages := (total + pageSize - 1) / pageSize
	writeJSON(w, http.StatusOK, model.PaginatedResponse{
		Data:       problems,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GetBySlug handles GET /api/problems/{slug}.
func (h *ProblemHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		writeError(w, http.StatusBadRequest, "slug is required")
		return
	}

	problem, err := h.problemRepo.GetBySlug(r.Context(), slug)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "problem not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get problem")
		return
	}

	// Get visible test cases
	testCases, err := h.testCaseRepo.GetByProblemID(r.Context(), problem.ID, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get test cases")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"problem":    problem,
		"test_cases": testCases,
	})
}
