package bridge

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type SensorKind string

const (
	KindTemp SensorKind = "temp"
	KindHum  SensorKind = "hum"
)

// ParseTopic extracts the sensor ID, channel ID, and kind from topics like sensors/{id}/{channel}/temp.
func ParseTopic(topic string) (sensor string, channel string, kind SensorKind, ok bool) {
	parts := strings.Split(topic, "/")
	if len(parts) != 4 {
		return "", "", "", false
	}
	if parts[0] != "sensors" {
		return "", "", "", false
	}
	if parts[1] == "" {
		return "", "", "", false
	}
	if parts[2] == "" {
		return "", "", "", false
	}
	switch parts[3] {
	case string(KindTemp):
		return parts[1], parts[2], KindTemp, true
	case string(KindHum):
		return parts[1], parts[2], KindHum, true
	default:
		return "", "", "", false
	}
}

// ParseV1StateTopic extracts the sensor ID and channel ID from v1/sensors/{id}/{channel}/state.
func ParseV1StateTopic(topic string) (sensor string, channel string, ok bool) {
	parts := strings.Split(topic, "/")
	if len(parts) != 5 {
		return "", "", false
	}
	if parts[0] != "v1" || parts[1] != "sensors" || parts[4] != "state" {
		return "", "", false
	}
	if parts[2] == "" {
		return "", "", false
	}
	if parts[3] == "" {
		return "", "", false
	}
	return parts[2], parts[3], true
}

// ParseV1MetaTopic extracts the sensor ID and channel ID from v1/sensors/{id}/{channel}/meta.
func ParseV1MetaTopic(topic string) (sensor string, channel string, ok bool) {
	parts := strings.Split(topic, "/")
	if len(parts) != 5 {
		return "", "", false
	}
	if parts[0] != "v1" || parts[1] != "sensors" || parts[4] != "meta" {
		return "", "", false
	}
	if parts[2] == "" {
		return "", "", false
	}
	if parts[3] == "" {
		return "", "", false
	}
	return parts[2], parts[3], true
}

// ParsePayload parses a float64 payload.
func ParsePayload(payload []byte) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(string(payload)), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid float payload: %w", err)
	}
	return v, nil
}

type V1State struct {
	TempC      *float64
	HumPct     *float64
	BatteryPct *float64
	VoltageMv  *float64
	CurrentMa  *float64
	PowerMw    *float64
	RSSIDbm    *float64
}

// ParseV1StatePayload parses optional measurements from a v1/state payload.
func ParseV1StatePayload(payload []byte) (*V1State, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, fmt.Errorf("invalid json payload: %w", err)
	}
	state := &V1State{}
	if v, ok := raw["temp_c"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("temp_c is not a number")
		}
		state.TempC = &f
	}
	if v, ok := raw["hum_pct"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("hum_pct is not a number")
		}
		state.HumPct = &f
	}
	if v, ok := raw["battery_pct"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("battery_pct is not a number")
		}
		state.BatteryPct = &f
	}
	if v, ok := raw["voltage_mv"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("voltage_mv is not a number")
		}
		state.VoltageMv = &f
	}
	if v, ok := raw["current_ma"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("current_ma is not a number")
		}
		state.CurrentMa = &f
	}
	if v, ok := raw["power_mw"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("power_mw is not a number")
		}
		state.PowerMw = &f
	}
	if v, ok := raw["rssi_dbm"]; ok {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("rssi_dbm is not a number")
		}
		state.RSSIDbm = &f
	}
	return state, nil
}

// ParseV1MetaPayloadTag parses an optional tag from a v1/meta payload.
func ParseV1MetaPayloadTag(payload []byte) (*string, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, fmt.Errorf("invalid json payload: %w", err)
	}
	if v, ok := raw["tag"]; ok {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("tag is not a string")
		}
		return &s, nil
	}
	return nil, nil
}
