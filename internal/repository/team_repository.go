package repository

import (
	"context"
	"database/sql"
	"errors"

	"my-pvz-service/internal/models"
)

var ErrTeamNotFound = errors.New("team not found")

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(ctx context.Context, name string) (*models.Team, error) {
	query := "INSERT INTO teams (name) VALUES ($1) RETURNING id, name, created_at"

	team := models.Team{}
	err := r.db.QueryRowContext(ctx, query, name).Scan(&team.ID, &team.Name, &team.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &team, nil
}

func (r *TeamRepository) GetByID(ctx context.Context, id int64) (*models.Team, error) {
	query := "SELECT id, name, created_at FROM teams WHERE id = $1"

	var team models.Team
	err := r.db.QueryRowContext(ctx, query, id).Scan(&team.ID, &team.Name, &team.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrTeamNotFound
	}
	if err != nil {
		return nil, err
	}

	return &team, nil
}
