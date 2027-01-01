package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/mail"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryOrderEmailRepo struct {
	mu   sync.Mutex
	rows map[string]*memoryOrderEmailRow
	now  func() time.Time
}

type memoryOrderEmailRow struct {
	id            uuid.UUID
	orderID       uuid.UUID
	userID        uuid.UUID
	status        entity.Status
	claimedAt     *time.Time
	sendStartedAt *time.Time
	sentAt        *time.Time
}

func newMemoryOrderEmailRepo() *memoryOrderEmailRepo {
	return &memoryOrderEmailRepo{
		rows: make(map[string]*memoryOrderEmailRow),
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func orderEmailKey(orderID uuid.UUID, status entity.Status) string {
	return orderID.String() + ":" + string(status)
}

func (r *memoryOrderEmailRepo) Ensure(_ context.Context, orderID, userID uuid.UUID, status entity.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := orderEmailKey(orderID, status)
	if _, ok := r.rows[key]; ok {
		return nil
	}
	r.rows[key] = &memoryOrderEmailRow{
		id:      uuid.New(),
		orderID: orderID,
		userID:  userID,
		status:  status,
	}
	return nil
}

func (r *memoryOrderEmailRepo) Claim(_ context.Context, orderID uuid.UUID, status entity.Status, staleAfter time.Duration) (*repository.OrderEmailClaim, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, ok := r.rows[orderEmailKey(orderID, status)]
	if !ok || row.sentAt != nil || row.sendStartedAt != nil {
		return nil, nil
	}
	now := r.now()
	if row.claimedAt != nil && now.Sub(*row.claimedAt) < staleAfter {
		return nil, nil
	}
	claimed := now
	row.claimedAt = &claimed
	return &repository.OrderEmailClaim{ID: row.id, Status: row.status}, nil
}

func (r *memoryOrderEmailRepo) MarkSendStarted(_ context.Context, claimID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.rows {
		if row.id == claimID && row.sentAt == nil && row.sendStartedAt == nil {
			now := r.now()
			row.sendStartedAt = &now
			return nil
		}
	}
	return apperrors.Conflict("order email send already started")
}

func (r *memoryOrderEmailRepo) MarkSent(_ context.Context, claimID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.rows {
		if row.id == claimID && row.sentAt == nil {
			now := r.now()
			row.sentAt = &now
			row.claimedAt = nil
			return nil
		}
	}
	return nil
}

func (r *memoryOrderEmailRepo) Release(_ context.Context, claimID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.rows {
		if row.id == claimID && row.sentAt == nil {
			row.claimedAt = nil
			row.sendStartedAt = nil
			return nil
		}
	}
	return nil
}

func (r *memoryOrderEmailRepo) ListUnsentStatuses(_ context.Context, orderID uuid.UUID) ([]entity.Status, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]entity.Status, 0)
	for _, row := range r.rows {
		if row.orderID == orderID && row.sentAt == nil && row.sendStartedAt == nil {
			out = append(out, row.status)
		}
	}
	return out, nil
}

func (r *memoryOrderEmailRepo) ListByOrderID(_ context.Context, orderID uuid.UUID) ([]repository.OrderEmailDelivery, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]repository.OrderEmailDelivery, 0)
	for _, row := range r.rows {
		if row.orderID != orderID {
			continue
		}
		out = append(out, repository.OrderEmailDelivery{
			Status:        row.status,
			SendStartedAt: row.sendStartedAt,
			SentAt:        row.sentAt,
		})
	}
	return out, nil
}

func (r *memoryOrderEmailRepo) sent(orderID uuid.UUID, status entity.Status) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, ok := r.rows[orderEmailKey(orderID, status)]
	return ok && row.sentAt != nil
}

type recordingOrderMailer struct {
	mu   sync.Mutex
	sent []mail.OrderStatusMessage
	err  error
}

func (m *recordingOrderMailer) SendOrderStatus(_ context.Context, msg mail.OrderStatusMessage, beforeData mail.OrderStatusBeforeData) error {
	m.mu.Lock()
	sendErr := m.err
	m.mu.Unlock()
	// A definite pre-DATA failure must stay retryable, matching the SMTP client.
	if beforeData != nil && !errors.Is(sendErr, mail.ErrSMTPNotAccepted) {
		if err := beforeData(); err != nil {
			return err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return m.err
}

func (m *recordingOrderMailer) messages() []mail.OrderStatusMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]mail.OrderStatusMessage, len(m.sent))
	copy(out, m.sent)
	return out
}

type stubAccountReader struct {
	user *memberentity.User
	err  error
}

func (s stubAccountReader) FindByID(_ context.Context, id uuid.UUID) (*memberentity.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.user == nil || s.user.ID != id {
		return nil, apperrors.NotFound("user not found")
	}
	clone := *s.user
	return &clone, nil
}

