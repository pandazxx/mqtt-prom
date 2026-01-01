#!/bin/sh
set -u

BROKER=${MQTT_URL:-"-h mosquitto -p 1883"}

sensors="a1 b2"
channels="ch1 ch2"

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
    for channel in $channels; do
      seed_base=$(date +%s)
      temp=$(awk -v seed="$seed_base" 'BEGIN{srand(seed); printf "%.2f", 18 + rand()*10}')
      hum=$(awk -v seed="$((seed_base + 1))" 'BEGIN{srand(seed); printf "%.2f", 35 + rand()*30}')
      battery=$(awk -v seed="$((seed_base + 2))" 'BEGIN{srand(seed); printf "%.0f", 40 + rand()*60}')
      voltage=$(awk -v seed="$((seed_base + 3))" 'BEGIN{srand(seed); printf "%.0f", 3000 + rand()*300}')
      current=$(awk -v seed="$((seed_base + 4))" 'BEGIN{srand(seed); printf "%.0f", 10 + rand()*90}')
      power=$(awk -v seed="$((seed_base + 5))" 'BEGIN{srand(seed); printf "%.0f", 200 + rand()*800}')
      rssi=$(awk -v seed="$((seed_base + 6))" 'BEGIN{srand(seed); printf "%.0f", -80 + rand()*20}')
      ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
      payload=$(printf '{"ts":"%s","temp_c":%s,"hum_pct":%s,"battery_pct":%s,"voltage_mv":%s,"current_ma":%s,"power_mw":%s,"rssi_dbm":%s}' "$ts" "$temp" "$hum" "$battery" "$voltage" "$current" "$power" "$rssi")
      meta=$(printf '{"ts":"%s","tag":"lab-%s","model":"acme-temp-v2","fw":"2.3.1","capabilities":["temp_c","hum_pct","battery_pct","voltage_mv","current_ma","power_mw","rssi_dbm"]}' "$ts" "$channel")
      # mosquitto_pub $BROKER -t "sensors/$sensor/$channel/temp" -m "$temp" || true
      # mosquitto_pub $BROKER -t "sensors/$sensor/$channel/hum" -m "$hum" || true
      mosquitto_pub $BROKER -t "v1/sensors/$sensor/$channel/meta" -m "$meta" || true
      mosquitto_pub $BROKER -t "v1/sensors/$sensor/$channel/state" -m "$payload" || true
    done
  done
  sleep 2
done
