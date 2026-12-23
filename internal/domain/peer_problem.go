package domain

import "time"

type PeerProblemStats struct {
	PeerID                  PeerIdentifier      `json:"PeerId"`
	DisplayName             string              `json:"DisplayName"`
	UserIdentifier          UserIdentifier      `json:"UserIdentifier"`
	InterfaceIdentifier     InterfaceIdentifier `json:"InterfaceIdentifier"`
	FlapCount               int64               `json:"FlapCount"`
	AvgSessionSeconds       int64               `json:"AvgSessionSeconds"`
	ShortSessionCount       int64               `json:"ShortSessionCount"`
	LastReason              string              `json:"LastReason"`
	MostFrequentReason      string              `json:"MostFrequentReason"`
	MostFrequentReasonCount int64               `json:"MostFrequentReasonCount"`
	ReasonCounts            map[string]int64    `json:"ReasonCounts"`
	LastDisconnectAt        *time.Time          `json:"LastDisconnectAt"`
	Score                   int64               `json:"Score"`
}
