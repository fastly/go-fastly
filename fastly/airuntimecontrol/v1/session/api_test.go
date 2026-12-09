package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fastly/go-fastly/v19/fastly"
)

func TestClient_Sessions(t *testing.T) {
	ctx := context.TODO()

	const pageSize = 2

	var err error

	var sessions []Session
	fastly.Record(t, "list", func(c *fastly.Client) {
		sessions, err = List(ctx, c, &ListInput{
			Limit: new(pageSize),
		})
	})
	require.NoError(t, err)
	require.Greater(t, len(sessions), pageSize, "expected results from more than one page")

	var flagged *Session
	for _, s := range sessions {
		if s.FirewallEnabled && s.Violations > 0 {
			flagged = &s
		}
		require.NotEmpty(t, s.ProviderConnectionID)
		require.Contains(t, []int{0, 1}, s.Violations)
		if !s.FirewallEnabled {
			require.Empty(t, s.FirewallOutcome)
			require.Empty(t, s.FirewallStage)
			require.Empty(t, s.FirewallPolicy)
		}
	}

	require.NotNil(t, flagged, "expected a session flagged by the AI firewall")
	require.NotEmpty(t, flagged.Provider)
	require.NotEqual(t, flagged.Provider, flagged.ProviderConnectionID, "provider is the connection name, not its ID")
	require.NotEmpty(t, flagged.FirewallOutcome)
	require.NotEmpty(t, flagged.FirewallStage)
	require.NotEmpty(t, flagged.FirewallPolicy)
}
