package rabbitmq

import (
	"fmt"
	"log"
	"math"

	amqp "github.com/rabbitmq/amqp091-go"
)

func InitializeRabbitmq(rmqConnectionString string) (*amqp.Connection, *amqp.Channel) {
	conn, err := amqp.Dial(rmqConnectionString)
	failOnError(err, "Failed to connect to RabbitMQ")

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")

	return conn, ch
}
func PublishMessage(ch *amqp.Channel, samples []float32, location string) {
	fmt.Printf("Publishing audio samples, length: %d, location: %s\n", len(samples), location)
	// Convert []float32 to []byte
	byteSamples := float32SliceToBytes(samples)

	// Publish directly to the queue instead of using an exchange
	err := ch.Publish("ingester", location, false, false, amqp.Publishing{
		ContentType: "application/octet-stream",
		Body:        byteSamples,
	})
	failOnError(err, "Failed to publish audio samples")
}

func ReadMessages(ch *amqp.Channel, queueName string, processMessage func([]byte)) {
	msgs, err := ch.Consume(
		queueName,   // queue
		"go-writer", // consumer
		true,        // auto-ack (changed to true for simplicity)
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)

	if err != nil {
		log.Fatalf("Failed to register consumer: %s", err)
	}

	fmt.Printf("Waiting for messages from queue '%s'...\n", queueName)
	go func() {
		for msg := range msgs {
			fmt.Printf("Received message, size: %d bytes\n", len(msg.Body))
			processMessage(msg.Body)
		}
	}()
}
func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

// Helper function to convert []float32 to []byte
func float32SliceToBytes(samples []float32) []byte {
	byteArr := make([]byte, len(samples)*4)
	for i, v := range samples {
		bits := math.Float32bits(v)
		byteArr[i*4] = byte(bits)
		byteArr[i*4+1] = byte(bits >> 8)
		byteArr[i*4+2] = byte(bits >> 16)
		byteArr[i*4+3] = byte(bits >> 24)
	}
	return byteArr
}
