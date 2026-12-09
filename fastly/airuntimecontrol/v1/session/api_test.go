package session

import (
	"context"
	"encoding/json"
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

// TestSession_FirewallAttributes uses a synthetic response because an
// incomplete AI firewall scan is impractical to reproduce in a recording.
func TestSession_FirewallAttributes(t *testing.T) {
	body := `{
		"id": "sess_1",
		"violations": 1,
		"firewall_enabled": true,
		"firewall_outcome": "logged",
		"firewall_stage": "input",
		"firewall_policy": "log",
		"firewall_incomplete_reason": "timeout"
	}`

	var s Session
	require.NoError(t, json.Unmarshal([]byte(body), &s))

	require.Equal(t, 1, s.Violations)
	require.True(t, s.FirewallEnabled)
	require.Equal(t, "logged", s.FirewallOutcome)
	require.Equal(t, "input", s.FirewallStage)
	require.Equal(t, "log", s.FirewallPolicy)
	require.Equal(t, "timeout", s.FirewallIncompleteReason)
}

// TestSession_Failover uses a synthetic response because a real failover is
// impractical to reproduce in a recording.
func TestSession_Failover(t *testing.T) {
	body := `{
		"id": "sess_1",
		"provider": "fallback-connection",
		"provider_connection_id": "fallback_id",
		"primary_provider": "primary_id"
	}`

	var s Session
	require.NoError(t, json.Unmarshal([]byte(body), &s))

	require.Equal(t, "fallback-connection", s.Provider)
	require.Equal(t, "fallback_id", s.ProviderConnectionID)
	require.Equal(t, "primary_id", s.PrimaryProvider)
}
