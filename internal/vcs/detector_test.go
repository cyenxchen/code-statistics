package vcs

import (
	"testing"

	"github.com/cyenx/vcsstat/internal/model"
)

func TestDetector_detectFromURL(t *testing.T) {
	d := NewDetector()

	tests := []struct {
		name     string
		location string
		want     model.VCSKind
	}{
		// Git patterns
		{"git@ prefix", "git@github.com:user/repo.git", model.VCSGit},
		{"git:// prefix", "git://github.com/user/repo.git", model.VCSGit},
		{".git suffix", "https://github.com/user/repo.git", model.VCSGit},
		{"ssh://git@", "ssh://git@github.com/user/repo.git", model.VCSGit},

		// SVN patterns
		{"svn:// prefix", "svn://svn.example.com/repo", model.VCSSVN},
		{"svn+ssh:// prefix", "svn+ssh://svn.example.com/repo", model.VCSSVN},
		{"contains /svn/", "https://example.com/svn/project", model.VCSSVN},
		{"contains /subversion/", "https://example.com/subversion/project", model.VCSSVN},

		// Unknown
		{"plain https", "https://example.com/repo", model.VCSUnknown},
		{"plain http", "http://example.com/repo", model.VCSUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := d.detectFromURL(tt.location)
			if got != tt.want {
				t.Errorf("detectFromURL(%q) = %v, want %v", tt.location, got, tt.want)
			}
		})
	}
}

func TestDetector_isLocalPath(t *testing.T) {
	d := NewDetector()

	tests := []struct {
		name     string
		location string
		want     bool
	}{
		{"absolute unix path", "/home/user/repo", true},
		{"relative path ./", "./repo", true},
		{"relative path ../", "../repo", true},
		{"windows path", "C:\\Users\\repo", true},
		{"https url", "https://github.com/user/repo", false},
		{"git@ url", "git@github.com:user/repo.git", false},
		{"svn:// url", "svn://svn.example.com/repo", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := d.isLocalPath(tt.location)
			if got != tt.want {
				t.Errorf("isLocalPath(%q) = %v, want %v", tt.location, got, tt.want)
			}
		})
	}
}
