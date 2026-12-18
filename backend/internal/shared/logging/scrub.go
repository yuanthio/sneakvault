package logging

import (
	"io"
	"regexp"
	"strings"

	"github.com/rs/zerolog"
)

// sensitiveFieldHints are substrings that must never appear as logged field names/values.
var sensitiveFieldHints = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"authorization",
	"server_key",
	"signature_secret",
	"api_key",
	"private_key",
}

// JSON object fields like "password":"..." or "authorization":"Bearer ..."
var sensitiveJSONField = regexp.MustCompile(
	`(?i)("(?:password|passwd|secret|token|authorization|server_key|signature_secret|api_key|private_key)[^"]*"\s*:\s*")([^"]*)(")`,
)

// ScrubHook is retained for zerolog.Hook attachment; redaction is applied via RedactingWriter.
type ScrubHook struct{}

func (ScrubHook) Run(_ *zerolog.Event, _ zerolog.Level, _ string) {}

// ScrubFieldName reports whether a log field name looks sensitive (OWASP A09).
func ScrubFieldName(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, hint := range sensitiveFieldHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

// SafeStr logs a string value or "[redacted]" when the field name is sensitive.
func SafeStr(event *zerolog.Event, key, value string) *zerolog.Event {
	if ScrubFieldName(key) {
		return event.Str(key, "[redacted]")
	}
	return event.Str(key, value)
}

// RedactingWriter wraps an io.Writer and redacts sensitive JSON field values in log lines.
type RedactingWriter struct {
	W io.Writer
}

func (w RedactingWriter) Write(p []byte) (int, error) {
	cleaned := sensitiveJSONField.ReplaceAll(p, []byte(`${1}[redacted]$3`))
	if _, err := w.W.Write(cleaned); err != nil {
		return 0, err
	}
	// Report original length so callers treat the write as complete.
	return len(p), nil
}

// ScrubJSONForTest exposes redaction for unit tests.
func ScrubJSONForTest(line string) string {
	return string(sensitiveJSONField.ReplaceAll([]byte(line), []byte(`${1}[redacted]$3`)))
}
