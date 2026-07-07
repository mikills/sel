package calc

import (
	"fmt"
	"strings"
	"time"
)

func AddMonths(date time.Time, months int64) time.Time {
	return date.AddDate(0, int(months), 0)
}

func MonthsBetween(start, end time.Time) int64 {
	months := int64((end.Year()-start.Year())*12 + int(end.Month()-start.Month()))
	if end.Day() < start.Day() {
		months--
	}
	return months
}

func DayCountByConvention(start, end time.Time, convention string) (float64, error) {
	switch strings.ToUpper(convention) {
	case "ACT/365", "ACTUAL/365":
		return end.Sub(start).Hours() / 24 / 365, nil
	case "ACT/360", "ACTUAL/360":
		return end.Sub(start).Hours() / 24 / 360, nil
	case "30/360":
		return Thirty360DayCount(start, end) / 360, nil
	default:
		return 0, fmt.Errorf("unsupported day count convention %q", convention)
	}
}

func Thirty360DayCount(start, end time.Time) float64 {
	startDay := start.Day()
	endDay := end.Day()
	if startDay == 31 {
		startDay = 30
	}
	if endDay == 31 && startDay == 30 {
		endDay = 30
	}
	years := end.Year() - start.Year()
	months := int(end.Month() - start.Month())
	days := endDay - startDay
	return float64(360*years + 30*months + days)
}
