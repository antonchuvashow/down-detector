package apiroute

import "testing"

func TestRouteURLValidation(t *testing.T) {
	for _, tc := range []struct {
		url   string
		valid bool
	}{
		{"https://example.com/path", true}, {"http://127.0.0.1:8080/health", true},
		{"", false}, {"example.com", false}, {"/relative", false}, {"ftp://example.com", false}, {"https:///path", false},
	} {
		if err := (CreateRequest{URL: tc.url}).Validate(); (err == nil) != tc.valid {
			t.Errorf("create %q: %v", tc.url, err)
		}
		if err := (UpdateRequest{URL: tc.url}).Validate(); (err == nil) != tc.valid {
			t.Errorf("update %q: %v", tc.url, err)
		}
	}
}
