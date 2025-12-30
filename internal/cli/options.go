// Package cli provides command line interface parsing.
package cli

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/cyenx/vcsstat/internal/model"
)

// Options holds the parsed command line options.
type Options struct {
	Repos           []model.RepoSpec
	Author          string
	TimeRange       string
	VCSKind         model.VCSKind
	Username        string
	Password        string
	RepoConcurrency int
	DiffConcurrency int
}

// repoFlag is a custom flag type that accumulates multiple values.
type repoFlag struct {
	values []string
}

func (r *repoFlag) String() string {
	return strings.Join(r.values, ",")
}

func (r *repoFlag) Set(value string) error {
	// Split by comma to support --repo=repo1,repo2,repo3
	parts := strings.Split(value, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			r.values = append(r.values, p)
		}
	}
	return nil
}

// Parse parses command line arguments and returns Options.
func Parse(args []string) (*Options, error) {
	fs := flag.NewFlagSet("vcsstat", flag.ContinueOnError)

	var repos repoFlag
	fs.Var(&repos, "repo", "Repository URL(s), comma-separated or specified multiple times")

	repoFile := fs.String("repo-file", "", "File containing repository URLs, one per line")
	author := fs.String("author", "", "Author name or email to filter (required)")
	timeRange := fs.String("time", "", "Time range (required): YYYY, YYYY-MM, YYYY-MM-DD, 7d, 24h, 'this week', 'last week'")
	vcsType := fs.String("vcs", "auto", "VCS type: auto, git, svn")
	username := fs.String("username", "", "VCS username for authentication")
	password := fs.String("password", "", "VCS password for authentication")
	repoConcurrency := fs.Int("repo-concurrency", 3, "Number of repositories to process in parallel")
	diffConcurrency := fs.Int("diff-concurrency", 5, "Number of diffs to fetch in parallel per repository")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	// Collect positional arguments as repos
	posArgs := fs.Args()
	allRepos := append(repos.values, posArgs...)

	// Read repos from file if specified
	if *repoFile != "" {
		fileRepos, err := readRepoFile(*repoFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read repo file: %w", err)
		}
		allRepos = append(allRepos, fileRepos...)
	}

	// Remove duplicates while preserving order
	allRepos = uniqueStrings(allRepos)

	if len(allRepos) == 0 {
		return nil, fmt.Errorf("at least one repository is required")
	}
	if *author == "" {
		return nil, fmt.Errorf("--author is required")
	}
	if *timeRange == "" {
		*timeRange = "30d" // default to last 30 days
	}

	// Parse VCS type
	vcsKind := parseVCSKind(*vcsType)

	// Build repo specs
	auth := model.Auth{Username: *username, Password: *password}
	repoSpecs := make([]model.RepoSpec, len(allRepos))
	for i, r := range allRepos {
		repoSpecs[i] = model.RepoSpec{
			Location: r,
			Kind:     vcsKind,
			Auth:     auth,
		}
	}

	return &Options{
		Repos:           repoSpecs,
		Author:          *author,
		TimeRange:       *timeRange,
		VCSKind:         vcsKind,
		Username:        *username,
		Password:        *password,
		RepoConcurrency: *repoConcurrency,
		DiffConcurrency: *diffConcurrency,
	}, nil
}

func readRepoFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var repos []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line != "" && !strings.HasPrefix(line, "#") {
			repos = append(repos, line)
		}
	}

	return repos, scanner.Err()
}

func parseVCSKind(s string) model.VCSKind {
	switch strings.ToLower(s) {
	case "git":
		return model.VCSGit
	case "svn":
		return model.VCSSVN
	default:
		return model.VCSUnknown // auto-detect
	}
}

func uniqueStrings(input []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(input))
	for _, s := range input {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// Usage returns the usage string.
func Usage() string {
	return `Usage: vcsstat [OPTIONS] [REPO...]

Statistics tool for VCS (SVN/Git) repositories.

Arguments:
  REPO...                   Repository URLs (positional arguments)

Options:
  --repo=URLS               Repository URL(s), comma-separated (can be specified multiple times)
  --repo-file=FILE          File containing repository URLs, one per line
  --author=NAME             Author name or email to filter (required)
  --time=RANGE              Time range (default: 30d):
                              YYYY          - entire year
                              YYYY-MM       - entire month
                              YYYY-MM-DD    - specific day
                              7d, 30d       - past N days
                              24h, 48h      - past N hours
                              "this week"   - current week (from Monday)
                              "last week"   - previous week
  --vcs=TYPE                VCS type: auto, git, svn (default: auto)
  --username=USER           VCS username for authentication
  --password=PASS           VCS password for authentication
  --repo-concurrency=N      Repositories to process in parallel (default: 3)
  --diff-concurrency=N      Diffs to fetch in parallel per repo (default: 5)

Examples:
  vcsstat https://svn.example.com/repo --author=john --time=7d
  vcsstat --repo=repo1,repo2 --author=john --time=2024-01
  vcsstat --repo-file=repos.txt --author=john@example.com --time="this week"
`
}
