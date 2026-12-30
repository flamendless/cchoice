package utils

import (
	"testing"
	"time"

	"cchoice/internal/constants"
	"cchoice/internal/enums"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustDate(t *testing.T, iso string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation(constants.DateLayoutISO, iso, phLocation)
	require.NoError(t, err)
	return parsed
}

func TestLeaveWorkingHoursBetween(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		start     string
		end       string
		timeIn    string
		timeOut   string
		holidays  map[string]enums.HolidayType
		wantDays  int
		wantHours float64
		invalid   bool
		defSched  bool
	}{
		{
			name:      "invalid range",
			start:     "2026-01-10",
			end:       "2026-01-09",
			wantHours: 0,
			invalid:   true,
		},
		{
			name:      "single weekday default schedule",
			start:     "2026-01-05",
			end:       "2026-01-05",
			wantDays:  1,
			wantHours: 8,
			defSched:  true,
		},
		{
			name:      "Mon to Fri one week",
			start:     "2026-01-05",
			end:       "2026-01-09",
			wantDays:  5,
			wantHours: 40,
			defSched:  true,
		},
		{
			name:      "spans weekend",
			start:     "2026-01-09",
			end:       "2026-01-12",
			wantDays:  2,
			wantHours: 16,
			defSched:  true,
		},
		{
			name:      "staff schedule 9h",
			start:     "2026-01-05",
			end:       "2026-01-05",
			timeIn:    "08:00",
			timeOut:   "17:00",
			wantDays:  1,
			wantHours: 9,
		},
		{
			name:      "public holiday skips weekday",
			start:     "2026-01-05",
			end:       "2026-01-07",
			holidays:  map[string]enums.HolidayType{"2026-01-06": enums.HOLIDAY_TYPE_PUBLIC},
			wantDays:  2,
			wantHours: 16,
			defSched:  true,
		},
		{
			name:      "special working on Saturday counts",
			start:     "2026-01-10",
			end:       "2026-01-10",
			holidays:  map[string]enums.HolidayType{"2026-01-10": enums.HOLIDAY_TYPE_SPECIAL_WORKING},
			wantDays:  1,
			wantHours: 8,
			defSched:  true,
		},
		{
			name:      "Mon to Wed three working days not 72 calendar hours",
			start:     "2026-01-05",
			end:       "2026-01-07",
			wantDays:  3,
			wantHours: 24,
			defSched:  true,
		},
		{
			name:      "multi week span weekdays only",
			start:     "2026-01-05",
			end:       "2026-01-23",
			wantDays:  15,
			wantHours: 120,
			defSched:  true,
		},
		{
			name:      "weekend only range",
			start:     "2026-01-10",
			end:       "2026-01-11",
			wantDays:  0,
			wantHours: 0,
			defSched:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := LeaveWorkingHoursBetween(
				mustDate(t, tt.start),
				mustDate(t, tt.end),
				tt.timeIn,
				tt.timeOut,
				tt.holidays,
			)
			if tt.invalid {
				assert.True(t, got.InvalidRange)
				return
			}
			assert.False(t, got.InvalidRange)
			assert.Equal(t, tt.wantDays, got.WorkingDays)
			assert.InDelta(t, tt.wantHours, got.WorkingHours, 0.001)
			assert.Equal(t, tt.defSched, got.UsedDefaultSchedule)
		})
	}
}