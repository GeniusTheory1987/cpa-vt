package callreport

import (
	"context"
	"testing"
	"time"

	internallogging "github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
	coreusage "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/usage"
)

func TestBuildRowMapsTrackingIDsAndUsage(t *testing.T) {
	ctx := internallogging.WithClientRequestMetadata(context.Background(), internallogging.ClientRequestMetadata{
		MRRequestID: "mr-request-1",
		MRSessionID: "mr-session-1",
	})
	started := time.UnixMilli(1796000000000)
	cost := 0.000000123
	row := buildRow(ctx, coreusage.Record{
		RequestID:   "exec-1",
		Provider:    "gemini",
		Model:       "gemini-4-argon",
		Alias:       "gemini-4-argon",
		APIKey:      "sk-test",
		RequestedAt: started,
		Latency:     1500 * time.Millisecond,
		Detail: coreusage.Detail{
			InputTokens:  12,
			OutputTokens: 34,
			CostDetails:  &coreusage.CostDetails{Cost: &cost},
		},
	})

	if row.ID != "exec-1" {
		t.Fatalf("ID = %q", row.ID)
	}
	if row.StartedAt != started.UnixMilli() || row.FinishedAt != started.Add(1500*time.Millisecond).UnixMilli() {
		t.Fatalf("timestamps = %d/%d", row.StartedAt, row.FinishedAt)
	}
	if row.MRRequestID != "mr-request-1" || row.MRSessionID != "mr-session-1" {
		t.Fatalf("tracking ids = %q/%q", row.MRRequestID, row.MRSessionID)
	}
	if row.InputTokens != 12 || row.OutputTokens != 34 {
		t.Fatalf("tokens = %d/%d", row.InputTokens, row.OutputTokens)
	}
	if row.Cost != 123 {
		t.Fatalf("cost = %d", row.Cost)
	}
	if row.Status != "success" || row.Operation != "generateContent" {
		t.Fatalf("status/operation = %q/%q", row.Status, row.Operation)
	}
}

func TestBuildRowMarksFailure(t *testing.T) {
	row := buildRow(context.Background(), coreusage.Record{
		RequestID: "exec-2",
		Failed:    true,
	})
	if row.Status != "failed" {
		t.Fatalf("status = %q", row.Status)
	}
}
