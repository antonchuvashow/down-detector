package ping

import (
	"testing"
	"time"
)

func TestStoredPingConfigurationDefaultsAndValidation(t *testing.T) {
	factory := &InspectorFactory{}
	instance, err := factory.Unmarshal(nil, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	c := instance.(*Inspector).Config()
	if *c.Threshold != 1 || *c.PingCount != 5 || *c.Interval != time.Second || *c.Timeout != 5*time.Second {
		t.Fatalf("config=%+v", c)
	}
	encoded, err := factory.Marshal(nil, instance)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := factory.Unmarshal(nil, encoded); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"threshold":-0.1}`, `{"timeout":0}`, `{"ping_count":-1}`} {
		if _, err := factory.Unmarshal(nil, []byte(raw)); err == nil {
			t.Fatalf("invalid stored config accepted: %s", raw)
		}
	}
}
