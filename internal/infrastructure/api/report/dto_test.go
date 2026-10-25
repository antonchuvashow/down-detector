package apireport

import (
	"math"
	"testing"
)

func TestReportValidation(t *testing.T) {
	valid := SubmitRequest{RouteID: "01890f19-d4b3-7000-8000-000000000001", Success: true, LatencyMs: 1.5}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*SubmitRequest){
		func(r *SubmitRequest) { r.RouteID = "bad" },
		func(r *SubmitRequest) { r.Source = "inspector" },
		func(r *SubmitRequest) { r.Platform = "invented" },
		func(r *SubmitRequest) { r.ErrorTypes = []string{"invented"} },
		func(r *SubmitRequest) { r.Latitude = 91 },
		func(r *SubmitRequest) { r.Longitude = -181 },
		func(r *SubmitRequest) { r.LatencyMs = -1 },
		func(r *SubmitRequest) { r.LatencyMs = math.Inf(1) },
		func(r *SubmitRequest) { r.LatencyMs = math.MaxFloat64 },
		func(r *SubmitRequest) { r.Success = false },
	} {
		r := valid
		mutate(&r)
		if err := r.Validate(); err == nil {
			t.Fatalf("invalid report accepted: %+v", r)
		}
	}
	valid.Success = false
	valid.ErrorTypes = []string{"network"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
}
