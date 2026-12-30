# datetime

Natural language date/time parser using a GLR parser with a yacc-generated grammar.

## Key Types/Functions

- `Parse(input, ParseOptions) (*DateTimeRanges, error)` — returns the first error-free reading. If every reading fails, returns the highest-ranked reading's error.
- `DateTimeRanges` — top-level result: a list of `DateTimeRange` items with optional `Recurrence`
- `ParseCandidates(input, ParseOptions)` — all readings in parser rank order. Each `Candidate` contains its own value and error.
- `DateTimeRange` — a start/end `DateTime` pair
- `DateTime` — a `Date` + `Time` + `TimeZone`
- `datetimeLexer` — tokenizer that preprocesses input (boundary splitting, weekday stripping, IANA tz extraction) then scans tokens for the GLR parser

Calendar values retain the precision stated in the input. A whole year,
month or day denotes its civil span. A dated clock requires a day and month;
a clock or a clock interval with minutes can also stand alone with no date.
The interval retains both printed clocks and timezone evidence. Missing years can be filled from
the normal parse context. A range is invalid when the latest possible end is
strictly earlier than the earliest possible start on a shared time basis.
`Parse`, `ParseCandidates` and the windows parsed by `ParseBlock` share this
validation. An explicit offset that conflicts with the default location
rejects the reading. Each block window checks its first grammar interpretation
before growing the window.

## Architecture

```
input string
    │
    ▼
datetimeLexer (parse_lex.go)
  - HTML unescape, strip markdown bold
  - Boundary splitting: "12pm" → "12 pm", "2023-02-03" → "2023 - 02 - 03"
  - Weekday plural prefix stripping → Recurrence
  - Counts in words before a weekday in figures: "second and fourth Wednesday" → "2nd and 4th Wednesday"
  - IANA timezone extraction
  - Token classification: YEAR, INT, MONTH_NAME, AM/PM, AT, SUB, etc.
    │
    ▼
GLR parser (../glr/glr_parse.go)
  - Reads grammar rules + parse states from generated code
  - Explores ALL shift/reduce paths in parallel (handles ambiguity)
  - Returns parse trees ranked by numTerms (more tokens consumed = better)
    │
    ▼
Semantic actions (parse_yacc.y → parse_yacc.go)
  - Each grammar rule has a Go action that builds DateTime structs
  - Called via reflection by glr.GetParseNodeValue
    │
    ▼
Parse() result selection (parse.go)
  - Iterates roots (sorted by numTerms desc), takes first without error
  - Resolves missing years via the ordinary defaults and validates partial calendar values
  - Caches results by input, parse options and result selection
```

## Files

| File | Role | Editable? |
|------|------|-----------|
| `parse_yacc.y` | Grammar (yacc) — the source of truth for what date formats are recognized | YES |
| `parse_lex.go` | Lexer — tokenization and input preprocessing | YES |
| `parse.go` | `Parse()` entry point, result selection, caching | YES |
| `datetime.go` | Domain types (`DateTimeRanges`, `Date`, `Time`, etc.) and constructors | YES |
| `generate.go` | `//go:generate` directives | YES |
| `parse_yacc.go` | Generated from `parse_yacc.y` by goyacc | NO — `go generate` |
| `parse_glr.go` | Generated GLR tables from yacc grammar + states | NO — `go generate` |

## Grammar Structure (parse_yacc.y)

The grammar is a hierarchy of nonterminals. Understanding this hierarchy is essential for debugging:

```
root
 └─ DateTimeRanges
     └─ DateTimeRange          (single or start-end pair)
         ├─ DateTime            (Date + Time + TimeZone)
         │   ├─ Date            (many formats: "Feb 3 2023", "2023-02-03", "3rd Feb", etc.)
         │   │   └─ RFC3339Date (Year SUB INT SUB INT — "2023-02-03")
         │   ├─ Time            (INT:INT AM/PM, TimePrefixPlus Time, etc.)
         │   │   └─ TimePrefix: AT | "TIME :"
         │   ├─ TimeZone        (abbreviation or name)
         │   └─ RFC3339DateTime (RFC3339Date + RFC3339Time + RFC3339TimeZone)
         │       └─ RFC3339Time (T INT:INT:INT — strict ISO format)
         ├─ RangeSep            (SUB, TO, THROUGH, TILL, UNTIL, DEC)
         └─ DateTimeSep         (COLON, COMMA, DEC, QUO, SUB, T)
```

