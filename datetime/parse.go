package datetime

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/findyourpaths/phil/glr"
	"github.com/kr/pretty"
	"github.com/tkuchiki/go-timezone"
)

// yearMonthRE matches ISO 8601 YYYY-MM format (e.g. "2023-02").
var yearMonthRE = regexp.MustCompile(`^\d{4}-\d{2}$`)
var printedYearRE = regexp.MustCompile(`\b(?:19|20)\d{2}\b`)

// DoDebug controls debug logging. Use atomic access for goroutine safety.
var DoDebug atomic.Bool

// SetDebug toggles debug logging.
func SetDebug(enabled bool) {
	DoDebug.Store(enabled)
}

// debugf prints debug messages if debug is enabled.
func debugf(format string, args ...any) {
	if DoDebug.Load() {
		fmt.Printf(format, args...)
	}
}

// daysre is a regexp to match day names, either long or short, regardless of case.
// var daysRE = regexp.MustCompile(`(?i:\b` + strings.Join(
// 	[]string{
// 		"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday",
// 		"sun", "mon", "tue", "wed", "thu", "fri", "sat",
// 	}, `\b|\b`) + `\b,?)`)

var timezoneTZ = timezone.New()

type parseSelection uint8

const (
	firstValid parseSelection = iota
	firstInterpreted
	allCandidates
)

type cachedParseKey struct {
	input     string
	selection parseSelection
}

var cache = map[cachedParseKey][]Candidate{}
var cacheMutex sync.RWMutex

// ClearParseCache drops cached Parse results. Long-running authoring processes
// use this to isolate exploratory parser calls from later deterministic passes.
func ClearParseCache() {
	cacheMutex.Lock()
	cache = map[cachedParseKey][]Candidate{}
	cacheMutex.Unlock()
}

// ParseOptions configures parse-time context that the grammar cannot infer
// from the input text alone.
type ParseOptions struct {
	MinDateTime *DateTime
	DateMode    string
	// DefaultLocation anchors otherwise civil results to an IANA location. When
	// nil, Parse preserves civil date/time output instead of inventing UTC.
	DefaultLocation *time.Location
	DefaultYear     int
}

type parserContext struct {
	minimumDateTime *DateTime
	dateMode        string
	defaultLocation *time.Location
	defaultYear     int
}

var parseCtx parserContext

// parseMutex protects parseCtx
// during Parse(). The GLR action system uses reflection to call action functions
// with only their parsed child values — there is no way to thread a context
// parameter through the action function signatures. The mutex serializes parsing
// to ensure the context remains stable for the duration of each Parse() call.
// This is acceptable because Parse() is CPU-only (microseconds per call).
var parseMutex sync.Mutex

// looksLikeDate performs a quick pre-validation check to reject strings that clearly
// aren't dates before invoking the GLR parser. This prevents panics from the parser
// trying to interpret random text (like titles or venue names) as dates.
//
// Requirements for a date-like string:
// 1. Must contain at least one digit OR a month name
//
// Examples that should pass:
//   - "Saturday, August 2, 2025 from 11am to 2pm"
//   - "2025-01-15"
//   - "January 15, 2025"
//   - "Feb - Mar"
//
// Examples that should fail:
//   - "Point Four Themes in Four Films" (no digits, no month names)
//   - "" (empty string)
func looksLikeDate(s string) bool {
	if len(s) == 0 {
		return false
	}

	// Check for digits - most dates have numbers
	for _, c := range s {
		if c >= '0' && c <= '9' {
			return true
		}
	}

	// Check for month names (handles cases like "Feb - Mar")
	lower := strings.ToLower(s)
	months := []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	for _, m := range months {
		if strings.Contains(lower, m) {
			return true
		}
	}

	return false
}

// ErrBackwardsRange identifies a range whose end date precedes its start.
var ErrBackwardsRange = errors.New("range end precedes range start")

// Candidate is a ranked reading with the error from interpreting or checking it.
// Ranges may be present even when the reading fails a semantic check.
type Candidate struct {
	Ranges *DateTimeRanges
	Err    error
}

// Parse returns the first error-free reading, or the highest-ranked reading's
// error if every reading fails. No readings and no parser error yield nil, nil.
func Parse(in string, opts ParseOptions) (*DateTimeRanges, error) {
	candidates, err := parse(in, opts, firstValid)
	if len(candidates) == 0 {
		return nil, err
	}
	if candidates[0].Err != nil {
		return nil, candidates[0].Err
	}
	return candidates[0].Ranges, nil
}

