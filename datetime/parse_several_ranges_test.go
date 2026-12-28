package datetime

import (
	"testing"
	"time"
)

// The schedules of twelve trainings of the IFS Institute, as their pages print
// them (https://ifs-institute.com/trainings). The expected ranges are read off
// the texts. Each text is read as a caller that wants every range does: as a
// whole, and as a block where that reading fails or leaves a date incomplete.
func TestParseSchedulesOfSeveralRanges(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2025, Month: time.July, Day: 22}}}
	for _, tt := range []struct{ name, in, want string }{
		{"1406 Denmark", "Schedule Module 1: September 28 – October 3, 2026 Module 2 : December 7 - 12, 2026 Bridge Days: November 13 - 14, 2026",
			"2026-09-28 - 2026-10-03, 2026-12-07 - 2026-12-12, 2026-11-13 - 2026-11-14"},
		{"1424 Israel", "Schedule Dates: Module 1: October 13-15 and 19-20, 2026 (5 days) Module 2: November 9-12, 2026 (4 days) Module 3: November 23-24, 2026 (2 days) Module 4: December 21-23, 2026 (3 days) Hours: Israel Time: 1:00PM-8:40PM US Eastern Time: 6:00AM-1:40PM GMT/UTC: 11:00AM-6:40PM Total Training Hours: 89.5",
			"2026-10-13 - 2026-10-15, 2026-10-19 - 2026-10-20, 2026-11-09 - 2026-11-12, 2026-11-23 - 2026-11-24, 2026-12-21 - 2026-12-23"},
		{"1425 Israel", "Schedule Module 1: July 26–28, 2026 (3 days) Module 2: August 9–10, 2026 (2 days) Module 3: September 2–3, 2026 (2 days) Module 4: October 6–7, 2026 (2 days) Module 5: October 26–27, 2026 (2 days) Module 6: November 22–24, 2026 (3 days) Hours: 10:00 AM - 7:40 PM Israel time",
			"2026-07-26 - 2026-07-28, 2026-08-09 - 2026-08-10, 2026-09-02 - 2026-09-03, 2026-10-06 - 2026-10-07, 2026-10-26 - 2026-10-27, 2026-11-22 - 2026-11-24"},
		{"1438 Barcelona", "Schedule Dates: Module 1: October 14-17, 2026 Module 2: November 18-21, 2026 Module 3: December 16-19, 2026 Bridge days: November 6 and December 4, 2026 2:00 pm to 10:00 pm Saturday: 2:00 to 7:00 pm Bridge days: 2:00 to 7:30 pm",
			"2026-10-14 - 2026-10-17, 2026-11-18 - 2026-11-21, 2026-12-16 - 2026-12-19, 2026-11-06, 2026-12-04"},
		{"1440 Madrid", "Schedule Module 1: 9-12 September, 2026 Module 2: 7-10 October, 2026 Module 3: 11- 14 November, 2026 Bridge Days: 23 September and 28 October, 2026",
			"2026-09-09 - 2026-09-12, 2026-10-07 - 2026-10-10, 2026-11-11 - 2026-11-14, 2026-09-23, 2026-10-28"},
		{"1453 UK", "Schedule Module 1: 1-3 November 2026 Module 2: 15-18 November 2026 Module 3: 5-7 January 2027 Module 4: 17-20 January 2027",
			"2026-11-01 - 2026-11-03, 2026-11-15 - 2026-11-18, 2027-01-05 - 2027-01-07, 2027-01-17 - 2027-01-20"},
		{"1463 Jordan", "Schedule October 22-27, 2026 (Onsite) November 19-22, 2026 (Online) December 17-20, 2026 (online) Bridge day November 7, 2026 (online)",
			"2026-10-22 - 2026-10-27, 2026-11-19 - 2026-11-22, 2026-12-17 - 2026-12-20, 2026-11-07"},
		{"1466 Germany", "Schedule Module 1: September 22-27, 2026 (onsite) Module 2: November 5-8, 2026 (online) Module 3: December 10-13, 2026 (online)",
			"2026-09-22 - 2026-09-27, 2026-11-05 - 2026-11-08, 2026-12-10 - 2026-12-13"},
		{"1487 Spain", "Schedule September 3-5, 2026 September 17-19, 2026 October 1-3, 2026 October 29-31, 2026",
			"2026-09-03 - 2026-09-05, 2026-09-17 - 2026-09-19, 2026-10-01 - 2026-10-03, 2026-10-29 - 2026-10-31"},
		{"1494 Mexico", "Schedule Session 1 / sesión 1: August/Agosto 5-8, 2026 (online/en línea) Bridge day / Día Puente : Agosto 29 de 2026 (online/en línea) Session 2 / Sesión 2: September/septiembre 9-12, 2026 (online/en línea) Bridge day/ Día Puente : October/Octubre 2, 2026 (online/en línea) Session 3 / Sesión 3: October/Octubre 14-17, 2026 (ONSITE/PRESENCIAL)",
			"2026-08-05 - 2026-08-08, 2026-08-29, 2026-09-09 - 2026-09-12, 2026-10-02, 2026-10-14 - 2026-10-17"},
		{"1703 LATAM", "Schedule March 11-13, 2027 April 8-10, 2027 May 20-22, 2027 June 10-12, 2027 Bridge days: March 20 and April 23, 2027",
			"2027-03-11 - 2027-03-13, 2027-04-08 - 2027-04-10, 2027-05-20 - 2027-05-22, 2027-06-10 - 2027-06-12, 2027-03-20, 2027-04-23"},
		{"1709 LATAM", "Schedule September 1-3, 2027 September 13-15, 2027",
			"2027-09-01 - 2027-09-03, 2027-09-13 - 2027-09-15"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseBlockExpression(tt.in, opts)
			how := "whole"
			if err != nil || !allItemsComplete(got) {
				how = "block"
				block, blockErr := ParseBlock(tt.in, opts)
				if blockErr != nil {
					t.Fatal(blockErr)
				}
				got = &DateTimeRanges{}
				for _, item := range block.Items {
					got.Items = append(got.Items, item.Range)
				}
			}
			if got.String() != tt.want {
				t.Errorf("%s reading\n got %s\nwant %s", how, got, tt.want)
			} else {
				t.Logf("%s reading is right", how)
			}
		})
	}
}

