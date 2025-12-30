package vcs

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/cyenx/vcsstat/internal/model"
)

// Detector detects the VCS type from a repository location.
type Detector struct{}

// NewDetector creates a new Detector.
func NewDetector() *Detector {
	return &Detector{}
}

// Detect determines the VCS type from the repository location.
// Returns the detected VCSKind and whether detection was successful.
func (d *Detector) Detect(location string) model.VCSKind {
	// Check if it's a local path
	if d.isLocalPath(location) {
		return d.detectLocalPath(location)
	}

	// Check URL patterns
	return d.detectFromURL(location)
}

func (d *Detector) isLocalPath(location string) bool {
	// Absolute path or relative path starting with . or /
	if strings.HasPrefix(location, "/") ||
		strings.HasPrefix(location, "./") ||
		strings.HasPrefix(location, "../") ||
		strings.HasPrefix(location, ".\\") ||
		strings.HasPrefix(location, "..\\") {
		return true
	}
	// Windows absolute path
	if len(location) >= 2 && location[1] == ':' {
		return true
	}
	// Check if path exists locally
	_, err := os.Stat(location)
	return err == nil
}

func (d *Detector) detectLocalPath(location string) model.VCSKind {
	// Check for .git directory
	gitDir := filepath.Join(location, ".git")
	if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
		return model.VCSGit
	}

	// Check for .svn directory
	svnDir := filepath.Join(location, ".svn")
	if info, err := os.Stat(svnDir); err == nil && info.IsDir() {
		return model.VCSSVN
	}

	return model.VCSUnknown
}

func (d *Detector) detectFromURL(location string) model.VCSKind {
	loc := strings.ToLower(location)

	// Git patterns
	if strings.HasPrefix(loc, "git@") ||
		strings.HasPrefix(loc, "git://") ||
		strings.HasPrefix(loc, "ssh://git@") ||
		strings.HasSuffix(loc, ".git") {
		return model.VCSGit
	}

	// SVN patterns
	if strings.HasPrefix(loc, "svn://") ||
		strings.HasPrefix(loc, "svn+ssh://") ||
		strings.Contains(loc, "/svn/") ||
		strings.Contains(loc, "/subversion/") {
		return model.VCSSVN
	}

	// For http(s) URLs, we can't reliably detect
	return model.VCSUnknown
}
