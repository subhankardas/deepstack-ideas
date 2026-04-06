package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/segmentio/kafka-go"
)

func main() {
	// Define and parse command-line flags
	topicsStr := flag.String("topics", "", "Comma-separated list of Kafka topics to consume from")
	brokerAddress := flag.String("broker", "localhost:9092", "Kafka broker address")
	flag.Parse()

	if *topicsStr == "" {
		log.Fatal("Please provide at least one topic using the -topics flag")
	}

	topics := strings.Split(*topicsStr, ",")

	// Set up a new Kafka reader (consumer)
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{*brokerAddress},
		GroupID:     "menu-service-consumer-group",
		GroupTopics: topics,
		MinBytes:    10e3, // 10KB
		MaxBytes:    10e6, // 10MB
	})

	fmt.Printf("Consuming messages from topics: %s\n", *topicsStr)

	// Set up a channel to handle OS signals for graceful shutdown
	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)

	// Run the consumer in a separate goroutine
	go func() {
		for {
			m, err := r.ReadMessage(context.Background())
			if err != nil {
				log.Printf("Error reading message: %v", err)
				break
			}
			fmt.Printf("Message at topic/partition/offset %v/%v/%v: %s = %s\n", m.Topic, m.Partition, m.Offset, string(m.Key), string(m.Value))
		}
	}()

	// Wait for a signal to gracefully shutdown
	<-sigchan
	fmt.Println("\nShutting down consumer...")

	if err := r.Close(); err != nil {
		log.Fatal("Failed to close reader:", err)
	}
}
