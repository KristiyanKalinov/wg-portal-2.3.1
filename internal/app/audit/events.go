package audit

import "github.com/h44z/wg-portal/internal/domain"

type AuthEvent struct {
	Username string
	Error    string
}

type InterfaceEvent struct {
	Interface domain.Interface
	Action    string
}

type PeerEvent struct {
	Peer   domain.Peer
	Action string
}

type StatisticsEvent struct {
	Interface domain.InterfaceIdentifier
	Action    string
	Details   string
}

type GroupEvent struct {
	Group        domain.Group
	PreviousName string
	Action       string
}
