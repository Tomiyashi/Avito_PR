package services

import (
	"context"
	"database/sql"
	"errors"

	"my-pvz-service/internal/models"
	"my-pvz-service/internal/repository"
)

var ErrNoReplacement = errors.New("no replacement candidates")

type PRService struct {
	db    *sql.DB // пока не используется, но может пригодиться для транзакций
	teams *repository.TeamRepository
	users *repository.UserRepository
	prs   *repository.PullRequestRepository
}

func NewPRService(db *sql.DB, teams *repository.TeamRepository, users *repository.UserRepository, prs *repository.PullRequestRepository) *PRService {
	return &PRService{
		db:    db,
		teams: teams,
		users: users,
		prs:   prs,
	}
}

func (s *PRService) CreatePR(ctx context.Context, title string, authorID int64) (*models.PullRequestDetails, error) {
	author, err := s.users.GetByID(ctx, authorID)
	if err != nil {
		return nil, err
	}

	exclude := []int64{author.ID}
	candidates, err := s.users.ListActiveTeammates(ctx, author.TeamID, exclude)
	if err != nil {
		return nil, err
	}
	reviewers := s.pickReviewers(candidates, 2)

	pr, err := s.prs.Create(ctx, title, authorID)
	if err != nil {
		return nil, err
	}

	for _, reviewer := range reviewers {
		if err := s.prs.AddReviewer(ctx, pr.ID, reviewer.ID); err != nil {
			return nil, err
		}
	}

	return s.prs.GetWithReviewers(ctx, pr.ID)
}

func (s *PRService) GetPR(ctx context.Context, prID int64) (*models.PullRequestDetails, error) {
	return s.prs.GetWithReviewers(ctx, prID)
}

func (s *PRService) ListAssignedPRs(ctx context.Context, userID int64) ([]models.PullRequest, error) {
	_, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.prs.ListAssignedToUser(ctx, userID)
}

func (s *PRService) ReassignReviewer(ctx context.Context, prID, reviewerID int64) (*models.PullRequestDetails, error) {
	reviewer, err := s.users.GetByID(ctx, reviewerID)
	if err != nil {
		return nil, err
	}
	current, err := s.prs.GetWithReviewers(ctx, prID)
	if err != nil {
		return nil, err
	}

	found := false
	for _, rev := range current.Reviewers {
		if rev.ID == reviewerID {
			found = true
			break
		}
	}
	if !found {
		return nil, repository.ErrReviewerNotAssigned
	}

	exclude := make([]int64, 0, len(current.Reviewers)+1)
	for _, rev := range current.Reviewers {
		exclude = append(exclude, rev.ID)
	}
	exclude = append(exclude, reviewerID)

	candidates, err := s.users.ListActiveTeammates(ctx, reviewer.TeamID, exclude)
	if err != nil {
		return nil, err
	}
	replacement := s.pickReviewers(candidates, 1)
	if len(replacement) == 0 {
		return nil, ErrNoReplacement
	}

	if err = s.prs.ReplaceReviewer(ctx, prID, reviewerID, replacement[0].ID); err != nil {
		return nil, err
	}

	return s.prs.GetWithReviewers(ctx, prID)
}

func (s *PRService) MergePR(ctx context.Context, prID int64) (*models.PullRequestDetails, error) {
	_, err := s.prs.MarkMerged(ctx, prID)
	if err != nil {
		return nil, err
	}
	return s.prs.GetWithReviewers(ctx, prID)
}

func (s *PRService) pickReviewers(candidates []models.User, limit int) []models.User {
	if len(candidates) == 0 {
		return nil
	}
	if limit <= 0 {
		return nil
	}

	if len(candidates) < limit {
		limit = len(candidates)
	}

	result := make([]models.User, limit)
	for i := 0; i < limit; i++ {
		result[i] = candidates[i]
	}

	return result
}
