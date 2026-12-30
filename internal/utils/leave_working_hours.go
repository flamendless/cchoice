package utils

import (
	"strconv"
	"time"

	"cchoice/internal/constants"
	"cchoice/internal/enums"
)

// LeaveWorkingHoursSummary is the result of counting working days/hours in a leave date range.
type LeaveWorkingHoursSummary struct {
	InvalidRange        bool
	WorkingDays         int
	WorkingHours        float64
	UsedDefaultSchedule bool
}

// ScheduledHoursPerDay returns shift length from schedule times, or DefaultLeaveHoursPerDay.
func ScheduledHoursPerDay(timeInSchedule, timeOutSchedule string) (hours float64, usedDefault bool) {
	inM, inOk := TimeToMinutes(timeInSchedule)
	outM, outOk := TimeToMinutes(timeOutSchedule)
	if inOk && outOk && outM > inM {
		return float64(outM-inM) / 60, false
	}
	return constants.DefaultLeaveHoursPerDay, true
}

func holidaySkipsWork(ht enums.HolidayType) bool {
	switch ht {
	case enums.HOLIDAY_TYPE_PUBLIC, enums.HOLIDAY_TYPE_REGULAR, enums.HOLIDAY_TYPE_SPECIAL_NON_WORKING:
		return true
	case enums.HOLIDAY_TYPE_SPECIAL_WORKING:
		return false
	default:
		return false
	}
}

func isWeekend(d time.Time) bool {
	wd := d.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// LeaveWorkingHoursBetween counts Mon–Fri working days (plus special-working holidays, minus non-working holidays)
// from start through end inclusive in PH calendar dates. holidays maps YYYY-MM-DD to holiday type.
func LeaveWorkingHoursBetween(
	startDate, endDate time.Time,
	timeInSchedule, timeOutSchedule string,
	holidays map[string]enums.HolidayType,
) LeaveWorkingHoursSummary {
	startDate = dateOnlyPH(startDate)
	endDate = dateOnlyPH(endDate)
	if endDate.Before(startDate) {
		return LeaveWorkingHoursSummary{InvalidRange: true}
	}
	hoursPerDay, usedDefault := ScheduledHoursPerDay(timeInSchedule, timeOutSchedule)
	var days int
	var totalHours float64
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		iso := d.Format(constants.DateLayoutISO)
		if ht, ok := holidays[iso]; ok {
			if holidaySkipsWork(ht) {
				continue
			}
			days++
			totalHours += hoursPerDay
			continue
		}
		if isWeekend(d) {
			continue
		}
		days++
		totalHours += hoursPerDay
	}
	return LeaveWorkingHoursSummary{
		WorkingDays:         days,
		WorkingHours:        totalHours,
		UsedDefaultSchedule: usedDefault,
	}
}

func dateOnlyPH(t time.Time) time.Time {
	t = t.In(phLocation)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, phLocation)
}

func FormatWorkingDaysLabel(days int) string {
	if days == 1 {
		return "1 working day"
	}
	return strconv.Itoa(days) + " working days"
}