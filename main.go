package main

import (
	"log"
	"net/http"

	"kaspersky-metrics/hostdetect"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Create a custom metrics registry (avoid global state)
	reg := prometheus.NewRegistry()

	// Standard Go runtime collectors
	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	reg.MustRegister(collectors.NewBuildInfoCollector())

	// Host type metric
	hostType := hostdetect.DetectHostType()

	hostTypeGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "host_type_info",
			Help: "Type of host where the service is running (1 = active type)",
		},
		[]string{"type"},
	)
	reg.MustRegister(hostTypeGauge)

	// Set value 1 for the detected type
	hostTypeGauge.WithLabelValues(hostType).Set(1)

	// Additional metrics for demonstration
	requestsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests received",
	})
	reg.MustRegister(requestsTotal)

	// Metrics handler at root path (localhost:8080 shows metrics)
	metricsHandler := promhttp.HandlerFor(reg, promhttp.HandlerOpts{
		Registry:          reg,
		EnableOpenMetrics: true,
	})

	http.Handle("/", metricsHandler)
	http.Handle("/metrics", metricsHandler)

	log.Printf("Starting metrics server on :8080 (host_type=%s)", hostType)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
