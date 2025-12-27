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

// ParseTopic extracts the sensor ID and kind from topics like sensors/{id}/temp.
func ParseTopic(topic string) (sensor string, kind SensorKind, ok bool) {
  parts := strings.Split(topic, "/")
  if len(parts) != 3 {
    return "", "", false
  }
  if parts[0] != "sensors" {
    return "", "", false
  }
  if parts[1] == "" {
    return "", "", false
  }
  switch parts[2] {
  case string(KindTemp):
    return parts[1], KindTemp, true
  case string(KindHum):
    return parts[1], KindHum, true
  default:
    return "", "", false
  }
}

// ParseV1StateTopic extracts the sensor ID from v1/sensors/{id}/state.
func ParseV1StateTopic(topic string) (sensor string, ok bool) {
  parts := strings.Split(topic, "/")
  if len(parts) != 4 {
    return "", false
  }
  if parts[0] != "v1" || parts[1] != "sensors" || parts[3] != "state" {
    return "", false
  }
  if parts[2] == "" {
    return "", false
  }
  return parts[2], true
}

// ParsePayload parses a float64 payload.
func ParsePayload(payload []byte) (float64, error) {
  v, err := strconv.ParseFloat(strings.TrimSpace(string(payload)), 64)
  if err != nil {
    return 0, fmt.Errorf("invalid float payload: %w", err)
  }
  return v, nil
}

// ParseV1StatePayload parses optional temp_c and hum_pct from a v1/state payload.
func ParseV1StatePayload(payload []byte) (temp *float64, hum *float64, err error) {
  var raw map[string]any
  if err := json.Unmarshal(payload, &raw); err != nil {
    return nil, nil, fmt.Errorf("invalid json payload: %w", err)
  }
  if v, ok := raw["temp_c"]; ok {
    f, ok := v.(float64)
    if !ok {
      return nil, nil, fmt.Errorf("temp_c is not a number")
    }
    temp = &f
  }
  if v, ok := raw["hum_pct"]; ok {
    f, ok := v.(float64)
    if !ok {
      return nil, nil, fmt.Errorf("hum_pct is not a number")
    }
    hum = &f
  }
  return temp, hum, nil
}
