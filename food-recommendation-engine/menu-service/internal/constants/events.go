package constants

// EventType is a custom type for our event types.
type EventType string

const (
	MenuEventsTopic = "menu-events"

	// Event types for menu items
	MenuItemCreate EventType = "menu-item-create"
	MenuItemUpdate EventType = "menu-item-update"
	MenuItemDelete EventType = "menu-item-delete"
)
