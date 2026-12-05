package logger_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/vikram-towers/hotel-management/platform/logger"
)

func TestLoggerRedactsSensitiveFields(t *testing.T) {
	var buf bytes.Buffer
	log := logger.NewWithWriter(&buf, "info", "production")

	log.Info("auth attempt",
		"email", "staff@vikramtowers.local",
		"password", "super-secret-value",
		"refresh_token", "tok_12345",
		"id_document_number", "ABCDE1234F",
	)

	out := buf.String()
	for _, leaked := range []string{"super-secret-value", "tok_12345", "ABCDE1234F"} {
		if strings.Contains(out, leaked) {
			t.Fatalf("expected sensitive value %q to be redacted in log output: %s", leaked, out)
		}
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] marker in log output: %s", out)
	}
	if !strings.Contains(out, "staff@vikramtowers.local") {
		t.Fatalf("expected non-sensitive email to be preserved in log output: %s", out)
	}
}
