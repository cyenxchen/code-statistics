// Package git provides Git implementation of the VCS provider.
package git

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cyenx/vcsstat/internal/model"
	"github.com/cyenx/vcsstat/internal/vcs"
)

// Provider implements vcs.Provider for Git repositories.
type Provider struct {
	runner   vcs.Runner
	tempDirs []string // track temp dirs for cleanup
}

// NewProvider creates a new Git provider.
func NewProvider(runner vcs.Runner) *Provider {
	return &Provider{runner: runner}
}

// Kind returns the VCS type.
func (p *Provider) Kind() model.VCSKind {
	return model.VCSGit
}

// ListCommits returns commits matching the query criteria.
func (p *Provider) ListCommits(ctx context.Context, repo model.RepoSpec, query model.CommitQuery) ([]model.Commit, error) {
	repoPath, err := p.ensureLocalRepo(ctx, repo)
	if err != nil {
		return nil, err
	}

	args := p.buildLogArgs(query)
	stdout, stderr, err := p.runner.Run(ctx, "git", append([]string{"-C", repoPath}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w, stderr: %s", err, string(stderr))
	}

	return p.parseLogOutput(stdout, query.Author)
}

// CommitStat returns the diff statistics for a specific commit.
func (p *Provider) CommitStat(ctx context.Context, repo model.RepoSpec, commitID string) (model.DiffStat, error) {
	repoPath, err := p.ensureLocalRepo(ctx, repo)
	if err != nil {
		return model.DiffStat{}, err
	}

	args := []string{"-C", repoPath, "show", "--numstat", "--format=", commitID}
	stdout, stderr, err := p.runner.Run(ctx, "git", args...)
	if err != nil {
		return model.DiffStat{}, fmt.Errorf("git show failed: %w, stderr: %s", err, string(stderr))
	}

	return p.parseNumstatOutput(stdout), nil
}

// Cleanup removes any temporary directories created during operation.
func (p *Provider) Cleanup() {
	for _, dir := range p.tempDirs {
		os.RemoveAll(dir)
	}
	p.tempDirs = nil
}

// ensureLocalRepo ensures we have a local copy of the repository.
// For local paths, returns the path directly.
// For remote URLs, clones to a temp directory.
func (p *Provider) ensureLocalRepo(ctx context.Context, repo model.RepoSpec) (string, error) {
	if p.isLocalPath(repo.Location) {
		return repo.Location, nil
	}

	// For remote repos, clone to temp dir
	return p.cloneToTemp(ctx, repo)
}

func (p *Provider) isLocalPath(location string) bool {
	// Check if it's an absolute or relative path that exists
	if strings.HasPrefix(location, "/") ||
		strings.HasPrefix(location, "./") ||
		strings.HasPrefix(location, "../") {
		if _, err := os.Stat(location); err == nil {
			return true
		}
	}
	// Windows absolute path
	if len(location) >= 2 && location[1] == ':' {
		if _, err := os.Stat(location); err == nil {
			return true
		}
	}
	return false
}

func (p *Provider) cloneToTemp(ctx context.Context, repo model.RepoSpec) (string, error) {
	// Check if we already cloned this repo
	for _, dir := range p.tempDirs {
		if strings.Contains(dir, sanitizeRepoName(repo.Location)) {
			return dir, nil
		}
	}

	tempDir, err := os.MkdirTemp("", "vcsstat-git-"+sanitizeRepoName(repo.Location)+"-")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	// Clone with minimal data (shallow clone with all branches)
	args := []string{"clone", "--bare", "--filter=blob:none", repo.Location, tempDir}
	_, stderr, err := p.runner.Run(ctx, "git", args...)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("git clone failed: %w, stderr: %s", err, string(stderr))
	}

	p.tempDirs = append(p.tempDirs, tempDir)
	return tempDir, nil
}

func sanitizeRepoName(location string) string {
	// Extract repo name from URL for temp dir naming
	name := filepath.Base(location)
	name = strings.TrimSuffix(name, ".git")
	// Remove any non-alphanumeric characters
	reg := regexp.MustCompile(`[^a-zA-Z0-9-_]`)
	return reg.ReplaceAllString(name, "")
}

func (p *Provider) buildLogArgs(query model.CommitQuery) []string {
	args := []string{"log", "--format=%H|%an|%ae|%aI|%P|%s"}

	// Add time range
	if !query.TimeRange.Start.IsZero() {
		args = append(args, "--after="+query.TimeRange.Start.Add(-time.Second).Format(time.RFC3339))
	}
	if !query.TimeRange.End.IsZero() {
		args = append(args, "--before="+query.TimeRange.End.Format(time.RFC3339))
	}

	// Filter by author if specified
	if query.Author != "" {
		// Git's --author does substring match, we'll filter exactly in parseLogOutput
		args = append(args, "--author="+query.Author)
	}

	// All branches
	args = append(args, "--all")

	return args
}

func (p *Provider) parseLogOutput(data []byte, author string) ([]model.Commit, error) {
	var commits []model.Commit
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 6)
		if len(parts) < 6 {
			continue
		}

		commitHash := parts[0]
		authorName := parts[1]
		authorEmail := parts[2]
		dateStr := parts[3]
		parents := parts[4]
		message := parts[5]

		// Exact author match (case-sensitive)
		if author != "" {
			if authorName != author && authorEmail != author {
				continue
			}
		}

		date, err := time.Parse(time.RFC3339, dateStr)
		if err != nil {
			continue
		}

		// Check if it's a merge commit (has multiple parents)
		isMerge := strings.Contains(parents, " ")

		commits = append(commits, model.Commit{
			ID:      commitHash,
			Author:  authorName,
			Email:   authorEmail,
			Date:    date,
			Message: message,
			IsMerge: isMerge,
		})
	}

	return commits, scanner.Err()
}

func (p *Provider) parseNumstatOutput(data []byte) model.DiffStat {
	var added, deleted int
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		// Format: added<tab>deleted<tab>filename
		// Binary files show as: -<tab>-<tab>filename
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}

		if parts[0] != "-" {
			if n, err := strconv.Atoi(parts[0]); err == nil {
				added += n
			}
		}
		if parts[1] != "-" {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				deleted += n
			}
		}
	}

	return model.DiffStat{Added: added, Deleted: deleted}
}
