package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// AudioMessage represents the JSON structure for audio data
type AudioMessage struct {
	Samples    []float32 `json:"samples"`
	Location   string    `json:"location"`
	Timestamp  int64     `json:"timestamp"`
	SampleRate int       `json:"sample_rate"`
}

func InitializeRabbitmq(rmqConnectionString string) (*amqp.Connection, *amqp.Channel) {
	conn, err := amqp.Dial(rmqConnectionString)
	failOnError(err, "Failed to connect to RabbitMQ")

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	ensureExchange(ch, "ingester")
	return conn, ch
}

func ensureExchange(ch *amqp.Channel, exchangeName string) {
	err := ch.ExchangeDeclare(
		exchangeName, // name
		"topic",      // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	failOnError(err, "Failed to declare exchange")
}

// PublishMessage sends audio samples as JSON to RabbitMQ
func PublishMessage(ch *amqp.Channel, location string, samples []float32) {
	fmt.Printf("Publishing audio samples, length: %d\n", len(samples))

	// Create clean JSON message
	msg := AudioMessage{
		Samples:    samples,
		Location:   location, // You can make this configurable
		Timestamp:  time.Now().UnixMilli(),
		SampleRate: 44100,
	}

	body, err := json.Marshal(msg)
	failOnError(err, "Failed to marshal audio message to JSON")

	err = ch.Publish("ingester", "audio", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
	failOnError(err, "Failed to publish audio message")
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

// Legacy helper function - can be removed if not needed elsewhere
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
