package datetime

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// lastWeekdayCount stands for "last" where the grammar reads a number.
const lastWeekdayCount = "0"

var weekdayCountsByWord = map[string]string{
	"first": "1st", "second": "2nd", "third": "3rd", "fourth": "4th", "fifth": "5th",
	"last": lastWeekdayCount + "th",
}

// weekdayCountWordRE matches a count in words before a weekday, directly or as
// the first of two: "last Saturday", "second and fourth Wednesday".
var weekdayCountWordRE = regexp.MustCompile(`(?i)\b(first|second|third|fourth|fifth|last)(\s+(?:(?:and|&)\s+\w+\s+)?(?:mon|tues|wednes|thurs|fri|satur|sun)days?\b)`)

// numberWeekdayCounts writes "second and fourth Wednesday" as "2nd and 4th
// Wednesday", the form that the grammar reads. The words stay as they are
// elsewhere, as in "first session".
func numberWeekdayCounts(input string) string {
	for weekdayCountWordRE.MatchString(input) {
		input = weekdayCountWordRE.ReplaceAllStringFunc(input, func(match string) string {
			sub := weekdayCountWordRE.FindStringSubmatch(match)
			return weekdayCountsByWord[strings.ToLower(sub[1])] + sub[2]
		})
	}
	return input
}

// newCountedWeekday reads "2nd and 4th Tuesdays" as a monthly recurrence. A
// singular weekday that no "of each month" follows states no repetition, so it
// has no frequency.
func newCountedWeekday(counts []string, weekdayName string, eachMonth bool) *Recurrence {
	weekday, ok := recurrenceWeekday(weekdayName)
	if !ok {
		panic(fmt.Sprintf("semantic error: %q is no weekday", weekdayName))
	}
	rec := &Recurrence{Weekdays: []time.Weekday{weekday}}
	for _, count := range counts {
		nth, err := strconv.Atoi(count)
		if err != nil || nth > 5 {
			panic(fmt.Sprintf("semantic error: no month has %s %ss", count, weekday))
		}
		if count == lastWeekdayCount {
			nth = -1
		}
		rec.NthWeekday = append(rec.NthWeekday, nth)
	}
	if eachMonth || strings.HasSuffix(strings.ToLower(weekdayName), "s") {
		rec.Frequency = FrequencyMonthly
	}
	return rec
}

// newCountedWeekdayRanges joins a counted weekday to the date, the days or the
// hours printed after it. A range of days bounds the series: its first day is
// the first occurrence and its last day the end.
func newCountedWeekdayRanges(rec *Recurrence, rng *DateTimeRange) *DateTimeRanges {
	if rec.Frequency == 0 {
		return NewRanges(rng)
	}
	if end := rng.End; end != nil && end.Date != nil && end.Date.String() != rng.Start.Date.String() {
		rec.Until = NewDateTime(end.Date, nil, nil).Date
		if rng.End = nil; end.Time != nil {
			rng = NewRange(rng.Start, NewDateTime(rng.Start.Date, end.Time, rng.Start.TimeZone))
		}
	}
	return NewRecurringRanges(rng, rec)
}
