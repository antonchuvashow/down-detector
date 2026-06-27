package inspector

import (
	"context"

	"detector/internal/route/domain"
)

type Inspector interface {
	Inspect(context.Context, route.Route) (Result, error)
}
