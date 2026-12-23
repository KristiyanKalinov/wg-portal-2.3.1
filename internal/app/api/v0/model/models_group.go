package model

import (
	"github.com/h44z/wg-portal/internal/domain"
)

type Group struct {
	Name        string `json:"Name" example:"sales"` // the name of the group
	Description string `json:"Description"`          // an optional description of the group
	PeerCount   int    `json:"PeerCount"`            // the number of peers assigned to the group
}

func NewGroup(src *domain.Group) *Group {
	return &Group{
		Name:        src.Name,
		Description: src.Description,
		PeerCount:   src.PeerCount,
	}
}

func NewGroups(src []domain.Group) []Group {
	results := make([]Group, len(src))
	for i := range src {
		results[i] = *NewGroup(&src[i])
	}

	return results
}

func NewDomainGroup(src *Group) *domain.Group {
	return &domain.Group{
		Name:        src.Name,
		Description: src.Description,
	}
}