// ParseCandidates returns every reading in parser rank order, including readings
// with errors. Its separate error reports failure to produce the ordered results.
func ParseCandidates(in string, opts ParseOptions) ([]Candidate, error) {
	return parse(in, opts, allCandidates)
}

// parseBlockExpression checks the first interpretation of a block window.
// A rejected window leaves its text available for the block scanner to grow.
func parseBlockExpression(in string, opts ParseOptions) (*DateTimeRanges, error) {
	candidates, err := parse(in, opts, firstInterpreted)
	if len(candidates) == 0 {
		return nil, err
	}
	return candidates[0].Ranges, candidates[0].Err
}

func parse(in string, opts ParseOptions, selection parseSelection) (candidates []Candidate, err error) {
	if err := validateDateMode(opts.DateMode); err != nil {
		return nil, err
	}

	// Pre-validation: reject strings that clearly aren't dates before invoking the GLR parser.
	// This prevents panics from the parser trying to interpret random text as timezones.
	if !looksLikeDate(in) {
		return nil, nil
	}

	// Handle ISO 8601 YYYY-MM format directly (e.g. "2023-02") since the GLR
	// parser misinterprets the "-" as a range separator.
	if text := strings.TrimSpace(in); yearMonthRE.MatchString(text) {
		year, _ := strconv.Atoi(text[:4])
		month, _ := strconv.Atoi(text[5:7])
		rs := NewRangesWithStartDates(&Date{Year: year, Month: time.Month(month)})
		candidate := Candidate{Ranges: rs}
		if month == 0 {
			// This syntax printed the month explicitly.
			candidate.Err = fmt.Errorf("semantic error: invalid calendar date %q", text)
		} else {
			candidate.Err = validateCandidate(rs, nil, opts)
		}
		return []Candidate{candidate}, nil
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Warn("in Parse(), got a panic trying to extract", "in", in, "err", recovered)
			candidates = nil
			err = fmt.Errorf("phil.Parse: panic parsing %q: %v", in, recovered)
		}
	}()

	key := cachedParseKey{input: parseCacheKey(in, opts), selection: selection}
	cacheMutex.RLock()
	r, found := cache[key]
	cacheMutex.RUnlock()
	if found {
		return cloneCandidates(r), nil
	}

	// Lock to protect global variables (minimumDateTime, parseDateMode) that are
	// read by functions called during GLR parsing via reflection-based actions.
	parseMutex.Lock()
	parseCtx = parserContext{
		minimumDateTime: opts.MinDateTime,
		dateMode:        normalizedDateMode(opts.DateMode),
		defaultLocation: opts.DefaultLocation,
		defaultYear:     opts.DefaultYear,
	}
	defer func() {
		parseCtx = parserContext{}
		parseMutex.Unlock()
	}()

	debugf("minimumDateTime: %q\n", parseCtx.minimumDateTime.String())
	debugf("parseDateMode: %q\n", parseCtx.dateMode)

	g := &glr.Grammar{
		Rules:   datetimeRules,
		Actions: datetimeActions,
		States:  datetimeStates,
	}
	lexer := NewDatetimeLexer(in)
	if lexer.root != nil {
		return []Candidate{{Ranges: lexer.root, Err: validateCandidate(lexer.root, lexer.recurrence, opts)}}, nil
	}
	roots, err := glr.Parse(g, lexer)
	if yyDebug == 3 {
		fmt.Printf("tree:\n%# v\n", pretty.Formatter(roots))
		fmt.Printf("err: %v\n", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to parse datetime ranges from %q", in)
	}
	if len(roots) == 0 || len(roots[0].Children) == 0 {
		return nil, nil // fmt.Errorf("no datetime ranges found in %q", in)
	}

readings:
	for i, root := range roots {
		value, candidateErr := glr.GetParseNodeValue(g, root, "")
		rs, _ := value.(*DateTimeRanges)
		if candidateErr == nil {
			if rs != nil {
				candidateErr = validateCandidate(rs, lexer.recurrence, opts)
				// The check above gives each day its year.
				if !printedYearRE.MatchString(in) {
					wrapListOfDays(rs, yearOfYearlessDays(opts))
				}
			} else {
				candidateErr = errors.New("grammar reading has no datetime value")
			}
		}
		debugf("root[%d]: score=%s err=%v value=%v\n", i, root, candidateErr, rs)
		candidate := Candidate{Ranges: rs, Err: candidateErr}
		switch selection {
		case allCandidates:
			candidates = append(candidates, candidate)
		case firstInterpreted:
			if rs != nil {
				candidates = []Candidate{candidate}
				break readings
			}
		case firstValid:
			if candidateErr == nil {
				candidates = []Candidate{candidate}
				break readings
			}
			if i == 0 {
				candidates = []Candidate{candidate}
			}
		}
	}

	cacheMutex.Lock()
	cache[key] = cloneCandidates(candidates)
	cacheMutex.Unlock()
	return candidates, nil
}

