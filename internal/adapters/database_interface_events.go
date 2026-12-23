package adapters

import (
	"context"

	"github.com/h44z/wg-portal/internal/domain"
)

// GetInterfaceConnectionEvents returns the newest events of all peers of an interface.
func (r *SqlRepo) GetInterfaceConnectionEvents(ctx context.Context, id domain.InterfaceIdentifier,
	eventType string, limit int) ([]domain.PeerConnectionEvent, error) {
	if limit <= 0 || limit > maxPeerConnectionEventsPerPeer {
		limit = 30
	}

	peerIds := r.db.WithContext(ctx).Model(&domain.Peer{}).Select("identifier").
		Where("interface_identifier = ?", id)

	tx := r.db.WithContext(ctx).Where("peer_id IN (?)", peerIds)
	if eventType != "" {
		tx = tx.Where("event_type = ?", eventType)
	}

	var events []domain.PeerConnectionEvent
	err := tx.Order("id desc").Limit(limit).Find(&events).Error
	return events, err
}