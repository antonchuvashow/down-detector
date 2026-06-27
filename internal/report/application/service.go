package reportapp

import (
	"context"
	"fmt"

	"detector/internal/inspector/domain"
	"detector/internal/report/domain"
)

type Service struct {
	processor Processor
	repo      Saver
}

func NewService(processor Processor, repo Saver) *Service {
	return &Service{
		processor: processor,
		repo:      repo,
	}
}

func (r *Service) SubmitUserReport(ctx context.Context, report report.Report) error {
	err := r.processor.ProcessUserReport(report)
	if err != nil {
		return fmt.Errorf("report service: %w", err)
	}
	err = r.repo.Save(ctx, report)
	if err != nil {
		return fmt.Errorf("report service: %w", err)
	}
	return nil
}

func (r *Service) SubmitInspectorReport(ctx context.Context, report report.Report, inspectorResult inspector.Result) error {
	err := r.processor.ProcessInspectorReport(report, inspectorResult)
	if err != nil {
		return fmt.Errorf("report service: %w", err)
	}
	err = r.repo.Save(ctx, report)
	if err != nil {
		return fmt.Errorf("report service: %w", err)
	}
	return nil
}
