package bridge

import "testing"

func TestParseTopic(t *testing.T) {
	cases := []struct {
		input   string
		sensor  string
		channel string
		kind    SensorKind
		ok      bool
	}{
		{"sensors/a1/ch1/temp", "a1", "ch1", KindTemp, true},
		{"sensors/a1/ch1/hum", "a1", "ch1", KindHum, true},
		{"sensors//ch1/temp", "", "", "", false},
		{"sensors/a1//temp", "", "", "", false},
		{"sensor/a1/ch1/temp", "", "", "", false},
		{"sensors/a1/ch1/other", "", "", "", false},
		{"sensors/a1/ch1", "", "", "", false},
	}

	for _, tc := range cases {
		sensor, channel, kind, ok := ParseTopic(tc.input)
		if ok != tc.ok || sensor != tc.sensor || channel != tc.channel || kind != tc.kind {
			t.Fatalf("ParseTopic(%q) = %q %q %q %v", tc.input, sensor, channel, kind, ok)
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
	sensor, channel, ok := ParseV1StateTopic("v1/sensors/a1/ch1/state")
	if !ok || sensor != "a1" || channel != "ch1" {
		t.Fatalf("unexpected result: %v %q %q", ok, sensor, channel)
	}

	if _, _, ok := ParseV1StateTopic("v1/sensors//ch1/state"); ok {
		t.Fatalf("expected invalid topic")
	}
	if _, _, ok := ParseV1StateTopic("v1/sensors/a1//state"); ok {
		t.Fatalf("expected invalid topic")
	}
}

func TestParseV1MetaTopic(t *testing.T) {
	sensor, channel, ok := ParseV1MetaTopic("v1/sensors/a1/ch1/meta")
	if !ok || sensor != "a1" || channel != "ch1" {
		t.Fatalf("unexpected result: %v %q %q", ok, sensor, channel)
	}

	if _, _, ok := ParseV1MetaTopic("v1/sensors//ch1/meta"); ok {
		t.Fatalf("expected invalid topic")
	}
	if _, _, ok := ParseV1MetaTopic("v1/sensors/a1//meta"); ok {
		t.Fatalf("expected invalid topic")
	}
}

func TestParseV1StatePayload(t *testing.T) {
	state, err := ParseV1StatePayload([]byte(`{"temp_c": 21.2, "hum_pct": 55.5}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state.TempC == nil || state.HumPct == nil || *state.TempC != 21.2 || *state.HumPct != 55.5 {
		t.Fatalf("unexpected parsed values: %v %v", state.TempC, state.HumPct)
	}

	if _, err := ParseV1StatePayload([]byte(`{"temp_c": "bad"}`)); err == nil {
		t.Fatalf("expected error for invalid temp")
	}
}

func TestParseV1MetaPayloadTag(t *testing.T) {
	tag, err := ParseV1MetaPayloadTag([]byte(`{"tag": "lab-1"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tag == nil || *tag != "lab-1" {
		t.Fatalf("unexpected tag: %v", tag)
	}

	if _, err := ParseV1MetaPayloadTag([]byte(`{"tag": 3}`)); err == nil {
		t.Fatalf("expected error for invalid tag type")
	}
}
