package secondary

import (
	"context"

	"github.com/google/uuid"
	"github.com/misalima/edunex-backend/internal/core/domain"
)

type LessonPlanLoader interface {
	CreateLessonPlanWithAnalysisJob(ctx context.Context, lp *domain.LessonPlan) (uuid.UUID, error)
	InsertLessonPlan(ctx context.Context, lp *domain.LessonPlan) (uuid.UUID, error)
	GetLessonPlanByID(ctx context.Context, id uuid.UUID) (*domain.LessonPlan, error)
	// ListLessonPlans returns every plan when userID is uuid.Nil, otherwise only that owner's plans.
	ListLessonPlans(ctx context.Context, userID uuid.UUID, params domain.PaginationParams) ([]*domain.LessonPlan, int64, error)
	UpdateLessonPlan(ctx context.Context, lp *domain.LessonPlan) error
	DeleteLessonPlan(ctx context.Context, id uuid.UUID) error
}
