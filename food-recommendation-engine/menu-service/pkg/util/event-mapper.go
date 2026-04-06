package util

import (
	"encoding/json"

	"github.com/subhankardas/deepstack-ideas/foodflix/internal/constants"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
)

// Event represents a generic event structure for Kafka.
type Event struct {
	Type      constants.EventType `json:"type"`
	Payload   *domain.MenuItem    `json:"payload,omitempty"`
	PayloadID string              `json:"payload_id,omitempty"`
}

// MenuItemToEvent maps a MenuItem and an event type to a JSON-encoded event message.
// For delete events, the item can be nil, and only the id is used.
func MenuItemToEvent(eventType constants.EventType, item *domain.MenuItem, id string) ([]byte, error) {
	event := Event{
		Type: eventType,
	}

	if item != nil {
		event.Payload = item
	}
	if id != "" {
		event.PayloadID = id
	}

	return json.Marshal(event)
}
