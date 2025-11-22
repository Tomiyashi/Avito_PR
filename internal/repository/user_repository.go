package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"my-pvz-service/internal/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, name string, teamID int64, isActive bool) (*models.User, error) {
	query := "INSERT INTO users (name, team_id, is_active) VALUES ($1, $2, $3) RETURNING id, name, team_id, is_active, created_at"

	user := models.User{}
	err := r.db.QueryRowContext(ctx, query, name, teamID, isActive).Scan(
		&user.ID,
		&user.Name,
		&user.TeamID,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	query := "SELECT id, name, team_id, is_active, created_at FROM users WHERE id = $1"

	var user models.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.TeamID,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) SetActivity(ctx context.Context, userID int64, isActive bool) error {
	query := "UPDATE users SET is_active = $1 WHERE id = $2"

	res, err := r.db.ExecContext(ctx, query, isActive, userID)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *UserRepository) ListActiveTeammates(ctx context.Context, teamID int64, excludeIDs []int64) ([]models.User, error) {
	query := "SELECT id, name, team_id, is_active, created_at FROM users WHERE team_id = $1 AND is_active = TRUE"
	args := []interface{}{teamID}
	
	if len(excludeIDs) > 0 {
		query += " AND id NOT IN ("
		for i, id := range excludeIDs {
			if i > 0 {
				query += ", "
			}
			query += fmt.Sprintf("$%d", len(args)+1)
			args = append(args, id)
		}
		query += ")"
	}
	
	query += " ORDER BY created_at ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.TeamID, &user.IsActive, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
