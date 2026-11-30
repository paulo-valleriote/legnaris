package analytics

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func counterValue(t *testing.T, counter interface{ Write(*dto.Metric) error }) float64 {
	t.Helper()
	var metric dto.Metric
	require.NoError(t, counter.Write(&metric))
	return metric.GetCounter().GetValue()
}

func TestMetrics(t *testing.T) {
	metrics := NewMetrics()
	metrics.EventStored(TypeGenerationSucceeded, ResultStored)
	metrics.EventStored(TypeGenerationSucceeded, ResultStored)
	metrics.Duplicate()
	metrics.Dead(DeadInvalidEvent)
	metrics.Anonymized(3)

	assert.InDelta(t, float64(2), counterValue(t, metrics.events.WithLabelValues(TypeGenerationSucceeded, ResultStored)), 0)
	assert.InDelta(t, float64(1), counterValue(t, metrics.duplicates), 0)
	assert.InDelta(t, float64(1), counterValue(t, metrics.dead.WithLabelValues(DeadInvalidEvent)), 0)
	assert.InDelta(t, float64(3), counterValue(t, metrics.anonymized), 0)
}
