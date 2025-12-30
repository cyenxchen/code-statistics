[English](README.md) | [中文](README_zh.md)

# vcsstat

A command-line tool for collecting code statistics from version control repositories (Git and SVN) for a specific author within a given time range.

## Features

- **Multi-VCS Support** - Works with both Git and SVN repositories
- **Auto Detection** - Automatically detects VCS type from path or URL
- **Multiple Repositories** - Process multiple repos in a single command
- **Flexible Time Ranges** - Support for absolute dates, relative days/hours, and named weeks
- **Concurrent Processing** - Parallel repository and diff analysis for performance
- **Progress Tracking** - Visual progress bar for long-running operations
- **Zero Dependencies** - Built with Go standard library only

## Installation

### From Source

```bash
go install github.com/cyenx/vcsstat/cmd/vcsstat@latest
```

### Build Locally

```bash
git clone https://github.com/cyenx/vcsstat.git
cd vcsstat
go build -o vcsstat ./cmd/vcsstat
```

## Quick Start

```bash
# Count lines for author "john" in the last 7 days
vcsstat https://github.com/user/repo --author=john --time=7d

# Multiple repositories
vcsstat repo1 repo2 repo3 --author=alice --time=30d

# Using email as author filter
vcsstat . --author=john@example.com --time="this week"
```

## CLI Options

| Option | Default | Description |
|--------|---------|-------------|
| `--author` | *required* | Author name or email to filter (case-sensitive, exact match) |
| `--time` | `30d` | Time range for filtering commits |
| `--repo` | - | Repository URL(s), comma-separated or multiple flags |
| `--repo-file` | - | File containing repository URLs (one per line) |
| `--vcs` | `auto` | VCS type: `auto`, `git`, or `svn` |
| `--username` | - | VCS username for authentication |
| `--password` | - | VCS password for authentication |
| `--repo-concurrency` | `3` | Number of repositories to process in parallel |
| `--diff-concurrency` | `5` | Number of diffs to fetch in parallel |

## Time Range Formats

| Format | Example | Description |
|--------|---------|-------------|
| `YYYY` | `2024` | Entire year |
| `YYYY-MM` | `2024-12` | Entire month |
| `YYYY-MM-DD` | `2024-12-25` | Specific day |
| `Nd` | `7d`, `30d` | Past N days |
| `Nh` | `24h`, `48h` | Past N hours |
| `this week` | - | Current week (Monday to now) |
| `last week` | - | Previous week (Monday to Sunday) |

## Usage Examples

### Single Repository

```bash
# Last 7 days
vcsstat https://github.com/user/repo --author=john --time=7d

# Specific month
vcsstat /path/to/local/repo --author=alice --time=2024-12

# Current week
vcsstat . --author=bob --time="this week"
```

### Multiple Repositories

```bash
# Positional arguments
vcsstat repo1 repo2 repo3 --author=john --time=30d

# Comma-separated
vcsstat --repo=repo1,repo2,repo3 --author=john --time=30d

# Multiple --repo flags
vcsstat --repo=repo1 --repo=repo2 --author=john --time=30d

# From file
vcsstat --repo-file=repos.txt --author=john --time=30d
```

### SVN with Authentication

```bash
vcsstat https://svn.example.com/project \
  --author=john --time=30d \
  --username=svnuser --password=secret
```

### Custom Concurrency

```bash
vcsstat --repo=repo1,repo2,repo3 --author=alice \
  --time=30d --repo-concurrency=5 --diff-concurrency=10
```

## Output Example

```
================================================================================
Repository: https://github.com/user/repo
User:       john
Period:     2024-12-01 00:00:00 ~ 2024-12-31 23:59:59
Commits:    42
Added:      1234 lines
Deleted:    567 lines
Net:        +667 lines
================================================================================
                              TOTAL
Repositories: 2 (0 failed)
Commits:      85
Added:        2468 lines
Deleted:      1134 lines
Net:          +1334 lines
================================================================================
```

## Requirements

- Go 1.23+
- Git (for Git repositories)
- SVN (for SVN repositories)

## License

MIT License
