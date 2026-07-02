package http

import (
	"net/http"
	"time"

	inspector "detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitHttpExtra(ExtraInspectionInfo, inspector.Result) error
}

type ExtraInspectionInfo struct {
	IsTimeout  bool
	StatusCode int
	Duration   time.Duration
	Config     InspectorConfig
}

func (e ExtraInspectionInfo) Accept(visitor inspector.ExtraInfoVisitor, result inspector.Result) error {
	switch t := visitor.(type) {
	case ExtraInfoVisitor:
		err := t.VisitHttpExtra(e, result)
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
