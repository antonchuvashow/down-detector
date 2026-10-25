package submitter

import (
	"context"
	"testing"
	"time"

	"detector/internal/infrastructure/inspector/composite"
	httpinspector "detector/internal/infrastructure/inspector/http"
	"detector/internal/infrastructure/inspector/ping"
	inspector "detector/internal/inspector/domain"
	reportapp "detector/internal/report/application"
	report "detector/internal/report/domain"
)

func TestCompositeSummaryUsesChildStatus(t *testing.T) {
	result := inspector.Result{Status: inspector.ResultStatusError, Extra: &composite.ExtraInspectionInfo{
		Results: map[string]inspector.Result{
			"ping": {Status: inspector.ResultStatusSuccess, Extra: &ping.ExtraInspectionInfo{AvgRtt: time.Millisecond}},
			"nested": {Status: inspector.ResultStatusError, Extra: &composite.ExtraInspectionInfo{Results: map[string]inspector.Result{
				"http": {Status: inspector.ResultStatusError, Extra: &httpinspector.ExtraInspectionInfo{StatusCode: 503, Duration: 2 * time.Millisecond}},
			}}},
		},
	}}
	v := NewSummaryExtractorVisitor()
	if err := result.Extra.Accept(v, result); err != nil {
		t.Fatal(err)
	}
	if _, exists := v.collectedErrors[report.ErrorTypeNetwork]; exists {
		t.Fatal("successful ping was classified as a network failure")
	}
	if _, exists := v.collectedErrors[report.ErrorTypeServer]; !exists {
		t.Fatal("missing server error")
	}
	if v.summary.Latency != 3*time.Millisecond {
		t.Fatalf("latency = %v", v.summary.Latency)
	}
}

type recordingProcessor struct{ user, automated int }

func (p *recordingProcessor) ProcessUserReport(report.Report) error { p.user++; return nil }
func (p *recordingProcessor) ProcessInspectorReport(report.Report, inspector.Result) error {
	p.automated++
	return nil
}

type recordingSaver struct{ reports []report.Report }

func (s *recordingSaver) Save(_ context.Context, r report.Report) error {
	s.reports = append(s.reports, r)
	return nil
}

func TestSubmitInspectorReport(t *testing.T) {
	p, saver := &recordingProcessor{}, &recordingSaver{}
	s := NewReportSubmitter(reportapp.NewService(p, saver), report.Descriptor{Source: report.SourceTypeInspector})
	result := inspector.Result{Status: inspector.ResultStatusSuccess, Start: time.Now(), Extra: &ping.ExtraInspectionInfo{AvgRtt: time.Millisecond}}
	if err := s.Submit(context.Background(), result, "route"); err != nil {
		t.Fatal(err)
	}
	if p.user != 0 || p.automated != 1 || len(saver.reports) != 1 {
		t.Fatalf("processor user=%d automated=%d saved=%d", p.user, p.automated, len(saver.reports))
	}
	if saver.reports[0].Result == nil || saver.reports[0].Descriptor.Source != report.SourceTypeInspector {
		t.Fatal("missing inspector result or source")
	}
}

func TestMissingDetailsReturnsErrorWithoutSaving(t *testing.T) {
	saver := &recordingSaver{}
	s := NewReportSubmitter(reportapp.NewService(&recordingProcessor{}, saver), report.Descriptor{})
	for _, result := range []inspector.Result{
		{},
		{Extra: &composite.ExtraInspectionInfo{Results: map[string]inspector.Result{"missing": {}}}},
	} {
		if err := s.Submit(context.Background(), result, "route"); err == nil {
			t.Fatal("missing details accepted")
		}
	}
	if len(saver.reports) != 0 {
		t.Fatal("incomplete result saved")
	}
}

func TestHTTPFailureClassification(t *testing.T) {
	for _, tc := range []struct {
		code    int
		timeout bool
		want    report.ErrorType
	}{
		{-1, false, report.ErrorTypeNetwork}, {-1, true, report.ErrorTypeNetwork},
		{503, false, report.ErrorTypeServer}, {404, false, report.ErrorTypeUnknown},
	} {
		v := NewSummaryExtractorVisitor()
		result := inspector.Result{Status: inspector.ResultStatusError, Extra: &httpinspector.ExtraInspectionInfo{StatusCode: tc.code, IsTimeout: tc.timeout}}
		if err := result.Extra.Accept(v, result); err != nil {
			t.Fatal(err)
		}
		if _, exists := v.collectedErrors[tc.want]; !exists {
			t.Fatalf("code=%d timeout=%v: errors=%v", tc.code, tc.timeout, v.collectedErrors)
		}
	}
}
