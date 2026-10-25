package ping

import (
	"fmt"
	"math"
	"time"

	inspector "detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitPingExtra(ExtraInspectionInfo, inspector.Result) error
}

type ExtraInspectionInfo struct {
	Error      string
	PacketLoss float64
	MinRtt     time.Duration
	AvgRtt     time.Duration
	MaxRtt     time.Duration
	Config     InspectorConfig
}

func (c InspectorConfig) WithDefaults() InspectorConfig {
	d := NewInspectorConfig()
	if c.PingCount == nil {
		c.PingCount = d.PingCount
	}
	if c.Interval == nil {
		c.Interval = d.Interval
	}
	if c.Timeout == nil {
		c.Timeout = d.Timeout
	}
	if c.Threshold == nil {
		c.Threshold = d.Threshold
	}
	return c
}

func (c InspectorConfig) Validate() error {
	if c.PingCount == nil || *c.PingCount <= 0 {
		return fmt.Errorf("ping_count must be positive")
	}
	if c.Interval == nil || *c.Interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	if c.Timeout == nil || *c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if c.Threshold == nil || math.IsNaN(*c.Threshold) || math.IsInf(*c.Threshold, 0) || *c.Threshold < 0 || *c.Threshold > 1 {
		return fmt.Errorf("threshold must be between 0 and 1")
	}
	return nil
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
