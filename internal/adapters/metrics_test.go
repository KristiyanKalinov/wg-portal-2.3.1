package adapters

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/h44z/wg-portal/internal/config"
	"github.com/h44z/wg-portal/internal/domain"
)

func TestMetricsServer_RecordPeerProblemEvent(t *testing.T) {
	srv := NewMetricsServer(&config.Config{})
	reg := prometheus.NewRegistry()
	require.NoError(t, reg.Register(srv.peerProblemEventsTotal))

	srv.RecordPeerProblemEvent("wg0", domain.PeerEventDisconnect, domain.PeerDisconnectReasonDuplicateEndpoint)
	srv.RecordPeerProblemEvent("wg0", "", "")

	families, err := reg.Gather()
	require.NoError(t, err)
	require.Len(t, families, 1)
	require.Equal(t, "wireguard_peer_problem_events_total", families[0].GetName())

	values := map[string]float64{}
	for _, metric := range families[0].GetMetric() {
		labels := map[string]string{}
		for _, label := range metric.GetLabel() {
			labels[label.GetName()] = label.GetValue()
		}
		values[labels["reason"]] = metric.GetCounter().GetValue()
	}

	require.Equal(t, float64(1), values[domain.PeerDisconnectReasonDuplicateEndpoint])
	require.Equal(t, float64(1), values[domain.PeerDisconnectReasonUnknown])
}
