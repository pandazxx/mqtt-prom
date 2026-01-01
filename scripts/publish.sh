#!/bin/sh
set -u

BROKER=${MQTT_URL:-"-h mosquitto -p 1883"}

sensors="a1 b2"
channels="ch1 ch2"
atx_sensor="atx_psu"
atx_channels="3.3v 5v 12v"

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
  for channel in $atx_channels; do
    seed_base=$(date +%s%N)
    case "$channel" in
      "3.3v") channel_offset=11 ;;
      "5v") channel_offset=29 ;;
      "12v") channel_offset=47 ;;
      *) channel_offset=0 ;;
    esac
    case "$channel" in
      "3.3v") nominal_mv=3300 ;;
      "5v") nominal_mv=5000 ;;
      "12v") nominal_mv=12000 ;;
      *) nominal_mv=5000 ;;
    esac
    voltage_mv=$(awk -v seed="$((seed_base + channel_offset))" -v base="$nominal_mv" 'BEGIN{srand(seed); printf "%.0f", base + (rand()*0.04 - 0.02) * base}')
    current_ma=$(awk -v seed="$((seed_base + channel_offset + 1))" 'BEGIN{srand(seed); printf "%.0f", 500 + rand()*7500}')
    power_mw=$(awk -v v="$voltage_mv" -v i="$current_ma" 'BEGIN{printf "%.0f", (v * i) / 1000}')
    ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
    payload=$(printf '{"ts":"%s","voltage_mv":%s,"current_ma":%s,"power_mw":%s}' "$ts" "$voltage_mv" "$current_ma" "$power_mw")
    meta=$(printf '{"ts":"%s","tag":"atx","model":"atx-psu","fw":"1.0.0","capabilities":["voltage_mv","current_ma","power_mw"]}' "$ts")
    mosquitto_pub $BROKER -t "v1/sensors/$atx_sensor/$channel/meta" -m "$meta" || true
    mosquitto_pub $BROKER -t "v1/sensors/$atx_sensor/$channel/state" -m "$payload" || true
  done
  sleep 2
done
