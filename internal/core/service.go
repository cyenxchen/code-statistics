// Package core provides the main business logic for VCS statistics.
package core

import (
	"context"
	"fmt"
	"sync"

	"github.com/cyenx/vcsstat/internal/model"
	"github.com/cyenx/vcsstat/internal/timerange"
	"github.com/cyenx/vcsstat/internal/vcs"
	"github.com/cyenx/vcsstat/internal/vcs/git"
	"github.com/cyenx/vcsstat/internal/vcs/svn"
)

// Service orchestrates the statistics collection.
type Service struct {
	detector        *vcs.Detector
	runner          vcs.Runner
	timeParser      *timerange.Parser
	repoConcurrency int
	diffConcurrency int
}

// NewService creates a new Service.
func NewService(runner vcs.Runner, timeParser *timerange.Parser, repoConcurrency, diffConcurrency int) *Service {
	if repoConcurrency <= 0 {
		repoConcurrency = 3
	}
	if diffConcurrency <= 0 {
		diffConcurrency = 5
	}
	return &Service{
		detector:        vcs.NewDetector(),
		runner:          runner,
		timeParser:      timeParser,
		repoConcurrency: repoConcurrency,
		diffConcurrency: diffConcurrency,
	}
}

// Run executes the statistics collection for multiple repositories.
func (s *Service) Run(ctx context.Context, input model.BatchInput) (model.BatchResult, error) {
	// Parse time range
	tr, err := s.timeParser.Parse(input.TimeRangeRaw)
	if err != nil {
		return model.BatchResult{}, fmt.Errorf("failed to parse time range: %w", err)
	}

	// Process repositories with concurrency control
	results := make([]model.RepoResult, len(input.Repos))
	var wg sync.WaitGroup
	sem := make(chan struct{}, s.repoConcurrency)

	for i, repo := range input.Repos {
		wg.Add(1)
		go func(idx int, r model.RepoSpec) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			query := model.CommitQuery{
				TimeRange:  tr,
				Author:     input.Author,
				DirectOnly: input.DirectOnly,
			}
			results[idx] = s.processRepo(ctx, r, query)
		}(i, repo)
	}

	wg.Wait()

	return s.aggregateResults(results, input.Author, tr), nil
}

func (s *Service) processRepo(ctx context.Context, repo model.RepoSpec, query model.CommitQuery) model.RepoResult {
	// Detect VCS type if not specified
	if repo.Kind == model.VCSUnknown || repo.Kind == "" {
		repo.Kind = s.detector.Detect(repo.Location)
	}

	// Get provider
	provider, err := s.getProvider(repo)
	if err != nil {
		return model.RepoResult{Repo: repo, Err: err}
	}

	// Cleanup Git provider temp dirs when done
	if gitProvider, ok := provider.(*git.Provider); ok {
		defer gitProvider.Cleanup()
	}

	// List commits
	commits, err := provider.ListCommits(ctx, repo, query)
	if err != nil {
		return model.RepoResult{Repo: repo, Err: err}
	}

	// Get stats for each commit with concurrency control
	stats, warnings := s.collectCommitStats(ctx, provider, repo, commits)

	// Aggregate stats
	var totalAdded, totalDeleted int
	for _, stat := range stats {
		totalAdded += stat.Added
		totalDeleted += stat.Deleted
	}

	result := model.Result{
		RepoURL:   repo.Location,
		Author:    query.Author,
		TimeRange: query.TimeRange,
		CommitNum: len(commits),
		Added:     totalAdded,
		Deleted:   totalDeleted,
		Net:       totalAdded - totalDeleted,
	}

	return model.RepoResult{
		Repo:     repo,
		Result:   result,
		Warnings: warnings,
	}
}

func (s *Service) getProvider(repo model.RepoSpec) (vcs.Provider, error) {
	switch repo.Kind {
	case model.VCSSVN:
		return svn.NewProvider(s.runner), nil
	case model.VCSGit:
		return git.NewProvider(s.runner), nil
	default:
		return nil, fmt.Errorf("unknown VCS type for repository: %s, please specify --vcs=git or --vcs=svn", repo.Location)
	}
}

func (s *Service) collectCommitStats(ctx context.Context, provider vcs.Provider, repo model.RepoSpec, commits []model.Commit) ([]model.DiffStat, []model.Warning) {
	stats := make([]model.DiffStat, len(commits))
	warnings := make([]model.Warning, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, s.diffConcurrency)

	for i, commit := range commits {
		wg.Add(1)
		go func(idx int, c model.Commit) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			stat, err := provider.CommitStat(ctx, repo, c.ID)
			if err != nil {
				mu.Lock()
				warnings = append(warnings, model.Warning{CommitID: c.ID, Err: err})
				mu.Unlock()
				return
			}
			stats[idx] = stat
		}(i, commit)
	}

	wg.Wait()
	return stats, warnings
}

func (s *Service) aggregateResults(results []model.RepoResult, author string, tr model.TimeRange) model.BatchResult {
	var totalCommits, totalAdded, totalDeleted, failed int

	for _, r := range results {
		if r.Err != nil {
			failed++
			continue
		}
		totalCommits += r.Result.CommitNum
		totalAdded += r.Result.Added
		totalDeleted += r.Result.Deleted
	}

	return model.BatchResult{
		RepoResults: results,
		Total: model.Result{
			Author:    author,
			TimeRange: tr,
			CommitNum: totalCommits,
			Added:     totalAdded,
			Deleted:   totalDeleted,
			Net:       totalAdded - totalDeleted,
		},
		Failed: failed,
	}
}
