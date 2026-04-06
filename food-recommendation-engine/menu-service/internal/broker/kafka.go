package broker

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
)

// kafkaProducer is a Kafka-based implementation of the MessageBroker interface.
type kafkaProducer struct {
	writer *kafka.Writer
}

// NewKafkaProducer creates a new Kafka producer.
func NewKafkaProducer(brokerAddress string) domain.MessageBroker {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokerAddress),
		Balancer: &kafka.LeastBytes{},
	}
	return &kafkaProducer{writer: writer}
}

// Publish sends a message to a Kafka topic.
func (p *kafkaProducer) Publish(topic string, message []byte) error {
	return p.writer.WriteMessages(context.Background(),
		kafka.Message{
			Topic: topic,
			Value: message,
		},
	)
}
