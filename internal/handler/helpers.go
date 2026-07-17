// Package handler provides HTTP request handlers for the Mango Prep API.
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/mango-prep/mango-prep/internal/model"
)

// JSON helper to write a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, model.ErrorResponse{Error: http.StatusText(status), Message: message})
}

// readJSON decodes the request body into the target.
func readJSON(r *http.Request, target interface{}) error {
	return json.NewDecoder(r.Body).Decode(target)
}

// getPagination extracts pagination params from query string.
func getPagination(r *http.Request) (page, pageSize int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return
}
