package entity

// IsOrderEmailStatus reports whether a committed status should produce an account email.
// PROCESSING stays in-app only.
func IsOrderEmailStatus(status Status) bool {
	switch status {
	case StatusPaid, StatusCancelled, StatusExpired, StatusFailed, StatusShipped, StatusDelivered:
		return true
	default:
		return false
	}
}

const (
	EmailConfirmationNone        = "none"
	EmailConfirmationPending     = "pending"
	EmailConfirmationSent        = "sent"
	EmailConfirmationUnconfirmed = "unconfirmed"
)

// EmailConfirmationStatus is the account email a member order page should describe.
// PROCESSING describes the earlier PAID confirmation. PENDING has no confirmation yet.
func EmailConfirmationStatus(orderStatus Status) (Status, bool) {
	if orderStatus == StatusProcessing {
		return StatusPaid, true
	}
	if IsOrderEmailStatus(orderStatus) {
		return orderStatus, true
	}
	return "", false
}

// EmailConfirmationState maps a delivery row to a member-facing send state.
func EmailConfirmationState(found bool, sent, sendStarted bool) string {
	if !found {
		return EmailConfirmationNone
	}
	if sent {
		return EmailConfirmationSent
	}
	if sendStarted {
		return EmailConfirmationUnconfirmed
	}
	return EmailConfirmationPending
}

// OrderReachedEmailStatus reports whether current has already passed the emailed status.
// A later fulfillment step may still deliver an earlier email that failed to send.
func OrderReachedEmailStatus(current, emailStatus Status) bool {
	switch emailStatus {
	case StatusPaid:
		return current == StatusPaid || current == StatusProcessing || current == StatusShipped || current == StatusDelivered
	case StatusShipped:
		return current == StatusShipped || current == StatusDelivered
	case StatusDelivered:
		return current == StatusDelivered
	case StatusCancelled, StatusExpired, StatusFailed:
		return current == emailStatus
	default:
		return false
	}
}
