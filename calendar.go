// Package holidaycal provides business-day arithmetic for the NYSE, Federal
// Reserve, US federal, England and Wales, and Euro T2 holiday calendars.
//
// The dates are embedded in the package (no network access, no dependencies).
// Every function that takes a date reports ErrOutOfCoverage when the date, or
// any date it has to step through, lies outside the years the calendar
// covers. An uncovered year is never treated as holiday-free.
//
// Only the calendar date (year, month, day in the time.Time's own location)
// matters. Time of day and location are ignored.
//
// Weekends are never business days. The data lists weekday closures only.
// Future unscheduled closures cannot be predicted; check official sources
// where a wrong date costs money.
package holidaycal

import (
	"errors"
	"fmt"
	"time"
)

// ErrOutOfCoverage is returned (wrapped; test with errors.Is) when a date is
// outside the years covered by a calendar.
var ErrOutOfCoverage = errors.New("holidaycal: date outside calendar coverage")

type rawHoliday struct {
	date int32 // YYYYMMDD
	name string
}

// Holiday is a closure on a single calendar date.
type Holiday struct {
	Date time.Time // midnight UTC on the closure date
	Name string
}

// Calendar is an immutable holiday calendar. Use the exported variables, Get
// or All to obtain one. Calendars are safe for concurrent use.
type Calendar struct {
	name        string
	description string
	first, last int
	names       map[int32]string
	data        []rawHoliday
}

// The embedded calendars.
var (
	// NYSE: New York Stock Exchange full-day closures 2000-2050, including
	// one-off closures. Early closes are not included.
	NYSE = newCalendar("nyse", "NYSE full-day closures", nyseFirst, nyseLast, nyseData)
	// FederalReserve: Federal Reserve Bank holidays 2000-2050.
	FederalReserve = newCalendar("fed", "Federal Reserve Bank holidays", fedFirst, fedLast, fedData)
	// USFederal: US federal holidays as observed by OPM, 2000-2050.
	USFederal = newCalendar("us-federal", "US federal holidays (OPM observed)", usFederalFirst, usFederalLast, usFederalData)
	// EnglandWales: England and Wales bank holidays 2026-2028, including
	// substitute days.
	EnglandWales = newCalendar("uk-england-wales", "England and Wales bank holidays", englandWalesFirst, englandWalesLast, englandWalesData)
	// EuroT2: Euro T2 (TARGET2) closing days 2026-2028.
	EuroT2 = newCalendar("euro-t2", "Euro T2 closing days", euroT2First, euroT2Last, euroT2Data)
)

func newCalendar(name, desc string, first, last int, data []rawHoliday) *Calendar {
	m := make(map[int32]string, len(data))
	for _, h := range data {
		m[h.date] = h.name
	}
	return &Calendar{name: name, description: desc, first: first, last: last, names: m, data: data}
}

// All returns every embedded calendar: NYSE, FederalReserve, USFederal,
// EnglandWales, EuroT2 (in that order).
func All() []*Calendar {
	return []*Calendar{NYSE, FederalReserve, USFederal, EnglandWales, EuroT2}
}

// Get returns a calendar by short name: "nyse", "fed", "us-federal",
// "uk-england-wales" or "euro-t2". The second result is false for an unknown
// name.
func Get(name string) (*Calendar, bool) {
	for _, c := range All() {
		if c.name == name {
			return c, true
		}
	}
	return nil, false
}

// Name returns the short name accepted by Get, for example "nyse".
func (c *Calendar) Name() string { return c.name }

// String returns the short name followed by a description and the coverage.
func (c *Calendar) String() string {
	return fmt.Sprintf("%s (%s, %d-%d)", c.name, c.description, c.first, c.last)
}

// Coverage returns the first and last calendar year with data (inclusive).
func (c *Calendar) Coverage() (firstYear, lastYear int) { return c.first, c.last }

// Covers reports whether t's year is inside the calendar's coverage. Use it
// with IsHoliday, which cannot return an error.
func (c *Calendar) Covers(t time.Time) bool {
	y := t.Year()
	return y >= c.first && y <= c.last
}

func (c *Calendar) check(y int, m time.Month, d int) error {
	if y < c.first || y > c.last {
		return fmt.Errorf("%w: %04d-%02d-%02d, %s covers %d-%d", ErrOutOfCoverage, y, int(m), d, c.name, c.first, c.last)
	}
	return nil
}

