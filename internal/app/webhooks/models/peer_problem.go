package models

import (
	"time"

	"github.com/h44z/wg-portal/internal/domain"
)

type PeerProblem struct {
	Interface  string    `json:"Interface"`
	Reason     string    `json:"Reason"`
	Peers      []string  `json:"Peers"`
	Details    string    `json:"Details"`
	DetectedAt time.Time `json:"DetectedAt"`
}

func NewPeerProblem(
	iface domain.InterfaceIdentifier,
	reason string,
	peers []domain.PeerIdentifier,
	details string,
	detectedAt time.Time,
) PeerProblem {
	ids := make([]string, 0, len(peers))
	for _, peer := range peers {
		ids = append(ids, string(peer))
	}
	return PeerProblem{
		Interface:  string(iface),
		Reason:     reason,
		Peers:      ids,
		Details:    details,
		DetectedAt: detectedAt,
	}
}
