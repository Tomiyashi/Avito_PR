package models

import "time"

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type Team struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

type User struct {
	ID        int64
	Name      string
	TeamID    int64
	IsActive  bool
	CreatedAt time.Time
}

type PullRequest struct {
	ID        int64
	Title     string
	AuthorID  int64
	Status    PRStatus
	CreatedAt time.Time
}

type PullRequestDetails struct {
	PullRequest
	Author    User
	Reviewers []User
}
