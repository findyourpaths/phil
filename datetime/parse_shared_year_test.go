package datetime

import (
	"slices"
	"testing"
	"time"
)

func TestSharedYearConjoinedDayGroups(t *testing.T) {
	want := []string{"2027-04-26", "2027-04-29", "2027-05-04", "2027-05-06"}
	for _, trial := range []struct {
		text  string
		days  []string
		hours bool
	}{
		{"26 & 29 April, 4 & 6 May 2027", want, false},
		{"26 and 29 April, 4 and 6 May 2027", want, false},
		{"26 & 29 April and 4 & 6 May 2027", want, false},
		{"26 & 29 April, 4 & 6 May 2027 17:00–21:00 SAST", want, true},
		{"5 May, 9 & 11 June 2027", []string{"2027-05-05", "2027-06-09", "2027-06-11"}, false},
	} {
		t.Run(trial.text, func(t *testing.T) {
			opts := ParseOptions{DefaultYear: 2026}
			ranked, err := Parse(trial.text, opts)
			if err != nil {
				t.Fatal(err)
			}
			var rankedDays []string
			for _, item := range ranked.Items {
				rankedDays = append(rankedDays, item.Start.Date.String())
				if trial.hours && (item.Start.Time == nil || item.Start.Time.Hour != 17 ||
					item.End == nil || item.End.Time == nil || item.End.Time.Hour != 21) {
					t.Errorf("expected 17:00–21:00, got %s", item)
				}
			}
			if !slices.Equal(rankedDays, trial.days) {
				t.Errorf("ranked dates %v, want %v", rankedDays, trial.days)
			}
		})
	}
}

func TestSharedYearAndHoursForTwoDateRanges(t *testing.T) {
	for _, trial := range []struct {
		input string
		want  []string
	}{
		{"29 Nov-02 Dec & 06-09 Dec 2027 09h00 -12h30 SAST", []string{
			"2027-11-29T09:00:00+02:00 - 2027-12-02T12:30:00+02:00",
			"2027-12-06T09:00:00+02:00 - 2027-12-09T12:30:00+02:00",
		}},
		{"29 Dec-02 Jan & 06-09 Jan 2027 09h00 -12h30 SAST", []string{
			"2026-12-29T09:00:00+02:00 - 2027-01-02T12:30:00+02:00",
			"2027-01-06T09:00:00+02:00 - 2027-01-09T12:30:00+02:00",
		}},
	} {
		t.Run(trial.input, func(t *testing.T) {
			ranges, err := Parse(trial.input, ParseOptions{DefaultYear: 2026})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, item := range ranges.Items {
				got = append(got, item.String())
			}
			if !slices.Equal(got, trial.want) {
				t.Errorf("ranked ranges %v, want %v", got, trial.want)
			}
		})
	}
}

func TestCommaBeforeHoursKeepsItsDay(t *testing.T) {
	for _, trial := range []struct {
		input, day string
	}{
		{"3 July, 10 & 11 am", "2026-07-03"},
		{"10 May, 7 & 9 pm", "2026-05-10"},
	} {
		ranges, err := Parse(trial.input, ParseOptions{DefaultYear: 2026})
		if err != nil {
			t.Fatal(err)
		}
		if got := ranges.Items[0].Start.Date.String(); got != trial.day {
			t.Errorf("%q starts on %s, want %s", trial.input, got, trial.day)
		}
	}
}
func TestThruPropagatesPrintedRangeYear(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2026, Month: time.December, Day: 29}}}
	for _, trial := range []struct {
		text, start, end string
	}{
		{"Wednesdays January 13 thru March 10,  2027", "2027-01-13", "2027-03-10"},
		{"July 6 thru July 9, 2027", "2027-07-06", "2027-07-09"},
	} {
		t.Run(trial.text, func(t *testing.T) {
			ranges, err := Parse(trial.text, opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(ranges.Items) != 1 || ranges.Items[0].End == nil {
				t.Fatalf("want one date range, got %v", ranges)
			}
			item := ranges.Items[0]
			if item.Start.Date.String() != trial.start || item.End.Date.String() != trial.end {
				t.Fatalf("range = %v, want %s through %s", item, trial.start, trial.end)
			}
		})
	}
}
