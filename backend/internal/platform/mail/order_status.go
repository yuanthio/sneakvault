package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"sync"
)

// OrderStatusEmail is a rendered transactional message ready for SMTP.
type OrderStatusEmail struct {
	To          string
	Subject     string
	ContentType string
	Body        string
	Text        string
	HTML        string
}

var (
	orderStatusHTMLOnce sync.Once
	orderStatusHTMLTmpl *template.Template
	orderStatusHTMLErr  error
)

const orderStatusHTMLSource = `<!DOCTYPE html>
<html lang="en">
<body>
<p>Hi {{.CustomerName}},</p>
<p>{{.Intro}}</p>
<p><strong>Order {{.OrderNumber}}</strong></p>
{{if .TrackingNumber}}<p>Tracking number: {{.TrackingNumber}}</p>{{end}}
<ul>
{{range .Items}}<li>{{.ProductName}} / EU {{.Size}} x {{.Quantity}} — {{.Subtotal}}</li>
{{end}}</ul>
<p>Subtotal: {{.ItemsSubtotal}}<br>
{{if .DiscountAmount}}Discount: {{.DiscountAmount}}<br>{{end}}
Shipping: {{.ShippingFee}}<br>
Total: {{.TotalAmount}}</p>
<p>Ship to:<br>
{{.RecipientName}}<br>
{{.Phone}}<br>
{{.StreetAddress}}<br>
{{.City}} {{.PostalCode}}</p>
{{if .OrderURL}}<p><a href="{{.OrderURL}}">View your order</a></p>{{end}}
</body>
</html>`

type orderStatusHTMLData struct {
	CustomerName   string
	Intro          string
	OrderNumber    string
	TrackingNumber string
	Items          []orderStatusHTMLItem
	ItemsSubtotal  string
	DiscountAmount string
	ShippingFee    string
	TotalAmount    string
	RecipientName  string
	Phone          string
	StreetAddress  string
	City           string
	PostalCode     string
	OrderURL       string
}

type orderStatusHTMLItem struct {
	ProductName string
	Size        string
	Quantity    int
	Subtotal    string
}

// BuildOrderStatusEmail renders the English order-status message and rejects unsafe headers.
func BuildOrderStatusEmail(msg OrderStatusMessage) (OrderStatusEmail, error) {
	to, err := normalizeMailbox(msg.To)
	if err != nil {
		return OrderStatusEmail{}, fmt.Errorf("order email recipient is invalid")
	}

	status := strings.ToUpper(strings.TrimSpace(msg.Status))
	subject, intro, ok := orderStatusCopy(status, sanitizeMailText(msg.OrderNumber))
	if !ok {
		return OrderStatusEmail{}, fmt.Errorf("order status is not emailed")
	}
	orderNumber := sanitizeMailText(msg.OrderNumber)
	if orderNumber == "" {
		return OrderStatusEmail{}, fmt.Errorf("order number is required")
	}

	tracking := sanitizeMailText(msg.TrackingNumber)
	if status == "SHIPPED" && tracking == "" {
		return OrderStatusEmail{}, fmt.Errorf("shipped email requires a tracking number")
	}
	if status != "SHIPPED" {
		tracking = ""
	}

	orderURL, err := safeOrderURL(msg.OrderURL)
	if err != nil {
		return OrderStatusEmail{}, err
	}

	customerName := sanitizeMailText(msg.CustomerName)
	if customerName == "" {
		customerName = "there"
	}

	text := buildOrderStatusText(customerName, intro, orderNumber, tracking, orderURL, msg)
	htmlBody, err := renderOrderStatusHTML(orderStatusHTMLData{
		CustomerName:   customerName,
		Intro:          intro,
		OrderNumber:    orderNumber,
		TrackingNumber: tracking,
		Items:          htmlItems(msg.Items),
		ItemsSubtotal:  formatIDR(msg.ItemsSubtotal),
		DiscountAmount: discountLabel(msg.DiscountAmount),
		ShippingFee:    formatIDR(msg.ShippingFee),
		TotalAmount:    formatIDR(msg.TotalAmount),
		RecipientName:  sanitizeMailText(msg.RecipientName),
		Phone:          sanitizeMailText(msg.Phone),
		StreetAddress:  sanitizeMailText(msg.StreetAddress),
		City:           sanitizeMailText(msg.City),
		PostalCode:     sanitizeMailText(msg.PostalCode),
		OrderURL:       orderURL,
	})
	if err != nil {
		return OrderStatusEmail{}, err
	}

	boundary, err := newMIMEBoundary()
	if err != nil {
		return OrderStatusEmail{}, fmt.Errorf("order email boundary: %w", err)
	}
	body := strings.Join([]string{
		"--" + boundary,
		"Content-Type: text/plain; charset=UTF-8",
		"",
		text,
		"--" + boundary,
		"Content-Type: text/html; charset=UTF-8",
		"",
		htmlBody,
		"--" + boundary + "--",
	}, "\r\n")

	return OrderStatusEmail{
		To:          to,
		Subject:     subject,
		ContentType: `multipart/alternative; boundary="` + boundary + `"`,
		Body:        body,
		Text:        text,
		HTML:        htmlBody,
	}, nil
}

