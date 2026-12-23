package domain

import (
	"errors"
	"strings"
)

const MaxGroupNameLength = 64
const MaxGroupDescriptionLength = 255

type Group struct {
	BaseModel

	Name        string `gorm:"primaryKey;column:name;size:64"`
	Description string `gorm:"size:255"`
	PeerCount   int    `gorm:"-"`
}

func (g *Group) Sanitize() {
	g.Name = strings.TrimSpace(g.Name)
	g.Description = strings.TrimSpace(g.Description)
}

func (g *Group) Validate() error {
	if g.Name == "" {
		return errors.Join(errors.New("group name is required"), ErrInvalidData)
	}
	if len(g.Name) > MaxGroupNameLength {
		return errors.Join(errors.New("group name is too long"), ErrInvalidData)
	}
	if strings.ContainsAny(g.Name, "\r\n\t") {
		return errors.Join(errors.New("group name contains invalid characters"), ErrInvalidData)
	}
	if len(g.Description) > MaxGroupDescriptionLength {
		return errors.Join(errors.New("group description is too long"), ErrInvalidData)
	}
	return nil
}
