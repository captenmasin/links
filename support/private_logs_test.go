package support

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestResetLinksAreRedactedFromLogs(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(PrivateLogs{slog.NewJSONHandler(&out, nil)}).With("path", "/reset-password/private-token").WithGroup("request")
	logger.Info("GET /reset-password/private-token 200", "error", fmt.Errorf("failed at https://links.test/reset-password/private-token"))
	if strings.Contains(out.String(), "private-token") || !strings.Contains(out.String(), "[redacted]") {
		t.Fatal("password reset token was not redacted")
	}
}
