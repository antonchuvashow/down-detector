package http

import (
	"context"
	"errors"
	"net"
	nethttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	inspector "detector/internal/inspector/domain"
	route "detector/internal/route/domain"
)

func TestInspectHTTPStatus(t *testing.T) {
	for _, code := range []int{200, 204, 404, 503} {
		t.Run(nethttp.StatusText(code), func(t *testing.T) {
			srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) { w.WriteHeader(code) }))
			defer srv.Close()
			u, _ := url.Parse(srv.URL)
			result, err := NewInspector(*NewInspectorConfig()).Inspect(context.Background(), route.Route{URL: *u})
			if err != nil {
				t.Fatal(err)
			}
			want := inspector.ResultStatusError
			if code == 200 || code == 204 {
				want = inspector.ResultStatusSuccess
			}
			if result.Status != want || result.End.Before(result.Start) {
				t.Fatalf("result=%+v", result)
			}
		})
	}
}

// A deterministic transport keeps DNS/connection tests independent of public services.
type failingTransport struct{ err error }

func (f failingTransport) RoundTrip(*nethttp.Request) (*nethttp.Response, error) { return nil, f.err }

func TestTransportFailureProducesReport(t *testing.T) {
	old := nethttp.DefaultTransport
	t.Cleanup(func() { nethttp.DefaultTransport = old })
	for _, failure := range []error{&net.DNSError{Err: "not found", Name: "invalid.test"}, &net.OpError{Op: "dial", Err: errors.New("connection refused")}} {
		nethttp.DefaultTransport = failingTransport{failure}
		u, _ := url.Parse("http://invalid.test")
		result, err := NewInspector(*NewInspectorConfig()).Inspect(context.Background(), route.Route{URL: *u})
		if err != nil {
			t.Fatalf("transport failure must produce an unsuccessful result: %v", err)
		}
		if result.Status != inspector.ResultStatusError {
			t.Fatalf("status=%s", result.Status)
		}
	}
}

func TestCancellationIsNotAnOutage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	u, _ := url.Parse("http://127.0.0.1")
	_, err := NewInspector(*NewInspectorConfig()).Inspect(ctx, route.Route{URL: *u})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestHTTPTimeoutProducesReport(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) { <-r.Context().Done() }))
	defer srv.Close()
	cfg := *NewInspectorConfig()
	cfg.Timeout = new(20 * time.Millisecond)
	u, _ := url.Parse(srv.URL)
	result, err := NewInspector(cfg).Inspect(context.Background(), route.Route{URL: *u})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != inspector.ResultStatusError || !result.Extra.(*ExtraInspectionInfo).IsTimeout {
		t.Fatalf("result=%+v", result)
	}
}
