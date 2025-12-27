package bridge

import (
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

// ParsePayload parses a float64 payload.
func ParsePayload(payload []byte) (float64, error) {
  v, err := strconv.ParseFloat(strings.TrimSpace(string(payload)), 64)
  if err != nil {
    return 0, fmt.Errorf("invalid float payload: %w", err)
  }
  return v, nil
}
