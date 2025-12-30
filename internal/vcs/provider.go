// Package vcs provides version control system abstractions.
package vcs

import (
	"context"

	"github.com/cyenx/vcsstat/internal/model"
)

// Provider defines the interface for VCS operations.
type Provider interface {
	// Kind returns the VCS type.
	Kind() model.VCSKind

	// ListCommits returns commits matching the query criteria.
	ListCommits(ctx context.Context, repo model.RepoSpec, query model.CommitQuery) ([]model.Commit, error)

	// CommitStat returns the diff statistics for a specific commit.
	CommitStat(ctx context.Context, repo model.RepoSpec, commitID string) (model.DiffStat, error)
}

// Runner executes external commands.
type Runner interface {
	// Run executes a command and returns stdout, stderr, and any error.
	Run(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)
}
