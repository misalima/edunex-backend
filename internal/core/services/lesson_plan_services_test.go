package services_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/misalima/edunex-backend/internal/core/domain"
	"github.com/misalima/edunex-backend/internal/core/domain_errors"
	"github.com/misalima/edunex-backend/internal/core/services"
)

type memPlans struct {
	items     map[uuid.UUID]*domain.LessonPlan
	listUser  uuid.UUID
	deleted   []uuid.UUID
	createErr error
	withJob   []uuid.UUID
}

func (m *memPlans) CreateLessonPlanWithAnalysisJob(ctx context.Context, lp *domain.LessonPlan) (uuid.UUID, error) {
	if m.createErr != nil {
		return uuid.Nil, m.createErr
	}
	id, err := m.InsertLessonPlan(ctx, lp)
	if err != nil {
		return uuid.Nil, err
	}
	m.withJob = append(m.withJob, id)
	return id, nil
}

func (m *memPlans) InsertLessonPlan(ctx context.Context, lp *domain.LessonPlan) (uuid.UUID, error) {
	id := uuid.New()
	cp := *lp
	cp.ID = id
	if m.items == nil {
		m.items = map[uuid.UUID]*domain.LessonPlan{}
	}
	m.items[id] = &cp
	return id, nil
}

func (m *memPlans) GetLessonPlanByID(ctx context.Context, id uuid.UUID) (*domain.LessonPlan, error) {
	lp := m.items[id]
	if lp == nil {
		return nil, domain_errors.NewNotFoundMsg("lesson plan not found")
	}
	return lp, nil
}

func (m *memPlans) ListLessonPlans(ctx context.Context, userID uuid.UUID, params domain.PaginationParams) ([]*domain.LessonPlan, int64, error) {
	m.listUser = userID
	var out []*domain.LessonPlan
	for _, lp := range m.items {
		if userID == uuid.Nil || lp.UserID == userID {
			out = append(out, lp)
		}
	}
	return out, int64(len(out)), nil
}

func (m *memPlans) UpdateLessonPlan(ctx context.Context, lp *domain.LessonPlan) error { return nil }

func (m *memPlans) DeleteLessonPlan(ctx context.Context, id uuid.UUID) error {
	m.deleted = append(m.deleted, id)
	delete(m.items, id)
	return nil
}

type memStore struct {
	deleted []string
}

func (m *memStore) Upload(ctx context.Context, objectPath string, reader io.Reader, contentType string) (string, error) {
	_, _ = io.Copy(io.Discard, reader)
	return "https://upload/" + objectPath, nil
}

func (m *memStore) Delete(ctx context.Context, objectPath string) error {
	m.deleted = append(m.deleted, objectPath)
	return nil
}

func (m *memStore) SignURL(ctx context.Context, objectPath string, expiresInSeconds int) (string, error) {
	return "https://signed/" + objectPath, nil
}

type memQueue struct {
	ids []uuid.UUID
	err error
}

func (m *memQueue) Enqueue(ctx context.Context, lessonPlanID uuid.UUID) (uuid.UUID, error) {
	if m.err != nil {
		return uuid.Nil, m.err
	}
	m.ids = append(m.ids, lessonPlanID)
	return uuid.New(), nil
}

type memJobs struct {
	byPlan map[uuid.UUID]*domain.AnalysisJob
}

