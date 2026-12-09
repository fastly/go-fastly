package usagemetrics

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fastly/go-fastly/v19/fastly"
)

func TestClient_UsageMetrics(t *testing.T) {
	ctx := context.TODO()

	var err error

	var metrics []UsageMetric
	fastly.Record(t, "list", func(c *fastly.Client) {
		metrics, err = List(ctx, c, &ListInput{
			Limit: new(1),
		})
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(metrics), 2, "expected at least two pages worth of usage metrics")
	for _, m := range metrics {
		require.NotEmpty(t, m.ProviderConnectionID)
	}

	var csv []byte
	fastly.Record(t, "export", func(c *fastly.Client) {
		csv, err = Export(ctx, c, &ExportInput{
			Sort: new("-date"),
		})
	})
	require.NoError(t, err)
	require.NotNil(t, csv)
}

// TestUsageMetric_Failover uses a synthetic response because a real failover is
// impractical to reproduce in a recording.
func TestUsageMetric_Failover(t *testing.T) {
	body := `{
		"provider": "fallback-connection",
		"provider_connection_id": "fallback_id",
		"primary_provider": "primary_id"
	}`

	var m UsageMetric
	require.NoError(t, json.Unmarshal([]byte(body), &m))

	require.Equal(t, "fallback-connection", m.Provider)
	require.Equal(t, "fallback_id", m.ProviderConnectionID)
	require.Equal(t, "primary_id", m.PrimaryProvider)
}
