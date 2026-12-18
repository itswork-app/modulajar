package worker

import (
	"context"
	"log/slog"
	"testing"
)

func TestExecuteJobRejectsMissingDIDSecretInProduction(t *testing.T) {
	t.Setenv("NODE_ENV", "production")
	t.Setenv("DID_SECRET", "")

	w := NewWorker(WorkerDeps{})
	_, err := w.ExecuteJob(context.Background(), TaskPayload{}, slog.Default())
	if err == nil {
		t.Fatal("expected missing DID_SECRET to fail in production")
	}
	if err.Error() != "DID_SECRET is required when NODE_ENV=production" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteJobAllowsDevelopmentDIDSecretFallback(t *testing.T) {
	t.Setenv("NODE_ENV", "development")
	t.Setenv("DID_SECRET", "")

	w := NewWorker(WorkerDeps{})
	// The call proceeds beyond secret validation and fails on missing planner.
	_, err := w.ExecuteJob(context.Background(), TaskPayload{}, slog.Default())
	if err != nil {
		t.Fatalf("development fallback should not fail at secret validation: %v", err)
	}
}
