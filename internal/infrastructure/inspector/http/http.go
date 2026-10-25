package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"detector/internal/inspector/domain"
	"detector/internal/route/domain"
)

type Inspector struct {
	config InspectorConfig
}

func NewInspector(config InspectorConfig) *Inspector {
	return &Inspector{config: config.WithDefaults()}
}

func (h *Inspector) Inspect(ctx context.Context, route route.Route) (inspector.Result, error) {
	if err := h.config.Validate(); err != nil {
		return inspector.Result{}, fmt.Errorf("http inspector: %w", err)
	}
	client := http.Client{Timeout: *h.config.Timeout}
	req, err := http.NewRequestWithContext(ctx, *h.config.Method, route.URL.String(), nil)
	if err != nil {
		return inspector.Result{}, fmt.Errorf("http inspector: unable to create http request: %w", err)
	}

	req.Header = h.config.Header.Clone()
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return inspector.Result{}, fmt.Errorf("http inspector: %w", ctx.Err())
		}
		urlErr, ok := errors.AsType[*url.Error](err)
		res := inspector.Result{
			Status: inspector.ResultStatusError,
			Start:  start,
			End:    time.Now(),
			Extra: &ExtraInspectionInfo{
				IsTimeout:  ok && urlErr.Timeout(),
				Error:      err.Error(),
				StatusCode: -1,
				Duration:   time.Since(start),
				Config:     h.config,
			},
		}
		return res, nil
	}
	defer resp.Body.Close()

	if _, ok := h.config.ExpectedCodes[resp.StatusCode]; !ok {
		res := inspector.Result{
			Status: inspector.ResultStatusError,
			Start:  start,
			End:    time.Now(),
			Extra: &ExtraInspectionInfo{
				IsTimeout:  false,
				StatusCode: resp.StatusCode,
				Duration:   time.Since(start),
				Config:     h.config,
			},
		}
		return res, nil
	}

	res := inspector.Result{
		Status: inspector.ResultStatusSuccess,
		Start:  start,
		End:    time.Now(),
		Extra: &ExtraInspectionInfo{
			IsTimeout:  false,
			StatusCode: resp.StatusCode,
			Duration:   time.Since(start),
			Config:     h.config,
		},
	}
	return res, nil
}

func (h *Inspector) Config() InspectorConfig {
	return h.config
}