func (m *memJobs) UpsertAnalysisJob(ctx context.Context, lessonPlanID uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (m *memJobs) FetchPendingJob(ctx context.Context, maxAttempts int) (*domain.AnalysisJob, error) {
	return nil, nil
}
func (m *memJobs) FetchPendingJobByID(ctx context.Context, jobID uuid.UUID, maxAttempts int) (*domain.AnalysisJob, error) {
	return nil, nil
}
func (m *memJobs) MarkJobDone(ctx context.Context, jobID uuid.UUID) error { return nil }
func (m *memJobs) MarkJobFailed(ctx context.Context, jobID uuid.UUID, errorMsg string, maxAttempts int) error {
	return nil
}
func (m *memJobs) GetJobByLessonPlanID(ctx context.Context, lessonPlanID uuid.UUID) (*domain.AnalysisJob, error) {
	if m.byPlan == nil {
		return nil, nil
	}
	return m.byPlan[lessonPlanID], nil
}
func (m *memJobs) CleanupStaleProcessingJobs(ctx context.Context, staleThreshold time.Duration, maxAttempts int) (int64, []uuid.UUID, error) {
	return 0, nil, nil
}
func (m *memJobs) GetJobStatistics(ctx context.Context) (map[string]int64, error) {
	return nil, nil
}
func (m *memJobs) SaveAnalysisAndMarkDone(ctx context.Context, analysis *domain.LessonPlanAnalysis, jobID uuid.UUID) error {
	return nil
}
func (m *memJobs) GetJobByID(ctx context.Context, jobID uuid.UUID) (*domain.AnalysisJob, error) {
	return nil, nil
}

type memAnalysis struct {
	byPlan map[uuid.UUID]*domain.LessonPlanAnalysis
}

func (m *memAnalysis) InsertAnalysis(ctx context.Context, analysis *domain.LessonPlanAnalysis) error {
	return nil
}

func (m *memAnalysis) GetAnalysisByLessonPlanID(ctx context.Context, lessonPlanID uuid.UUID) (*domain.LessonPlanAnalysis, error) {
	return m.byPlan[lessonPlanID], nil
}

type memUsers struct {
	byID map[uuid.UUID]*domain.User
}

func (m *memUsers) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	u := m.byID[id]
	if u == nil {
		return nil, domain_errors.NewNotFoundMsg("user not found")
	}
	return u, nil
}
func (m *memUsers) InsertUser(ctx context.Context, user *domain.User) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (m *memUsers) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, nil
}
func (m *memUsers) UpdateUser(ctx context.Context, user *domain.User) error { return nil }
func (m *memUsers) ListUsers(ctx context.Context) ([]*domain.User, error)   { return nil, nil }
func (m *memUsers) UpdateRole(ctx context.Context, userID uuid.UUID, role string) error {
	return nil
}
func (m *memUsers) Exists(ctx context.Context, id uuid.UUID) (bool, error)  { return false, nil }
func (m *memUsers) UpsertUser(ctx context.Context, user *domain.User) error { return nil }

func statusOf(err error) int {
	var de *domain_errors.DomainError
	if errors.As(err, &de) {
		return de.HTTPStatus
	}
	return 0
}

func TestCreateLessonPlanWithAnalysisJobAndStorageCleanup(t *testing.T) {
	owner := uuid.New()
	plans := &memPlans{}
	store := &memStore{}
	queue := &memQueue{}
	svc := services.NewLessonPlanService(plans, store, queue, &memJobs{}, &memAnalysis{}, &memUsers{})

	created, err := svc.CreateLessonPlan(context.Background(), &domain.LessonPlan{
		UserID: owner,
		Title:  "Frações",
	}, bytes.NewReader([]byte("pdf")), "plan.pdf", "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	if len(plans.withJob) != 1 || plans.withJob[0] != created.ID {
		t.Fatalf("withJob = %v, want %s", plans.withJob, created.ID)
	}
	if len(queue.ids) != 0 {
		t.Fatalf("enqueue should not run on create, got %v", queue.ids)
	}

	plans.createErr = domain_errors.NewUnexpectedMsg("db down")
	_, err = svc.CreateLessonPlan(context.Background(), &domain.LessonPlan{
		UserID: owner,
		Title:  "Falhou",
	}, bytes.NewReader([]byte("pdf")), "plan.pdf", "application/pdf")
	if statusOf(err) != http.StatusInternalServerError {
		t.Fatalf("status = %d, err = %v", statusOf(err), err)
	}
	if len(plans.deleted) != 0 {
		t.Fatalf("plan delete compensatory should not run, got %v", plans.deleted)
	}
	if len(store.deleted) != 1 {
		t.Fatalf("storage cleanup = %v, want 1", store.deleted)
	}
}

