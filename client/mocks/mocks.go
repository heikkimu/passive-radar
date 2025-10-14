package mocks

import (
	"client/interfaces"
	"errors"
	"math"
	"math/rand"
)

// MockAudioStream for testing
type MockAudioStream struct {
	input         []float32
	readError     error
	startError    error
	stopError     error
	closeError    error
	readCount     int
	maxReads      int
	generateNoise bool
}

func NewMockAudioStream(chunkSize int) *MockAudioStream {
	return &MockAudioStream{
		input:         make([]float32, chunkSize),
		maxReads:      10, // Default to 10 reads before stopping
		generateNoise: true,
	}
}

func (m *MockAudioStream) SetErrors(readErr, startErr, stopErr, closeErr error) {
	m.readError = readErr
	m.startError = startErr
	m.stopError = stopErr
	m.closeError = closeErr
}

func (m *MockAudioStream) SetMaxReads(maxReads int) {
	m.maxReads = maxReads
}

func (m *MockAudioStream) SetGenerateNoise(generate bool) {
	m.generateNoise = generate
}

func (m *MockAudioStream) Read() error {
	if m.readError != nil {
		return m.readError
	}

	m.readCount++
	if m.readCount > m.maxReads {
		return errors.New("max reads exceeded")
	}

	// Generate mock audio data
	if m.generateNoise {
		// Generate some random noise
		for i := range m.input {
			m.input[i] = (rand.Float32() - 0.5) * 0.1 // Low amplitude noise
		}
	} else {
		// Generate silence
		for i := range m.input {
			m.input[i] = 0.0
		}
	}

	return nil
}

func (m *MockAudioStream) Start() error {
	return m.startError
}

func (m *MockAudioStream) Stop() error {
	return m.stopError
}

func (m *MockAudioStream) Close() error {
	return m.closeError
}

func (m *MockAudioStream) GetInput() []float32 {
	return m.input
}

// MockPublisher for testing
type MockPublisher struct {
	PublishedSamples [][]float32
	PublishError     error
	PublishCount     int
}

func NewMockPublisher() *MockPublisher {
	return &MockPublisher{
		PublishedSamples: make([][]float32, 0),
	}
}

func (m *MockPublisher) SetPublishError(err error) {
	m.PublishError = err
}

func (m *MockPublisher) Publish(samples []float32) error {
	if m.PublishError != nil {
		return m.PublishError
	}

	// Make a copy of the samples to avoid reference issues
	samplesCopy := make([]float32, len(samples))
	copy(samplesCopy, samples)
	m.PublishedSamples = append(m.PublishedSamples, samplesCopy)
	m.PublishCount++

	return nil
}

func (m *MockPublisher) GetPublishedCount() int {
	return m.PublishCount
}

func (m *MockPublisher) GetLastPublishedSamples() []float32 {
	if len(m.PublishedSamples) == 0 {
		return nil
	}
	return m.PublishedSamples[len(m.PublishedSamples)-1]
}

// MockLoudAudioStream generates loud audio to trigger threshold
type MockLoudAudioStream struct {
	*MockAudioStream
	amplitude float32
}

func NewMockLoudAudioStream(chunkSize int, amplitude float32) *MockLoudAudioStream {
	return &MockLoudAudioStream{
		MockAudioStream: NewMockAudioStream(chunkSize),
		amplitude:       amplitude,
	}
}

func (m *MockLoudAudioStream) Read() error {
	if m.readError != nil {
		return m.readError
	}

	m.readCount++
	if m.readCount > m.maxReads {
		return errors.New("max reads exceeded")
	}

	// Generate loud sine wave
	frequency := 1000.0 // 1kHz tone
	sampleRate := 44100.0

	for i := range m.input {
		t := float64(m.readCount*len(m.input)+i) / sampleRate
		m.input[i] = m.amplitude * float32(math.Sin(2*math.Pi*frequency*t))
	}

	return nil
}

// Helper function to create a stream factory for testing
func CreateMockStreamFactory(stream interfaces.AudioStream) func() (interfaces.AudioStream, error) {
	return func() (interfaces.AudioStream, error) {
		return stream, nil
	}
}

func CreateMockStreamFactoryWithError(err error) func() (interfaces.AudioStream, error) {
	return func() (interfaces.AudioStream, error) {
		return nil, err
	}
}
