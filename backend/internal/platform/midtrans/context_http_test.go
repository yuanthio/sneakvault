package midtrans

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/midtrans/midtrans-go"
)

func TestContextHTTPClientHonorsCanceledContext(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status_code":"200"}`))
	}))
	t.Cleanup(server.Close)

	client := &contextHTTPClient{
		inner: &midtrans.HttpClientImplementation{
			HttpClient: server.Client(),
			Logger:     &midtrans.LoggerImplementation{LogLevel: midtrans.LogError},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan *midtrans.Error, 1)
	go func() {
		var result map[string]any
		key := "SB-Mid-server-test"
		errCh <- client.Call(http.MethodGet, server.URL, &key, &midtrans.ConfigOptions{Ctx: ctx}, nil, &result)
	}()

	<-started
	cancel()

	select {
	case callErr := <-errCh:
		if callErr == nil {
			t.Fatal("expected canceled Midtrans call to fail")
		}
	case <-time.After(time.Second):
		t.Fatal("canceled context did not abort the Midtrans HTTP call")
	}
}
