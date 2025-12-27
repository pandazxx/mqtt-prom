#!/bin/sh
set -u

BROKER=${MQTT_URL:-"-h mosquitto -p 1883"}

sensors="a1 b2"

connected=0
until [ "$connected" -eq 1 ]; do
  if mosquitto_pub $BROKER -t "sensors/health" -m "ping" >/dev/null 2>&1; then
    connected=1
  else
    echo "waiting for broker..."
    sleep 2
  fi
done

while true; do
  for sensor in $sensors; do
    temp=$(awk 'BEGIN{srand(); printf "%.2f", 18 + rand()*10}')
    hum=$(awk 'BEGIN{srand(); printf "%.2f", 35 + rand()*30}')
    ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
    payload=$(printf '{"ts":"%s","temp_c":%s,"hum_pct":%s}' "$ts" "$temp" "$hum")
    mosquitto_pub $BROKER -t "sensors/$sensor/temp" -m "$temp" || true
    mosquitto_pub $BROKER -t "sensors/$sensor/hum" -m "$hum" || true
    mosquitto_pub $BROKER -t "v1/sensors/$sensor/state" -m "$payload" || true
  done
  sleep 2
done
