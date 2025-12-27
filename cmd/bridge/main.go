package main

import (
  "context"
  "log"
  "net/http"
  "os"
  "os/signal"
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
    []string{"sensor"},
  )
  humGauge := prometheus.NewGaugeVec(
    prometheus.GaugeOpts{
      Name: "sensor_humidity_pct",
      Help: "Sensor relative humidity percent.",
    },
    []string{"sensor"},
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

  prometheus.MustRegister(tempGauge, humGauge, msgCounter, parseErrs)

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

    sensor, kind, ok := bridge.ParseTopic(msg.Topic())
    if ok {
      value, err := bridge.ParsePayload(msg.Payload())
      if err != nil {
        parseErrs.Inc()
        log.Printf("invalid payload for %s: %v", msg.Topic(), err)
        return
      }
      switch kind {
      case bridge.KindTemp:
        tempGauge.WithLabelValues(sensor).Set(value)
      case bridge.KindHum:
        humGauge.WithLabelValues(sensor).Set(value)
      default:
        parseErrs.Inc()
      }
      return
    }

    if sensor, ok := bridge.ParseV1StateTopic(msg.Topic()); ok {
      temp, hum, err := bridge.ParseV1StatePayload(msg.Payload())
      if err != nil {
        parseErrs.Inc()
        log.Printf("invalid v1 payload for %s: %v", msg.Topic(), err)
        return
      }
      if temp != nil {
        tempGauge.WithLabelValues(sensor).Set(*temp)
      }
      if hum != nil {
        humGauge.WithLabelValues(sensor).Set(*hum)
      }
      return
    }

    parseErrs.Inc()
    log.Printf("invalid topic: %s", msg.Topic())
  }

  if token := client.Subscribe("sensors/+/temp", 0, messageHandler); token.Wait() &&
    token.Error() != nil {
    log.Fatalf("MQTT subscribe error: %v", token.Error())
  }
  if token := client.Subscribe("sensors/+/hum", 0, messageHandler); token.Wait() &&
    token.Error() != nil {
    log.Fatalf("MQTT subscribe error: %v", token.Error())
  }
  if token := client.Subscribe("v1/sensors/+/state", 0, messageHandler); token.Wait() &&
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
