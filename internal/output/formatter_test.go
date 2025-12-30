package output

import (
	"strings"
	"testing"
	"time"

	"github.com/cyenx/vcsstat/internal/model"
)

func TestFormatter_FormatBatchResult_SingleRepo(t *testing.T) {
	f := NewFormatter()

	result := model.BatchResult{
		RepoResults: []model.RepoResult{
			{
				Repo: model.RepoSpec{Location: "https://svn.example.com/repo"},
				Result: model.Result{
					RepoURL: "https://svn.example.com/repo",
					Author:  "john",
					TimeRange: model.TimeRange{
						Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
						End:   time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC),
					},
					CommitNum: 15,
					Added:     1234,
					Deleted:   456,
					Net:       778,
				},
			},
		},
		Total: model.Result{
			CommitNum: 15,
			Added:     1234,
			Deleted:   456,
			Net:       778,
		},
	}

	output := f.FormatBatchResult(result)

	// Should contain repo info
	if !strings.Contains(output, "https://svn.example.com/repo") {
		t.Error("Output should contain repo URL")
	}
	if !strings.Contains(output, "john") {
		t.Error("Output should contain author")
	}
	if !strings.Contains(output, "15") {
		t.Error("Output should contain commit count")
	}
	if !strings.Contains(output, "1234") {
		t.Error("Output should contain added lines")
	}
	if !strings.Contains(output, "456") {
		t.Error("Output should contain deleted lines")
	}
	if !strings.Contains(output, "+778") {
		t.Error("Output should contain net with + sign")
	}

	// Single repo should NOT have TOTAL section
	if strings.Contains(output, "TOTAL") {
		t.Error("Single repo output should not contain TOTAL section")
	}
}

func TestFormatter_FormatBatchResult_MultipleRepos(t *testing.T) {
	f := NewFormatter()

	result := model.BatchResult{
		RepoResults: []model.RepoResult{
			{
				Repo: model.RepoSpec{Location: "repo1"},
				Result: model.Result{
					RepoURL:   "repo1",
					Author:    "john",
					CommitNum: 10,
					Added:     100,
					Deleted:   50,
					Net:       50,
				},
			},
			{
				Repo: model.RepoSpec{Location: "repo2"},
				Result: model.Result{
					RepoURL:   "repo2",
					Author:    "john",
					CommitNum: 5,
					Added:     50,
					Deleted:   25,
					Net:       25,
				},
			},
		},
		Total: model.Result{
			CommitNum: 15,
			Added:     150,
			Deleted:   75,
			Net:       75,
		},
	}

	output := f.FormatBatchResult(result)

	// Should contain both repos
	if !strings.Contains(output, "repo1") {
		t.Error("Output should contain repo1")
	}
	if !strings.Contains(output, "repo2") {
		t.Error("Output should contain repo2")
	}

	// Should have TOTAL section
	if !strings.Contains(output, "TOTAL") {
		t.Error("Multiple repos output should contain TOTAL section")
	}
	if !strings.Contains(output, "Repositories: 2") {
		t.Error("TOTAL should show repository count")
	}
}

func TestFormatter_FormatBatchResult_WithError(t *testing.T) {
	f := NewFormatter()

	result := model.BatchResult{
		RepoResults: []model.RepoResult{
			{
				Repo: model.RepoSpec{Location: "repo1"},
				Result: model.Result{
					RepoURL:   "repo1",
					CommitNum: 10,
					Added:     100,
					Deleted:   50,
					Net:       50,
				},
			},
			{
				Repo: model.RepoSpec{Location: "repo2"},
				Err:  &mockError{msg: "connection failed"},
			},
		},
		Total: model.Result{
			CommitNum: 10,
			Added:     100,
			Deleted:   50,
			Net:       50,
		},
		Failed: 1,
	}

	output := f.FormatBatchResult(result)

	// Should show error for repo2
	if !strings.Contains(output, "connection failed") {
		t.Error("Output should contain error message")
	}

	// Should show failed count in TOTAL
	if !strings.Contains(output, "(1 failed)") {
		t.Error("TOTAL should show failed count")
	}
}

func TestFormatter_formatNet(t *testing.T) {
	f := NewFormatter()

	tests := []struct {
		net  int
		want string
	}{
		{100, "+100"},
		{0, "+0"},
		{-50, "-50"},
	}

	for _, tt := range tests {
		got := f.formatNet(tt.net)
		if got != tt.want {
			t.Errorf("formatNet(%d) = %s, want %s", tt.net, got, tt.want)
		}
	}
}

type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}
