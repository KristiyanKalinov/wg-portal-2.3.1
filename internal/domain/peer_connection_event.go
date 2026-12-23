package domain

import "time"

const (
	PeerEventConnect        = "connect"
	PeerEventDisconnect     = "disconnect"
	PeerEventEndpointChange = "endpoint_change"

	PeerDisconnectReasonTimeout           = "timeout"
	PeerDisconnectReasonEndpointRoam      = "endpoint_roaming"
	PeerDisconnectReasonRapidEndpoint     = "rapid_endpoint_switch"
	PeerDisconnectReasonDuplicateEndpoint = "duplicate_endpoint"
	PeerDisconnectReasonMassDisconnect    = "mass_disconnect"
	PeerDisconnectReasonAdminDisabled     = "admin_disabled"
	PeerDisconnectReasonPingTimeout       = "ping_timeout"
	PeerDisconnectReasonUnknown           = "unknown"
)

type PeerConnectionEvent struct {
	ID               uint           `gorm:"primaryKey" json:"ID"`
	PeerID           PeerIdentifier `gorm:"column:peer_id;index" json:"PeerId"`
	EventType        string         `gorm:"column:event_type;index" json:"EventType"`
	Reason           string         `gorm:"column:reason;index" json:"Reason"`
	Endpoint         string         `gorm:"column:endpoint" json:"Endpoint"`
	PreviousEndpoint string         `gorm:"column:previous_endpoint" json:"PreviousEndpoint"`
	Details          string         `gorm:"column:details" json:"Details"`
	OccurredAt       time.Time      `gorm:"column:occurred_at;index" json:"OccurredAt"`
	DurationSec      int64          `gorm:"column:duration_sec" json:"DurationSec"`
}

func NewPeerConnectionEvent(status PeerStatus) PeerConnectionEvent {
	return NewPeerConnectionEventWithReason(status, "", "", "")
}

func NewPeerConnectionEventWithReason(status PeerStatus, reason, previousEndpoint, details string) PeerConnectionEvent {
	now := time.Now().UTC()
	if !status.UpdatedAt.IsZero() {
		now = status.UpdatedAt
	}

	eventType := PeerEventDisconnect
	if status.IsConnected {
		eventType = PeerEventConnect
	}

	var durationSec int64
	if !status.IsConnected && status.LastSessionStart != nil && !status.LastSessionStart.IsZero() {
		diff := now.Sub(*status.LastSessionStart)
		if diff > 0 {
			durationSec = int64(diff.Seconds())
		}
	}

	return PeerConnectionEvent{
		PeerID:           status.PeerId,
		EventType:        eventType,
		Reason:           reason,
		Endpoint:         status.Endpoint,
		PreviousEndpoint: previousEndpoint,
		Details:          details,
		OccurredAt:       now,
		DurationSec:      durationSec,
	}
}

func NewPeerEndpointChangeEvent(peerID PeerIdentifier, previousEndpoint, newEndpoint string, at time.Time, reason, details string) PeerConnectionEvent {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	if reason == "" {
		reason = PeerDisconnectReasonEndpointRoam
	}
	return PeerConnectionEvent{
		PeerID:           peerID,
		EventType:        PeerEventEndpointChange,
		Reason:           reason,
		Endpoint:         newEndpoint,
		PreviousEndpoint: previousEndpoint,
		Details:          details,
		OccurredAt:       at,
	}
}

func PeerDisconnectReasonLabel(reason string) string {
	switch reason {
	case PeerDisconnectReasonTimeout:
		return "Timeout"
	case PeerDisconnectReasonEndpointRoam:
		return "Roaming"
	case PeerDisconnectReasonRapidEndpoint:
		return "Rapid endpoint switch"
	case PeerDisconnectReasonDuplicateEndpoint:
		return "Duplicate endpoint/key"
	case PeerDisconnectReasonMassDisconnect:
		return "Mass disconnect"
	case PeerDisconnectReasonAdminDisabled:
		return "Disabled by admin"
	case PeerDisconnectReasonPingTimeout:
		return "Ping timeout"
	default:
		return "Unknown"
	}
}
