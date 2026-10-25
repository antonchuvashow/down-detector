package apireport

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"detector/internal/report/domain"
)

// SubmitRequest is the JSON body for POST /reports.
type SubmitRequest struct {
	// RouteID is the UUID of the monitored route being reported.
	RouteID string `json:"route_id" binding:"required"`

	// Success indicates whether the user considers the service reachable.
	Success bool `json:"success"`

	// ErrorTypes is a list of error type strings chosen by the user.
	// Valid values are defined in report.ErrorType.
	ErrorTypes []string `json:"error_types"`

	// Source identifies whether this is a user or automated report.
	// Defaults to "user" when omitted.
	Source string `json:"source"`

	// Platform is the device/OS type reported by the client.
	// Allowed: unknown, linux, windows, android, ios.
	Platform string `json:"platform"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	LatencyMs float64 `json:"latency_ms"`
}

// Validate performs domain-level validation of the request.
func (r *SubmitRequest) Validate() error {
	if r.RouteID == "" {
		return errors.New("route_id is required")
	}
	if _, err := uuid.Parse(r.RouteID); err != nil {
		return errors.New("route_id must be a UUID")
	}
	if r.Source != "" && r.Source != string(report.SourceTypeUser) {
		return errors.New("source must be user")
	}
	switch report.PlatformType(r.Platform) {
	case "", report.PlatformTypeUnknown, report.PlatformTypeLinux, report.PlatformTypeWindows, report.PlatformTypeAndroid, report.PlatformTypeIOS:
	default:
		return errors.New("invalid platform")
	}
	if math.IsNaN(r.Latitude) || math.IsInf(r.Latitude, 0) || r.Latitude < -90 || r.Latitude > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	if math.IsNaN(r.Longitude) || math.IsInf(r.Longitude, 0) || r.Longitude < -180 || r.Longitude > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	if math.IsNaN(r.LatencyMs) || math.IsInf(r.LatencyMs, 0) || r.LatencyMs < 0 || r.LatencyMs >= float64(math.MaxInt64)/float64(time.Millisecond) {
		return errors.New("latency_ms must be non-negative and fit in a duration")
	}
	for _, et := range r.ErrorTypes {
		switch report.ErrorType(et) {
		case report.ErrorTypeUnknown, report.ErrorTypeServer, report.ErrorTypeNetwork, report.ErrorTypeWebAccess, report.ErrorTypeMobileAccess:
		default:
			return fmt.Errorf("invalid error_type: %s", et)
		}
	}
	if !r.Success && len(r.ErrorTypes) == 0 {
		return errors.New("at least one error_type must be provided when success is false")
	}
	return nil
}

// ErrorTypeSet converts the slice of error type strings into the domain set.
func (r *SubmitRequest) ErrorTypeSet() map[report.ErrorType]struct{} {
	set := make(map[report.ErrorType]struct{}, len(r.ErrorTypes))
	for _, et := range r.ErrorTypes {
		set[report.ErrorType(et)] = struct{}{}
	}
	return set
}

// ErrorResponse is a generic JSON error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ValidationErrorResponse wraps a validation error.
func ValidationErrorResponse(err error) ErrorResponse {
	return ErrorResponse{Error: err.Error()}
}
