package bridge

import "testing"

func TestParseTopic(t *testing.T) {
  cases := []struct {
    input  string
    sensor string
    kind   SensorKind
    ok     bool
  }{
    {"sensors/a1/temp", "a1", KindTemp, true},
    {"sensors/a1/hum", "a1", KindHum, true},
    {"sensors//temp", "", "", false},
    {"sensor/a1/temp", "", "", false},
    {"sensors/a1/other", "", "", false},
    {"sensors/a1", "", "", false},
  }

  for _, tc := range cases {
    sensor, kind, ok := ParseTopic(tc.input)
    if ok != tc.ok || sensor != tc.sensor || kind != tc.kind {
      t.Fatalf("ParseTopic(%q) = %q %q %v", tc.input, sensor, kind, ok)
    }
  }
}

func TestParsePayload(t *testing.T) {
  value, err := ParsePayload([]byte("21.5"))
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if value != 21.5 {
    t.Fatalf("expected 21.5, got %v", value)
  }

  if _, err := ParsePayload([]byte("nope")); err == nil {
    t.Fatalf("expected error for invalid payload")
  }
}
