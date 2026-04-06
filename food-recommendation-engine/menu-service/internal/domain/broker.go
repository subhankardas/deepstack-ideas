package domain

// MessageBroker defines the interface for a message broker.
type MessageBroker interface {
	Publish(topic string, message []byte) error
}
