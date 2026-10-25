package http

import (
	"testing"
	"time"
)

func TestStoredHTTPConfigurationDefaultsAndValidation(t *testing.T) {
	factory := &InspectorFactory{}
	instance, err := factory.Unmarshal(nil, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	c := instance.(*Inspector).Config()
	if *c.Method != "HEAD" || *c.Timeout != time.Second || len(c.ExpectedCodes) != 2 {
		t.Fatalf("config=%+v", c)
	}
	encoded, err := factory.Marshal(nil, instance)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := factory.Unmarshal(nil, encoded); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"timeout":-1}`, `{"expected_codes":[]}`, `{"method":"BAD METHOD"}`} {
		if _, err := factory.Unmarshal(nil, []byte(raw)); err == nil {
			t.Fatalf("invalid stored config accepted: %s", raw)
		}
	}
}
