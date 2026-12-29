package entity

import (
	"errors"
	"testing"
	"time"
)

func TestCountsTowardRevenueOnlyPaidFulfillmentStatuses(t *testing.T) {
	t.Parallel()

	included := []Status{StatusPaid, StatusProcessing, StatusShipped, StatusDelivered}
	for _, status := range included {
		if !CountsTowardRevenue(status) {
			t.Fatalf("%s should count toward revenue", status)
		}
	}

	excluded := []Status{StatusPending, StatusExpired, StatusFailed, StatusCancelled, Status("UNKNOWN")}
	for _, status := range excluded {
		if CountsTowardRevenue(status) {
			t.Fatalf("%s must not count toward revenue", status)
		}
	}
}

func TestParseReportWindowUsesStoreMidnightAndExclusiveEnd(t *testing.T) {
	t.Parallel()

	from, to, err := ParseReportWindow("2026-12-25", "2026-12-25")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	wantFrom := time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) || !to.Equal(wantTo) {
		t.Fatalf("window=%s..%s want %s..%s", from, to, wantFrom, wantTo)
	}
}

func TestParseReportWindowRejectsInvalidRanges(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		start string
		end   string
		want  error
	}{
		{name: "missing", start: "", end: "2026-12-25", want: ErrReportDatesRequired},
		{name: "timestamp", start: "2026-12-25T00:00:00Z", end: "2026-12-25", want: ErrReportDateInvalid},
		{name: "reversed", start: "2026-12-26", end: "2026-12-25", want: ErrReportRangeOrder},
		{name: "too long", start: "2025-01-01", end: "2026-01-02", want: ErrReportRangeTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, _, err := ParseReportWindow(tc.start, tc.end)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err=%v want %v", err, tc.want)
			}
		})
	}
}

func TestParseReportWindowAllowsLeapYearLength(t *testing.T) {
	t.Parallel()

	if _, _, err := ParseReportWindow("2024-01-01", "2024-12-31"); err != nil {
		t.Fatalf("366-day leap year should be allowed: %v", err)
	}
}