func cloneCandidates(candidates []Candidate) []Candidate {
	out := make([]Candidate, len(candidates))
	for i, candidate := range candidates {
		out[i] = Candidate{Ranges: candidate.Ranges.Clone(), Err: candidate.Err}
	}
	return out
}

func validateCandidate(rs *DateTimeRanges, recurrence *Recurrence, opts ParseOptions) error {
	// Attach recurrence captured from preprocessing (e.g., stripped plural weekday).
	// Only attach to single-range results — multi-range results are already expanded
	// and the recurrence is just informational (would cause ICS expansion errors).
	if recurrence != nil && rs.Recurrence == nil && len(rs.Items) <= 1 {
		rs.Recurrence = recurrence.Clone()
	}

	// Resolve missing years using minimumDateTime. Grammar actions like
	// NewRangesWithStartDates create Dates that bypass NewDateTime (and thus
	// setNewDateYear). NewRange propagates year across start/end within a
	// range, but day-list items (DayPlus1 Month without Year) have no range
	// partner to inherit from. Fix them here after all parsing is complete.
	if opts.DefaultYear != 0 || opts.MinDateTime != nil {
		for _, item := range rs.Items {
			if item == nil {
				continue
			}
			if item.Start != nil && item.Start.Date != nil && item.Start.Date.Year == 0 &&
				item.Start.Date.Month != 0 && item.Start.Date.Day != 0 {
				setNewDateYear(item.Start.Date)
			}
			if item.End != nil && item.End.Date != nil && item.End.Date.Year == 0 &&
				item.End.Date.Month != 0 && item.End.Date.Day != 0 {
				setNewDateYear(item.End.Date)
			}
		}
	}

	if err := stampDateTimeRangesDefaultTZ(rs, opts.DefaultLocation); err != nil {
		return err
	}

	for _, item := range rs.Items {
		if item == nil {
			continue
		}
		startLoc, endLoc := endpointLocation(item.Start), endpointLocation(item.End)
		if startLoc == nil || endLoc == nil {
			// Compare civil values when there is no shared instant basis.
			startLoc, endLoc = time.UTC, time.UTC
		}
		start, _, err := calendarSpan(item.Start, startLoc)
		if err != nil {
			return err
		}
		_, end, err := calendarSpan(item.End, endLoc)
		if err != nil {
			return err
		}
		// Separate ranges can legitimately be listed out of order.
		if hasCalendarYear(item.Start) && hasCalendarYear(item.End) && end.Before(start) {
			return fmt.Errorf("semantic error: %w (%s before %s)", ErrBackwardsRange, item.End, item.Start)
		}
	}
	return nil
}

func hasCalendarYear(dt *DateTime) bool {
	return dt != nil && dt.Date != nil && dt.Date.Year != 0
}

func endpointLocation(dt *DateTime) *time.Location {
	if dt == nil || dt.TimeZone == nil {
		return nil
	}
	if name := dt.TimeZone.IANAName(); name != "" {
		loc, _ := time.LoadLocation(name)
		return loc
	}
	if offset, err := time.Parse("Z07:00", dt.TimeZone.Offset); err == nil {
		_, seconds := offset.Zone()
		return time.FixedZone(dt.TimeZone.Offset, seconds)
	}
	return nil
}

