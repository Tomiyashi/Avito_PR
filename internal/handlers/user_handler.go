package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"my-pvz-service/internal/repository"
)

type UserHandler struct {
	teams *repository.TeamRepository
	users *repository.UserRepository
}

func NewUserHandler(teams *repository.TeamRepository, users *repository.UserRepository) *UserHandler {
	return &UserHandler{
		teams: teams,
		users: users,
	}
}

type createUserRequest struct {
	Name     string `json:"name"`
	IsActive *bool  `json:"isActive"`
}

type userResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	TeamID   int64  `json:"teamId"`
	IsActive bool   `json:"isActive"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamID, err := strconv.ParseInt(vars["teamId"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid team id")
		return
	}

	_, err = h.teams.GetByID(r.Context(), teamID)
	if err != nil {
		if err == repository.ErrTeamNotFound {
			writeError(w, http.StatusNotFound, "team not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load team")
		return
	}

	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "user name is required")
		return
	}

	// по умолчанию пользователь активен?????? Оставлю актиным
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	user, err := h.users.Create(r.Context(), name, teamID, isActive)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	writeJSON(w, http.StatusCreated, userResponse{
		ID:       user.ID,
		Name:     user.Name,
		TeamID:   user.TeamID,
		IsActive: user.IsActive,
	})
}

type activityRequest struct {
	IsActive bool `json:"isActive"`
}

func (h *UserHandler) UpdateActivity(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseInt(vars["userId"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req activityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.users.SetActivity(r.Context(), userID, req.IsActive); err != nil {
		if err == repository.ErrUserNotFound {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load user")
		return
	}

	writeJSON(w, http.StatusOK, userResponse{
		ID:       user.ID,
		Name:     user.Name,
		TeamID:   user.TeamID,
		IsActive: user.IsActive,
	})
}
