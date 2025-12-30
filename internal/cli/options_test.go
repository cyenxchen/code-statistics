package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cyenx/vcsstat/internal/model"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantRepos []string
		wantErr   bool
	}{
		{
			name:      "positional args after flags",
			args:      []string{"--author=john", "--time=7d", "repo1", "repo2"},
			wantRepos: []string{"repo1", "repo2"},
		},
		{
			name:      "repo flag with comma",
			args:      []string{"--repo=repo1,repo2,repo3", "--author=john", "--time=7d"},
			wantRepos: []string{"repo1", "repo2", "repo3"},
		},
		{
			name:      "multiple repo flags",
			args:      []string{"--repo=repo1", "--repo=repo2", "--author=john", "--time=7d"},
			wantRepos: []string{"repo1", "repo2"},
		},
		{
			name:      "mixed positional and flags",
			args:      []string{"--repo=repo2,repo3", "--author=john", "--time=7d", "repo1"},
			wantRepos: []string{"repo2", "repo3", "repo1"},
		},
		{
			name:    "missing author",
			args:    []string{"--time=7d", "repo1"},
			wantErr: true,
		},
		{
			name:      "missing time uses default 30d",
			args:      []string{"--author=john", "repo1"},
			wantRepos: []string{"repo1"},
		},
		{
			name:    "no repos",
			args:    []string{"--author=john", "--time=7d"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := Parse(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			gotRepos := make([]string, len(opts.Repos))
			for i, r := range opts.Repos {
				gotRepos[i] = r.Location
			}

			if len(gotRepos) != len(tt.wantRepos) {
				t.Errorf("Parse() repos count = %d, want %d", len(gotRepos), len(tt.wantRepos))
				return
			}

			for i, want := range tt.wantRepos {
				if gotRepos[i] != want {
					t.Errorf("Parse() repo[%d] = %s, want %s", i, gotRepos[i], want)
				}
			}
		})
	}
}

func TestParse_Deduplication(t *testing.T) {
	args := []string{"--repo=repo1,repo2", "--author=john", "--time=7d", "repo1", "repo1"}
	opts, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(opts.Repos) != 2 {
		t.Errorf("Parse() should deduplicate repos, got %d, want 2", len(opts.Repos))
	}
}

func TestParse_VCSType(t *testing.T) {
	tests := []struct {
		name     string
		vcsFlag  string
		wantKind model.VCSKind
	}{
		{"auto", "auto", model.VCSUnknown},
		{"git", "git", model.VCSGit},
		{"svn", "svn", model.VCSSVN},
		{"GIT uppercase", "GIT", model.VCSGit},
		{"SVN uppercase", "SVN", model.VCSSVN},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := []string{"--author=john", "--time=7d", "--vcs=" + tt.vcsFlag, "repo1"}
			opts, err := Parse(args)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if opts.VCSKind != tt.wantKind {
				t.Errorf("Parse() VCSKind = %v, want %v", opts.VCSKind, tt.wantKind)
			}
		})
	}
}

func TestParse_RepoFile(t *testing.T) {
	// Create temp file
	dir := t.TempDir()
	repoFile := filepath.Join(dir, "repos.txt")
	content := "repo1\nrepo2\n# comment\n\nrepo3\n"
	if err := os.WriteFile(repoFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	args := []string{"--repo-file=" + repoFile, "--author=john", "--time=7d"}
	opts, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(opts.Repos) != 3 {
		t.Errorf("Parse() repos count = %d, want 3", len(opts.Repos))
	}

	wantRepos := []string{"repo1", "repo2", "repo3"}
	for i, want := range wantRepos {
		if opts.Repos[i].Location != want {
			t.Errorf("Parse() repo[%d] = %s, want %s", i, opts.Repos[i].Location, want)
		}
	}
}

func TestParse_Auth(t *testing.T) {
	args := []string{"--author=john", "--time=7d", "--username=user", "--password=pass", "repo1"}
	opts, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if opts.Username != "user" {
		t.Errorf("Parse() Username = %s, want user", opts.Username)
	}
	if opts.Password != "pass" {
		t.Errorf("Parse() Password = %s, want pass", opts.Password)
	}
	if opts.Repos[0].Auth.Username != "user" {
		t.Errorf("Parse() Repo Auth.Username = %s, want user", opts.Repos[0].Auth.Username)
	}
}

func TestParse_Concurrency(t *testing.T) {
	args := []string{"--author=john", "--time=7d", "--repo-concurrency=5", "--diff-concurrency=10", "repo1"}
	opts, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if opts.RepoConcurrency != 5 {
		t.Errorf("Parse() RepoConcurrency = %d, want 5", opts.RepoConcurrency)
	}
	if opts.DiffConcurrency != 10 {
		t.Errorf("Parse() DiffConcurrency = %d, want 10", opts.DiffConcurrency)
	}
}

func TestParse_DefaultTimeRange(t *testing.T) {
	args := []string{"--author=john", "repo1"}
	opts, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if opts.TimeRange != "30d" {
		t.Errorf("Parse() TimeRange = %s, want 30d", opts.TimeRange)
	}
}
