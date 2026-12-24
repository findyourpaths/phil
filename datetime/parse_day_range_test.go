package datetime

import (
	"testing"
	"time"
)

// A range of days that names its month once takes the hours printed after it,
// as the range that names the month twice does. The expected values are read
// off the texts. The July and August ones stand on roxannemanning.com, and the
// one with a single clock, which starts the day, on ifs-institute.com.
func TestParseDayRangeWithHours(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2026, Month: time.July, Day: 1}}}
	const pacific = "2026-07-09T10:30:00-07:00 - 2026-07-30T12:30:00-07:00"
	for _, tt := range []struct{ in, want string }{
		{"July 9 – 30, 2026 10:30am - 12:30pm Pacific Time", pacific},
		{"July 9 - 30, 2026 10:30am - 12:30pm Pacific Time", pacific},
		{"July 9 – July 30, 2026 10:30am - 12:30pm Pacific Time", pacific},
		{"9 – 30 July 2026 10:30am - 12:30pm Pacific Time", pacific},
		{"July 9 – 30, 2026 10:30am", "2026-07-09T10:30:00 - 2026-07-30"},
		{"Schedule September 14-19, 2026 Start at 08am EDT", "2026-09-14T08:00:00-04:00 - 2026-09-19"},
		{"July 9 – 30, 2026", "2026-07-09 - 2026-07-30"},
		{"July 9 – 30", "2026-07-09 - 2026-07-30"},
		{"July 9 – 30 10:30am - 12:30pm", "2026-07-09T10:30:00 - 2026-07-30T12:30:00"},
		// After two whole dates the one clock stays with the second.
		{"July 9 – August 30, 2026 at 10:30am ET", "2026-07-09 - 2026-08-30T10:30:00-04:00"},
		// Two sessions a day, each on all four days.
		{"August 20 – 23, 2026 9:00–11:30am & 1:30–4:00pm PT, Daily",
			"2026-08-20T09:00:00-07:00 - 2026-08-23T11:30:00-07:00, 2026-08-20T13:30:00-07:00 - 2026-08-23T16:00:00-07:00"},
	} {
		t.Run(tt.in, func(t *testing.T) {
			candidates, err := ParseCandidates(tt.in, opts)
			if err != nil || len(candidates) == 0 {
				t.Fatalf("no reading: %v", err)
			}
			if best := candidates[0]; best.Err != nil || best.Ranges.String() != tt.want {
				t.Errorf("best reading = %v, %v; want %s", best.Ranges, best.Err, tt.want)
			}
		})
	}
}

// The number in a day count, as ifs-institute.com prints it, is no hour.
func TestParseDayRangeWithDayCount(t *testing.T) {
	const in = "July 26–28, 2026 (3 days)"
	got, err := Parse(in, ParseOptions{})
	if err != nil || got.String() != "2026-07-26 - 2026-07-28" {
		t.Errorf("Parse(%q) = %v, %v; want the three days without a clock", in, got, err)
	}
}
