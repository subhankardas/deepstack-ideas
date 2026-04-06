package event

import (
	"log/slog"

	cnst "github.com/subhankardas/deepstack-ideas/foodflix/internal/constants"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
	"github.com/subhankardas/deepstack-ideas/foodflix/pkg/util"
)

// MenuEventPublisher is responsible for publishing menu-related events.
type MenuEventPublisher struct {
	broker domain.MessageBroker
}

// NewMenuEventPublisher creates a new event publisher for menu items.
func NewMenuEventPublisher(broker domain.MessageBroker) *MenuEventPublisher {
	return &MenuEventPublisher{broker: broker}
}

// PublishMenuItemCreated publishes an event for a newly created menu item.
func (p *MenuEventPublisher) PublishMenuItemCreated(item *domain.MenuItem) {
	message, err := util.MenuItemToEvent(cnst.MenuItemCreate, item, item.ID)
	if err != nil {
		slog.Error("Failed to marshal menu item for create event", "error", err, "menu_item_id", item.ID)
		return
	}
	if err := p.broker.Publish(cnst.MenuEventsTopic, message); err != nil {
		slog.Error("Failed to publish menu create event", "error", err, "menu_item_id", item.ID)
	} else {
		slog.Info("Successfully published menu create event", "menu_item_id", item.ID)
	}
}

// PublishMenuItemUpdated publishes an event for an updated menu item.
func (p *MenuEventPublisher) PublishMenuItemUpdated(item *domain.MenuItem) {
	message, err := util.MenuItemToEvent(cnst.MenuItemUpdate, item, item.ID)
	if err != nil {
		slog.Error("Failed to marshal menu item for update event", "error", err, "menu_item_id", item.ID)
		return
	}
	if err := p.broker.Publish(cnst.MenuEventsTopic, message); err != nil {
		slog.Error("Failed to publish menu update event", "error", err, "menu_item_id", item.ID)
	} else {
		slog.Info("Successfully published menu update event", "menu_item_id", item.ID)
	}
}

// PublishMenuItemDeleted publishes an event for a deleted menu item.
func (p *MenuEventPublisher) PublishMenuItemDeleted(id string) {
	message, err := util.MenuItemToEvent(cnst.MenuItemDelete, nil, id)
	if err != nil {
		slog.Error("Failed to marshal menu item for delete event", "error", err, "menu_item_id", id)
		return
	}
	if err := p.broker.Publish(cnst.MenuEventsTopic, message); err != nil {
		slog.Error("Failed to publish menu delete event", "error", err, "menu_item_id", id)
	} else {
		slog.Info("Successfully published menu delete event", "menu_item_id", id)
	}
}