func seedEmailOrder(t *testing.T, status entity.Status) (*memoryOrderRepo, *memberentity.User, *entity.Order) {
	t.Helper()
	user := &memberentity.User{ID: uuid.New(), Name: "Ada", Email: "ada@example.com"}
	order := &entity.Order{
		ID:             uuid.New(),
		OrderNumber:    "SV-EMAIL-1",
		UserID:         user.ID,
		Status:         status,
		ItemsSubtotal:  800_000,
		ShippingFee:    20_000,
		TotalAmount:    820_000,
		TrackingNumber: "JX-1",
		ShippingAddressSnapshot: entity.ShippingAddressSnapshot{
			RecipientName: "Ada",
			Phone:         "0812",
			StreetAddress: "Jl Mawar",
			City:          "Jakarta",
			PostalCode:    "10110",
		},
		Items: []entity.OrderItem{{
			ProductNameSnapshot: "Gazelle",
			SizeSnapshot:        "41",
			Quantity:            1,
			UnitPrice:           800_000,
			Subtotal:            800_000,
		}},
	}
	orders := newMemoryOrderRepo()
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}
	stored, err := orders.GetByOrderNumber(context.Background(), order.OrderNumber)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return orders, user, stored
}

func newTestOrderEmailService(orders *memoryOrderRepo, user *memberentity.User, deliveries repository.OrderEmailRepository, mailer mail.OrderStatusMailer) *OrderStatusEmailService {
	return NewOrderStatusEmailService(orders, stubAccountReader{user: user}, deliveries, mailer, "http://localhost:3000", zerolog.Nop())
}

func TestOrderStatusEmailSendsOncePerStatus(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	mailer := &recordingOrderMailer{}
	svc := newTestOrderEmailService(orders, user, deliveries, mailer)

	change := contracts.OrderStatusEmailChange{OrderNumber: order.OrderNumber, Status: "PAID"}
	if err := svc.NotifyOrderEmail(context.Background(), change); err != nil {
		t.Fatalf("first send: %v", err)
	}
	if err := svc.NotifyOrderEmail(context.Background(), change); err != nil {
		t.Fatalf("second send: %v", err)
	}
	got := mailer.messages()
	if len(got) != 1 {
		t.Fatalf("emails=%d want 1", len(got))
	}
	if got[0].To != user.Email || got[0].Status != "PAID" || got[0].OrderNumber != order.OrderNumber {
		t.Fatalf("unexpected email: %+v", got[0])
	}
	if !deliveries.sent(order.ID, entity.StatusPaid) {
		t.Fatal("paid email was not marked sent")
	}
}

func TestOrderStatusEmailIncludesTrackingForShipped(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusShipped)
	mailer := &recordingOrderMailer{}
	svc := newTestOrderEmailService(orders, user, newMemoryOrderEmailRepo(), mailer)

	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "SHIPPED",
	}); err != nil {
		t.Fatalf("send: %v", err)
	}
	got := mailer.messages()
	if len(got) != 1 || got[0].TrackingNumber != "JX-1" {
		t.Fatalf("shipped email=%+v", got)
	}
}

func TestOrderStatusEmailSkipsProcessingAndLeavesOrderUnchangedOnSMTPFailure(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusProcessing)
	mailer := &recordingOrderMailer{}
	svc := newTestOrderEmailService(orders, user, newMemoryOrderEmailRepo(), mailer)
	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PROCESSING",
	}); err != nil {
		t.Fatalf("processing: %v", err)
	}
	if len(mailer.messages()) != 0 {
		t.Fatal("processing must not send email")
	}

	orders, user, order = seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	mailer = &recordingOrderMailer{err: fmt.Errorf("%w: smtp unavailable", mail.ErrSMTPNotAccepted)}
	svc = newTestOrderEmailService(orders, user, deliveries, mailer)
	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); err == nil {
		t.Fatal("expected smtp failure")
	}
	stored, err := orders.GetByOrderNumber(context.Background(), order.OrderNumber)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.Status != entity.StatusPaid {
		t.Fatalf("status=%s want PAID", stored.Status)
	}
	if deliveries.sent(order.ID, entity.StatusPaid) {
		t.Fatal("failed send must stay unsent")
	}

	mailer.err = nil
	if err := svc.RetryUnsentOrderEmails(context.Background(), order.OrderNumber); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if len(mailer.messages()) != 2 {
		t.Fatalf("retry emails=%d want 2 attempts", len(mailer.messages()))
	}
	if !deliveries.sent(order.ID, entity.StatusPaid) {
		t.Fatal("retry must mark the paid email sent")
	}
}

