package backend

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/h44z/wg-portal/internal/app"
	"github.com/h44z/wg-portal/internal/app/audit"
	"github.com/h44z/wg-portal/internal/domain"
)

type GroupServiceRepository interface {
	GetAllGroups(ctx context.Context) ([]domain.Group, error)
	GetGroup(ctx context.Context, name string) (*domain.Group, error)
	CreateGroup(ctx context.Context, group *domain.Group) (*domain.Group, error)
	UpdateGroup(ctx context.Context, currentName string, group *domain.Group) (*domain.Group, error)
	DeleteGroup(ctx context.Context, name string) error
}

type GroupServiceEventBus interface {
	Publish(topic string, args ...any)
}

type GroupService struct {
	bus    GroupServiceEventBus
	groups GroupServiceRepository
}

func NewGroupService(groups GroupServiceRepository, bus ...GroupServiceEventBus) *GroupService {
	s := &GroupService{groups: groups}
	if len(bus) > 0 {
		s.bus = bus[0]
	}
	return s
}

func (s GroupService) GetAllGroups(ctx context.Context) ([]domain.Group, error) {
	return s.groups.GetAllGroups(ctx)
}

func (s GroupService) GetGroup(ctx context.Context, name string) (*domain.Group, error) {
	return s.groups.GetGroup(ctx, name)
}

func (s GroupService) CreateGroup(ctx context.Context, group *domain.Group) (*domain.Group, error) {
	group.Sanitize()
	if err := group.Validate(); err != nil {
		return nil, err
	}

	created, err := s.groups.CreateGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	slog.Info("group created", "group", created.Name)
	s.publishGroupEvent(ctx, "create", "", *created)
	return created, nil
}

func (s GroupService) UpdateGroup(ctx context.Context, currentName string, group *domain.Group) (*domain.Group, error) {
	group.Sanitize()
	if err := group.Validate(); err != nil {
		return nil, err
	}

	updated, err := s.groups.UpdateGroup(ctx, currentName, group)
	if err != nil {
		return nil, err
	}

	slog.Info("group updated", "group", updated.Name, "previous_name", currentName)
	s.publishGroupEvent(ctx, "update", currentName, *updated)
	return updated, nil
}

func (s GroupService) DeleteGroup(ctx context.Context, name string) error {
	if err := s.groups.DeleteGroup(ctx, name); err != nil {
		return err
	}

	slog.Info("group deleted", "group", name)
	s.publishGroupEvent(ctx, "delete", name, domain.Group{Name: name})
	return nil
}

func (s GroupService) publishGroupEvent(ctx context.Context, action, previousName string, group domain.Group) {
	if s.bus == nil {
		return
	}

	s.bus.Publish(app.TopicAuditGroupChanged, domain.AuditEventWrapper[audit.GroupEvent]{
		Ctx: ctx,
		Event: audit.GroupEvent{
			Group:        group,
			PreviousName: previousName,
			Action:       action,
		},
	})
}

// ValidatePeerGroup ensures that a peer's group is either empty or refers to an existing group.
func (s GroupService) ValidatePeerGroup(ctx context.Context, name string) error {
	if name == "" {
		return nil
	}
	if _, err := s.groups.GetGroup(ctx, name); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("group %q does not exist: %w", name, domain.ErrInvalidData)
		}
		return err
	}
	return nil
}
