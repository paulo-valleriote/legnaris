package analytics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry   *prometheus.Registry
	events     *prometheus.CounterVec
	duplicates prometheus.Counter
	dead       *prometheus.CounterVec
	anonymized prometheus.Counter
}

func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()
	events := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "analytics_events_total",
		Help: "Analytics events handled, by type and result.",
	}, []string{fieldType, "result"})
	duplicates := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "analytics_duplicate_total",
		Help: "Analytics events ignored because the envelope id was already stored.",
	})
	dead := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "analytics_dead_total",
		Help: "Analytics messages moved to analytics.dead, by reason.",
	}, []string{"reason"})
	anonymized := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "analytics_anonymized_total",
		Help: "Stored analytics rows whose user identifier was cleared.",
	})
	registry.MustRegister(events, duplicates, dead, anonymized)
	return &Metrics{
		registry:   registry,
		events:     events,
		duplicates: duplicates,
		dead:       dead,
		anonymized: anonymized,
	}
}

func (m *Metrics) EventStored(eventType, result string) {
	m.events.WithLabelValues(eventType, result).Inc()
}

func (m *Metrics) Duplicate() {
	m.duplicates.Inc()
}

func (m *Metrics) Dead(reason string) {
	m.dead.WithLabelValues(reason).Inc()
}

func (m *Metrics) Anonymized(rows int64) {
	m.anonymized.Add(float64(rows))
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}
