package inmemory

import (
	"context"

	"detector/internal/report/domain"
)

type ReportSaver struct {
	reports []report.Report
}

func NewReportSaver() *ReportSaver {
	return &ReportSaver{}
}

func (r *ReportSaver) Save(ctx context.Context, report report.Report) error {
	r.reports = append(r.reports, report)
	return nil
}