func orderStatusCopy(status, orderNumber string) (subject, intro string, ok bool) {
	switch status {
	case "PAID":
		return "Payment received for order " + orderNumber, "Payment for order " + orderNumber + " was received.", true
	case "CANCELLED":
		return "Order " + orderNumber + " was cancelled", "Order " + orderNumber + " was cancelled.", true
	case "EXPIRED":
		return "Order " + orderNumber + " expired", "Order " + orderNumber + " expired because payment was not completed.", true
	case "FAILED":
		return "Payment failed for order " + orderNumber, "Payment for order " + orderNumber + " failed.", true
	case "SHIPPED":
		return "Order " + orderNumber + " has shipped", "Order " + orderNumber + " has been shipped.", true
	case "DELIVERED":
		return "Order " + orderNumber + " was delivered", "Order " + orderNumber + " was delivered.", true
	default:
		return "", "", false
	}
}

func buildOrderStatusText(customerName, intro, orderNumber, tracking, orderURL string, msg OrderStatusMessage) string {
	var b strings.Builder
	b.WriteString("Hi ")
	b.WriteString(customerName)
	b.WriteString(",\r\n\r\n")
	b.WriteString(intro)
	b.WriteString("\r\n\r\nOrder ")
	b.WriteString(orderNumber)
	b.WriteString("\r\n")
	if tracking != "" {
		b.WriteString("Tracking number: ")
		b.WriteString(tracking)
		b.WriteString("\r\n")
	}
	b.WriteString("\r\n")
	for _, item := range msg.Items {
		b.WriteString("- ")
		b.WriteString(sanitizeMailText(item.ProductName))
		b.WriteString(" / EU ")
		b.WriteString(sanitizeMailText(item.Size))
		b.WriteString(" x ")
		b.WriteString(fmt.Sprintf("%d", item.Quantity))
		b.WriteString(" — ")
		b.WriteString(formatIDR(item.Subtotal))
		b.WriteString("\r\n")
	}
	b.WriteString("\r\nSubtotal: ")
	b.WriteString(formatIDR(msg.ItemsSubtotal))
	b.WriteString("\r\n")
	if msg.DiscountAmount > 0 {
		b.WriteString("Discount: ")
		b.WriteString(formatIDR(msg.DiscountAmount))
		b.WriteString("\r\n")
	}
	b.WriteString("Shipping: ")
	b.WriteString(formatIDR(msg.ShippingFee))
	b.WriteString("\r\nTotal: ")
	b.WriteString(formatIDR(msg.TotalAmount))
	b.WriteString("\r\n\r\nShip to:\r\n")
	b.WriteString(sanitizeMailText(msg.RecipientName))
	b.WriteString("\r\n")
	b.WriteString(sanitizeMailText(msg.Phone))
	b.WriteString("\r\n")
	b.WriteString(sanitizeMailText(msg.StreetAddress))
	b.WriteString("\r\n")
	b.WriteString(sanitizeMailText(msg.City))
	b.WriteString(" ")
	b.WriteString(sanitizeMailText(msg.PostalCode))
	b.WriteString("\r\n")
	if orderURL != "" {
		b.WriteString("\r\nView your order: ")
		b.WriteString(orderURL)
		b.WriteString("\r\n")
	}
	return b.String()
}

func renderOrderStatusHTML(data orderStatusHTMLData) (string, error) {
	orderStatusHTMLOnce.Do(func() {
		orderStatusHTMLTmpl, orderStatusHTMLErr = template.New("order-status").Parse(orderStatusHTMLSource)
	})
	if orderStatusHTMLErr != nil {
		return "", fmt.Errorf("order email template: %w", orderStatusHTMLErr)
	}
	var buf bytes.Buffer
	if err := orderStatusHTMLTmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("order email template: %w", err)
	}
	return buf.String(), nil
}

func htmlItems(items []OrderStatusItem) []orderStatusHTMLItem {
	out := make([]orderStatusHTMLItem, 0, len(items))
	for _, item := range items {
		out = append(out, orderStatusHTMLItem{
			ProductName: sanitizeMailText(item.ProductName),
			Size:        sanitizeMailText(item.Size),
			Quantity:    item.Quantity,
			Subtotal:    formatIDR(item.Subtotal),
		})
	}
	return out
}

func discountLabel(amount int64) string {
	if amount <= 0 {
		return ""
	}
	return formatIDR(amount)
}

func sanitizeMailText(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return strings.Join(strings.Fields(value), " ")
}

func safeOrderURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if err := rejectHeaderBreaks(raw); err != nil {
		return "", fmt.Errorf("order url is invalid")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("order url is invalid")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("order url is invalid")
	}
	return parsed.String(), nil
}

func formatIDR(amount int64) string {
	if amount < 0 {
		amount = 0
	}
	raw := fmt.Sprintf("%d", amount)
	if len(raw) <= 3 {
		return "IDR " + raw
	}
	var b strings.Builder
	b.WriteString("IDR ")
	lead := len(raw) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(raw[:lead])
	for i := lead; i < len(raw); i += 3 {
		b.WriteByte(',')
		b.WriteString(raw[i : i+3])
	}
	return b.String()
}
