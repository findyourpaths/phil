package datetime

import (
	"slices"
	"testing"
	"time"
)

// A weekday with a number before it is counted within a month. The number is
// no day and no hour. The expected values are read off the texts, which stand
// on the sites named beside them, and off the calendar: 28 January 2027 is the
// fourth Thursday of its month.
func TestParseCountedWeekday(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2026, Month: time.October, Day: 6}}}
	for _, tt := range []struct {
		in, want string // want is the first occurrence, or the hours alone
		weekday  time.Weekday
		nths     []int // none means that the text states no repetition
		until    string
	}{
		// nvcacademy.com, without and with the hours that follow
		{"4th Thursday of each month, January 28-December 16, 2027",
			"2027-01-28", time.Thursday, []int{4}, "2027-12-16"},
		{"4th Thursday of each month, January 28-December 16, 2027 (12 sessions) 11:00am to 12:30pm Pacific (California) Time • Check the time in your location Online via Zoom",
			"2027-01-28T11:00:00-08:00 - 2027-01-28T12:30:00-08:00", time.Thursday, []int{4}, "2027-12-16"},
		{"4th Thursday, January 28, 2027", "2027-01-28", 0, nil, ""},
		{"Dates: 4th Thursday, January 28, 2027", "2027-01-28", 0, nil, ""},
		// ieaninepoints.com
		{"1st Wednesday of the month from 5:30pm - 7:00pm PST", "T17:30:00 - T19:00:00", time.Wednesday, []int{1}, ""},
		{"3rd Tuesday of the month- 6:45pm-8:15pm", "T18:45:00 - T20:15:00", time.Tuesday, []int{3}, ""},
		{"last Saturday of every month, at 3pm SAST", "T15:00:00", time.Saturday, []int{-1}, ""},
		// a sign-up form that an older copy of the saved cases holds
		{"2nd & 4th Wednesday of the month, 7:00 - 8:30pm EST", "T19:00:00 - T20:30:00", time.Wednesday, []int{2, 4}, ""},
		// integrallife.com
		{"2nd and 4th Tuesdays at noon Eastern Time", "T12:00:00", time.Tuesday, []int{2, 4}, ""},
		{"second and fourth Wednesday of the month at 10 AM PT", "T10:00:00", time.Wednesday, []int{2, 4}, ""},
		{"first Saturday of each month at 2:00 PM PT", "T14:00:00", time.Saturday, []int{1}, ""},
		// consciousenneagram.com
		{"first Monday of every month, from 6-8p CST", "T18:00:00 - T20:00:00", time.Monday, []int{1}, ""},
	} {
		t.Run(tt.in, func(t *testing.T) {
			candidates, err := ParseCandidates(tt.in, opts)
			if err != nil || len(candidates) == 0 {
				t.Fatalf("no reading: %v", err)
			}
			best := candidates[0]
			if best.Err != nil || best.Ranges == nil {
				t.Fatalf("best reading = %v, %v", best.Ranges, best.Err)
			}
			recurrence := best.Ranges.Recurrence
			if got := NewRanges(best.Ranges.Items...).String(); got != tt.want {
				t.Errorf("best reading = %s, want %s", got, tt.want)
			}
			if len(tt.nths) == 0 {
				if recurrence != nil {
					t.Errorf("the text states no repetition, got %v", recurrence)
				}
				return
			}
			if recurrence == nil || recurrence.Frequency != FrequencyMonthly ||
				!slices.Equal(recurrence.Weekdays, []time.Weekday{tt.weekday}) || !slices.Equal(recurrence.NthWeekday, tt.nths) {
				t.Fatalf("recurrence = %+v, want monthly %v %s", recurrence, tt.nths, tt.weekday)
			}
			if got := recurrence.Until.String(); got != tt.until {
				t.Errorf("last day = %q, want %q", got, tt.until)
			}
		})
	}
}

// A day of the month beside its weekday stays a day.
func TestParseDayBesideWeekdayIsNotCounted(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2023, Month: time.January, Day: 1}}}
	for in, want := range map[string]string{
		"February 4th Saturday":                               "2023-02-04",
		"4th Sat February 2023":                               "2023-02-04",
		"4th Saturday February 2023":                          "2023-02-04",
		"3rd Friday February":                                 "2023-02-03",
		"Fri 3rd Feb - 4th Sat February, 2023":                "2023-02-03 - 2023-02-04",
		"Friday, October 2nd, 2026 Sunday, October 4th, 2026": "2026-10-02, 2026-10-04",
	} {
		got, err := Parse(in, opts)
		if err != nil || got.String() != want {
			t.Errorf("Parse(%q) = %v, %v; want %s", in, got, err, want)
		}
	}
}
