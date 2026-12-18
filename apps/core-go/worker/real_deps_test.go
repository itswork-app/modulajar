package worker

import (
	"context"
	"modulajar/apps/core-go/adapters/ai"
	"modulajar/apps/core-go/db"
	"modulajar/apps/core-go/planner"
	"modulajar/apps/core-go/render"
	"modulajar/apps/core-go/validator"
	"testing"
	"strings"
)

func TestNewRealWorker(t *testing.T) {
	t.Setenv("NODE_ENV", "test")
	t.Setenv("GEMINI_API_KEY", "test-key")
	t.Setenv("GCS_BUCKET", "")

	ctx := context.Background()
	w, err := NewRealWorker(ctx)
	if err != nil {
		t.Fatalf("NewRealWorker failed: %v", err)
	}

	if w == nil {
		t.Fatal("Expected worker, got nil")
	}
}

func TestRealDepsWrappers(t *testing.T) {
	tryPanic := func(fn func()) {
		defer func() { recover() }()
		fn()
	}

	pdf := &RealPDFEngine{}
	tryPanic(func() { pdf.Generate(context.Background(), "html", render.GeneratePDFOptions{}) })

	plannerObj := &RealPlanner{}
	tryPanic(func() { plannerObj.Plan(planner.PlannerInput{}) })

	val := &RealValidator{}
	tryPanic(func() { val.Validate(validator.ValidatorInput{}) })

	aiEng := &RealAIEngine{}
	tryPanic(func() { aiEng.Generate(context.Background(), ai.GenerateRequest{}) })

	storage := &RealStorage{}
	tryPanic(func() { storage.Exists(context.Background(), "test") })
	tryPanic(func() { storage.UploadFile(context.Background(), "test", "test", "test") })
	tryPanic(func() { storage.DownloadFile(context.Background(), "test") })
	tryPanic(func() { storage.Close() })

	jobStore := &RealJobStore{}
	tryPanic(func() { jobStore.AcquireJob(context.Background()) })
	tryPanic(func() { jobStore.UpdateJobMetadata(context.Background(), "test", "test", nil) })
	tryPanic(func() { jobStore.MarkJobDone(context.Background(), "test", "test") })
	tryPanic(func() { jobStore.MarkJobFailed(context.Background(), "test", "test", "test", 1) })
	tryPanic(func() { jobStore.UpdatePackageStatus(context.Background(), "test", "test", "test") })
	tryPanic(func() { jobStore.SaveDocument(context.Background(), db.Document{}) })
	tryPanic(func() { jobStore.UpdateDocumentStatus(context.Background(), "test", "test", "test") })
	tryPanic(func() { jobStore.UpdateDocumentMetadata(context.Background(), "test", "test", nil) })
}

func TestNewRealWorkerRejectsMissingProductionStorage(t *testing.T) {
	t.Setenv("NODE_ENV", "production")
	t.Setenv("GCS_BUCKET", "")
	t.Setenv("GEMINI_API_KEY", "test-key")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")

	w, err := NewRealWorker(context.Background())
	if err == nil {
		t.Fatal("expected production worker initialization to fail without object storage")
	}
	if w != nil {
		t.Fatal("worker must not be returned when production storage is unavailable")
	}
	if !strings.Contains(err.Error(), "object storage is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}
