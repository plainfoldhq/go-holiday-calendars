package holidaycal

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func parse(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestFixtureCases(t *testing.T) {
	f, err := os.Open("testdata/busday_cases.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	rows = rows[1:]
	perCal := map[string]int{}
	for _, r := range rows {
		cal, ok := Get(r[0])
		if !ok {
			t.Fatalf("unknown calendar %q", r[0])
		}
		perCal[r[0]]++
		s, e := parse(t, r[1]), parse(t, r[2])
		var wantCount, n int
		if _, err := fmt.Sscan(r[3], &wantCount); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Sscan(r[4], &n); err != nil {
			t.Fatal(err)
		}
		want := parse(t, r[5])
		got, err := cal.BusinessDaysBetween(s, e)
		if err != nil || got != wantCount {
			t.Fatalf("%s BusinessDaysBetween(%s,%s) = %d, %v; want %d", r[0], r[1], r[2], got, err, wantCount)
		}
		added, err := cal.AddBusinessDays(s, n)
		if err != nil || !added.Equal(want) {
			t.Fatalf("%s AddBusinessDays(%s,%d) = %v, %v; want %s", r[0], r[1], n, added, err, r[5])
		}
	}
	if len(rows) != 10000 {
		t.Errorf("fixture has %d rows, want 10000", len(rows))
	}
	for _, c := range All() {
		if perCal[c.Name()] != 2000 {
			t.Errorf("%s: %d cases, want 2000", c.Name(), perCal[c.Name()])
		}
	}
}

func TestHandCases(t *testing.T) {
	got, err := NYSE.AddBusinessDays(day(2026, 7, 2), 1)
	if err != nil || !got.Equal(day(2026, 7, 6)) {
		t.Fatalf("NYSE 2026-07-02 +1 = %v, %v; want 2026-07-06", got, err)
	}
	for d := 11; d <= 14; d++ {
		if name, ok := NYSE.IsHoliday(day(2001, 9, d)); !ok || name == "" {
			t.Errorf("NYSE 2001-09-%d should be closed", d)
		}
		if biz, err := NYSE.IsBusinessDay(day(2001, 9, d)); err != nil || biz {
			t.Errorf("NYSE 2001-09-%d IsBusinessDay = %v, %v", d, biz, err)
		}
	}
	if biz, _ := NYSE.IsBusinessDay(day(2001, 9, 17)); !biz {
		t.Error("NYSE 2001-09-17 should be open")
	}
	// Federal Reserve 2026: the true count from the embedded data (10: July 4, 2026 is a Saturday and the Fed does not observe it on Friday).
	hs, err := FederalReserve.Holidays(2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 10 {
		t.Errorf("Fed 2026 holidays = %d, want 10 (%v)", len(hs), hs)
	}
	// n == 0 returns t unchanged, even on a Saturday.
	sat := time.Date(2026, 7, 4, 15, 30, 0, 0, time.FixedZone("x", 3600))
	if got, err := NYSE.AddBusinessDays(sat, 0); err != nil || !got.Equal(sat) {
		t.Errorf("n=0: %v, %v", got, err)
	}
	// Time of day and location are ignored.
	late := time.Date(2026, 7, 3, 23, 59, 0, 0, time.FixedZone("x", -8*3600))
	if name, ok := NYSE.IsHoliday(late); !ok || name == "" {
		t.Errorf("2026-07-03 late: %q %v", name, ok)
	}
	// start == end, and the negative direction.
	if n, _ := NYSE.BusinessDaysBetween(day(2026, 7, 6), day(2026, 7, 6)); n != 0 {
		t.Errorf("same day = %d", n)
	}
	if got, _ := NYSE.AddBusinessDays(day(2026, 7, 6), -1); !got.Equal(day(2026, 7, 2)) {
		t.Errorf("NYSE 2026-07-06 -1 = %v", got)
	}
	// From a Saturday, +1 lands on Monday; -1 from a Sunday lands on Friday.
	if got, _ := NYSE.AddBusinessDays(day(2026, 11, 28), 1); !got.Equal(day(2026, 11, 30)) {
		t.Errorf("Sat +1 = %v", got)
	}
	if got, _ := NYSE.AddBusinessDays(day(2026, 11, 29), -1); !got.Equal(day(2026, 11, 27)) {
		t.Errorf("Sun -1 = %v", got)
	}
}

func TestOutOfCoverage(t *testing.T) {
	for _, c := range All() {
		first, last := c.Coverage()
		in := day(first, 6, 15)
		before, after := day(first-1, 12, 31), day(last+1, 1, 1)
		for _, bad := range []time.Time{before, after} {
			if _, err := c.IsBusinessDay(bad); !errors.Is(err, ErrOutOfCoverage) {
				t.Errorf("%s IsBusinessDay(%v): %v", c.Name(), bad, err)
			}
			if _, err := c.AddBusinessDays(bad, 1); !errors.Is(err, ErrOutOfCoverage) {
				t.Errorf("%s AddBusinessDays start %v: %v", c.Name(), bad, err)
			}
			if _, err := c.AddBusinessDays(bad, 0); !errors.Is(err, ErrOutOfCoverage) {
				t.Errorf("%s AddBusinessDays n=0 %v: %v", c.Name(), bad, err)
			}
			if _, err := c.BusinessDaysBetween(in, bad); !errors.Is(err, ErrOutOfCoverage) {
				t.Errorf("%s BusinessDaysBetween end %v: %v", c.Name(), bad, err)
			}
			if _, err := c.BusinessDaysBetween(bad, in); !errors.Is(err, ErrOutOfCoverage) {
				t.Errorf("%s BusinessDaysBetween start %v: %v", c.Name(), bad, err)
			}
			if c.Covers(bad) {
				t.Errorf("%s Covers(%v) = true", c.Name(), bad)
			}
		}
		if _, err := c.Holidays(first - 1); !errors.Is(err, ErrOutOfCoverage) {
			t.Errorf("%s Holidays(first-1): %v", c.Name(), err)
		}
		if _, err := c.Holidays(last + 1); !errors.Is(err, ErrOutOfCoverage) {
			t.Errorf("%s Holidays(last+1): %v", c.Name(), err)
		}
		// Stepping off either end of the coverage is an error, not a silent result.
		if _, err := c.AddBusinessDays(day(last, 12, 30), 5); !errors.Is(err, ErrOutOfCoverage) {
			t.Errorf("%s step past end: %v", c.Name(), err)
		}
		if _, err := c.AddBusinessDays(day(first, 1, 2), -5); !errors.Is(err, ErrOutOfCoverage) {
			t.Errorf("%s step before start: %v", c.Name(), err)
		}
	}
}

func TestGetAndAll(t *testing.T) {
	want := map[string]*Calendar{"nyse": NYSE, "fed": FederalReserve, "us-federal": USFederal,
		"uk-england-wales": EnglandWales, "euro-t2": EuroT2}
	for name, c := range want {
		got, ok := Get(name)
		if !ok || got != c || got.Name() != name {
			t.Errorf("Get(%q) = %v, %v", name, got, ok)
		}
	}
	if c, ok := Get("nope"); ok || c != nil {
		t.Error("Get(nope) should fail")
	}
	if len(All()) != 5 {
		t.Errorf("All() = %d calendars", len(All()))
	}
}

func TestHolidaysMatchData(t *testing.T) {
	data := map[*Calendar][]rawHoliday{NYSE: nyseData, FederalReserve: fedData, USFederal: usFederalData,
		EnglandWales: englandWalesData, EuroT2: euroT2Data}
	for c, raw := range data {
		first, last := c.Coverage()
		total := 0
		for y := first; y <= last; y++ {
			hs, err := c.Holidays(y)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			for _, r := range raw {
				if int(r.date/10000) == y {
					want++
				}
			}
			if len(hs) != want {
				t.Errorf("%s %d: %d holidays, data has %d", c.Name(), y, len(hs), want)
			}
			for i, h := range hs {
				if h.Date.Weekday() == time.Saturday || h.Date.Weekday() == time.Sunday {
					t.Errorf("%s %v on a weekend", c.Name(), h.Date)
				}
				if i > 0 && !h.Date.After(hs[i-1].Date) {
					t.Errorf("%s %d not ascending", c.Name(), y)
				}
				if name, ok := c.IsHoliday(h.Date); !ok || name != h.Name {
					t.Errorf("%s IsHoliday(%v) = %q, %v", c.Name(), h.Date, name, ok)
				}
			}
			total += len(hs)
		}
		if total != len(raw) {
			t.Errorf("%s: %d holidays over coverage, data has %d", c.Name(), total, len(raw))
		}
	}
}
