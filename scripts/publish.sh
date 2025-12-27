#!/bin/sh
set -eu

BROKER=${MQTT_URL:-"-h mosquitto -p 1883"}

sensors="a1 b2"

while true; do
  for sensor in $sensors; do
    temp=$(awk 'BEGIN{srand(); printf "%.2f", 18 + rand()*10}')
    hum=$(awk 'BEGIN{srand(); printf "%.2f", 35 + rand()*30}')
    mosquitto_pub $BROKER -t "sensors/$sensor/temp" -m "$temp"
    mosquitto_pub $BROKER -t "sensors/$sensor/hum" -m "$hum"
  done
  sleep 2
done
