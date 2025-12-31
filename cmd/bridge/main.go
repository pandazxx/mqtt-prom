package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"example.com/mqtt-prom-proto/internal/bridge"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	defaultMQTTURL = "tcp://mosquitto:1883"
	metricsAddr    = ":9100"
	unknownTag     = "unknown"
)

func main() {
	mqttURL := os.Getenv("MQTT_URL")
	if mqttURL == "" {
		mqttURL = defaultMQTTURL
	}

	tempGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_temperature_c",
			Help: "Sensor temperature in Celsius.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	humGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_humidity_pct",
			Help: "Sensor relative humidity percent.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	batteryGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_battery_pct",
			Help: "Sensor battery percent.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	voltageGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_voltage_mv",
			Help: "Sensor voltage in millivolts.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	currentGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_current_ma",
			Help: "Sensor current in milliamps.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	powerGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_power_mw",
			Help: "Sensor power in milliwatts.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	rssiGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sensor_rssi_dbm",
			Help: "Sensor RSSI in dBm.",
		},
		[]string{"sensor", "channel", "tag"},
	)
	msgCounter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mqtt_messages_total",
			Help: "Total MQTT messages observed by topic.",
		},
		[]string{"topic"},
	)
	parseErrs := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "mqtt_parse_errors_total",
			Help: "Total MQTT message parse errors.",
		},
	)

	prometheus.MustRegister(
		tempGauge,
		humGauge,
		batteryGauge,
		voltageGauge,
		currentGauge,
		powerGauge,
		rssiGauge,
		msgCounter,
		parseErrs,
	)

	type sensorKey struct {
		sensor  string
		channel string
	}
	type tagStore struct {
		mu   sync.RWMutex
		byID map[sensorKey]string
	}
	tags := &tagStore{byID: make(map[sensorKey]string)}
	getTag := func(sensor, channel string) string {
		key := sensorKey{sensor: sensor, channel: channel}
		tags.mu.RLock()
		tag := tags.byID[key]
		tags.mu.RUnlock()
		if tag == "" {
			return unknownTag
		}
		return tag
	}
	setTag := func(sensor, channel, tag string) {
		key := sensorKey{sensor: sensor, channel: channel}
		tags.mu.Lock()
		if tag == "" {
			delete(tags.byID, key)
		} else {
			tags.byID[key] = tag
		}
		tags.mu.Unlock()
	}

	opts := mqtt.NewClientOptions().
		AddBroker(mqttURL).
		SetClientID("mqtt-prom-bridge").
		SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT connect error: %v", token.Error())
	}

	messageHandler := func(_ mqtt.Client, msg mqtt.Message) {
		msgCounter.WithLabelValues(msg.Topic()).Inc()

		sensor, channel, kind, ok := bridge.ParseTopic(msg.Topic())
		if ok {
			value, err := bridge.ParsePayload(msg.Payload())
			if err != nil {
				parseErrs.Inc()
				log.Printf("invalid payload for %s: %v", msg.Topic(), err)
				return
			}
			switch kind {
			case bridge.KindTemp:
				tempGauge.WithLabelValues(sensor, channel, getTag(sensor, channel)).Set(value)
			case bridge.KindHum:
				humGauge.WithLabelValues(sensor, channel, getTag(sensor, channel)).Set(value)
			default:
				parseErrs.Inc()
			}
			return
		}

		if sensor, channel, ok := bridge.ParseV1StateTopic(msg.Topic()); ok {
			state, err := bridge.ParseV1StatePayload(msg.Payload())
			if err != nil {
				parseErrs.Inc()
				log.Printf("invalid v1 payload for %s: %v", msg.Topic(), err)
				return
			}
			tag := getTag(sensor, channel)
			if state.TempC != nil {
				tempGauge.WithLabelValues(sensor, channel, tag).Set(*state.TempC)
			}
			if state.HumPct != nil {
				humGauge.WithLabelValues(sensor, channel, tag).Set(*state.HumPct)
			}
			if state.BatteryPct != nil {
				batteryGauge.WithLabelValues(sensor, channel, tag).Set(*state.BatteryPct)
			}
			if state.VoltageMv != nil {
				voltageGauge.WithLabelValues(sensor, channel, tag).Set(*state.VoltageMv)
			}
			if state.CurrentMa != nil {
				currentGauge.WithLabelValues(sensor, channel, tag).Set(*state.CurrentMa)
			}
			if state.PowerMw != nil {
				powerGauge.WithLabelValues(sensor, channel, tag).Set(*state.PowerMw)
			}
			if state.RSSIDbm != nil {
				rssiGauge.WithLabelValues(sensor, channel, tag).Set(*state.RSSIDbm)
			}
			return
		}

		if sensor, channel, ok := bridge.ParseV1MetaTopic(msg.Topic()); ok {
			tag, err := bridge.ParseV1MetaPayloadTag(msg.Payload())
			if err != nil {
				parseErrs.Inc()
				log.Printf("invalid v1 meta payload for %s: %v", msg.Topic(), err)
				return
			}
			if tag != nil {
				setTag(sensor, channel, *tag)
			}
			return
		}

		parseErrs.Inc()
		log.Printf("invalid topic: %s", msg.Topic())
	}

	if token := client.Subscribe("sensors/+/+/temp", 0, messageHandler); token.Wait() &&
		token.Error() != nil {
		log.Fatalf("MQTT subscribe error: %v", token.Error())
	}
	if token := client.Subscribe("sensors/+/+/hum", 0, messageHandler); token.Wait() &&
		token.Error() != nil {
		log.Fatalf("MQTT subscribe error: %v", token.Error())
	}
	if token := client.Subscribe("v1/sensors/+/+/state", 0, messageHandler); token.Wait() &&
		token.Error() != nil {
		log.Fatalf("MQTT subscribe error: %v", token.Error())
	}
	if token := client.Subscribe("v1/sensors/+/+/meta", 0, messageHandler); token.Wait() &&
		token.Error() != nil {
		log.Fatalf("MQTT subscribe error: %v", token.Error())
	}

	srv := &http.Server{
		Addr:              metricsAddr,
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           promhttp.Handler(),
	}

	go func() {
		log.Printf("metrics listening on %s", metricsAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("metrics server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	client.Disconnect(250)
}
