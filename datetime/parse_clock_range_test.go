package datetime

import "testing"

func TestParseMinuteClockRangeWithoutDate(t *testing.T) {
	tests := []struct {
		text string
		hour int
	}{
		{"9:30 am to 1:00 pm ET", 9},
		{"12:30 pm to 1:00 pm ET", 12},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, err := Parse(tt.text, ParseOptions{})
			if err != nil || len(got.Items) != 1 {
				t.Fatalf("Parse(%q) = %v, %v", tt.text, got, err)
			}
			item := got.Items[0]
			if item.Start.Date != nil || item.Start.Time.Hour != tt.hour || item.Start.Time.Minute != 30 ||
				item.End == nil || item.End.Date != nil || item.End.Time.Hour != 13 || item.End.Time.Minute != 0 ||
				item.IANAName() != "America/New_York" {
				t.Fatalf("got %v, want a date-free interval with both clocks and Eastern timezone", got)
			}
		})
	}
}