Key design decisions:
- **`RFC3339Date` is a `Date` alternative**: ISO dates like `2023-02-03` reduce to `Date`, so ALL existing `Date Time` rules work automatically (`Date Time TimeZoneOpt`, `Date INT Am`, etc.)
- **`RFC3339DateTime` is a `DateTime` alternative**: for strict RFC3339 (`2023-02-03T12:00:00Z`)
- **Time-only rules live at `DateTimeRange` level**, not `DateTime`, to avoid GLR ambiguity
- **Explicit `Date INT Am/Pm` inlines**: yacc reduces INT to Day after Date, blocking `Time: INT Am`. Inline rules bypass this.
- **`DateSep` excludes `SUB`** but `DateTimeSep` includes it: prevents `2023-02` from being parsed as `Year DateSep Day` (ambiguous with range separator)

## Conventions

- **Explicit IANA cities keep their identity**: protect valid IANA names with the existing lexer placeholder; canonicalize only the closed twelve-name `US/*` legacy alias map from tzdata, never arbitrary links (which can merge cities). Unstated zones remain unstated; abbreviation handling is unchanged.
- **Regenerate after grammar changes**: `cd phil/datetime && go generate -v ./...` — runs goyacc then glr-generate. Use `goyacc` of `golang.org/x/tools` v0.53.0: an older one rewrites the parse tables without a grammar change
- **Conflicts are expected**: the GLR parser handles shift/reduce and reduce/reduce conflicts by exploring all paths; conflict counts in `go generate` output are informational
- **"never reduced" warnings** for `*PrefixPlus` rules are expected (the Plus variant handles repetition)
- **Test naming**: tests are numbered `TestParse/NNN__input_text`; run specific tests with `go test -v -run 'TestParse/192'`
- **Debug a parse**: `DEBUG=true go test -v -run 'TestParse/192' ./phil/datetime/` — prints full GLR trace (token shifts, reductions, parser forks, result ranking)
- **`skip` field in test cases**: if non-empty, test runs parse but skips on failure; fatals with "REMOVE SKIP" if it unexpectedly passes
- **Global state**: `minimumDateTime` and `parseDateMode` are protected by `parseMutex` — Parse() is goroutine-safe but serialized
- **Range validation**: separate occurrences may be mentioned out of order. Overnight clocks on consecutive dates are valid ranges. The validator uses span bounds for checking and returns the original parsed endpoint precision.
- **Authored range years precede defaults**: propagate raw date endpoints before constructing resolved date/time endpoints; explicit-year adjacent range lists consume each range's trailing year locally.
- **Multi-month comma day lists remain dates**: the existing comma normalizer admits a second comma-separated list of at most 31 days and presents the shared-year conjunction to the existing grammar. The real Professional Pairs input preserves four explicit 2026 date-only items even under a different default year, without inventing clocks or extending Paths' block fallback.
- **Block windows end where the expression ends**: a window that is complete under a defaulted year goes on across a range separator, "and", "of" or "de", also into the next month. So `September 28 – October 3, 2026` keeps its end, and `March 20 and April 23, 2027` and `Agosto 29 de 2026` keep their printed year. Unrelated entries retain ordinary next-anchor boundaries; no year is propagated across arbitrary prose.
- **A label's number is no date and no clock**: in `Module 1: 9-12 September` or `Session 2 / Sesión 2: September 9-12` the word before the number is one that the grammar has no token for, and a colon and a space follow. The lexer takes such a label out. `February 3: 9am` is no label, because `February` has a token.
- **A list of days goes into the next year**: where no year is printed, the days of a list, each with or without its hours, that follow December in January count in the next year, as in a block of dates.
- **A range of days is one range**: `1-3 November` and `November 1-3` give one range, never the single days between their ends. The days printed for one month can mix both, with one year and one set of hours for all, as in `October 13-15 and 19-20, 2026` or `01-04 & 08-11 Sep 2026 09h00 -12h30`.
- **Date-labelled clock rows remain complete**: for `Month Day: clock-clock [zone]`, preserve the bounded explicit clock-range expression before accepting its shorter date-only prefix. Reuse the existing clock-range recognizer and grammar; empty labels, missing end clocks and trailing prose do not extend the window. The ordinary block-year label supplies an advertised shared year without relying on the capture year.
- **Bounded weekly prose separates duration from series bounds**: an explicit plural weekday after date bounds and clock hours, or before two month-day bounds with a printed year and clock hours, supplies recurrence. The first occurrence uses the start date and clock duration, while `Recurrence.Until` keeps the inclusive stop. The hours can follow on the next line, and `thru` is read like `through`. Treat `Time` and `Times` labels alike. A singular weekday does not supply recurrence.
- **Explicit hour duration follows a complete dated clock**: the grammar accepts `for one hour` and positive integer hour counts. Compute the end as elapsed time in the stated zone, retaining civil output when no zone was advertised; do not invent a clock for a date-only input.
- **Hours follow a range of days that names its month once**: `July 9 – 30, 2026` takes `10:30am - 12:30pm` as `July 9 – July 30, 2026` does. They are the hours of each day, so `1:30–4:00pm` starts in the afternoon; the first day gets the start and the last day the end. After the short form one clock starts the first day, as in `September 14-19, 2026 Start at 08am EDT`, and the bare number in `July 26–28, 2026 (3 days)` is no clock. Two daily sessions, as in `9:00–11:30am & 1:30–4:00pm PT`, give two ranges over the same days and share the zone.
- **A counted weekday belongs to its month**: in `4th Thursday of each month, January 28-December 16, 2027` the number is neither a day nor an hour. The grammar reads it as `CountedWeekday`, and the date, the days or the hours after it stay whole. `of each month`, `of every month`, `of the month` and a plural weekday state a monthly repetition with `NthWeekday`, where -1 is the last. A range of days bounds the series: the first day is the first occurrence and the last day is `Recurrence.Until`. `4th Thursday, January 28, 2027` states no repetition and gives that day alone. A day of the month keeps its place beside a weekday, as in `February 4th Saturday` and `15th Thursday January 2026`.

