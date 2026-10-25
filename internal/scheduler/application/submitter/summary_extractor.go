package submitter

import (
	"fmt"

	"detector/internal/infrastructure/inspector/composite"
	"detector/internal/infrastructure/inspector/http"
	"detector/internal/infrastructure/inspector/ping"
	"detector/internal/inspector/domain"
	report "detector/internal/report/domain"
)

// SummaryExtractorVisitor implements visitor interface. Composite visitor method collects
// full duration of all the results inside.
type SummaryExtractorVisitor struct {
	summary         report.Summary
	collectedErrors map[report.ErrorType]struct{}
}

func NewSummaryExtractorVisitor() *SummaryExtractorVisitor {
	return &SummaryExtractorVisitor{
		collectedErrors: make(map[report.ErrorType]struct{}),
	}
}

func (v *SummaryExtractorVisitor) VisitPingExtra(extra ping.ExtraInspectionInfo, result inspector.Result) error {
	v.summary.Latency += extra.AvgRtt
	if result.Status == inspector.ResultStatusError {
		v.collectedErrors[report.ErrorTypeNetwork] = struct{}{}
	}
	return nil
}

func (v *SummaryExtractorVisitor) VisitHttpExtra(extra http.ExtraInspectionInfo, result inspector.Result) error {
	v.summary.Latency += extra.Duration
	if result.Status == inspector.ResultStatusError {
		if extra.IsTimeout || extra.StatusCode <= 0 {
			v.collectedErrors[report.ErrorTypeNetwork] = struct{}{}
		} else if extra.StatusCode >= 500 {
			v.collectedErrors[report.ErrorTypeServer] = struct{}{}
			v.collectedErrors[report.ErrorTypeWebAccess] = struct{}{}
			v.collectedErrors[report.ErrorTypeMobileAccess] = struct{}{}
		} else {
			v.collectedErrors[report.ErrorTypeUnknown] = struct{}{}
		}
	}
	return nil
}

func (v *SummaryExtractorVisitor) VisitCompositeExtra(extra composite.ExtraInspectionInfo, result inspector.Result) error {
	for name, inspResult := range extra.Results {
		if inspResult.Extra == nil {
			return fmt.Errorf("summary extractor visitor %s: missing inspection details", name)
		}
		err := inspResult.Extra.Accept(v, inspResult)
		if err != nil {
			return fmt.Errorf("summary extractor visitor %s: %w", name, err)
		}
	}
	return nil
}