func TestLessonPlanOwnershipAndAnalysis(t *testing.T) {
	owner := uuid.New()
	other := uuid.New()
	admin := uuid.New()
	planID := uuid.New()
	otherPlan := uuid.New()

	plans := &memPlans{items: map[uuid.UUID]*domain.LessonPlan{
		planID:    {ID: planID, UserID: owner, Title: "Mine", FilePath: "a.pdf"},
		otherPlan: {ID: otherPlan, UserID: other, Title: "Theirs", FilePath: "b.pdf"},
	}}
	users := &memUsers{byID: map[uuid.UUID]*domain.User{
		owner: {ID: owner, Role: "coordinator"},
		other: {ID: other, Role: "coordinator"},
		admin: {ID: admin, Role: "admin"},
	}}
	jobs := &memJobs{byPlan: map[uuid.UUID]*domain.AnalysisJob{
		planID: {ID: uuid.New(), LessonPlanID: planID, Status: "done"},
	}}
	analysis := &memAnalysis{byPlan: map[uuid.UUID]*domain.LessonPlanAnalysis{
		planID: {LessonPlanID: planID, Feedback: "aligned"},
	}}
	queue := &memQueue{}
	svc := services.NewLessonPlanService(plans, &memStore{}, queue, jobs, analysis, users)
	ctx := context.Background()

	mine, _, _, err := svc.ListLessonPlansWithSignedURLs(ctx, owner, domain.PaginationParams{})
	if err != nil || len(mine) != 1 || mine[0].ID != planID {
		t.Fatalf("owner list = %+v err=%v filter=%s", mine, err, plans.listUser)
	}
	if plans.listUser != owner {
		t.Fatalf("list filter = %s", plans.listUser)
	}

	all, _, _, err := svc.ListLessonPlansWithSignedURLs(ctx, admin, domain.PaginationParams{})
	if err != nil || len(all) != 2 || plans.listUser != uuid.Nil {
		t.Fatalf("admin list len=%d filter=%s err=%v", len(all), plans.listUser, err)
	}

	if _, _, err := svc.GetLessonPlanWithSignedURL(ctx, other, planID); statusOf(err) != http.StatusForbidden {
		t.Fatalf("other get status = %d err=%v", statusOf(err), err)
	}
	lp, url, err := svc.GetLessonPlanWithSignedURL(ctx, owner, planID)
	if err != nil || lp.ID != planID || url == "" {
		t.Fatalf("owner get lp=%v url=%s err=%v", lp, url, err)
	}
	if _, _, err := svc.GetLessonPlanWithSignedURL(ctx, admin, planID); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.GetAnalysisStatus(ctx, other, planID); statusOf(err) != http.StatusForbidden {
		t.Fatalf("other analysis status = %d", statusOf(err))
	}
	got, err := svc.GetAnalysisStatus(ctx, owner, planID)
	if err != nil || got.Status != "done" || got.Analysis == nil || got.Analysis.Feedback != "aligned" {
		t.Fatalf("analysis = %+v err=%v", got, err)
	}

	if _, err := svc.RequestAnalysis(ctx, other, uuid.New()); statusOf(err) != http.StatusNotFound || len(queue.ids) != 0 {
		t.Fatalf("missing plan status=%d enqueued=%v err=%v", statusOf(err), queue.ids, err)
	}
	if _, err := svc.RequestAnalysis(ctx, other, planID); statusOf(err) != http.StatusForbidden || len(queue.ids) != 0 {
		t.Fatalf("forbidden enqueue status=%d enqueued=%v", statusOf(err), queue.ids)
	}
	jobID, err := svc.RequestAnalysis(ctx, owner, planID)
	if err != nil || jobID == uuid.Nil || len(queue.ids) != 1 || queue.ids[0] != planID {
		t.Fatalf("job=%s enqueued=%v err=%v", jobID, queue.ids, err)
	}
}
