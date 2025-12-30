// Package core provides the main business logic for VCS statistics.
package core

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/cyenx/vcsstat/internal/model"
	"github.com/cyenx/vcsstat/internal/timerange"
	"github.com/cyenx/vcsstat/internal/vcs"
	"github.com/cyenx/vcsstat/internal/vcs/git"
	"github.com/cyenx/vcsstat/internal/vcs/svn"
)

// ProgressCallback is called to report progress during processing.
// phase: "clone", "commits", "diff"
// current: current progress (0 for indeterminate)
// total: total items (0 for indeterminate)
// message: status message
type ProgressCallback func(phase string, current, total int, message string)

// Service orchestrates the statistics collection.
type Service struct {
	detector        *vcs.Detector
	runner          vcs.Runner
	timeParser      *timerange.Parser
	repoConcurrency int
	diffConcurrency int
	onProgress      ProgressCallback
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

// SetProgressCallback sets the progress callback function.
func (s *Service) SetProgressCallback(cb ProgressCallback) {
	s.onProgress = cb
}

func (s *Service) reportProgress(phase string, current, total int, message string) {
	if s.onProgress != nil {
		s.onProgress(phase, current, total, message)
	}
}

// repoCommits holds commits for a single repository.
type repoCommits struct {
	repo     model.RepoSpec
	provider vcs.Provider
	commits  []model.Commit
	err      error
}

// Run executes the statistics collection for multiple repositories.
func (s *Service) Run(ctx context.Context, input model.BatchInput) (model.BatchResult, error) {
	// Parse time range
	tr, err := s.timeParser.Parse(input.TimeRangeRaw)
	if err != nil {
		return model.BatchResult{}, fmt.Errorf("failed to parse time range: %w", err)
	}

	query := model.CommitQuery{
		TimeRange:  tr,
		Author:     input.Author,
		DirectOnly: input.DirectOnly,
	}

	// Phase 1: Fetch commits from all repositories (concurrent)
	repoData := make([]repoCommits, len(input.Repos))
	var wg sync.WaitGroup
	sem := make(chan struct{}, s.repoConcurrency)

	for i, repo := range input.Repos {
		wg.Add(1)
		go func(idx int, r model.RepoSpec) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			repoData[idx] = s.fetchRepoCommits(ctx, r, query)
		}(i, repo)
	}
	wg.Wait()

	// Calculate total commits across all repos
	var totalCommits int
	for _, rd := range repoData {
		if rd.err == nil {
			totalCommits += len(rd.commits)
		}
	}

	// Phase 2: Collect diff stats with unified progress (concurrent across repos)
	var completed int64
	s.reportProgress("diff", 0, totalCommits, "")

	results := make([]model.RepoResult, len(input.Repos))
	var wg2 sync.WaitGroup
	sem2 := make(chan struct{}, s.repoConcurrency)

	for i, rd := range repoData {
		// Cleanup Git provider temp dirs (even on error)
		if gitProvider, ok := rd.provider.(*git.Provider); ok {
			defer gitProvider.Cleanup()
		}

		if rd.err != nil {
			results[i] = model.RepoResult{Repo: rd.repo, Err: rd.err}
			continue
		}

		wg2.Add(1)
		go func(idx int, rd repoCommits) {
			defer wg2.Done()
			sem2 <- struct{}{}        // Acquire
			defer func() { <-sem2 }() // Release

			stats, warnings := s.collectCommitStatsUnified(ctx, rd.provider, rd.repo, rd.commits, totalCommits, &completed)

			// Aggregate stats
			var totalAdded, totalDeleted int
			for _, stat := range stats {
				totalAdded += stat.Added
				totalDeleted += stat.Deleted
			}

			results[idx] = model.RepoResult{
				Repo: rd.repo,
				Result: model.Result{
					RepoURL:   rd.repo.Location,
					Author:    query.Author,
					TimeRange: query.TimeRange,
					CommitNum: len(rd.commits),
					Added:     totalAdded,
					Deleted:   totalDeleted,
					Net:       totalAdded - totalDeleted,
				},
				Warnings: warnings,
			}
		}(i, rd)
	}

	wg2.Wait()
	s.reportProgress("done", totalCommits, totalCommits, "")
	return s.aggregateResults(results, input.Author, tr), nil
}

func (s *Service) fetchRepoCommits(ctx context.Context, repo model.RepoSpec, query model.CommitQuery) repoCommits {
	// Detect VCS type if not specified
	if repo.Kind == model.VCSUnknown || repo.Kind == "" {
		repo.Kind = s.detector.Detect(repo.Location)
	}

	// Get provider
	provider, err := s.getProvider(repo)
	if err != nil {
		return repoCommits{repo: repo, err: err}
	}

	// List commits (always return provider for cleanup even on error)
	commits, err := provider.ListCommits(ctx, repo, query)
	if err != nil {
		return repoCommits{repo: repo, provider: provider, err: err}
	}

	return repoCommits{
		repo:     repo,
		provider: provider,
		commits:  commits,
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

func (s *Service) collectCommitStatsUnified(ctx context.Context, provider vcs.Provider, repo model.RepoSpec, commits []model.Commit, totalCommits int, completed *int64) ([]model.DiffStat, []model.Warning) {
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
			} else {
				stats[idx] = stat
			}

			// Report unified progress
			current := int(atomic.AddInt64(completed, 1))
			s.reportProgress("diff", current, totalCommits, "")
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
