package timerange

import (
	"testing"
	"time"
)

func TestParser_Parse(t *testing.T) {
	// Fixed time for testing: 2024-03-15 14:30:00 (Friday)
	fixedNow := time.Date(2024, 3, 15, 14, 30, 0, 0, time.UTC)

	p := &Parser{
		now: func() time.Time { return fixedNow },
		loc: time.UTC,
	}

	tests := []struct {
		name      string
		input     string
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{
			name:      "year",
			input:     "2024",
			wantStart: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "month",
			input:     "2024-01",
			wantStart: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "day",
			input:     "2024-01-15",
			wantStart: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "this week",
			input:     "this week",
			wantStart: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC), // Monday
			wantEnd:   fixedNow,
		},
		{
			name:      "thisweek (no space)",
			input:     "thisweek",
			wantStart: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC),
			wantEnd:   fixedNow,
		},
		{
			name:      "last week",
			input:     "last week",
			wantStart: time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC),  // Last Monday
			wantEnd:   time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC), // This Monday
		},
		{
			name:      "7d",
			input:     "7d",
			wantStart: time.Date(2024, 3, 8, 14, 30, 0, 0, time.UTC),
			wantEnd:   fixedNow,
		},
		{
			name:      "30d",
			input:     "30d",
			wantStart: time.Date(2024, 2, 14, 14, 30, 0, 0, time.UTC),
			wantEnd:   fixedNow,
		},
		{
			name:      "24h",
			input:     "24h",
			wantStart: time.Date(2024, 3, 14, 14, 30, 0, 0, time.UTC),
			wantEnd:   fixedNow,
		},
		{
			name:      "48h",
			input:     "48h",
			wantStart: time.Date(2024, 3, 13, 14, 30, 0, 0, time.UTC),
			wantEnd:   fixedNow,
		},
		{
			name:    "invalid format",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := p.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if !got.Start.Equal(tt.wantStart) {
				t.Errorf("Parse() Start = %v, want %v", got.Start, tt.wantStart)
			}
			if !got.End.Equal(tt.wantEnd) {
				t.Errorf("Parse() End = %v, want %v", got.End, tt.wantEnd)
			}
		})
	}
}

func TestParser_startOfWeek(t *testing.T) {
	p := &Parser{loc: time.UTC}

	tests := []struct {
		name string
		time time.Time
		want time.Time
	}{
		{
			name: "Monday",
			time: time.Date(2024, 3, 11, 10, 0, 0, 0, time.UTC),
			want: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Friday",
			time: time.Date(2024, 3, 15, 14, 30, 0, 0, time.UTC),
			want: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Sunday",
			time: time.Date(2024, 3, 17, 23, 59, 0, 0, time.UTC),
			want: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Saturday",
			time: time.Date(2024, 3, 16, 12, 0, 0, 0, time.UTC),
			want: time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.startOfWeek(tt.time)
			if !got.Equal(tt.want) {
				t.Errorf("startOfWeek() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParser_CaseInsensitive(t *testing.T) {
	fixedNow := time.Date(2024, 3, 15, 14, 30, 0, 0, time.UTC)
	p := &Parser{
		now: func() time.Time { return fixedNow },
		loc: time.UTC,
	}

	inputs := []string{"THIS WEEK", "This Week", "this week", "THISWEEK", "ThisWeek"}
	expectedStart := time.Date(2024, 3, 11, 0, 0, 0, 0, time.UTC)

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			got, err := p.Parse(input)
			if err != nil {
				t.Errorf("Parse(%q) error = %v", input, err)
				return
			}
			if !got.Start.Equal(expectedStart) {
				t.Errorf("Parse(%q) Start = %v, want %v", input, got.Start, expectedStart)
			}
		})
	}
}
