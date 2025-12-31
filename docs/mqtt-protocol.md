# MQTT Sensor Protocol (Expanded v1)

This spec extends the legacy topic format used by the prototype while introducing a versioned, structured payload format that supports metadata and multiple measurements per message.

## Goals

- Keep legacy topics working.
- Provide a versioned namespace for evolution.
- Use self-describing field names with units.

## Topic Scheme

### Legacy (compat)

- `sensors/{sensor_id}/{channel_id}/temp` -> float payload (Celsius)
- `sensors/{sensor_id}/{channel_id}/hum` -> float payload (percent)

### v1 (expanded)

- `v1/sensors/{sensor_id}/{channel_id}/state` -> JSON payload with multiple measurements
- `v1/sensors/{sensor_id}/{channel_id}/event` -> JSON payload for discrete events
- `v1/sensors/{sensor_id}/{channel_id}/meta` -> JSON payload with device metadata

`{sensor_id}` should be a stable identifier (ASCII, URL-safe).

## Payloads

### v1/state

```json
{
  "ts": "2025-01-15T12:34:56Z",
  "temp_c": 22.4,
  "hum_pct": 41.7,
  "battery_pct": 86,
  "voltage_mv": 100,
  "current_ma": 100,
  "power_mw": 100,
  "rssi_dbm": -62
}
```

- `ts`: RFC3339 timestamp (UTC recommended)
- All metric fields are optional; publish only those available
- Units are encoded in field names

### v1/event

```json
{
  "ts": "2025-01-15T12:35:01Z",
  "type": "battery_low",
  "detail": "battery below 15%"
}
```

- `type`: event identifier (string)
- `detail`: optional human-readable detail

### v1/meta

```json
{
  "ts": "2025-01-15T12:00:00Z",
  "tag": "lab-1",
  "model": "acme-temp-v2",
  "fw": "2.3.1",
  "capabilities": ["temp_c", "hum_pct", "battery_pct"]
}
```

- `model`: device model name
- `fw`: firmware version
- `tag`: optional grouping tag (string)
- `capabilities`: list of supported fields

## QoS and Retain

- `v1/sensors/{id}/{channel_id}/state`: QoS 1, retain = true
- `v1/sensors/{id}/{channel_id}/event`: QoS 1, retain = false
- `v1/sensors/{id}/{channel_id}/meta`: QoS 1, retain = true
- Legacy topics: QoS 0 or 1, retain optional

## Versioning

- `v1/` prefix is mandatory for expanded topics.
- Breaking changes must use a new prefix (e.g., `v2/`).

## Error Handling

- Invalid JSON or invalid field types should be treated as parse errors.
- Producers may optionally publish an error event to `v1/sensors/{id}/{channel_id}/event` with `type: "parse_error"`.

## Security (recommended)

- Use broker authentication (user/pass or client certs).
- Restrict publish permissions by topic prefix and sensor ID.
