package interfaces

// AudioStream represents an audio input stream
type AudioStream interface {
	Read() error
	Start() error
	Stop() error
	Close() error
	GetInput() []float32
}

// Publisher handles publishing audio samples
type Publisher interface {
	Publish(samples []float32) error
}

// AudioRecorder defines the contract for audio recording
type AudioRecorder interface {
	Record(audioThreshold int, publisher Publisher) error
}

// MessageConsumer handles consuming messages
type MessageConsumer interface {
	StartConsuming(queueName string, handler func([]byte)) error
}

// FileWriter handles writing audio samples to files
type FileWriter interface {
	WriteToFile(samples []float32) error
}
