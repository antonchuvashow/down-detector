package apiinspector

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	httpinspector "detector/internal/infrastructure/inspector/http"
	"detector/internal/infrastructure/inspector/ping"
	"github.com/gin-gonic/gin"
)

func TestInspectorDefaults(t *testing.T) {
	for _, kind := range []string{"http", "ping"} {
		var model Inspector
		if err := json.Unmarshal([]byte(`{"type":"`+kind+`","config":{}}`), &model); err != nil {
			t.Fatal(err)
		}
		instance, err := InspectorToDomain(model)
		if err != nil {
			t.Fatal(err)
		}
		switch i := instance.(type) {
		case *httpinspector.Inspector:
			c := i.Config()
			if *c.Timeout != time.Second || *c.Method != "HEAD" || len(c.ExpectedCodes) != 2 {
				t.Fatalf("config=%+v", c)
			}
		case *ping.Inspector:
			c := i.Config()
			if *c.PingCount != 5 || *c.Interval != time.Second || *c.Timeout != 5*time.Second || *c.Threshold != 1 {
				t.Fatalf("config=%+v", c)
			}
		}
	}
}

func TestRejectInvalidInspectorConfiguration(t *testing.T) {
	for _, body := range []string{
		`{"type":"http","config":{"timeout_ms":0}}`,
		`{"type":"http","config":{"method":""}}`,
		`{"type":"http","config":{"method":"BAD METHOD"}}`,
		`{"type":"http","config":{"expected_codes":[]}}`,
		`{"type":"http","config":{"expected_codes":[999]}}`,
		`{"type":"http","config":{"header":{"X-Test":["bad\r\nvalue"]}}}`,
		`{"type":"ping","config":{"ping_count":0}}`,
		`{"type":"ping","config":{"interval_ms":-1}}`,
		`{"type":"ping","config":{"threshold":1.1}}`,
		`{"type":"composite","config":{"inspectors":{}}}`,
		`{"type":"composite","config":{"inspectors":{"child":{"type":"ping","config":{"timeout_ms":-1}}}}}`,
	} {
		t.Run(body, func(t *testing.T) {
			var model Inspector
			if err := json.Unmarshal([]byte(body), &model); err != nil {
				t.Fatal(err)
			}
			if _, err := InspectorToDomain(model); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
}

func TestInvalidConfigurationReturnsBadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHandler(nil).RegisterInspectors(r.Group("/api/v1"))
	w := httptest.NewRecorder()
	req := httptest.NewRequest("PUT", "/api/v1/routes/id/inspector", strings.NewReader(`{"inspector":{"type":"http","config":{"timeout_ms":-1}}}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "timeout must be positive") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}

func TestDurationRejectsOverflow(t *testing.T) {
	var d DurationMs
	for _, raw := range []string{"9223372036854775807", "-9223372036854775808"} {
		if err := json.Unmarshal([]byte(raw), &d); err == nil {
			t.Fatal("overflow accepted")
		}
	}
}
