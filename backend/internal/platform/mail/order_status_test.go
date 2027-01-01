package mail

import (
	"strings"
	"testing"
)

func sampleOrderStatusMessage() OrderStatusMessage {
	return OrderStatusMessage{
		To:             "ada@example.com",
		CustomerName:   "Ada",
		OrderNumber:    "SV-100",
		Status:         "SHIPPED",
		TrackingNumber: "JX-99",
		Items: []OrderStatusItem{{
			ProductName: "Gazelle",
			Size:        "41",
			Quantity:    1,
			Subtotal:    800_000,
		}},
		ItemsSubtotal:  800_000,
		ShippingFee:    20_000,
		DiscountAmount: 10_000,
		TotalAmount:    810_000,
		RecipientName:  "Ada",
		Phone:          "0812",
		StreetAddress:  "Jl Mawar",
		City:           "Jakarta",
		PostalCode:     "10110",
		OrderURL:       "http://localhost:3000/account/orders/SV-100",
	}
}

func TestBuildOrderStatusEmailIncludesTrackingAndEscapesHTML(t *testing.T) {
	msg := sampleOrderStatusMessage()
	msg.CustomerName = `<script>alert(1)</script>`
	msg.Items[0].ProductName = `Tee <b>x</b>`

	got, err := BuildOrderStatusEmail(msg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if !strings.Contains(got.Text, "Tracking number: JX-99") {
		t.Fatalf("shipped text missing tracking: %s", got.Text)
	}
	if !strings.Contains(got.Subject, "SV-100") {
		t.Fatalf("subject=%q", got.Subject)
	}
	if strings.Contains(got.HTML, "<script>") || strings.Contains(got.HTML, "<b>x</b>") {
		t.Fatalf("html was not escaped: %s", got.HTML)
	}
	if !strings.Contains(got.HTML, "&lt;script&gt;") {
		t.Fatalf("expected escaped customer name, got %s", got.HTML)
	}
	if strings.Contains(got.Text, "smtp") || strings.Contains(strings.ToLower(got.Text), "password") {
		t.Fatal("order email must not include secrets")
	}
}

func TestBuildOrderStatusEmailRejectsUnsafeInput(t *testing.T) {
	msg := sampleOrderStatusMessage()
	msg.To = "ada@example.com\r\nBcc: attacker@example.com"
	if _, err := BuildOrderStatusEmail(msg); err == nil {
		t.Fatal("expected header injection recipient to fail")
	}

	msg = sampleOrderStatusMessage()
	msg.Status = "PROCESSING"
	if _, err := BuildOrderStatusEmail(msg); err == nil {
		t.Fatal("expected processing status to be rejected")
	}

	msg = sampleOrderStatusMessage()
	msg.TrackingNumber = ""
	if _, err := BuildOrderStatusEmail(msg); err == nil {
		t.Fatal("expected shipped email without tracking to fail")
	}

	msg = sampleOrderStatusMessage()
	msg.OrderURL = "javascript:alert(1)"
	if _, err := BuildOrderStatusEmail(msg); err == nil {
		t.Fatal("expected unsafe order url to fail")
	}
}

func TestBuildOrderStatusEmailPaidOmitsTracking(t *testing.T) {
	msg := sampleOrderStatusMessage()
	msg.Status = "PAID"
	msg.TrackingNumber = "JX-99"
	got, err := BuildOrderStatusEmail(msg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if strings.Contains(got.Text, "Tracking number") {
		t.Fatalf("paid email must not include tracking: %s", got.Text)
	}
	if !strings.Contains(got.Text, "Payment for order SV-100 was received.") {
		t.Fatalf("paid text=%s", got.Text)
	}
}
