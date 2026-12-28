package datetime

import (
	"strings"
	"time"
)

// newDays returns the days printed for one month. An element such as "13-15"
// is a range of days and stays one.
func newDays(days []string, month, year any) []*DateTimeRange {
	var ranges []*DateTimeRange
	for _, day := range days {
		first, last, isRange := strings.Cut(day, "-")
		start := NewRawDateFromDMY(first, month, year)
		if isRange {
			ranges = append(ranges, NewRangeWithStartEndDates(start, NewRawDateFromDMY(last, month, year)))
			continue
		}
		ranges = append(ranges, NewRangeWithStartDate(start))
	}
	return ranges
}

// newDaysWithHours gives each day, or range of days, the hours printed after
// the list.
func newDaysWithHours(days []*DateTimeRange, start, end *Time, zone *TimeZone) *DateTimeRanges {
	hours := NewRange(NewDateTime(nil, start, zone), NewDateTime(nil, end, zone))
	ranges := NewRanges()
	for _, day := range days {
		last := day.Start.Date
		if day.End != nil {
			last = day.End.Date
		}
		ranges.Items = append(ranges.Items, newRangeOfDays(day.Start.Date, last, hours))
	}
	return ranges
}

// yearOfYearlessDays is the year that a day without one gets, or 0.
func yearOfYearlessDays(opts ParseOptions) int {
	if opts.DefaultYear == 0 && opts.MinDateTime != nil && opts.MinDateTime.Date != nil {
		return opts.MinDateTime.Date.Year
	}
	return opts.DefaultYear
}

// wrapListOfDays counts the days of a list, each with or without its hours, that follow December in
// January in the year after the one that yearless days get, as a block of dates does. A list that
// holds a range of several days stays as read. It can run twice on the same days.
func wrapListOfDays(ranges *DateTimeRanges, year int) {
	for _, item := range ranges.Items {
		if year == 0 || item == nil || item.Start == nil || item.Start.Date == nil || !endsOnItsDay(item) {
			return
		}
	}
	later, previous := 0, time.Month(0)
	for _, item := range ranges.Items {
		date := item.Start.Date
		if previous == time.December && date.Month == time.January {
			later++
		}
		if date.Year != year && date.Year != year+later {
			return
		}
		date.Year, previous = year+later, date.Month
		if item.End != nil && item.End.Date != nil {
			item.End.Date.Year = date.Year
		}
	}
}

// endsOnItsDay reports an item that is one day. Its end can hold the year of
// the list before the day got the one after it.
func endsOnItsDay(item *DateTimeRange) bool {
	if item.End == nil || item.End.Date == nil {
		return true
	}
	end, start := item.End.Date, item.Start.Date
	return end.Month == start.Month && end.Day == start.Day
}
