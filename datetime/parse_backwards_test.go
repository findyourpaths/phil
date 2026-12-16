package datetime

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParseCandidatesKeepsBackwardsRangeErrors(t *testing.T) {
	minDT := &DateTime{Date: &Date{Year: 2026, Month: 8, Day: 8}}
	opts := ParseOptions{MinDateTime: minDT}

	for _, in := range []string{
		"Saturday, March 6th, 2027 - Sunday, March 8th, 2026",
		"March 6th, 2027 - March 8th, 2026",
		"Saturday, April 17th, 2027 - Sunday, April 19th, 2026",
	} {
		candidates, err := ParseCandidates(in, opts)
		if err != nil || len(candidates) == 0 || !errors.Is(candidates[0].Err, ErrBackwardsRange) {
			t.Fatalf("ParseCandidates(%q) = %v, %v; want an error on the leading reading", in, candidates, err)
		}
	}

	in := "2027-03-06 @10:00 AM - 2026-03-08@05:30 PM"
	candidates, err := ParseCandidates(in, opts)
	if err != nil || len(candidates) != 27 {
		t.Fatalf("ParseCandidates(%q) returned %d readings, %v; want all 27 ranked roots", in, len(candidates), err)
	}
	if got := candidates[0].Ranges.String(); got != "2027-03-06T10:00:00 - 2026-03-08T17:30:00" {
		t.Errorf("leading reading = %q; want the full printed range", got)
	}
	for rank, candidate := range candidates[:13] {
		if rank == 7 || rank == 8 {
			if candidate.Err == nil || !strings.Contains(candidate.Err.Error(), "gap in endpoint precision") {
				t.Errorf("rank %d error = %v; want a precision gap", rank, candidate.Err)
			}
		} else if !errors.Is(candidate.Err, ErrBackwardsRange) {
			t.Errorf("rank %d error = %v; want backwards-range rejection", rank, candidate.Err)
		}
	}
	first := candidates[13]
	if first.Err != nil {
		t.Fatalf("rank 13 error = %v", first.Err)
	}
	assertStartDate(t, first.Ranges, 2027, time.March, 6)
	assertStartTime(t, first.Ranges, 10, 0)
	if len(first.Ranges.Items) != 1 || first.Ranges.Items[0].End != nil {
		t.Fatalf("rank 13 = %v; want a start-only reading", first.Ranges)
	}
	if got, err := Parse(in, opts); err != nil || got.String() != first.Ranges.String() {
		t.Fatalf("Parse(%q) = %v, %v; want rank 13: %v", in, got, err, first.Ranges)
	}
	candidates[0].Ranges.Items[0].Start.Date.Year = 1900
	candidates[0].Err = nil
	again, err := ParseCandidates(in, opts)
	if err != nil || !errors.Is(again[0].Err, ErrBackwardsRange) {
		t.Fatalf("cached leading reading = %v, %v; want its original error", again, err)
	}
	assertStartDate(t, again[0].Ranges, 2027, time.March, 6)

	// A clock earlier on the following day remains a forward range.
	if _, err := Parse("March 6th, 2027 9:00pm - March 7th, 2027 1:00am", opts); err != nil {
		t.Errorf("overnight range parse failed: %v", err)
	}
}

func TestParseReturnsTopErrorWhenEveryReadingFails(t *testing.T) {
	const input = "2026-00"
	candidates, err := ParseCandidates(input, ParseOptions{})
	if err != nil || len(candidates) != 1 || candidates[0].Err == nil {
		t.Fatalf("ParseCandidates(%q) = %v, %v; want an error on the sole reading", input, candidates, err)
	}
	if got, err := Parse(input, ParseOptions{}); got != nil || err == nil || err.Error() != candidates[0].Err.Error() {
		t.Fatalf("Parse(%q) = %v, %v; want %v", input, got, err, candidates[0].Err)
	}
}

func TestParsePartialRangeBounds(t *testing.T) {
	for _, input := range []string{
		"2027-03-06 @10:00 AM - 2026",
		"March 6, 2027 - February 2027",
		"March 6, 2027 at 10:00 am - March 6, 2027 at 9:59 am",
	} {
		candidates, err := ParseCandidates(input, ParseOptions{})
		if err != nil || len(candidates) == 0 || !errors.Is(candidates[0].Err, ErrBackwardsRange) {
			t.Errorf("ParseCandidates(%q) = %v, %v; want backwards-range rejection on the leading reading", input, candidates, err)
		}
	}
	for _, input := range []string{
		"March 6, 2027 - March 2027",
		"March 6, 2027 at 10:30 am - March 6, 2027 at 10 am",
		"10am to 2pm",
	} {
		got, err := Parse(input, ParseOptions{})
		if err != nil || got == nil || len(got.Items) != 1 || got.Items[0].End == nil {
			t.Errorf("Parse(%q) = %v, %v; want a range", input, got, err)
		}
	}
}
