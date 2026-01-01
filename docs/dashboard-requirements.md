# Dashboard Requirements

This document captures the current requirements for Grafana dashboards in this repo.
Update sections as new metrics, labels, and panels are needed.

## Datasource

- Prometheus datasource (provisioned in `grafana/provisioning/datasources/`).
- Metrics exposed by the bridge on `:9100` and scraped by Prometheus.

## Metric Labels

- All sensor metrics are labeled with:
  - `sensor`
  - `channel`
  - `tag`

## Dashboards

### Demo dashboard
#### Panels

##### Overview

- Total sensors (distinct `sensor` label count).
- Total channels (distinct `sensor` + `channel` pairs).
- Latest message count by topic (`mqtt_messages_total`).
- Parse error count (`mqtt_parse_errors_total`).

##### Environmental

- Temperature (C) time series by `sensor`, `channel`, `tag`.
- Humidity (%) time series by `sensor`, `channel`, `tag`.

##### Power

- Battery (%) time series by `sensor`, `channel`, `tag`.
- Voltage (mV) time series by `sensor`, `channel`, `tag`.
- Current (mA) time series by `sensor`, `channel`, `tag`.
- Power (mW) time series by `sensor`, `channel`, `tag`.

##### Signal

- RSSI (dBm) time series by `sensor`, `channel`, `tag`.

### ATX power supply dashboard

#### datasource
 - `Sensor`: `atx_psu`

#### Realtime monitor
 - Current instant value (A) with label on the left by `channel`
 - Voltage instant value (V) with label on the left by `channel`
 - Power instant value (W) with label on the left by `channel`

#### Current panel
 - Current (A) time series by `channel`

#### Power panel
 - Power (W) time series by `channel`


## Variables

- `sensor` (multi-select)
- `channel` (multi-select)
- `tag` (multi-select)

## Filtering and Grouping

- Default view groups by `tag`, then `sensor` and `channel`.
- Allow per-panel overrides to group by only `sensor` or only `channel`.

## Alerts (Optional)

- Battery low threshold (per `sensor`, `channel`).
- RSSI below threshold (per `sensor`, `channel`).
- No data for X minutes (per `sensor`, `channel`).

## Notes / Future Changes

- Add new metrics here before updating dashboards.
- Add new labels here before updating dashboards.
- Document any panel layout changes or new panels.
