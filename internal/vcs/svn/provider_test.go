package svn

import (
	"context"
	"testing"
	"time"

	"github.com/cyenx/vcsstat/internal/model"
)

// mockRunner is a mock implementation of vcs.Runner for testing.
type mockRunner struct {
	stdout []byte
	stderr []byte
	err    error
}

func (m *mockRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	return m.stdout, m.stderr, m.err
}

func TestProvider_parseLogOutput(t *testing.T) {
	p := &Provider{}

	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<log>
<logentry revision="123">
<author>john</author>
<date>2024-01-15T10:30:00.000000Z</date>
<msg>Fix bug in login</msg>
</logentry>
<logentry revision="124">
<author>jane</author>
<date>2024-01-16T11:00:00.000000Z</date>
<msg>Add new feature</msg>
</logentry>
<logentry revision="125">
<author>john</author>
<date>2024-01-17T09:00:00.000000Z</date>
<msg>Update docs</msg>
</logentry>
</log>`)

	t.Run("filter by author", func(t *testing.T) {
		commits, err := p.parseLogOutput(xmlData, "john")
		if err != nil {
			t.Fatalf("parseLogOutput() error = %v", err)
		}
		if len(commits) != 2 {
			t.Errorf("parseLogOutput() got %d commits, want 2", len(commits))
		}
		if commits[0].ID != "123" || commits[1].ID != "125" {
			t.Errorf("parseLogOutput() wrong commit IDs")
		}
	})

	t.Run("no filter", func(t *testing.T) {
		commits, err := p.parseLogOutput(xmlData, "")
		if err != nil {
			t.Fatalf("parseLogOutput() error = %v", err)
		}
		if len(commits) != 3 {
			t.Errorf("parseLogOutput() got %d commits, want 3", len(commits))
		}
	})

	t.Run("case sensitive author match", func(t *testing.T) {
		commits, err := p.parseLogOutput(xmlData, "John")
		if err != nil {
			t.Fatalf("parseLogOutput() error = %v", err)
		}
		if len(commits) != 0 {
			t.Errorf("parseLogOutput() got %d commits, want 0 (case sensitive)", len(commits))
		}
	})
}

func TestProvider_parseDiffOutput(t *testing.T) {
	p := &Provider{}

	tests := []struct {
		name        string
		diff        string
		wantAdded   int
		wantDeleted int
	}{
		{
			name: "simple diff",
			diff: `Index: file.go
===================================================================
--- file.go	(revision 122)
+++ file.go	(revision 123)
@@ -1,3 +1,4 @@
 package main

+import "fmt"
+
 func main() {
-    println("hello")
+    fmt.Println("hello")
 }
`,
			wantAdded:   3,
			wantDeleted: 1,
		},
		{
			name: "only additions",
			diff: `Index: new.go
===================================================================
--- new.go	(nonexistent)
+++ new.go	(revision 123)
@@ -0,0 +1,5 @@
+package main
+
+func helper() {
+    return
+}
`,
			wantAdded:   5,
			wantDeleted: 0,
		},
		{
			name: "only deletions",
			diff: `Index: old.go
===================================================================
--- old.go	(revision 122)
+++ old.go	(nonexistent)
@@ -1,3 +0,0 @@
-package main
-
-func old() {}
`,
			wantAdded:   0,
			wantDeleted: 3,
		},
		{
			name: "binary file",
			diff: `Index: image.png
===================================================================
Cannot display: file marked as a binary type.
`,
			wantAdded:   0,
			wantDeleted: 0,
		},
		{
			name: "property change only",
			diff: `Index: script.sh
===================================================================
Property changes on: script.sh
___________________________________________________________________
Added: svn:executable
## -0,0 +1 ##
+*
`,
			wantAdded:   0,
			wantDeleted: 0,
		},
		{
			name:        "empty diff",
			diff:        "",
			wantAdded:   0,
			wantDeleted: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.parseDiffOutput([]byte(tt.diff))
			if got.Added != tt.wantAdded {
				t.Errorf("parseDiffOutput() Added = %d, want %d", got.Added, tt.wantAdded)
			}
			if got.Deleted != tt.wantDeleted {
				t.Errorf("parseDiffOutput() Deleted = %d, want %d", got.Deleted, tt.wantDeleted)
			}
		})
	}
}

func TestProvider_ListCommits(t *testing.T) {
	xmlOutput := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<log>
<logentry revision="100">
<author>john</author>
<date>2024-01-15T10:00:00.000000Z</date>
<msg>Test commit</msg>
</logentry>
</log>`)

	runner := &mockRunner{stdout: xmlOutput}
	p := NewProvider(runner)

	repo := model.RepoSpec{Location: "https://svn.example.com/repo"}
	query := model.CommitQuery{
		TimeRange: model.TimeRange{
			Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		},
		Author: "john",
	}

	commits, err := p.ListCommits(context.Background(), repo, query)
	if err != nil {
		t.Fatalf("ListCommits() error = %v", err)
	}
	if len(commits) != 1 {
		t.Fatalf("ListCommits() got %d commits, want 1", len(commits))
	}
	if commits[0].ID != "100" {
		t.Errorf("ListCommits() commit ID = %s, want 100", commits[0].ID)
	}
	if commits[0].Author != "john" {
		t.Errorf("ListCommits() author = %s, want john", commits[0].Author)
	}
}

func TestProvider_CommitStat(t *testing.T) {
	diffOutput := []byte(`Index: file.go
===================================================================
--- file.go	(revision 99)
+++ file.go	(revision 100)
@@ -1,2 +1,3 @@
 package main
+import "fmt"
 func main() {}
`)

	runner := &mockRunner{stdout: diffOutput}
	p := NewProvider(runner)

	repo := model.RepoSpec{Location: "https://svn.example.com/repo"}

	stat, err := p.CommitStat(context.Background(), repo, "100")
	if err != nil {
		t.Fatalf("CommitStat() error = %v", err)
	}
	if stat.Added != 1 {
		t.Errorf("CommitStat() Added = %d, want 1", stat.Added)
	}
	if stat.Deleted != 0 {
		t.Errorf("CommitStat() Deleted = %d, want 0", stat.Deleted)
	}
}
