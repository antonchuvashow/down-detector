package submitter

import (
	"context"
	"fmt"

	"detector/internal/inspector/domain"
	"detector/internal/report/application"
	"detector/internal/report/domain"
	"detector/internal/route/domain"
)

type ReportSubmitter struct {
	reportService *reportapp.Service
	descriptor    report.Descriptor
}

func NewReportSubmitter(reportService *reportapp.Service, descriptor report.Descriptor) *ReportSubmitter {
	return &ReportSubmitter{
		reportService: reportService,
		descriptor:    descriptor,
	}
}

func (s *ReportSubmitter) Submit(ctx context.Context, result inspector.Result, routeID route.ID) error {
	if result.Extra == nil {
		return fmt.Errorf("report submitter: missing inspection details")
	}
	visitor := NewSummaryExtractorVisitor()
	err := result.Extra.Accept(visitor, result)
	if err != nil {
		return fmt.Errorf("report submitter: %w", err)
	}

	r := report.Report{
		Success:    result.Status == inspector.ResultStatusSuccess,
		RouteID:    routeID,
		ErrorTypes: visitor.collectedErrors,
		Time:       result.Start,
		Descriptor: s.descriptor,
		Summary:    visitor.summary,
		Result:     &result,
	}

	err = s.reportService.SubmitInspectorReport(ctx, r, result)
	if err != nil {
		return fmt.Errorf("submit inspector report: %w", err)
	}
	return nil
}
