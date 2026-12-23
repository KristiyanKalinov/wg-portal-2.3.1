package wireguard

import (
	"context"

	"github.com/h44z/wg-portal/internal/app"
	"github.com/h44z/wg-portal/internal/app/audit"
	"github.com/h44z/wg-portal/internal/domain"
)

// GetInterfaceConnectionEvents returns the latest connect/disconnect events of all peers of an interface.
func (m Manager) GetInterfaceConnectionEvents(ctx context.Context, id domain.InterfaceIdentifier,
	eventType string, limit int) ([]domain.PeerConnectionEvent, error) {
	if err := m.checkInterfaceAccess(ctx, id); err != nil {
		return nil, err
	}

	return m.db.GetInterfaceConnectionEvents(ctx, id, eventType, limit)
}

func (m Manager) ClearPeerConnectionEvents(ctx context.Context, id domain.InterfaceIdentifier) error {
	if err := m.checkInterfaceAccess(ctx, id); err != nil {
		return err
	}

	if err := m.db.ClearPeerConnectionEvents(ctx, id); err != nil {
		return err
	}

	m.bus.Publish(app.TopicAuditStatisticsChanged, domain.AuditEventWrapper[audit.StatisticsEvent]{
		Ctx: ctx,
		Event: audit.StatisticsEvent{
			Interface: id,
			Action:    "reset_history",
			Details:   "connection history cleared",
		},
	})
	return nil
}
