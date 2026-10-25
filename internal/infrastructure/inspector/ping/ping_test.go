package ping

import (
	"testing"

	inspector "detector/internal/inspector/domain"
	probing "github.com/prometheus-community/pro-bing"
)

func TestThresholdUsesPercentagePacketLoss(t *testing.T) {
	i := NewInspector(InspectorConfig{Threshold: new(0.8)})
	for _, tc := range []struct {
		loss float64
		want inspector.ResultStatus
	}{{0, inspector.ResultStatusSuccess}, {20, inspector.ResultStatusSuccess}, {21, inspector.ResultStatusError}, {100, inspector.ResultStatusError}} {
		if got := i.determineStatus(&probing.Statistics{PacketLoss: tc.loss}); got != tc.want {
			t.Errorf("loss=%v: got %s, want %s", tc.loss, got, tc.want)
		}
	}
}
