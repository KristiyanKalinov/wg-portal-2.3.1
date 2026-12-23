package adapters

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/h44z/wg-portal/internal/domain"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSqlRepo_GetTopPeerProblems(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:peer-problems-test?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.Exec(`CREATE TABLE peers (
		identifier text PRIMARY KEY,
		display_name text,
		user_identifier text,
		interface_identifier text
	)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE peer_connection_events (
		id integer PRIMARY KEY AUTOINCREMENT,
		peer_id text,
		event_type text,
		reason text,
		endpoint text,
		previous_endpoint text,
		details text,
		occurred_at text,
		duration_sec integer
	)`).Error)

	now := time.Now().UTC()
	insertPeer := func(id, name, iface string) {
		require.NoError(t, db.Exec(
			`INSERT INTO peers (identifier, display_name, user_identifier, interface_identifier) VALUES (?, ?, ?, ?)`,
			id, name, "user-1", iface).Error)
	}
	insertEvent := func(peerID, reason string, minutesAgo int, durationSec int64) {
		at := now.Add(-time.Duration(minutesAgo) * time.Minute).Format("2006-01-02 15:04:05")
		require.NoError(t, db.Exec(
			`INSERT INTO peer_connection_events (peer_id, event_type, reason, occurred_at, duration_sec)
			 VALUES (?, ?, ?, ?, ?)`,
			peerID, domain.PeerEventDisconnect, reason, at, durationSec).Error)
	}

	insertPeer("peer-a", "Phone A", "wg0")
	insertPeer("peer-b", "Laptop B", "wg0")
	insertPeer("peer-c", "Old Device", "wg0")
	insertEvent("peer-a", domain.PeerDisconnectReasonTimeout, 100, 600)
	insertEvent("peer-a", domain.PeerDisconnectReasonTimeout, 80, 100)
	insertEvent("peer-a", domain.PeerDisconnectReasonEndpointRoam, 10, 50)
	insertEvent("peer-a", domain.PeerDisconnectReasonAdminDisabled, 5, 10)
	insertEvent("peer-b", domain.PeerDisconnectReasonMassDisconnect, 30, 60)
	insertEvent("peer-b", domain.PeerDisconnectReasonMassDisconnect, 20, 70)
	insertEvent("peer-c", domain.PeerDisconnectReasonTimeout, 20000, 400)

	repo := &SqlRepo{db: db}
	items, err := repo.GetTopPeerProblems(context.Background(), "wg0", 5, 168*time.Hour)
	require.NoError(t, err)
	require.Len(t, items, 2)

	require.Equal(t, domain.PeerIdentifier("peer-a"), items[0].PeerID)
	require.Equal(t, "Phone A", items[0].DisplayName)
	require.Equal(t, int64(3), items[0].FlapCount)
	require.Equal(t, int64(250), items[0].AvgSessionSeconds)
	require.Equal(t, int64(2), items[0].ShortSessionCount)
	require.Equal(t, domain.PeerDisconnectReasonTimeout, items[0].MostFrequentReason)
	require.Equal(t, int64(2), items[0].MostFrequentReasonCount)
	require.Equal(t, int64(2), items[0].ReasonCounts[domain.PeerDisconnectReasonTimeout])
	require.Equal(t, int64(1), items[0].ReasonCounts[domain.PeerDisconnectReasonEndpointRoam])
	require.NotContains(t, items[0].ReasonCounts, domain.PeerDisconnectReasonAdminDisabled)
	require.Equal(t, domain.PeerDisconnectReasonEndpointRoam, items[0].LastReason)
	require.NotNil(t, items[0].LastDisconnectAt)

	require.Equal(t, domain.PeerIdentifier("peer-b"), items[1].PeerID)
	require.Equal(t, int64(2), items[1].FlapCount)
	require.Equal(t, domain.PeerDisconnectReasonMassDisconnect, items[1].MostFrequentReason)
}

func TestParseDbTimestamp(t *testing.T) {
	values := []string{
		"2026-12-20 10:11:12",
		"2026-12-20 10:11:12.123456789+00:00",
		"2026-12-20T10:11:12Z",
	}
	for _, value := range values {
		parsed, err := parseDbTimestamp(value)
		require.NoError(t, err, value)
		require.False(t, parsed.IsZero(), value)
	}
	_, err := parseDbTimestamp("not-a-timestamp")
	require.Error(t, err)
}
