package ical

import (
	"testing"
	"time"

	"github.com/findyourpaths/phil/datetime"
)

func TestFormatRRule(t *testing.T) {
	tests := []struct {
		name string
		rec  *datetime.Recurrence
		want string
	}{
		{
			name: "weekly_interval",
			rec: &datetime.Recurrence{
				Frequency: datetime.FrequencyWeekly,
				Interval:  2,
				Count:     3,
				Weekdays:  []time.Weekday{time.Wednesday},
			},
			want: "FREQ=WEEKLY;INTERVAL=2;COUNT=3;BYDAY=WE",
		},
		{
			name: "monthly_ordinal_weekday",
			rec: &datetime.Recurrence{
				Frequency:  datetime.FrequencyMonthly,
				Weekdays:   []time.Weekday{time.Wednesday},
				NthWeekday: []int{1},
			},
			want: "FREQ=MONTHLY;BYDAY=1WE",
		},
		{
			name: "monthly_two_counts",
			rec: &datetime.Recurrence{
				Frequency:  datetime.FrequencyMonthly,
				Weekdays:   []time.Weekday{time.Tuesday},
				NthWeekday: []int{2, 4},
			},
			want: "FREQ=MONTHLY;BYDAY=2TU,4TU",
		},
		{
			name: "monthly_last_until",
			rec: &datetime.Recurrence{
				Frequency:  datetime.FrequencyMonthly,
				Weekdays:   []time.Weekday{time.Saturday},
				NthWeekday: []int{-1},
				Until:      &datetime.Date{Year: 2027, Month: time.December, Day: 16},
			},
			want: "FREQ=MONTHLY;BYDAY=-1SA;UNTIL=20271216",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatRRule(tc.rec); got != tc.want {
				t.Fatalf("FormatRRule() = %q, want %q", got, tc.want)
			}
		})
	}
}
