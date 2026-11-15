package handlers

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/misalima/edunex-backend/internal/core/domain"
	"github.com/misalima/edunex-backend/internal/core/domain_errors"
)

type fakeUsers struct {
	self    *domain.User
	listed  bool
	updated *domain.User
}

func (f *fakeUsers) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	return nil, nil
}
func (f *fakeUsers) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if f.self != nil && id == f.self.ID {
		return f.self, nil
	}
	return nil, domain_errors.NewNotFoundMsg("user not found")
}
func (f *fakeUsers) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, nil
}
func (f *fakeUsers) UpdateUser(ctx context.Context, user *domain.User) error {
	f.updated = user
	return nil
}
func (f *fakeUsers) ListUsers(ctx context.Context) ([]*domain.User, error) {
	f.listed = true
	return []*domain.User{f.self, {ID: uuid.New(), Name: "Other", Role: "coordinator"}}, nil
}
func (f *fakeUsers) UpdateUserRole(ctx context.Context, userID uuid.UUID, newRole string) error {
	return nil
}
func (f *fakeUsers) GetOrCreateUserFromSupabaseID(ctx context.Context, userID uuid.UUID, userEmail string) (*domain.User, error) {
	return nil, nil
}

func TestUserHandlerScopesToCallerOrAdmin(t *testing.T) {
	me := &domain.User{ID: uuid.New(), Name: "Me", Email: "me@edunex.test", Role: "coordinator"}
	fake := &fakeUsers{self: me}
	h := NewUserHandler(fake)

	c, rec := newCtx(http.MethodGet, "/users", nil, "", &me.ID)
	if err := h.ListUsers(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || fake.listed {
		t.Fatalf("coordinator list status=%d listed=%v body=%s", rec.Code, fake.listed, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), me.ID.String()) || strings.Contains(rec.Body.String(), "Other") {
		t.Fatalf("body=%s", rec.Body.String())
	}

	other := uuid.New()
	c, rec = newCtx(http.MethodGet, "/users/"+other.String(), nil, "", &me.ID)
	c.SetParamNames("id")
	c.SetParamValues(other.String())
	if err := h.GetUserByID(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("get other status=%d body=%s", rec.Code, rec.Body.String())
	}

	c, rec = newCtx(http.MethodPut, "/users/"+other.String(), bytes.NewBufferString(`{"name":"Nope"}`), echo.MIMEApplicationJSON, &me.ID)
	c.SetParamNames("id")
	c.SetParamValues(other.String())
	if err := h.UpdateUser(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusForbidden || fake.updated != nil {
		t.Fatalf("update other status=%d updated=%v", rec.Code, fake.updated)
	}

	admin := &domain.User{ID: uuid.New(), Name: "Admin", Email: "admin@edunex.test", Role: "admin"}
	fake = &fakeUsers{self: admin}
	h = NewUserHandler(fake)
	c, rec = newCtx(http.MethodGet, "/users", nil, "", &admin.ID)
	if err := h.ListUsers(c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || !fake.listed || !strings.Contains(rec.Body.String(), "Other") {
		t.Fatalf("admin list status=%d listed=%v body=%s", rec.Code, fake.listed, rec.Body.String())
	}
}
