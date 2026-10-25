package ping

import (
	"context"
	"fmt"
	"time"

	"detector/internal/inspector/domain"
	"detector/internal/route/domain"

	"github.com/prometheus-community/pro-bing"
)

type Inspector struct {
	config InspectorConfig
}

func NewInspector(config InspectorConfig) *Inspector {
	return &Inspector{
		config: config.WithDefaults(),
	}
}

func (i *Inspector) Inspect(ctx context.Context, route route.Route) (inspector.Result, error) {
	if err := i.config.Validate(); err != nil {
		return inspector.Result{}, fmt.Errorf("ping inspector: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return inspector.Result{}, err
	}
	if route.URL.Hostname() == "" {
		return inspector.Result{}, fmt.Errorf("ping inspector: hostname is required")
	}
	start := time.Now()
	pinger, err := probing.NewPinger(route.URL.Hostname())
	if err != nil {
		if ctx.Err() != nil {
			return inspector.Result{}, ctx.Err()
		}
		return i.failureResult(start, err), nil
	}
	if i.config.PingCount != nil {
		pinger.Count = *i.config.PingCount
	}
	if i.config.Interval != nil {
		pinger.Interval = *i.config.Interval
	}
	if i.config.Timeout != nil {
		pinger.Timeout = *i.config.Timeout
	}

	err = pinger.RunWithContext(ctx)
	if ctx.Err() != nil {
		return inspector.Result{}, ctx.Err()
	}
	if err != nil {
		return inspector.Result{}, fmt.Errorf("ping inspector: failed to run pinger: %w", err)
	}

	stats := pinger.Statistics()
	return inspector.Result{
		Status: i.determineStatus(stats),
		Start:  start,
		End:    time.Now(),
		Extra: &ExtraInspectionInfo{
			PacketLoss: stats.PacketLoss,
			MinRtt:     stats.MinRtt,
			AvgRtt:     stats.AvgRtt,
			MaxRtt:     stats.MaxRtt,
			Config:     i.config,
		},
	}, nil
}

func (i *Inspector) determineStatus(stats *probing.Statistics) inspector.ResultStatus {
	if 1-stats.PacketLoss/100 >= *i.config.Threshold {
		return inspector.ResultStatusSuccess
	}
	return inspector.ResultStatusError
}

func (i *Inspector) failureResult(start time.Time, err error) inspector.Result {
	return inspector.Result{
		Status: inspector.ResultStatusError, Start: start, End: time.Now(),
		Extra: &ExtraInspectionInfo{Error: err.Error(), PacketLoss: 100, Config: i.config},
	}
}

func (i *Inspector) Config() InspectorConfig {
	return i.config
}
