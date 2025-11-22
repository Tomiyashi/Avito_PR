package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"my-pvz-service/internal/models"
	"my-pvz-service/internal/repository"
	"my-pvz-service/internal/services"
)

type PRHandler struct {
	service *services.PRService
}

func NewPRHandler(service *services.PRService) *PRHandler {
	return &PRHandler{service: service}
}

type createPRRequest struct {
	Title    string `json:"title"`
	AuthorID int64  `json:"authorId"`
}

type prResponse struct {
	ID        int64           `json:"id"`
	Title     string          `json:"title"`
	Status    models.PRStatus `json:"status"`
	Author    userResponse    `json:"author"`
	Reviewers []userResponse  `json:"reviewers"`
	CreatedAt string          `json:"createdAt"`
}

func (h *PRHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createPRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.AuthorID <= 0 {
		writeError(w, http.StatusBadRequest, "authorId is required")
		return
	}
	pr, err := h.service.CreatePR(r.Context(), title, req.AuthorID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			writeError(w, http.StatusNotFound, "author not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create pull request")
		return
	}

	writeJSON(w, http.StatusCreated, mapPRResponse(pr))
}

func (h *PRHandler) Get(w http.ResponseWriter, r *http.Request) {
	prID, ok := parseID(mux.Vars(r)["prId"])
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid pull request id")
		return
	}

	pr, err := h.service.GetPR(r.Context(), prID)
	if err != nil {
		if err == repository.ErrPullRequestNotFound {
			writeError(w, http.StatusNotFound, "pull request not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load pull request")
		return
	}

	writeJSON(w, http.StatusOK, mapPRResponse(pr))
}

func (h *PRHandler) Reassign(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prID, err := strconv.ParseInt(vars["prId"], 10, 64)
	if err != nil || prID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid pull request id")
		return
	}

	reviewerIDStr := vars["reviewerId"]
	reviewerID, err := strconv.ParseInt(reviewerIDStr, 10, 64)
	if err != nil || reviewerID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid reviewer id")
		return
	}

	pr, err := h.service.ReassignReviewer(r.Context(), prID, reviewerID)
	if err != nil {
		if err == repository.ErrPullRequestNotFound {
			writeError(w, http.StatusNotFound, "pull request not found")
			return
		}
		if err == repository.ErrPullRequestNotOpen {
			writeError(w, http.StatusConflict, "pull request already merged")
			return
		}
		if err == repository.ErrReviewerNotAssigned {
			writeError(w, http.StatusBadRequest, "reviewer is not assigned to pull request")
			return
		}
		if err == services.ErrNoReplacement {
			writeError(w, http.StatusConflict, "no replacement available in reviewer team")
			return
		}
		if err == repository.ErrUserNotFound {
			writeError(w, http.StatusNotFound, "reviewer not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to reassign reviewer")
		return
	}

	writeJSON(w, http.StatusOK, mapPRResponse(pr))
}

func (h *PRHandler) Merge(w http.ResponseWriter, r *http.Request) {
	prID, ok := parseID(mux.Vars(r)["prId"])
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid pull request id")
		return
	}

	pr, err := h.service.MergePR(r.Context(), prID)
	if err != nil {
		if err == repository.ErrPullRequestNotFound {
			writeError(w, http.StatusNotFound, "pull request not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to merge pull request")
		return
	}

	writeJSON(w, http.StatusOK, mapPRResponse(pr))
}
func (h *PRHandler) ListAssignedToUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseID(mux.Vars(r)["userId"])
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	prs, err := h.service.ListAssignedPRs(r.Context(), userID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load pull requests")
		return
	}
	response := make([]prResponse, 0, len(prs))
	for _, pr := range prs {
		response = append(response, prResponse{
			ID:        pr.ID,
			Title:     pr.Title,
			Status:    pr.Status,
			Author:    userResponse{ID: pr.AuthorID},
			Reviewers: nil,
			CreatedAt: pr.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"items": response,
		"total": len(response),
	})
}

func mapPRResponse(details *models.PullRequestDetails) prResponse {
	reviewers := make([]userResponse, 0, len(details.Reviewers))
	for _, reviewer := range details.Reviewers {
		reviewers = append(reviewers, userResponse{
			ID:       reviewer.ID,
			Name:     reviewer.Name,
			TeamID:   reviewer.TeamID,
			IsActive: reviewer.IsActive,
		})
	}
	return prResponse{
		ID:     details.ID,
		Title:  details.Title,
		Status: details.Status,
		Author: userResponse{
			ID:       details.Author.ID,
			Name:     details.Author.Name,
			TeamID:   details.Author.TeamID,
			IsActive: details.Author.IsActive,
		},
		Reviewers: reviewers,
		CreatedAt: details.CreatedAt.UTC().Format(time.RFC3339),
	}
}
