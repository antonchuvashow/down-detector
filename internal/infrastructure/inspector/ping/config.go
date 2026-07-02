package ping

import (
	"time"

	inspector "detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitPingExtra(ExtraInspectionInfo, inspector.Result) error
}

type ExtraInspectionInfo struct {
	PacketLoss float64
	MinRtt     time.Duration
	AvgRtt     time.Duration
	MaxRtt     time.Duration
	Config     InspectorConfig
}

func (e ExtraInspectionInfo) Accept(visitor inspector.ExtraInfoVisitor, result inspector.Result) error {
	switch t := visitor.(type) {
	case ExtraInfoVisitor:
		err := t.VisitPingExtra(e, result)
		if err != nil {
			return err
		}
		return nil
	default:
		return inspector.ErrVisitorNotFound
	}
}

type InspectorConfig struct {
	PingCount *int
	Interval  *time.Duration
	Timeout   *time.Duration
	Threshold *float64
}

func NewInspectorConfig() *InspectorConfig {
	return &InspectorConfig{
		PingCount: new(5),
		Interval:  new(time.Second),
		Timeout:   new(5 * time.Second),
		Threshold: new(1.0),
	}
}