func key(y int, m time.Month, d int) int32 { return int32(y*10000 + int(m)*100 + d) }

// IsHoliday reports whether t falls on a listed closure and returns its name.
// Weekends are not listed, so they return ("", false). Outside the covered
// years it also returns ("", false): call Covers (or use IsBusinessDay) to
// tell "not a holiday" from "no data".
func (c *Calendar) IsHoliday(t time.Time) (name string, ok bool) {
	y, m, d := t.Date()
	name, ok = c.names[key(y, m, d)]
	return name, ok
}

func (c *Calendar) isBiz(y int, m time.Month, d int, wd time.Weekday) bool {
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	_, hol := c.names[key(y, m, d)]
	return !hol
}

// IsBusinessDay reports whether t is a Monday-Friday that is not a listed
// closure. It returns ErrOutOfCoverage outside the covered years.
func (c *Calendar) IsBusinessDay(t time.Time) (bool, error) {
	y, m, d := t.Date()
	if err := c.check(y, m, d); err != nil {
		return false, err
	}
	return c.isBiz(y, m, d, t.Weekday()), nil
}

// AddBusinessDays moves t by n business days, like pandas
// Timestamp + n*CustomBusinessDay. For n > 0 it moves forward and for n < 0
// backward; t itself is never counted, even when it is a business day, and
// when t is not a business day the first business day reached counts as one.
// n == 0 returns t unchanged (it is not rolled to a business day), after
// checking that t is covered. The result keeps t's time of day and location.
//
// It returns ErrOutOfCoverage if t, or any date stepped through, is outside
// the covered years.
func (c *Calendar) AddBusinessDays(t time.Time, n int) (time.Time, error) {
	y, m, d := t.Date()
	if err := c.check(y, m, d); err != nil {
		return time.Time{}, err
	}
	if n == 0 {
		return t, nil
	}
	step := 1
	if n < 0 {
		step, n = -1, -n
	}
	cur := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	for n > 0 {
		cur = cur.AddDate(0, 0, step)
		cy, cm, cd := cur.Date()
		if err := c.check(cy, cm, cd); err != nil {
			return time.Time{}, err
		}
		if c.isBiz(cy, cm, cd, cur.Weekday()) {
			n--
		}
	}
	cy, cm, cd := cur.Date()
	return time.Date(cy, cm, cd, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location()), nil
}

// BusinessDaysBetween counts business days from start up to but excluding
// end, like numpy.busday_count: start is counted when it is a business day,
// end is not. When end is before start the result is negative, and start is
// still counted and end still excluded: it is minus the number of business
// days after end up to and including start. It returns ErrOutOfCoverage if start or
// end is outside the covered years.
func (c *Calendar) BusinessDaysBetween(start, end time.Time) (int, error) {
	sy, sm, sd := start.Date()
	if err := c.check(sy, sm, sd); err != nil {
		return 0, err
	}
	ey, em, ed := end.Date()
	if err := c.check(ey, em, ed); err != nil {
		return 0, err
	}
	a := time.Date(sy, sm, sd, 0, 0, 0, 0, time.UTC)
	b := time.Date(ey, em, ed, 0, 0, 0, 0, time.UTC)
	sign := 1
	if b.Before(a) {
		// (end, start] counted as negative: shift both bounds by one day.
		a, b, sign = b.AddDate(0, 0, 1), a.AddDate(0, 0, 1), -1
	}
	n := 0
	for cur := a; cur.Before(b); cur = cur.AddDate(0, 0, 1) {
		cy, cm, cd := cur.Date()
		if c.isBiz(cy, cm, cd, cur.Weekday()) {
			n++
		}
	}
	return sign * n, nil
}

// Holidays returns the closures in the given year in date order (all fall on
// weekdays). Each Date is midnight UTC. It returns ErrOutOfCoverage for a
// year outside the coverage.
func (c *Calendar) Holidays(year int) ([]Holiday, error) {
	if year < c.first || year > c.last {
		return nil, fmt.Errorf("%w: year %d, %s covers %d-%d", ErrOutOfCoverage, year, c.name, c.first, c.last)
	}
	var out []Holiday
	for _, h := range c.data {
		if int(h.date/10000) != year {
			continue
		}
		out = append(out, Holiday{
			Date: time.Date(year, time.Month(h.date/100%100), int(h.date%100), 0, 0, 0, 0, time.UTC),
			Name: h.name,
		})
	}
	return out, nil
}
