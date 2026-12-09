package insight

import (
	"testing"
	"time"
)

func TestComparableRangeCutsThePreviousPeriodAtTheSamePoint(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	// The three-day default on 2026-12-09 at 14:30 Seoul time: 12-07..12-09,
	// with today two-thirds unfinished.
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, seoul)
	to := time.Date(2026, 12, 10, 0, 0, 0, 0, seoul)
	now := time.Date(2026, 12, 9, 14, 30, 0, 0, seoul)

	previousFrom, previousTo, partial := ComparableRange(from, to, now, seoul)
	if !partial {
		t.Fatal("a period that ends tomorrow is still running")
	}
	if want := time.Date(2026, 12, 4, 0, 0, 0, 0, seoul); !previousFrom.Equal(want) {
		t.Fatalf("previous from = %s, want %s", previousFrom.In(seoul), want)
	}
	if want := time.Date(2026, 12, 6, 14, 30, 0, 0, seoul); !previousTo.Equal(want) {
		t.Fatalf("previous to = %s, want %s: two days and fourteen and a half hours after it began, like now", previousTo.In(seoul), want)
	}

	// A finished period is compared with the whole period before it.
	fullFrom, fullTo, partial := ComparableRange(time.Date(2026, 11, 1, 0, 0, 0, 0, seoul), time.Date(2026, 11, 8, 0, 0, 0, 0, seoul), now, seoul)
	if partial {
		t.Fatal("a finished week is not partial")
	}
	if !fullFrom.Equal(time.Date(2026, 10, 25, 0, 0, 0, 0, seoul)) || !fullTo.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, seoul)) {
		t.Fatalf("finished week compared with %s..%s", fullFrom.In(seoul), fullTo.In(seoul))
	}
}

func TestComparableRangeKeepsWallClockAcrossAClockChange(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// Clocks went back on 2026-11-01. A week that is running on 11-04 at 09:00
	// is compared with the previous week up to 10-28 09:00 local time, not 168
	// hours before, which would land at 08:00.
	from := time.Date(2026, 11, 2, 0, 0, 0, 0, newYork)
	to := time.Date(2026, 11, 9, 0, 0, 0, 0, newYork)
	now := time.Date(2026, 11, 4, 9, 0, 0, 0, newYork)
	_, previousTo, partial := ComparableRange(from, to, now, newYork)
	if !partial {
		t.Fatal("the week is running")
	}
	if got := previousTo.In(newYork); got.Hour() != 9 || got.Day() != 28 {
		t.Fatalf("previous to = %s, want 10-28 09:00 local", got)
	}
}