func TestOrderStatusEmailDoesNotRetryUnknownSMTPOutcome(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	mailer := &recordingOrderMailer{err: mail.ErrSMTPOutcomeUnknown}
	svc := newTestOrderEmailService(orders, user, deliveries, mailer)

	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); !errors.Is(err, mail.ErrSMTPOutcomeUnknown) {
		t.Fatalf("expected unknown smtp outcome, got %v", err)
	}
	if err := svc.RetryUnsentOrderEmails(context.Background(), order.OrderNumber); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if len(mailer.messages()) != 1 {
		t.Fatalf("unknown outcome must not send again, attempts=%d", len(mailer.messages()))
	}
	if deliveries.sent(order.ID, entity.StatusPaid) {
		t.Fatal("unknown outcome must not be marked sent")
	}
}

func TestOrderStatusEmailDoesNotRetryUnclassifiedSMTPError(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	mailer := &recordingOrderMailer{err: errors.New("smtp unavailable")}
	svc := newTestOrderEmailService(orders, user, deliveries, mailer)

	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); err == nil {
		t.Fatal("expected smtp failure")
	}
	if err := svc.RetryUnsentOrderEmails(context.Background(), order.OrderNumber); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if len(mailer.messages()) != 1 {
		t.Fatalf("unclassified smtp error must not send again, attempts=%d", len(mailer.messages()))
	}
}

func TestRecordOrderEmailIntentSurvivesWithoutSending(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusShipped)
	deliveries := newMemoryOrderEmailRepo()
	mailer := &recordingOrderMailer{}
	svc := newTestOrderEmailService(orders, user, deliveries, mailer)

	if err := svc.RecordOrderEmailIntent(context.Background(), order.ID, order.UserID, "SHIPPED"); err != nil {
		t.Fatalf("record: %v", err)
	}
	if len(mailer.messages()) != 0 {
		t.Fatal("recording intent must not send mail")
	}
	if err := svc.RetryUnsentOrderEmails(context.Background(), order.OrderNumber); err != nil {
		t.Fatalf("retry: %v", err)
	}
	got := mailer.messages()
	if len(got) != 1 || got[0].Status != "SHIPPED" || got[0].TrackingNumber != "JX-1" {
		t.Fatalf("retry email=%+v", got)
	}
}

func TestDescribeOrderEmailReportsRecordedSendState(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	svc := newTestOrderEmailService(orders, user, deliveries, &recordingOrderMailer{})

	missing, err := svc.DescribeOrderEmail(context.Background(), order.ID, "PAID")
	if err != nil || missing.State != entity.EmailConfirmationNone {
		t.Fatalf("historical order state=%+v err=%v", missing, err)
	}

	if err := svc.RecordOrderEmailIntent(context.Background(), order.ID, order.UserID, "PAID"); err != nil {
		t.Fatalf("record: %v", err)
	}
	pending, err := svc.DescribeOrderEmail(context.Background(), order.ID, "PAID")
	if err != nil || pending.State != entity.EmailConfirmationPending {
		t.Fatalf("pending state=%+v err=%v", pending, err)
	}

	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); err != nil {
		t.Fatalf("send: %v", err)
	}
	sent, err := svc.DescribeOrderEmail(context.Background(), order.ID, "PROCESSING")
	if err != nil || sent.State != entity.EmailConfirmationSent {
		t.Fatalf("processing should describe the paid confirmation, got %+v err=%v", sent, err)
	}
}

func TestOrderStatusEmailRetriesWhenSMTPFailsBeforeData(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusPaid)
	deliveries := newMemoryOrderEmailRepo()
	mailer := &recordingOrderMailer{err: fmt.Errorf("%w: dial failed", mail.ErrSMTPNotAccepted)}
	svc := newTestOrderEmailService(orders, user, deliveries, mailer)

	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); err == nil {
		t.Fatal("expected smtp failure")
	}
	pending, err := svc.DescribeOrderEmail(context.Background(), order.ID, "PAID")
	if err != nil || pending.State != entity.EmailConfirmationPending {
		t.Fatalf("pre-data failure must stay pending, got %+v err=%v", pending, err)
	}

	mailer.err = nil
	if err := svc.RetryUnsentOrderEmails(context.Background(), order.OrderNumber); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !deliveries.sent(order.ID, entity.StatusPaid) {
		t.Fatal("retry after a pre-data failure must send")
	}
}

func TestOrderStatusEmailDoesNotSendPaidAfterCancel(t *testing.T) {
	t.Parallel()

	orders, user, order := seedEmailOrder(t, entity.StatusCancelled)
	mailer := &recordingOrderMailer{}
	svc := newTestOrderEmailService(orders, user, newMemoryOrderEmailRepo(), mailer)
	if err := svc.NotifyOrderEmail(context.Background(), contracts.OrderStatusEmailChange{
		OrderNumber: order.OrderNumber,
		Status:      "PAID",
	}); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if len(mailer.messages()) != 0 {
		t.Fatal("cancelled order must not receive a paid email")
	}
}
