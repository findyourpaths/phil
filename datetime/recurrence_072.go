package datetime

import (
	"fmt"
	"strings"
	"time"
)

// newRangeOfDays propagates the range's explicit year before combining its days
// with the hours printed after them. With one clock the last day has none.
func newRangeOfDays(startDate, endDate *Date, hours *DateTimeRange) *DateTimeRange {
	days := NewRangeWithStartEndDates(startDate, endDate)
	if hours == nil {
		return days
	}
	var endTime *Time
	if hours.End != nil {
		endTime = hours.End.Time
	}
	return NewRange(
		NewDateTime(days.Start.Date, hours.Start.Time, hours.Start.TimeZone),
		NewDateTime(days.End.Date, endTime, hours.Start.TimeZone),
	)
}

// newRangesOfDays gives two daily sessions the same days. A zone printed only
// after the second session is that of both.
func newRangesOfDays(startDate, endDate *Date, first, second *DateTimeRange) *DateTimeRanges {
	if first.Start.TimeZone == nil {
		first.Start.TimeZone = second.Start.TimeZone
	}
	return NewRanges(newRangeOfDays(startDate, endDate, first), newRangeOfDays(startDate, endDate, second))
}

// newBoundedWeeklyRanges composes a grammar-recognized plural weekday series.
// The date range bounds the series; its first occurrence has only the stated
// clock duration. A singular weekday does not authorize a recurrence reading.
func newBoundedWeeklyRanges(startDate, untilDate *Date, startTime, endTime *Time, zone *TimeZone, weekdayName string) *DateTimeRanges {
	weekday, ok := recurrenceWeekday(weekdayName)
	if !ok || !strings.HasSuffix(strings.ToLower(weekdayName), "days") {
		panic(fmt.Sprintf("semantic error: bounded weekly series requires a plural weekday, got %q", weekdayName))
	}
	bounds := NewRangeWithStartEndDates(startDate, untilDate)
	first := NewRange(
		NewDateTime(bounds.Start.Date, startTime, zone),
		NewDateTime(bounds.Start.Date, endTime, zone),
	)
	return NewRecurringRanges(first, &Recurrence{
		Frequency: FrequencyWeekly,
		Weekdays:  []time.Weekday{weekday},
		Until:     bounds.End.Date,
	})
}
