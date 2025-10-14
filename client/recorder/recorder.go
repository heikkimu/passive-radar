package recorder

import (
	"client/interfaces"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/gordonklaus/portaudio"
)

// Audio settings
const (
	DefaultSampleRate    = 44100 // Hz
	DefaultChunkDuration = 100 * time.Millisecond
	DefaultChunkSize     = int(DefaultSampleRate * DefaultChunkDuration / time.Second)
)

// ==================== AUDIO STREAM IMPLEMENTATION ====================

// PortAudioStream wraps portaudio.Stream to implement AudioStream interface
type PortAudioStream struct {
	stream *portaudio.Stream
	input  []float32
}

func (p *PortAudioStream) Read() error {
	return p.stream.Read()
}

func (p *PortAudioStream) Start() error {
	return p.stream.Start()
}

func (p *PortAudioStream) Stop() error {
	return p.stream.Stop()
}

func (p *PortAudioStream) Close() error {
	return p.stream.Close()
}

func (p *PortAudioStream) GetInput() []float32 {
	return p.input
}

// ==================== AUDIO RECORDER ====================

// AudioRecorder handles audio recording with configurable dependencies
type AudioRecorder struct {
	sampleRate    int
	chunkSize     int
	streamFactory func() (interfaces.AudioStream, error)
	initPortAudio bool
}

// NewAudioRecorder creates a new AudioRecorder with default PortAudio settings
func NewAudioRecorder() *AudioRecorder {
	return &AudioRecorder{
		sampleRate:    DefaultSampleRate,
		chunkSize:     DefaultChunkSize,
		initPortAudio: true,
		streamFactory: createDefaultStreamFactory(DefaultSampleRate, DefaultChunkSize),
	}
}

// NewTestableAudioRecorder creates a new AudioRecorder with injectable dependencies for testing
func NewTestableAudioRecorder(sampleRate, chunkSize int, streamFactory func() (interfaces.AudioStream, error)) *AudioRecorder {
	return &AudioRecorder{
		sampleRate:    sampleRate,
		chunkSize:     chunkSize,
		streamFactory: streamFactory,
		initPortAudio: false, // Tests don't need PortAudio initialization
	}
}

// createDefaultStreamFactory creates the default PortAudio stream factory
func createDefaultStreamFactory(sampleRate, chunkSize int) func() (interfaces.AudioStream, error) {
	return func() (interfaces.AudioStream, error) {
		input := make([]float32, chunkSize)
		stream, err := portaudio.OpenDefaultStream(1, 0, float64(sampleRate), chunkSize, input)
		if err != nil {
			return nil, err
		}
		return &PortAudioStream{stream: stream, input: input}, nil
	}
}

// Record starts audio recording and publishes samples above the threshold
func (r *AudioRecorder) Record(audioThreshold int, publisher interfaces.Publisher) error {
	if err := r.validateThreshold(audioThreshold); err != nil {
		return err
	}

	if err := r.initializeAudio(); err != nil {
		return err
	}

	stream, err := r.createStream()
	if err != nil {
		return err
	}
	defer stream.Close()

	if err := r.startStream(stream); err != nil {
		return err
	}
	defer stream.Stop()

	return r.recordLoop(stream, audioThreshold, publisher)
}

// validateThreshold checks if the audio threshold is valid
func (r *AudioRecorder) validateThreshold(threshold int) error {
	if threshold >= 0 || threshold < -100 {
		return fmt.Errorf("threshold must be a negative integer between 0 and -100")
	}
	return nil
}

// initializeAudio initializes PortAudio if needed
func (r *AudioRecorder) initializeAudio() error {
	if r.initPortAudio {
		portaudio.Initialize()
		// Note: defer portaudio.Terminate() should be called by the caller
	}
	return nil
}

// createStream creates and returns an audio stream
func (r *AudioRecorder) createStream() (interfaces.AudioStream, error) {
	stream, err := r.streamFactory()
	if err != nil {
		return nil, fmt.Errorf("failed to create audio stream: %w", err)
	}
	return stream, nil
}

// startStream starts the audio stream
func (r *AudioRecorder) startStream(stream interfaces.AudioStream) error {
	if err := stream.Start(); err != nil {
		return fmt.Errorf("failed to start audio stream: %w", err)
	}
	return nil
}

// recordLoop is the main recording loop
func (r *AudioRecorder) recordLoop(stream interfaces.AudioStream, threshold int, publisher interfaces.Publisher) error {
	fmt.Println("Recording... (Ctrl+C to stop)")

	for {
		if err := stream.Read(); err != nil {
			return fmt.Errorf("failed to read from audio stream: %w", err)
		}

		input := stream.GetInput()
		if r.shouldPublish(input, threshold) {
			if err := publisher.Publish(input); err != nil {
				log.Printf("Failed to publish audio: %v", err)
			}
		}
	}
}

// shouldPublish determines if audio should be published based on volume threshold
func (r *AudioRecorder) shouldPublish(samples []float32, threshold int) bool {
	rms := CalcRMS(samples)
	db := 20 * math.Log10(rms+1e-9)

	if int(db) > threshold {
		fmt.Printf("Loud sound detected: %.2f dB\n", db)
		return true
	} else {
		fmt.Printf("Silence (%.2f dB)\n", db)
		return false
	}
}

// ==================== PUBLISHER WRAPPER ====================

// FuncPublisher wraps a function to implement the Publisher interface
type FuncPublisher struct {
	publishFunc func([]float32, string)
}

func (f *FuncPublisher) Publish(samples []float32) error {
	f.publishFunc(samples, "")
	return nil
}

// NewFuncPublisher creates a new FuncPublisher with the given function
func NewFuncPublisher(publishFunc func([]float32, string)) *FuncPublisher {
	return &FuncPublisher{publishFunc: publishFunc}
}

// ==================== UTILITY FUNCTIONS ====================

// CalcRMS calculates the Root Mean Square of audio samples
func CalcRMS(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}

	var sum float64
	for _, s := range samples {
		sum += float64(s * s)
	}
	return math.Sqrt(sum / float64(len(samples)))
}
