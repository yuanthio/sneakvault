package midtrans

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/midtrans/midtrans-go"
)

// contextHTTPClient sends Midtrans requests with the caller context.
// midtrans-go stores ConfigOptions.Ctx but does not attach it to the HTTP request.
type contextHTTPClient struct {
	inner *midtrans.HttpClientImplementation
}

func (c *contextHTTPClient) Call(
	method string,
	url string,
	apiKey *string,
	options *midtrans.ConfigOptions,
	body io.Reader,
	result interface{},
) *midtrans.Error {
	ctx := context.Background()
	if options != nil && options.Ctx != nil {
		ctx = options.Ctx
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return &midtrans.Error{
			Message:  fmt.Sprintf("Error Request creation failed: %s", err.Error()),
			RawError: err,
		}
	}

	if options != nil {
		if options.IrisIdempotencyKey != nil {
			req.Header.Add("X-Idempotency-Key", *options.IrisIdempotencyKey)
		}
		if options.PaymentIdempotencyKey != nil {
			req.Header.Add("Idempotency-Key", *options.PaymentIdempotencyKey)
		}
		if options.PaymentOverrideNotification != nil {
			req.Header.Add("X-Override-Notification", *options.PaymentOverrideNotification)
		}
		if options.PaymentAppendNotification != nil {
			req.Header.Add("X-Append-Notification", *options.PaymentAppendNotification)
		}
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("User-Agent", "SneakVault-Midtrans")
	if apiKey != nil {
		key := *apiKey
		if key == "" || strings.Contains(key, " ") {
			return &midtrans.Error{Message: "The API Key (ServerKey/IrisApiKey) is invalid"}
		}
		req.SetBasicAuth(key, "")
	}

	return c.inner.DoRequest(req, result)
}

func optionsWithContext(base *midtrans.ConfigOptions, ctx context.Context) *midtrans.ConfigOptions {
	opts := midtrans.ConfigOptions{}
	if base != nil {
		opts = *base
	}
	opts.Ctx = ctx
	return &opts
}
