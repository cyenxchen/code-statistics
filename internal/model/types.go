// Package model defines the core data structures used throughout the application.
package model

import "time"

// VCSKind represents the type of version control system.
type VCSKind string

const (
	VCSUnknown VCSKind = "unknown"
	VCSGit     VCSKind = "git"
	VCSSVN     VCSKind = "svn"
)

// Auth holds authentication credentials for VCS access.
type Auth struct {
	Username string
	Password string
}

// RepoSpec specifies a repository location and its metadata.
type RepoSpec struct {
	Location string
	Kind     VCSKind
	Auth     Auth
}

// TimeRange represents a time interval [Start, End).
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// CommitQuery defines the criteria for querying commits.
type CommitQuery struct {
	TimeRange  TimeRange
	Author     string // exact match, case-sensitive
	DirectOnly bool   // exclude merge commits
}

// Commit represents a single VCS commit.
type Commit struct {
	ID      string
	Author  string
	Email   string // for Git, parsed from "Name <email>"
	Date    time.Time
	Message string
	IsMerge bool
}

// DiffStat holds the line count statistics for a diff.
type DiffStat struct {
	Added   int
	Deleted int
}

// RepoInput represents input for a single repository.
type RepoInput struct {
	Repo         RepoSpec
	Author       string
	TimeRange    TimeRange
	DirectOnly   bool
	Concurrency  int
}

// BatchInput represents input for multiple repositories.
type BatchInput struct {
	Repos           []RepoSpec
	Author          string
	TimeRangeRaw    string
	DirectOnly      bool
	RepoConcurrency int
	DiffConcurrency int
}

// RepoResult holds the result for a single repository.
type RepoResult struct {
	Repo     RepoSpec
	Result   Result
	Warnings []Warning
	Err      error
}

// Result holds the statistics for a repository.
type Result struct {
	RepoURL   string
	Author    string
	TimeRange TimeRange
	CommitNum int
	Added     int
	Deleted   int
	Net       int
}

// Warning represents a non-fatal error during processing.
type Warning struct {
	CommitID string
	Err      error
}

// BatchResult holds the results for multiple repositories.
type BatchResult struct {
	RepoResults []RepoResult
	Total       Result
	Failed      int
}
