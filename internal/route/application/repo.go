package routeapp

import (
	"context"

	"detector/internal/route/domain"
)

type Repository interface {
	GetAllRoutes(ctx context.Context) ([]route.Route, error)
	Get(ctx context.Context, id route.ID) (route.Route, error)
	Add(ctx context.Context, route route.Route) error
	Update(ctx context.Context, route route.Route) error
	Delete(ctx context.Context, id route.ID) error
}
