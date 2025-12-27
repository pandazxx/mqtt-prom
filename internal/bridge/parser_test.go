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

func TestParseV1StateTopic(t *testing.T) {
  sensor, ok := ParseV1StateTopic("v1/sensors/a1/state")
  if !ok || sensor != "a1" {
    t.Fatalf("unexpected result: %v %q", ok, sensor)
  }

  if _, ok := ParseV1StateTopic("v1/sensors//state"); ok {
    t.Fatalf("expected invalid topic")
  }
}

func TestParseV1StatePayload(t *testing.T) {
  temp, hum, err := ParseV1StatePayload([]byte(`{"temp_c": 21.2, "hum_pct": 55.5}`))
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if temp == nil || hum == nil || *temp != 21.2 || *hum != 55.5 {
    t.Fatalf("unexpected parsed values: %v %v", temp, hum)
  }

  if _, _, err := ParseV1StatePayload([]byte(`{"temp_c": "bad"}`)); err == nil {
    t.Fatalf("expected error for invalid temp")
  }
}
