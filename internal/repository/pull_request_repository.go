package repository

import (
	"context"
	"database/sql"
	"errors"

	"my-pvz-service/internal/models"

	"github.com/lib/pq"
)

var (
	ErrPullRequestNotFound   = errors.New("pull request not found")
	ErrReviewerAlreadyLinked = errors.New("reviewer already assigned")
	ErrReviewerNotAssigned   = errors.New("reviewer not assigned to pull request")
	ErrPullRequestNotOpen    = errors.New("pull request is not open")
)

type PullRequestRepository struct {
	db *sql.DB
}

func NewPullRequestRepository(db *sql.DB) *PullRequestRepository {
	return &PullRequestRepository{db: db}
}

func (r *PullRequestRepository) Create(ctx context.Context, title string, authorID int64) (*models.PullRequest, error) {
	query := "INSERT INTO pull_requests (title, author_id) VALUES ($1, $2) RETURNING id, title, author_id, status, created_at"

	pr := models.PullRequest{}
	err := r.db.QueryRowContext(ctx, query, title, authorID).Scan(
		&pr.ID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &pr, nil
}

func (r *PullRequestRepository) AddReviewer(ctx context.Context, prID, reviewerID int64) error {
	query := "INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)"

	_, err := r.db.ExecContext(ctx, query, prID, reviewerID)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return ErrReviewerAlreadyLinked
			}
		}
		return err
	}

	return nil
}

func (r *PullRequestRepository) ReplaceReviewer(ctx context.Context, prID, reviewerID, replacementID int64) error {
	query1 := "DELETE FROM pr_reviewers WHERE pr_id = $1 AND reviewer_id = $2"
	res, err := r.db.ExecContext(ctx, query1, prID, reviewerID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrReviewerNotAssigned
	}

	query2 := "INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)"
	_, err = r.db.ExecContext(ctx, query2, prID, replacementID)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return ErrReviewerAlreadyLinked
			}
		}
		return err
	}

	return nil
}

func (r *PullRequestRepository) GetWithReviewers(ctx context.Context, prID int64) (*models.PullRequestDetails, error) {
	query := "SELECT pr.id, pr.title, pr.author_id, pr.status, pr.created_at, u.id, u.name, u.team_id, u.is_active, u.created_at FROM pull_requests pr JOIN users u ON pr.author_id = u.id WHERE pr.id = $1"

	var details models.PullRequestDetails
	err := r.db.QueryRowContext(ctx, query, prID).Scan(
		&details.ID, &details.Title, &details.AuthorID, &details.Status, &details.CreatedAt,
		&details.Author.ID, &details.Author.Name, &details.Author.TeamID, &details.Author.IsActive, &details.Author.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrPullRequestNotFound
	}
	if err != nil {
		return nil, err
	}

	reviewers, err := r.listReviewers(ctx, prID)
	if err != nil {
		return nil, err
	}
	details.Reviewers = reviewers

	return &details, nil
}

func (r *PullRequestRepository) listReviewers(ctx context.Context, prID int64) ([]models.User, error) {
	query := "SELECT u.id, u.name, u.team_id, u.is_active, u.created_at FROM pr_reviewers prr JOIN users u ON prr.reviewer_id = u.id WHERE prr.pr_id = $1 ORDER BY prr.assigned_at ASC"

	rows, err := r.db.QueryContext(ctx, query, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviewers := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.TeamID, &user.IsActive, &user.CreatedAt); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, user)
	}

	return reviewers, nil
}

func (r *PullRequestRepository) ListAssignedToUser(ctx context.Context, userID int64) ([]models.PullRequest, error) {
	query := "SELECT pr.id, pr.title, pr.author_id, pr.status, pr.created_at FROM pr_reviewers prr JOIN pull_requests pr ON pr.id = prr.pr_id WHERE prr.reviewer_id = $1 ORDER BY pr.created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		err := rows.Scan(&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.CreatedAt)
		if err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

func (r *PullRequestRepository) MarkMerged(ctx context.Context, prID int64) (*models.PullRequest, error) {
	query := "UPDATE pull_requests SET status = 'MERGED' WHERE id = $1 RETURNING id, title, author_id, status, created_at"

	var pr models.PullRequest
	err := r.db.QueryRowContext(ctx, query, prID).Scan(
		&pr.ID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrPullRequestNotFound
	}
	if err != nil {
		return nil, err
	}

	return &pr, nil
}

func (r *PullRequestRepository) EnsureOpen(ctx context.Context, prID int64) error {
	query := "SELECT status FROM pull_requests WHERE id = $1"

	var status models.PRStatus
	err := r.db.QueryRowContext(ctx, query, prID).Scan(&status)
	if err == sql.ErrNoRows {
		return ErrPullRequestNotFound
	}
	if err != nil {
		return err
	}

	if status != "OPEN" {
		return ErrPullRequestNotOpen
	}

	return nil
}