// calendarSpan checks a dated value's precision and gives its inclusive bounds
// for comparison. Clock-only and unresolved yearless values stay unanchored.
func calendarSpan(dt *DateTime, loc *time.Location) (first, last time.Time, err error) {
	if dt == nil || dt.Date == nil {
		return first, last, nil
	}
	date := dt.Date
	if (date.Month == 0 && date.Day != 0) ||
		(dt.Time != nil && (date.Month == 0 || date.Day == 0)) {
		return first, last, fmt.Errorf("semantic error: invalid calendar date %s: gap in endpoint precision", date)
	}
	year := date.Year
	if year == 0 {
		year = 2000 // Check that the month and day could exist in a leap year.
	}
	month, day := max(date.Month, time.January), max(date.Day, 1)
	civil := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if date.Year < 0 || date.Month < 0 || date.Day < 0 || civil.Month() != month || civil.Day() != day {
		return first, last, fmt.Errorf("semantic error: invalid calendar date %s", date)
	}
	if date.Year == 0 {
		return first, last, nil
	}

	first = time.Date(year, month, day, 0, 0, 0, 0, loc)
	switch {
	case date.Month == 0:
		return first, first.AddDate(1, 0, 0).Add(-time.Nanosecond), nil
	case date.Day == 0:
		return first, first.AddDate(0, 1, 0).Add(-time.Nanosecond), nil
	case dt.Time == nil:
		return first, first.AddDate(0, 0, 1).Add(-time.Nanosecond), nil
	default:
		first = timeForLocation(loc, date, dt.Time)
		return first, first.Add(max(dt.Time.precision, time.Nanosecond) - time.Nanosecond), nil
	}
}

func validateDateMode(mode string) error {
	switch mode {
	case DateModeUnknown, DateModeNorthAmerican, DateModeRest:
		return nil
	default:
		return fmt.Errorf("phil.Parse: invalid DateMode %q; want '', 'na', or 'rest'", mode)
	}
}

func normalizedDateMode(mode string) string {
	if mode == DateModeUnknown {
		return DateModeNorthAmerican
	}
	return mode
}

func parseCacheKey(in string, opts ParseOptions) string {
	tzKey := ""
	if opts.DefaultLocation != nil {
		tzKey = opts.DefaultLocation.String()
	}
	yearKey := ""
	if opts.DefaultYear != 0 {
		yearKey = strconv.Itoa(opts.DefaultYear)
	}
	return fmt.Sprintf("%q %q %q %q %q", opts.MinDateTime.String(), opts.DateMode, tzKey, yearKey, in)
}

func stampDateTimeRangesDefaultTZ(rs *DateTimeRanges, loc *time.Location) error {
	if rs == nil {
		return nil
	}
	for _, item := range rs.Items {
		if item == nil {
			continue
		}
		// Meridiem inheritance has already run at range construction; drop the
		// parse-internal ambiguity marker so Parse output is canonical.
		clearMeridiemImplied(item.Start)
		clearMeridiemImplied(item.End)
		if err := stampDefaultTZ(item.Start, loc); err != nil {
			return err
		}
		if err := stampDefaultTZ(item.End, loc); err != nil {
			return err
		}
	}
	return nil
}

func clearMeridiemImplied(dt *DateTime) {
	if dt != nil && dt.Time != nil {
		dt.Time.MeridiemImplied = false
	}
}

func stampDefaultTZ(dt *DateTime, loc *time.Location) error {
	if dt == nil || dt.Date == nil ||
		dt.Date.Year == 0 || dt.Date.Month == 0 || dt.Date.Day == 0 {
		return nil
	}
	if dt.TimeZone != nil && dt.TimeZone.IANAName() != "" {
		return nil
	}
	if loc == nil {
		return nil
	}

	if dt.TimeZone != nil && dt.TimeZone.Offset != "" {
		want := offsetForLocation(loc, dt)
		if !offsetsEqual(dt.TimeZone.Offset, want) {
			return fmt.Errorf("phil.Parse: parsed datetime %q has numeric offset %s, which does not match DefaultLocation %s offset %s",
				dt, dt.TimeZone.Offset, loc.String(), want)
		}
	}

	dt.TimeZone = timeZoneForLocation(loc, dt.Date, dt.Time)
	return nil
}

func offsetForLocation(loc *time.Location, dt *DateTime) string {
	t := timeForLocation(loc, dt.Date, dt.Time)
	_, offsetSec := t.Zone()
	return formatOffset(offsetSec)
}

func offsetsEqual(got, want string) bool {
	if got == "-00:00" {
		got = "+00:00"
	}
	if want == "-00:00" {
		want = "+00:00"
	}
	return got == want
}
