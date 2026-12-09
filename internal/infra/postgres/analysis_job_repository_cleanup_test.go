package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/misalima/edunex-backend/internal/core/domain"
	"github.com/misalima/edunex-backend/internal/infra/postgres/models"
	"gorm.io/gorm"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	_ = godotenv.Load("../../../.env")

	host := envOr("DB_HOST", "localhost")
	user := envOr("DB_USER", "edunex_user")
	pass := os.Getenv("DB_PASSWORD")
	name := envOr("DB_NAME", "edunex_db")
	port := envOr("DB_PORT", "5432")
	ssl := envOr("DB_SSLMODE", "disable")
	if pass == "" {
		t.Skip("DB_PASSWORD not set; skipping postgres integration test")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", host, user, pass, name, port, ssl)
	db, err := InitDB(dsn)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	return db
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func TestCleanupStaleProcessingJobs_ReclaimAndAbandon(t *testing.T) {
	db := openTestDB(t)
	repo := NewAnalysisJobRepository(db)
	ctx := context.Background()

	userID := uuid.New()
	reclaimPlanID := uuid.New()
	abandonPlanID := uuid.New()
	freshPlanID := uuid.New()

	staleStarted := time.Now().Add(-2 * time.Hour)

	cleanup := seedCleanupFixtures(t, db, userID, reclaimPlanID, abandonPlanID, freshPlanID, staleStarted)
	t.Cleanup(cleanup)

	reclaimed, abandoned, err := repo.CleanupStaleProcessingJobs(ctx, 30*time.Minute, 3)
	if err != nil {
		t.Fatalf("CleanupStaleProcessingJobs: %v", err)
	}
	if reclaimed != 1 {
		t.Fatalf("reclaimed = %d, want 1", reclaimed)
	}
	if len(abandoned) != 1 || abandoned[0] != abandonPlanID {
		t.Fatalf("abandoned = %v, want [%s]", abandoned, abandonPlanID)
	}

	assertJobStatus(t, db, reclaimPlanID, string(domain.JobPending), true)
	assertJobStatus(t, db, abandonPlanID, string(domain.JobFailed), false)
	assertJobStatus(t, db, freshPlanID, string(domain.JobProcessing), false)

	var abandonedJob models.AnalysisJobModel
	if err := db.Where("lesson_plan_id = ?", abandonPlanID).First(&abandonedJob).Error; err != nil {
		t.Fatalf("load abandoned job: %v", err)
	}
	if abandonedJob.ErrorMessage != "Abandoned job after max attempts" {
		t.Fatalf("error_message = %q", abandonedJob.ErrorMessage)
	}
	if abandonedJob.FinishedAt == nil {
		t.Fatal("expected finished_at on abandoned job")
	}
}

func seedCleanupFixtures(
	t *testing.T,
	db *gorm.DB,
	userID, reclaimPlanID, abandonPlanID, freshPlanID uuid.UUID,
	staleStarted time.Time,
) func() {
	t.Helper()

	mustExec(t, db, `INSERT INTO users (id, name, email, role) VALUES (?, ?, ?, 'coordinator')`,
		userID, "cleanup-test", fmt.Sprintf("cleanup-%s@test.local", userID.String()))

	for _, planID := range []uuid.UUID{reclaimPlanID, abandonPlanID, freshPlanID} {
		mustExec(t, db, `INSERT INTO lesson_plans (id, user_id, title, file_path, status) VALUES (?, ?, ?, ?, 'pending')`,
			planID, userID, "cleanup plan", "cleanup.pdf")
	}

	mustExec(t, db, `
		INSERT INTO analysis_jobs (id, lesson_plan_id, status, attempts, started_at, created_at)
		VALUES (?, ?, 'processing', 1, ?, now())`,
		uuid.New(), reclaimPlanID, staleStarted)
	mustExec(t, db, `
		INSERT INTO analysis_jobs (id, lesson_plan_id, status, attempts, started_at, created_at)
		VALUES (?, ?, 'processing', 3, ?, now())`,
		uuid.New(), abandonPlanID, staleStarted)
	mustExec(t, db, `
		INSERT INTO analysis_jobs (id, lesson_plan_id, status, attempts, started_at, created_at)
		VALUES (?, ?, 'processing', 1, ?, now())`,
		uuid.New(), freshPlanID, time.Now())

	return func() {
		_ = db.Exec(`DELETE FROM analysis_jobs WHERE lesson_plan_id IN (?, ?, ?)`, reclaimPlanID, abandonPlanID, freshPlanID)
		_ = db.Exec(`DELETE FROM lesson_plans WHERE id IN (?, ?, ?)`, reclaimPlanID, abandonPlanID, freshPlanID)
		_ = db.Exec(`DELETE FROM users WHERE id = ?`, userID)
	}
}

func mustExec(t *testing.T, db *gorm.DB, sql string, args ...interface{}) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func assertJobStatus(t *testing.T, db *gorm.DB, lessonPlanID uuid.UUID, wantStatus string, wantStartedNil bool) {
	t.Helper()
	var job models.AnalysisJobModel
	if err := db.Where("lesson_plan_id = ?", lessonPlanID).First(&job).Error; err != nil {
		t.Fatalf("load job %s: %v", lessonPlanID, err)
	}
	if job.Status != wantStatus {
		t.Fatalf("job %s status = %q, want %q", lessonPlanID, job.Status, wantStatus)
	}
	if wantStartedNil && job.StartedAt != nil {
		t.Fatalf("job %s started_at = %v, want nil", lessonPlanID, job.StartedAt)
	}
	if !wantStartedNil && wantStatus == string(domain.JobProcessing) && job.StartedAt == nil {
		t.Fatalf("job %s expected started_at to remain set", lessonPlanID)
	}
}
