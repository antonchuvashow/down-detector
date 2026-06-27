package schedulerapp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"go.uber.org/zap"

	inspectorapp "detector/internal/inspector/application"
	routeapp "detector/internal/route/application"
)

type Scheduler struct {
	routeService             *routeapp.Service
	routeInspectorBridge     *inspectorapp.RouteInspectorBridge
	inspectorResultSubmitter InspectorResultSubmitter

	cronJob       gocron.JobDefinition
	cronScheduler gocron.Scheduler

	ctx    context.Context
	cancel context.CancelFunc

	tickTimeout time.Duration
	logger      *zap.Logger
}

func NewScheduler(
	service *routeapp.Service,
	bridge *inspectorapp.RouteInspectorBridge,
	submitter InspectorResultSubmitter,
	cronJob gocron.JobDefinition,
	logger *zap.Logger,
) *Scheduler {
	return &Scheduler{
		routeService:             service,
		routeInspectorBridge:     bridge,
		inspectorResultSubmitter: submitter,
		cronJob:                  cronJob,
		logger:                   logger,
		tickTimeout:              time.Minute,
	}
}

func (s *Scheduler) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.ctx, s.cancel = context.WithCancel(ctx)

	var err error
	s.cronScheduler, err = gocron.NewScheduler()
	if err != nil {
		return fmt.Errorf("error creating cron scheduler: %w", err)
	}

	_, err = s.cronScheduler.NewJob(
		s.cronJob,
		gocron.NewTask(s.tick),
	)
	if err != nil {
		return fmt.Errorf("error creating inspection job: %w", err)
	}

	s.cronScheduler.Start()
	return nil
}

func (s *Scheduler) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}

	if s.cronScheduler == nil {
		return nil
	}

	if err := s.cronScheduler.Shutdown(); err != nil {
		return fmt.Errorf("shutdown cron job: %w", err)
	}

	return nil
}

func (s *Scheduler) tick() {
	baseCtx := s.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(baseCtx, s.tickTimeout)
	defer cancel()

	routes, err := s.routeService.GetAllRoutes(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			s.logger.Warn("route inspection tick cancelled", zap.Error(err))
			return
		}

		s.logger.Error("error getting routes", zap.Error(err))
		return
	}

	for _, route := range routes {
		select {
		case <-ctx.Done():
			s.logger.Warn("route inspection tick stopped", zap.Error(ctx.Err()))
			return
		default:
		}

		insp, err := s.routeInspectorBridge.FindInspector(ctx, route.ID)
		if err != nil {
			if _, ok := errors.AsType[*inspectorapp.ErrNotFound](err); !ok {
				s.logger.Error("error finding inspector", zap.Error(err))
			}
			continue
		}

		result, err := insp.Inspect(ctx, route)
		if err != nil {
			s.logger.Error("error inspecting route", zap.Error(err))
			continue
		}

		if err := s.inspectorResultSubmitter.Submit(ctx, result, route.ID); err != nil {
			s.logger.Error("error submitting inspection result", zap.Error(err))
		}
	}
}
