// Package timerange provides time range parsing functionality.
package timerange

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cyenx/vcsstat/internal/model"
)

// Parser parses time range strings into TimeRange.
type Parser struct {
	now func() time.Time
	loc *time.Location
}

// NewParser creates a new Parser with the given location.
// If loc is nil, local time zone is used.
func NewParser(loc *time.Location) *Parser {
	if loc == nil {
		loc = time.Local
	}
	return &Parser{
		now: time.Now,
		loc: loc,
	}
}

// Parse parses the input string and returns a TimeRange.
// Supported formats:
//   - YYYY (year): 2024
//   - YYYY-MM (month): 2024-01
//   - YYYY-MM-DD (date): 2024-01-15
//   - "this week", "thisweek": current week (Monday to now)
//   - "last week", "lastweek": previous week (Monday to Sunday)
//   - Nd (days): 7d, 30d (past N days)
//   - Nh (hours): 24h, 48h (past N hours)
func (p *Parser) Parse(input string) (model.TimeRange, error) {
	input = strings.TrimSpace(strings.ToLower(input))
	now := p.now().In(p.loc)

	// Try relative time patterns first
	if tr, ok := p.parseRelative(input, now); ok {
		return tr, nil
	}

	// Try absolute date patterns
	if tr, ok := p.parseAbsolute(input, now); ok {
		return tr, nil
	}

	return model.TimeRange{}, fmt.Errorf("unsupported time range format: %s", input)
}

var (
	patternDays  = regexp.MustCompile(`^(\d+)d$`)
	patternHours = regexp.MustCompile(`^(\d+)h$`)
)

func (p *Parser) parseRelative(input string, now time.Time) (model.TimeRange, bool) {
	// this week
	if input == "this week" || input == "thisweek" {
		start := p.startOfWeek(now)
		return model.TimeRange{Start: start, End: now}, true
	}

	// last week
	if input == "last week" || input == "lastweek" {
		thisWeekStart := p.startOfWeek(now)
		lastWeekStart := thisWeekStart.AddDate(0, 0, -7)
		return model.TimeRange{Start: lastWeekStart, End: thisWeekStart}, true
	}

	// Nd (days)
	if m := patternDays.FindStringSubmatch(input); m != nil {
		days, err := strconv.Atoi(m[1])
		if err != nil || days <= 0 {
			return model.TimeRange{}, false
		}
		start := now.AddDate(0, 0, -days)
		return model.TimeRange{Start: start, End: now}, true
	}

	// Nh (hours)
	if m := patternHours.FindStringSubmatch(input); m != nil {
		hours, err := strconv.Atoi(m[1])
		if err != nil || hours <= 0 {
			return model.TimeRange{}, false
		}
		start := now.Add(-time.Duration(hours) * time.Hour)
		return model.TimeRange{Start: start, End: now}, true
	}

	return model.TimeRange{}, false
}

func (p *Parser) parseAbsolute(input string, now time.Time) (model.TimeRange, bool) {
	// YYYY-MM-DD
	if t, err := time.ParseInLocation("2006-01-02", input, p.loc); err == nil {
		start := t
		end := t.AddDate(0, 0, 1)
		return model.TimeRange{Start: start, End: end}, true
	}

	// YYYY-MM
	if t, err := time.ParseInLocation("2006-01", input, p.loc); err == nil {
		start := t
		end := t.AddDate(0, 1, 0)
		return model.TimeRange{Start: start, End: end}, true
	}

	// YYYY
	if t, err := time.ParseInLocation("2006", input, p.loc); err == nil {
		start := t
		end := t.AddDate(1, 0, 0)
		return model.TimeRange{Start: start, End: end}, true
	}

	return model.TimeRange{}, false
}

// startOfWeek returns the Monday 00:00:00 of the week containing t.
func (p *Parser) startOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday is 7
	}
	daysToMonday := weekday - 1
	monday := t.AddDate(0, 0, -daysToMonday)
	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, p.loc)
}
