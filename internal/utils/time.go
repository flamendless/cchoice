package utils

import (
	"fmt"
	"time"

	"cchoice/internal/constants"
	"cchoice/internal/errs"
)

var phLocation *time.Location

func init() {
	var err error
	phLocation, err = time.LoadLocation("Asia/Manila")
	if err != nil {
		phLocation = time.FixedZone("PHT", 8*60*60)
	}
}

func NowPH() time.Time {
	return time.Now().In(phLocation)
}

// ParseLeaveGrantValidFromDatePH is the first second of dateISO in Asia/Manila, stored as UTC.
func ParseLeaveGrantValidFromDatePH(dateISO string) (time.Time, error) {
	day, err := parseDateOnlyPH(dateISO)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, phLocation).UTC(), nil
}

// ParseLeaveGrantValidUntilDatePH is the last second of dateISO in Asia/Manila, stored as UTC.
func ParseLeaveGrantValidUntilDatePH(dateISO string) (time.Time, error) {
	day, err := parseDateOnlyPH(dateISO)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, phLocation).UTC(), nil
}

// FormatLeaveCreditValidityDateDisplay shows the PH calendar date for a UTC-stored grant validity timestamp.
func FormatLeaveCreditValidityDateDisplay(storedUTC string) string {
	if storedUTC == "" {
		return ""
	}
	t, err := time.Parse(constants.DateTimeLayoutISO, storedUTC)
	if err != nil {
		return ConvertToPH(storedUTC)
	}
	return t.In(phLocation).Format(constants.DateLayoutISO)
}

func parseDateOnlyPH(dateISO string) (time.Time, error) {
	if dateISO == "" {
		return time.Time{}, errs.ErrTimeParse
	}
	day, err := time.ParseInLocation(constants.DateLayoutISO, dateISO, phLocation)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: %w", dateISO, err)
	}
	return day, nil
}

func ParseDateAndTimePH(dateISO, timeStr string) (time.Time, error) {
	if dateISO == "" {
		return time.Time{}, errs.ErrTimeParse
	}
	day, err := time.ParseInLocation(constants.DateLayoutISO, dateISO, phLocation)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: %w", dateISO, err)
	}
	if timeStr == "" {
		timeStr = "00:00"
	}
	parsedTime, ok := TimeToMinutes(timeStr)
	if !ok {
		return time.Time{}, fmt.Errorf("invalid time %q", timeStr)
	}
	hour := parsedTime / 60
	min := parsedTime % 60
	dt := time.Date(day.Year(), day.Month(), day.Day(), hour, min, 0, 0, phLocation)
	return dt.UTC(), nil
}

func FormatDateTimeUTCStorage(t time.Time) string {
	return t.UTC().Format(constants.DateTimeLayoutISO)
}

func ParseOnlyBeforePH(value string) (time.Time, error) {
	if value == "" {
		now := NowPH()
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, phLocation)
		return start.UTC(), nil
	}

	if t, err := time.ParseInLocation(constants.DateTimeLayoutISO, value, phLocation); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.ParseInLocation(constants.DateLayoutISO, value, phLocation); err == nil {
		start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, phLocation)
		return start.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("invalid only-before value %q", value)
}

func ConvertToPH(datetimeStr string) string {
	if datetimeStr == "" {
		return ""
	}
	t, err := time.Parse(constants.DateTimeLayoutISO, datetimeStr)
	if err != nil {
		return datetimeStr
	}
	return t.In(phLocation).Format(constants.DateTimeLayoutISO)
}

func FormatTimePH(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().In(phLocation).Format(constants.DateTimeLayoutISO)
}

func TimeToMinutes(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	layouts := []string{
		constants.DateTimeLayoutISO,
		constants.TimeLayoutHHMMSS,
		constants.TimeLayoutHHMM,
	}
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t.Hour()*60 + t.Minute(), true
		}
	}
	return 0, false
}

func FormatDurationFromMinutes(m int) string {
	if m < 0 {
		return "-"
	}
	h := m / 60
	min := m % 60
	return fmt.Sprintf("%dh %dm", h, min)
}

func ExtractTimeToPH(datetimeStr string) string {
	if datetimeStr == "" {
		return ""
	}
	t, err := time.Parse(constants.DateTimeLayoutISO, datetimeStr)
	if err != nil {
		return datetimeStr
	}
	return t.In(phLocation).Format(constants.TimeLayoutHHMMSS)
}

func ParseAttendanceDate(date string) string {
	if date == "" {
		return time.Now().Format(constants.DateLayoutISO)
	}
	if _, err := time.Parse(constants.DateLayoutISO, date); err != nil {
		return time.Now().Format(constants.DateLayoutISO)
	}
	return date
}

func GetTotalDaysBetweenDates(startDate string, endDate string) (int, error) {
	dtStart, err := time.Parse(constants.DateLayoutISO, startDate)
	if err != nil {
		return 0, err
	}
	dtEnd, err := time.Parse(constants.DateLayoutISO, endDate)
	if err != nil {
		return 0, err
	}
	totalDays := (dtEnd.Sub(dtStart).Hours() / 24) + 1
	return int(totalDays), nil
}
