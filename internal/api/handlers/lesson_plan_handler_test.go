package handlers

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/misalima/edunex-backend/internal/core/domain"
	"github.com/misalima/edunex-backend/internal/core/domain_errors"
)

type fakePlans struct {
	caller   uuid.UUID
	created  *domain.LessonPlan
	filename string
}

func (f *fakePlans) CreateLessonPlan(ctx context.Context, lp *domain.LessonPlan, fileReader io.Reader, filename, contentType string) (*domain.LessonPlan, error) {
	_, _ = io.Copy(io.Discard, fileReader)
	f.created = lp
	f.filename = filename
	return &domain.LessonPlan{ID: uuid.New(), UserID: lp.UserID, Title: lp.Title, Status: domain.LessonPlanPending}, nil
}

func (f *fakePlans) GetLessonPlanWithSignedURL(ctx context.Context, callerID, id uuid.UUID) (*domain.LessonPlan, string, error) {
	f.caller = callerID
	return nil, "", domain_errors.NewForbiddenMsg("access denied")
}

func (f *fakePlans) ListLessonPlansWithSignedURLs(ctx context.Context, callerID uuid.UUID, params domain.PaginationParams) ([]*domain.LessonPlan, map[string]string, int64, error) {
	f.caller = callerID
	items := []*domain.LessonPlan{{ID: uuid.New(), UserID: callerID, Title: "Mine"}}
	return items, map[string]string{}, int64(len(items)), nil
}

func (f *fakePlans) DeleteLessonPlan(ctx context.Context, userID, lessonPlanID uuid.UUID) error {
	return nil
}

func (f *fakePlans) GetAnalysisStatus(ctx context.Context, callerID, lessonPlanID uuid.UUID) (*domain.LessonPlanAnalysisStatus, error) {
	f.caller = callerID
	return &domain.LessonPlanAnalysisStatus{
		Status:   "done",
		Analysis: &domain.LessonPlanAnalysis{Feedback: "aligned"},
	}, nil
}

func (f *fakePlans) RequestAnalysis(ctx context.Context, callerID, lessonPlanID uuid.UUID) (uuid.UUID, error) {
	f.caller = callerID
	if lessonPlanID == uuid.Nil {
		return uuid.Nil, domain_errors.NewNotFoundMsg("lesson plan not found")
	}
	return uuid.New(), nil
}

func newCtx(method, target string, body *bytes.Buffer, contentType string, userID *uuid.UUID) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	var reader io.Reader
	if body != nil {
		reader = body
	}
	req := httptest.NewRequest(method, target, reader)
	if contentType != "" {
		req.Header.Set(echo.HeaderContentType, contentType)
	}
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if userID != nil {
		c.Set("user_id", userID.String())
	}
	return c, rec
}

func TestLessonPlanHandlerUploadListAndAnalysis(t *testing.T) {
	userID := uuid.New()
	fake := &fakePlans{}
	h := NewLessonPlanHandler(fake)

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	if err := w.WriteField("title", "Frações"); err != nil {
		t.Fatal(err)
	}
	fw, err := w.CreateFormFile("file", "plan.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte("%PDF")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	c, rec := newCtx(http.MethodPost, "/lesson-plans", body, w.FormDataContentType(), &userID)
	if err := h.Create(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	if fake.created == nil || fake.created.UserID != userID || fake.created.Title != "Frações" || fake.filename != "plan.pdf" {
		t.Fatalf("created = %+v file=%s", fake.created, fake.filename)
	}

	c, rec = newCtx(http.MethodGet, "/lesson-plans", nil, "", nil)
	if err := h.List(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("list status = %d", rec.Code)
	}

	c, rec = newCtx(http.MethodGet, "/lesson-plans", nil, "", &userID)
	if err := h.List(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || fake.caller != userID {
		t.Fatalf("list status=%d caller=%s", rec.Code, fake.caller)
	}

	planID := uuid.New()
	c, rec = newCtx(http.MethodGet, "/lesson-plans/"+planID.String(), nil, "", &userID)
	c.SetParamNames("id")
	c.SetParamValues(planID.String())
	if err := h.GetByID(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("get status = %d body=%s", rec.Code, rec.Body.String())
	}

	c, rec = newCtx(http.MethodGet, "/lesson-plans/"+planID.String()+"/analysis", nil, "", &userID)
	c.SetParamNames("id")
	c.SetParamValues(planID.String())
	if err := h.GetAnalysis(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"status":"done"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"feedback":"aligned"`)) {
		t.Fatalf("analysis status=%d body=%s", rec.Code, rec.Body.String())
	}

	missing := uuid.Nil
	c, rec = newCtx(http.MethodPost, "/analyze", nil, "", &userID)
	c.SetParamNames("lesson_plan_id")
	c.SetParamValues(missing.String())
	if err := h.Analyze(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("analyze missing status=%d body=%s", rec.Code, rec.Body.String())
	}

	c, rec = newCtx(http.MethodPost, "/analyze", nil, "", &userID)
	c.SetParamNames("lesson_plan_id")
	c.SetParamValues(planID.String())
	if err := h.Analyze(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusAccepted || fake.caller != userID || !bytes.Contains(rec.Body.Bytes(), []byte(`"status":"pending"`)) {
		t.Fatalf("analyze status=%d caller=%s body=%s", rec.Code, fake.caller, rec.Body.String())
	}
}
