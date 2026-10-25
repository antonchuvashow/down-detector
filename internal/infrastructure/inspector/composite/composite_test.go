package composite

import (
	"context"
	"errors"
	"testing"
	"time"

	inspector "detector/internal/inspector/domain"
	route "detector/internal/route/domain"
)

type stubInspector struct{ status inspector.ResultStatus }

func (s stubInspector) Inspect(context.Context, route.Route) (inspector.Result, error) {
	return inspector.Result{Status: s.status, Start: time.Now(), End: time.Now()}, nil
}

func TestCompositeResultAndCancellation(t *testing.T) {
	i := NewInspector(InspectorConfig{Inspectors: map[string]inspector.Inspector{
		"ok": stubInspector{inspector.ResultStatusSuccess}, "fail": stubInspector{inspector.ResultStatusError},
	}})
	r, err := i.Inspect(context.Background(), route.Route{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != inspector.ResultStatusError || r.End.IsZero() || r.End.Before(r.Start) || len(r.Extra.(*ExtraInspectionInfo).Results) != 2 {
		t.Fatalf("result=%+v", r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := i.Inspect(ctx, route.Route{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
