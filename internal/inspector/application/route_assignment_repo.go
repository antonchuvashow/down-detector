package inspectorapp

import (
	"context"

	"detector/internal/inspector/application/dto"
	"detector/internal/route/domain"
)

type RouteAssignmentRepository interface {
	Save(ctx context.Context, routeAssignment inspectordto.RouteAssignment) error
	Get(ctx context.Context, routeID route.ID) (*inspectordto.RouteAssignment, error)
	Delete(ctx context.Context, routeID route.ID) error
}
