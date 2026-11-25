package holidaycal_test

import (
	"errors"
	"fmt"
	"time"

	holidaycal "github.com/plainfoldhq/go-holiday-calendars"
)

func ExampleCalendar_AddBusinessDays() {
	// 2026-07-03 is the observed Independence Day holiday, so the NYSE is closed.
	t := time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)
	next, err := holidaycal.NYSE.AddBusinessDays(t, 1)
	fmt.Println(next.Format("2006-01-02 Mon"), err)
	// Output: 2026-07-06 Mon <nil>
}

func ExampleCalendar_BusinessDaysBetween() {
	start := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	n, err := holidaycal.NYSE.BusinessDaysBetween(start, end)
	fmt.Println(n, err)
	// Output: 8 <nil>
}

func ExampleCalendar_Holidays() {
	hs, err := holidaycal.EuroT2.Holidays(2027)
	if err != nil {
		panic(err)
	}
	for _, h := range hs {
		fmt.Println(h.Date.Format("2006-01-02"), h.Name)
	}
	// Output:
	// 2027-01-01 New Year's Day
	// 2027-03-26 Good Friday
	// 2027-03-29 Easter Monday
}

func ExampleCalendar_IsBusinessDay() {
	t := time.Date(2001, 9, 12, 0, 0, 0, 0, time.UTC)
	ok, err := holidaycal.NYSE.IsBusinessDay(t)
	name, _ := holidaycal.NYSE.IsHoliday(t)
	fmt.Println(ok, err, name)
	// Output: false <nil> Closed following Attacks on the World Trade Center
}

func ExampleErrOutOfCoverage() {
	// England and Wales data covers 2026-2028 only.
	_, err := holidaycal.EnglandWales.IsBusinessDay(time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC))
	fmt.Println(errors.Is(err, holidaycal.ErrOutOfCoverage))
	// Output: true
}

func ExampleGet() {
	c, ok := holidaycal.Get("fed")
	first, last := c.Coverage()
	fmt.Println(c.Name(), ok, first, last)
	// Output: fed true 2000 2050
}