## Debugging a Parse Failure

When a date string fails to parse or returns wrong results:

1. **Add a test case** in `parse_test.go` with the input and expected output
2. **Run with DEBUG**: `DEBUG=true go test -v -run 'TestParse/NNN'` — check the token stream ("input after processing") and the GLR trace
3. **Check the lexer** (`parse_lex.go`): is the input tokenized correctly? Look at "scanned literal" lines. Common issues: `@` not lexed as `AT`, boundary splitting wrong
4. **Check the grammar** (`parse_yacc.y`): does a rule exist for this date format? Trace the nonterminal hierarchy — which `Date` rule matches? Which `DateTime` rule combines Date + Time?
5. **Check result ranking**: the GLR parser returns multiple results sorted by `numTerms` (tokens consumed). If a partial parse ranks above the full parse, the wrong result is selected. Look for "result[N]" lines at the end of the debug trace — `score=[numTerms, size, depths]`

Common root causes:
- **Missing grammar rule**: a date format has no path through the nonterminal hierarchy (e.g., RFC3339Date + regular Time was missing before adding `Date: RFC3339Date`)
- **Wrong token type**: lexer assigns wrong token (e.g., `@` as `AMP` instead of `AT`)
- **Partial parse wins**: GLR accepts a short parse; full parse exists but as a lower-ranked partial result — indicates a missing grammar path for the full parse, NOT a GLR bug

## Design Docs

- [design_migration-072.md](design_migration-072.md) — authored years, labelled date/time composition and bounded weekly parsing contracts.
- [../glr/](../glr/) — GLR parser implementation (`glr_parse.go`)
- [../AGENTS.md](../AGENTS.md) — Phil project context
