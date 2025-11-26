package main

import (
	"client/rabbitmq"
	"client/recorder"
	"log"
	"strconv"

	"github.com/gordonklaus/portaudio"
	"github.com/joho/godotenv"
)

type Env struct {
	RMQ_CONNECTION_STRING string
	LOCATION              string
	AUDIO_THRESHOLD       int
}

func main() {
	// Load environment variables from .env file
	env := loadEnv()
	conn, channel := rabbitmq.InitializeRabbitmq(env.RMQ_CONNECTION_STRING)
	defer conn.Close()
	defer channel.Close()

	// Start recorder (this will block)
	audioRecorder := recorder.NewAudioRecorder()
	publisher := recorder.NewFuncPublisher(func(samples []float32) {
		rabbitmq.PublishMessage(channel, env.LOCATION, samples)
	})

	// Handle PortAudio termination properly
	defer portaudio.Terminate()

	if err := audioRecorder.Record(env.AUDIO_THRESHOLD, publisher); err != nil {
		log.Fatal("Recording failed:", err)
	}
}
func loadEnv() Env {
	env, err := godotenv.Read()
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	audioThreshold, err := strconv.Atoi(env["AUDIO_THRESHOLD"])
	if err != nil {
		log.Fatalf("Error parsing AUDIO_THRESHOLD: %s", err)
	}
	return Env{
		RMQ_CONNECTION_STRING: env["RMQ_CONNECTION_STRING"],
		LOCATION:              env["LOCATION"],
		AUDIO_THRESHOLD:       audioThreshold,
	}
}
