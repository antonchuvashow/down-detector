package http

import (
	"fmt"
	"net/http"
	"time"

	"golang.org/x/net/http/httpguts"

	inspector "detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitHttpExtra(ExtraInspectionInfo, inspector.Result) error
}

type ExtraInspectionInfo struct {
	Error      string
	IsTimeout  bool
	StatusCode int
	Duration   time.Duration
	Config     InspectorConfig
}

func (c InspectorConfig) WithDefaults() InspectorConfig {
	d := NewInspectorConfig()
	if c.Timeout == nil {
		c.Timeout = d.Timeout
	}
	if c.Method == nil {
		c.Method = d.Method
	}
	if c.ExpectedCodes == nil {
		c.ExpectedCodes = d.ExpectedCodes
	}
	if c.Header == nil {
		c.Header = d.Header
	}
	return c
}

func (c InspectorConfig) Validate() error {
	if c.Timeout == nil || *c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if c.Method == nil || *c.Method == "" {
		return fmt.Errorf("HTTP method is required")
	}
	if _, err := http.NewRequest(*c.Method, "http://localhost", nil); err != nil {
		return fmt.Errorf("invalid HTTP method")
	}
	if len(c.ExpectedCodes) == 0 {
		return fmt.Errorf("expected_codes must not be empty")
	}
	for code := range c.ExpectedCodes {
		if code < 100 || code > 599 {
			return fmt.Errorf("invalid HTTP status code: %d", code)
		}
	}
	for name, values := range c.Header {
		if !httpguts.ValidHeaderFieldName(name) {
			return fmt.Errorf("invalid HTTP header name")
		}
		for _, value := range values {
			if !httpguts.ValidHeaderFieldValue(value) {
				return fmt.Errorf("invalid HTTP header value")
			}
		}
	}
	return nil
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
