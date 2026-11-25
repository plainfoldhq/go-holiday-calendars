#!/usr/bin/env python3
"""Write free/testdata/busday_cases.csv: seeded random cases with expected results.

Expected values come from numpy.busday_count (count) and pandas CustomBusinessDay (add), using the
pandas_holiday_calendars classes. Before writing, every case is also computed with QuantLib and the
two must agree. The only exclusion: US federal pairs spanning 2021-06-18 are skipped for the
QuantLib comparison only (QuantLib has no Juneteenth before 2022); they stay in the fixture.

Run: /home/user/venv/bin/python scripts/make_fixtures.py
"""
import csv
import datetime as dt
import random
from pathlib import Path

import numpy as np
import pandas as pd
import QuantLib as ql
import pandas_holiday_calendars as phc

_ROOT = Path(__file__).resolve().parent.parent
OUT = (_ROOT / "testdata" if _ROOT.name == "free" else _ROOT / "free/testdata") / "busday_cases.csv"
N = 2000
SEED = 20261125
JUNETEENTH_2021 = dt.date(2021, 6, 18)

CALS = [  # go short name, pandas class name, QuantLib calendar
    ("nyse", "NYSECalendar", ql.UnitedStates(ql.UnitedStates.NYSE)),
    ("fed", "FederalReserveCalendar", ql.UnitedStates(ql.UnitedStates.FederalReserve)),
    ("us-federal", "USFederalCalendar", ql.UnitedStates(ql.UnitedStates.Settlement)),
    ("uk-england-wales", "EnglandWalesCalendar", ql.UnitedKingdom(ql.UnitedKingdom.Settlement)),
    ("euro-t2", "EuroT2Calendar", ql.TARGET()),
]


def qd(d):
    return ql.Date(d.day, d.month, d.year)


def pd_(q):
    return dt.date(q.year(), q.month(), q.dayOfMonth())


def main():
    rng = random.Random(SEED)
    rows, report = [], []
    for short, cls, qcal in CALS:
        first, last = phc.COVERAGE[cls]
        lo, hi = dt.date(first, 1, 1), dt.date(last, 12, 31)
        span = (hi - lo).days
        bc = phc.busdaycalendar(cls)
        cbd = phc.business_day(cls)
        n_ql_count = n_ql_add = n_skip = 0
        for _ in range(N):
            while True:
                s = lo + dt.timedelta(days=rng.randint(0, span))
                e = lo + dt.timedelta(days=rng.randint(0, span))
                n = rng.choice([v for v in range(-250, 251) if v != 0])  # n == 0 is defined as "unchanged" in Go (pandas rolls forward), so not in the fixture
                if rng.random() < 0.15:
                    n = rng.choice([-1, 1])
                try:
                    res = (pd.Timestamp(s) + n * cbd).date()
                except Exception:
                    continue
                if lo <= res <= hi:
                    break
            cnt = int(np.busday_count(np.datetime64(s), np.datetime64(e), busdaycal=bc))
            skip_ql = short == "us-federal" and (
                min(s, e, res) <= JUNETEENTH_2021 <= max(s, e, res))
            if skip_ql:
                n_skip += 1
            else:
                # QuantLib businessDaysBetween(from, to, includeFirst, includeLast). numpy counts the
                # start and excludes the end in both directions: for end < start the result is minus
                # the number of business days in (end, start], i.e. QuantLib(end, start, False, True).
                if s <= e:
                    qc = qcal.businessDaysBetween(qd(s), qd(e), True, False)
                else:
                    qc = -qcal.businessDaysBetween(qd(e), qd(s), False, True)
                assert qc == cnt, (short, s, e, qc, cnt)
                qa = pd_(qcal.advance(qd(s), n, ql.Days))
                assert qa == res, (short, s, n, qa, res)
                n_ql_count += 1
                n_ql_add += 1
            rows.append((short, s.isoformat(), e.isoformat(), cnt, n, res.isoformat()))
        report.append((short, N, n_ql_count, n_ql_add, n_skip))
    OUT.parent.mkdir(parents=True, exist_ok=True)
    with open(OUT, "w", newline="") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(["calendar", "start", "end", "busday_count", "n", "added"])
        w.writerows(rows)
    print("wrote", OUT, len(rows), "rows; seed", SEED)
    for r in report:
        print("%-18s cases=%d quantlib_count_agree=%d quantlib_add_agree=%d quantlib_skipped=%d" % r)


if __name__ == "__main__":
    main()
