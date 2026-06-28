package http

import (
	"net/http"
	"time"

	inspector "detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitHttpExtra(*ExtraInspectionInfo) error
}

type ExtraInspectionInfo struct {
	IsTimeout  bool
	StatusCode int
	Config     InspectorConfig
}

func (e *ExtraInspectionInfo) Accept(visitor inspector.ExtraInfoVisitor) error {
	switch t := visitor.(type) {
	case ExtraInfoVisitor:
		err := t.VisitHttpExtra(e)
		if err != nil {
			return err
		}
		return nil
	default:
		return inspector.ErrVisitorNotFound
	}
}

type InspectorConfig struct {
	Timeout       *time.Duration
	ExpectedCodes map[int]struct{}
	Method        *string
	Header        http.Header
}

func NewInspectorConfig() *InspectorConfig {
	expectedCodes := make(map[int]struct{})
	expectedCodes[200] = struct{}{}
	expectedCodes[204] = struct{}{}

	return &InspectorConfig{
		Timeout:       new(time.Second),
		ExpectedCodes: expectedCodes,
		Method:        new("HEAD"),
		Header:        make(http.Header),
	}
}
