# MQTT -> Prometheus Bridge Prototype

This repo contains a Go bridge that subscribes to MQTT sensor topics and exposes Prometheus metrics, plus a local observability stack (Mosquitto, Prometheus, Grafana) with a starter dashboard.

## Quick start

```sh
make up
```

Services:
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)
- Bridge metrics: http://localhost:9100/metrics

A publisher container sends demo messages to `sensors/+/temp` and `sensors/+/hum`.

## Metrics

- `sensor_temperature_c{sensor="..."}`
- `sensor_humidity_pct{sensor="..."}`
- `mqtt_messages_total{topic="..."}`
- `mqtt_parse_errors_total`

## Grafana

The dashboard "MQTT Sensor Overview" is provisioned automatically.

## Configuration

- MQTT broker URL: set `MQTT_URL` (default `tcp://mosquitto:1883`).

## Protocol Spec

See `docs/mqtt-protocol.md` for the expanded MQTT message protocol.

## Development

```sh
make test
make logs
make down
```
