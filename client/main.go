package main

import (
	"client/rabbitmq"
	"client/recorder"
	"log"

	"github.com/joho/godotenv"
)

type Env struct {
	RMQ_CONNECTION_STRING string
	LOCATION              string
}

func main() {
	// Load environment variables from .env file
	env := loadEnv()
	conn, channel := rabbitmq.InitializeRabbitmq(env.RMQ_CONNECTION_STRING)
	defer conn.Close()
	defer channel.Close()

	// Start recorder (this will block)
	audioRecorder := recorder.NewAudioRecorder()
	publisher := recorder.NewFuncPublisher(func(samples []float32, location string) {
		rabbitmq.PublishMessage(channel, samples, env.LOCATION)
	})

	if err := audioRecorder.Record(-86, publisher); err != nil {
		log.Fatal("Recording failed:", err)
	}
}

func loadEnv() Env {
	env, err := godotenv.Read()
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	return Env{
		RMQ_CONNECTION_STRING: env["RMQ_CONNECTION_STRING"],
		LOCATION:              env["LOCATION"],
	}
}
