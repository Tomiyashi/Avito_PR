package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"my-pvz-service/internal/repository"
)

type TeamHandler struct {
	teams *repository.TeamRepository
}

func NewTeamHandler(teams *repository.TeamRepository) *TeamHandler {
	return &TeamHandler{teams: teams}
}

type createTeamRequest struct {
	Name string `json:"name"`
}

type teamResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (h *TeamHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "team name is required")
		return
	}

	team, err := h.teams.Create(r.Context(), name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create team")
		return
	}

	writeJSON(w, http.StatusCreated, teamResponse{
		ID:   team.ID,
		Name: team.Name,
	})
}
