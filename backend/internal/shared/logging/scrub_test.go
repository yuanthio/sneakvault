package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestScrubFieldName(t *testing.T) {
	t.Parallel()
	sensitive := []string{"password", "JWT_SECRET", "midtrans_server_key", "Authorization", "access_token"}
	for _, key := range sensitive {
		if !ScrubFieldName(key) {
			t.Fatalf("expected %q to be scrubbed", key)
		}
	}
	safe := []string{"order_id", "path", "status", "client_ip"}
	for _, key := range safe {
		if ScrubFieldName(key) {
			t.Fatalf("did not expect %q to be scrubbed", key)
		}
	}
}

func TestRedactingWriterScrubsSecretJSONFields(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	w := RedactingWriter{W: &buf}
	line := `{"level":"info","password":"hunter2","authorization":"Bearer abc.def","order_id":"SV-1","message":"ok"}` + "\n"
	if _, err := w.Write([]byte(line)); err != nil {
		t.Fatalf("write: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "hunter2") || strings.Contains(out, "Bearer abc.def") {
		t.Fatalf("secret leaked in log output: %s", out)
	}
	if !strings.Contains(out, `"password":"[redacted]"`) {
		t.Fatalf("expected password redacted, got %s", out)
	}
	if !strings.Contains(out, `"order_id":"SV-1"`) {
		t.Fatalf("safe fields must remain, got %s", out)
	}
}

func TestScrubJSONForTest(t *testing.T) {
	t.Parallel()
	got := ScrubJSONForTest(`{"server_key":"SB-Mid-server-xxx","path":"/api"}`)
	if strings.Contains(got, "SB-Mid-server-xxx") {
		t.Fatalf("server_key not redacted: %s", got)
	}
}
