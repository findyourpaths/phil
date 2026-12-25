package datetime

import "strings"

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
