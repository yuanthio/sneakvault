package entity

import (
	"errors"
	"strings"
	"time"
)

const (
	// MaxReportRangeDays caps an admin report window so one query cannot scan unbounded history.
	MaxReportRangeDays = 366
	// ReportListLimit bounds best-seller and highest-selling size rows returned to the admin UI.
	ReportListLimit = 10
)

// StoreLocation is Western Indonesia Time. The store has no daylight saving, so a fixed offset is stable in CI.
var StoreLocation = time.FixedZone("WIB", 7*60*60)

var (
	ErrReportDatesRequired = errors.New("start_date and end_date are required")
	ErrReportDateInvalid   = errors.New("start_date and end_date must use YYYY-MM-DD")
	ErrReportRangeOrder    = errors.New("end_date must be on or after start_date")
	ErrReportRangeTooLong  = errors.New("report range cannot exceed 366 days")
)

// RevenueStatuses are the paid, non-cancelled order states that count as omzet.
func RevenueStatuses() []Status {
	return []Status{StatusPaid, StatusProcessing, StatusShipped, StatusDelivered}
}

// CountsTowardRevenue reports whether an order status is included in admin sales reports.
func CountsTowardRevenue(status Status) bool {
	for _, allowed := range RevenueStatuses() {
		if status == allowed {
			return true
		}
	}
	return false
}

// RevenueStatusNames returns CountsTowardRevenue statuses as query parameters.
func RevenueStatusNames() []string {
	statuses := RevenueStatuses()
	names := make([]string, 0, len(statuses))
	for _, status := range statuses {
		names = append(names, string(status))
	}
	return names
}

// ParseReportWindow converts inclusive store-calendar dates into a half-open paid_at window.
// The returned end instant is exclusive and already shifted to the next store midnight.
func ParseReportWindow(startDate, endDate string) (time.Time, time.Time, error) {
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)
	if startDate == "" || endDate == "" {
		return time.Time{}, time.Time{}, ErrReportDatesRequired
	}

	start, err := time.ParseInLocation("2006-01-02", startDate, StoreLocation)
	if err != nil {
		return time.Time{}, time.Time{}, ErrReportDateInvalid
	}
	endDay, err := time.ParseInLocation("2006-01-02", endDate, StoreLocation)
	if err != nil {
		return time.Time{}, time.Time{}, ErrReportDateInvalid
	}
	if endDay.Before(start) {
		return time.Time{}, time.Time{}, ErrReportRangeOrder
	}

	endExclusive := endDay.AddDate(0, 0, 1)
	if endExclusive.Sub(start) > time.Duration(MaxReportRangeDays)*24*time.Hour {
		return time.Time{}, time.Time{}, ErrReportRangeTooLong
	}
	return start.UTC(), endExclusive.UTC(), nil
}
