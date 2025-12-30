// Package output provides output formatting functionality.
package output

import (
	"fmt"
	"strings"

	"github.com/cyenx/vcsstat/internal/model"
)

const separator = "================================================================================"

// Formatter formats the output.
type Formatter struct{}

// NewFormatter creates a new Formatter.
func NewFormatter() *Formatter {
	return &Formatter{}
}

// FormatBatchResult formats a BatchResult for display.
func (f *Formatter) FormatBatchResult(result model.BatchResult) string {
	var sb strings.Builder

	// Format each repository result
	for _, rr := range result.RepoResults {
		sb.WriteString(separator)
		sb.WriteString("\n")

		if rr.Err != nil {
			sb.WriteString(fmt.Sprintf("Repository: %s\n", rr.Repo.Location))
			sb.WriteString(fmt.Sprintf("Error:      %s\n", rr.Err.Error()))
		} else {
			sb.WriteString(f.formatResult(rr.Result))

			// Format warnings if any
			if len(rr.Warnings) > 0 {
				sb.WriteString(fmt.Sprintf("Warnings:   %d commits failed to get diff\n", len(rr.Warnings)))
			}
		}
	}

	// Format total if more than one repository
	if len(result.RepoResults) > 1 {
		sb.WriteString(separator)
		sb.WriteString("\n")
		sb.WriteString(f.formatTotal(result))
	}

	sb.WriteString(separator)
	sb.WriteString("\n")

	return sb.String()
}

func (f *Formatter) formatResult(r model.Result) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Repository: %s\n", r.RepoURL))
	sb.WriteString(fmt.Sprintf("User:       %s\n", r.Author))
	sb.WriteString(fmt.Sprintf("Period:     %s ~ %s\n",
		r.TimeRange.Start.Format("2006-01-02 15:04:05"),
		r.TimeRange.End.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("Commits:    %d\n", r.CommitNum))
	sb.WriteString(fmt.Sprintf("Added:      %d lines\n", r.Added))
	sb.WriteString(fmt.Sprintf("Deleted:    %d lines\n", r.Deleted))
	sb.WriteString(fmt.Sprintf("Net:        %s lines\n", f.formatNet(r.Net)))

	return sb.String()
}

func (f *Formatter) formatTotal(result model.BatchResult) string {
	var sb strings.Builder

	sb.WriteString("                              TOTAL\n")
	sb.WriteString(fmt.Sprintf("Repositories: %d", len(result.RepoResults)))
	if result.Failed > 0 {
		sb.WriteString(fmt.Sprintf(" (%d failed)", result.Failed))
	}
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("Commits:      %d\n", result.Total.CommitNum))
	sb.WriteString(fmt.Sprintf("Added:        %d lines\n", result.Total.Added))
	sb.WriteString(fmt.Sprintf("Deleted:      %d lines\n", result.Total.Deleted))
	sb.WriteString(fmt.Sprintf("Net:          %s lines\n", f.formatNet(result.Total.Net)))

	return sb.String()
}

func (f *Formatter) formatNet(net int) string {
	if net >= 0 {
		return fmt.Sprintf("+%d", net)
	}
	return fmt.Sprintf("%d", net)
}
