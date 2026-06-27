package reportapp

import (
	"context"

	"detector/internal/report/domain"
)

type Saver interface {
	Save(ctx context.Context, report report.Report) error
}
