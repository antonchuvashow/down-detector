package schedulerapp

import (
	"context"

	"detector/internal/inspector/domain"
	"detector/internal/route/domain"
)

type InspectorResultSubmitter interface {
	Submit(ctx context.Context, result inspector.Result, routeID route.ID) error
}
