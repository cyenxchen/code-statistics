// Package svn provides SVN implementation of the VCS provider.
package svn

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/cyenx/vcsstat/internal/model"
	"github.com/cyenx/vcsstat/internal/vcs"
)

// Provider implements vcs.Provider for SVN repositories.
type Provider struct {
	runner vcs.Runner
}

// NewProvider creates a new SVN provider.
func NewProvider(runner vcs.Runner) *Provider {
	return &Provider{runner: runner}
}

// Kind returns the VCS type.
func (p *Provider) Kind() model.VCSKind {
	return model.VCSSVN
}

// svnLog represents the XML structure of svn log output.
type svnLog struct {
	XMLName  xml.Name       `xml:"log"`
	LogEntry []svnLogEntry `xml:"logentry"`
}

type svnLogEntry struct {
	Revision string `xml:"revision,attr"`
	Author   string `xml:"author"`
	Date     string `xml:"date"`
	Msg      string `xml:"msg"`
}

// ListCommits returns commits matching the query criteria.
func (p *Provider) ListCommits(ctx context.Context, repo model.RepoSpec, query model.CommitQuery) ([]model.Commit, error) {
	args := p.buildLogArgs(repo, query)
	stdout, stderr, err := p.runner.Run(ctx, "svn", args...)
	if err != nil {
		return nil, fmt.Errorf("svn log failed: %w, stderr: %s", err, string(stderr))
	}

	return p.parseLogOutput(stdout, query.Author)
}

func (p *Provider) buildLogArgs(repo model.RepoSpec, query model.CommitQuery) []string {
	args := []string{"log", "--xml"}

	// Add time range
	startStr := query.TimeRange.Start.Format("2006-01-02T15:04:05")
	endStr := query.TimeRange.End.Format("2006-01-02T15:04:05")
	args = append(args, "-r", fmt.Sprintf("{%s}:{%s}", startStr, endStr))

	// Add authentication if provided
	if repo.Auth.Username != "" {
		args = append(args, "--username", repo.Auth.Username)
	}
	if repo.Auth.Password != "" {
		args = append(args, "--password", repo.Auth.Password)
	}

	// Add non-interactive flag
	args = append(args, "--non-interactive")

	// Use -- to prevent repo location from being interpreted as a flag
	args = append(args, "--", repo.Location)

	return args
}

func (p *Provider) parseLogOutput(data []byte, author string) ([]model.Commit, error) {
	var log svnLog
	if err := xml.Unmarshal(data, &log); err != nil {
		return nil, fmt.Errorf("failed to parse svn log XML: %w", err)
	}

	var commits []model.Commit
	for _, entry := range log.LogEntry {
		// Filter by author (case-sensitive, exact match)
		if author != "" && entry.Author != author {
			continue
		}

		date, err := time.Parse(time.RFC3339, entry.Date)
		if err != nil {
			date, err = time.Parse("2006-01-02T15:04:05.000000Z", entry.Date)
			if err != nil {
				continue
			}
		}

		commits = append(commits, model.Commit{
			ID:      entry.Revision,
			Author:  entry.Author,
			Date:    date,
			Message: strings.TrimSpace(entry.Msg),
			IsMerge: false, // SVN doesn't have native merge commits like Git
		})
	}

	return commits, nil
}

// CommitStat returns the diff statistics for a specific commit.
func (p *Provider) CommitStat(ctx context.Context, repo model.RepoSpec, commitID string) (model.DiffStat, error) {
	args := p.buildDiffArgs(repo, commitID)
	stdout, stderr, err := p.runner.Run(ctx, "svn", args...)
	if err != nil {
		return model.DiffStat{}, fmt.Errorf("svn diff failed: %w, stderr: %s", err, string(stderr))
	}

	return p.parseDiffOutput(stdout), nil
}

func (p *Provider) buildDiffArgs(repo model.RepoSpec, commitID string) []string {
	args := []string{"diff", "-c", commitID}

	// Add authentication if provided
	if repo.Auth.Username != "" {
		args = append(args, "--username", repo.Auth.Username)
	}
	if repo.Auth.Password != "" {
		args = append(args, "--password", repo.Auth.Password)
	}

	// Add non-interactive flag
	args = append(args, "--non-interactive")

	// Use -- to prevent repo location from being interpreted as a flag
	args = append(args, "--", repo.Location)

	return args
}

func (p *Provider) parseDiffOutput(data []byte) model.DiffStat {
	lines := strings.Split(string(data), "\n")
	var added, deleted int
	inPropertySection := false

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		// Track property change sections (skip all content within)
		if strings.HasPrefix(line, "Property changes on:") {
			inPropertySection = true
			continue
		}

		// A new Index: line marks the start of a new file diff section
		if strings.HasPrefix(line, "Index:") {
			inPropertySection = false
			continue
		}

		// Skip all lines in property section
		if inPropertySection {
			continue
		}

		// Skip diff headers
		if strings.HasPrefix(line, "===") ||
			strings.HasPrefix(line, "---") ||
			strings.HasPrefix(line, "+++") ||
			strings.HasPrefix(line, "@@") ||
			strings.HasPrefix(line, "Cannot display:") ||
			strings.HasPrefix(line, "Binary files") ||
			strings.HasPrefix(line, "\\ No newline") {
			continue
		}

		if strings.HasPrefix(line, "+") {
			added++
		} else if strings.HasPrefix(line, "-") {
			deleted++
		}
	}

	return model.DiffStat{Added: added, Deleted: deleted}
}
