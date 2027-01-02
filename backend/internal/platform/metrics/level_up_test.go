package metrics

import (
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestLevelUpCapMetrics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		used  int
		limit int
		want  []string
	}{
		{
			name: "Happy path: used, limit and ratio are exported",
			used: 80, limit: 100,
			want: []string{"legnaris_level_up_cap_used 80", "legnaris_level_up_cap_limit 100", "legnaris_level_up_cap_used_ratio 0.8"},
		},
		{
			name: "Edge: a zero limit reports a zero ratio, never a division by zero",
			want: []string{"legnaris_level_up_cap_limit 0", "legnaris_level_up_cap_used_ratio 0"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			m := New()
			m.Register(e)
			m.LevelUpCapUsage(tc.used, tc.limit)

			body := scrapeMetrics(t, e)

			for _, line := range tc.want {
				assert.Contains(t, body, line)
			}
		})
	}
}

func TestLevelUpSearchFallbackMetric(t *testing.T) {
	e := echo.New()
	m := New()
	m.Register(e)

	m.SearchFallback()
	m.SearchFallback()

	assert.Contains(t, scrapeMetrics(t, e), "legnaris_level_up_search_fallback_total 2")
}
