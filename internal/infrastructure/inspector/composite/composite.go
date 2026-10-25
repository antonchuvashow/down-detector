package composite

import (
	"context"
	"fmt"
	"time"

	"detector/internal/inspector/domain"
	"detector/internal/route/domain"
)

type Inspector struct {
	config InspectorConfig
}

func (c *Inspector) Inspect(ctx context.Context, route route.Route) (inspector.Result, error) {
	if err := c.config.Validate(); err != nil {
		return inspector.Result{}, err
	}
	result := inspector.Result{
		Start:  time.Now(),
		Status: inspector.ResultStatusSuccess,
	}
	allResults := &ExtraInspectionInfo{make(map[string]inspector.Result), c.config}

	for name, insp := range c.config.Inspectors {
		if err := ctx.Err(); err != nil {
			return inspector.Result{}, err
		}
		partialResult, err := insp.Inspect(ctx, route)
		if err != nil {
			return inspector.Result{}, fmt.Errorf("error in %s inspector: %w", name, err)
		}
		if partialResult.Status == inspector.ResultStatusError {
			result.Status = inspector.ResultStatusError
		}
		allResults.Results[name] = partialResult
	}
	result.Extra = allResults
	result.End = time.Now()

	return result, nil
}

func (c *Inspector) Config() InspectorConfig {
	return c.config
}

func NewInspector(config InspectorConfig) *Inspector {
	return &Inspector{config: config}
}
