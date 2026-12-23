package adapters

import (
	"context"

	"github.com/h44z/wg-portal/internal/domain"
)

const maxPeerConnectionEventsPerPeer = 200

// SavePeerConnectionEvent stores an event and prunes old events of the same peer.
func (r *SqlRepo) SavePeerConnectionEvent(ctx context.Context, ev domain.PeerConnectionEvent) error {
	if err := r.db.WithContext(ctx).Create(&ev).Error; err != nil {
		return err
	}

	// find the first event beyond the retention limit and delete it and everything older
	var old []domain.PeerConnectionEvent
	err := r.db.WithContext(ctx).
		Where("peer_id = ?", ev.PeerID).
		Order("id desc").
		Offset(maxPeerConnectionEventsPerPeer).
		Limit(1).
		Find(&old).Error
	if err != nil || len(old) == 0 {
		return err
	}

	return r.db.WithContext(ctx).
		Where("peer_id = ? AND id <= ?", ev.PeerID, old[0].ID).
		Delete(&domain.PeerConnectionEvent{}).Error
}

func (r *SqlRepo) ClearPeerConnectionEvents(ctx context.Context, id domain.InterfaceIdentifier) error {
	peerIds := r.db.WithContext(ctx).Model(&domain.Peer{}).Select("identifier").
		Where("interface_identifier = ?", id)

	return r.db.WithContext(ctx).Where("peer_id IN (?)", peerIds).
		Delete(&domain.PeerConnectionEvent{}).Error
}

// GetPeerConnectionEvents returns the newest events of a peer, optionally filtered by event type.
func (r *SqlRepo) GetPeerConnectionEvents(ctx context.Context, id domain.PeerIdentifier, eventType string,
	limit int) ([]domain.PeerConnectionEvent, error) {
	if limit <= 0 || limit > maxPeerConnectionEventsPerPeer {
		limit = 5
	}

	tx := r.db.WithContext(ctx).Where("peer_id = ?", id)
	if eventType != "" {
		tx = tx.Where("event_type = ?", eventType)
	}

	var events []domain.PeerConnectionEvent
	err := tx.Order("id desc").Limit(limit).Find(&events).Error
	return events, err
}