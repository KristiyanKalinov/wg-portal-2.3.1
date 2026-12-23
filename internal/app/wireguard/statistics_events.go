package wireguard

import (
	"context"
	"log/slog"
	"time"

	"github.com/h44z/wg-portal/internal/app"
	webhookModels "github.com/h44z/wg-portal/internal/app/webhooks/models"
	"github.com/h44z/wg-portal/internal/domain"
)

func (c *StatisticsCollector) saveConnectionEvent(ctx context.Context, iface domain.InterfaceIdentifier, status domain.PeerStatus) {
	c.saveEvent(ctx, iface, domain.NewPeerConnectionEvent(status))
}

func (c *StatisticsCollector) saveEvent(ctx context.Context, iface domain.InterfaceIdentifier, ev domain.PeerConnectionEvent) {
	if err := c.db.SavePeerConnectionEvent(ctx, ev); err != nil {
		slog.Error("failed to save peer connection event", "peer", ev.PeerID, "type", ev.EventType, "error", err)
	}
	if ev.Reason != "" && c.ms != nil {
		c.ms.RecordPeerProblemEvent(iface, ev.EventType, ev.Reason)
	}
}

func (c *StatisticsCollector) publishProblemAlert(
	iface domain.InterfaceIdentifier,
	reason string,
	peers []domain.PeerIdentifier,
	details string,
	detectedAt time.Time,
) {
	if c.bus == nil || len(peers) == 0 {
		return
	}
	c.bus.Publish(app.TopicPeerProblemDetected, webhookModels.NewPeerProblem(iface, reason, peers, details, detectedAt))
}

func (c *StatisticsCollector) classifyDisconnectReason(previousEndpoint, currentEndpoint string, endpointChanged, rapidSwitch bool) string {
	if rapidSwitch {
		return domain.PeerDisconnectReasonRapidEndpoint
	}
	if endpointChanged || (previousEndpoint != "" && currentEndpoint != "" && previousEndpoint != currentEndpoint) {
		return domain.PeerDisconnectReasonEndpointRoam
	}
	return domain.PeerDisconnectReasonTimeout
}

func (c *StatisticsCollector) isMassDisconnect(connectedBefore, disconnectedNow int) bool {
	if disconnectedNow < 2 {
		return false
	}
	if connectedBefore <= 0 {
		return disconnectedNow >= 2
	}
	return disconnectedNow >= 3 || (disconnectedNow*100/connectedBefore) >= 40
}