// The days printed for one month can be single days and ranges of days, before
// or after the month, with a year and hours for all of them. The first text
// stands on integrative9.com, the second is a module of training 1424.
func TestParseDaysAndRangesOfAMonth(t *testing.T) {
	opts := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2025, Month: time.July, Day: 22}}}
	for _, tt := range []struct{ in, want string }{
		{"01-04 & 08-11 Sep 2026 09h00 -12h30 PST", "2026-09-01T09:00:00-07:00 - 2026-09-04T12:30:00-07:00, 2026-09-08T09:00:00-07:00 - 2026-09-11T12:30:00-07:00"},
		{"October 13-15 and 19-20, 2026", "2026-10-13 - 2026-10-15, 2026-10-19 - 2026-10-20"},
		{"October 13-15, 19-20, 2026", "2026-10-13 - 2026-10-15, 2026-10-19 - 2026-10-20"},
		{"1-3 February 2026", "2026-02-01 - 2026-02-03"},
		{"1-3 & 5 February 2026", "2026-02-01 - 2026-02-03, 2026-02-05"},
		{"1, 3-5 February 2026", "2026-02-01, 2026-02-03 - 2026-02-05"},
		{"February 5 and 8-10, 2026 10am - 5pm", "2026-02-05T10:00:00 - 2026-02-05T17:00:00, 2026-02-08T10:00:00 - 2026-02-10T17:00:00"},
		{"1-3 Feb and 2 Mar 2026", "2026-02-01 - 2026-02-03, 2026-03-02"},
		{"Feb 1-3 and Mar 2-4, 2026", "2026-02-01 - 2026-02-03, 2026-03-02 - 2026-03-04"},
		{"February 1, 3 and 5, 2026", "2026-02-01, 2026-02-03, 2026-02-05"},
	} {
		got, err := Parse(tt.in, opts)
		if err != nil || got.String() != tt.want {
			t.Errorf("Parse(%q)\n got %v, %v\nwant %s", tt.in, got, err, tt.want)
		}
	}
}

// Roxanne Manning's courses print their days line by line from September to April without a year,
// with or without hours.
func TestParseDaysIntoTheNextYear(t *testing.T) {
	given := ParseOptions{DefaultYear: 2026}
	expected := ParseOptions{MinDateTime: &DateTime{Date: &Date{Year: 2026, Month: time.December, Day: 28}}}
	for _, tt := range []struct {
		opts     ParseOptions
		in, want string
	}{
		{given, "December 12:\n\nDecember 13:\n\nJanuary 9:\n\nApril 17:", "2026-12-12, 2026-12-13, 2027-01-09, 2027-04-17"},
		{expected, "December 12:\n\nDecember 13:\n\nJanuary 9:", "2026-12-12, 2026-12-13, 2027-01-09"},
		{
			given, "December 12: 9:00 am-4:00 pm\n\nJanuary 8: 9:00 am-4:00 pm",
			"2026-12-12T09:00:00 - 2026-12-12T16:00:00, 2027-01-08T09:00:00 - 2027-01-08T16:00:00",
		},
		{given, "January 9:\n\nDecember 12:", "2026-01-09, 2026-12-12"},
		{given, "December 12, 2026 and January 9, 2026", "2026-12-12, 2026-01-09"},
	} {
		got, err := Parse(tt.in, tt.opts)
		if err != nil || got.String() != tt.want {
			t.Errorf("Parse(%q)\n got %v, %v\nwant %s", tt.in, got, err, tt.want)
		}
	}
}
