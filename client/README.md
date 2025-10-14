# Audio Recording System

A clean, testable audio recording system built with Go that captures audio samples and publishes them via RabbitMQ.

## Architecture

### Components

- **Audio Recorder** (`recorder/recorder.go`) - Core audio recording with dependency injection
- **Interfaces** (`interfaces/interfaces.go`) - Clean contracts for testability  
- **Mocks** (`mocks/mocks.go`) - Test doubles for unit testing
- **File Writer** (`file_writer/write.go`) - WAV file generation
- **RabbitMQ Integration** (`rabbitmq/`) - Message publishing and consuming

### Key Features

- **Testable Design**: Dependency injection with interfaces
- **Audio Processing**: Real-time audio capture with volume threshold detection
- **Message Queue**: RabbitMQ integration for scalable audio processing
- **File Output**: WAV file generation for audio samples
- **Clean Architecture**: Modular, maintainable codebase

## Usage

### Production

```go
// Create audio recorder
audioRecorder := recorder.NewAudioRecorder()

// Create publisher for handling audio samples
publisher := recorder.NewFuncPublisher(func(samples []float32) {
    // Process your audio samples here
    fmt.Printf("Received %d audio samples\n", len(samples))
})

// Start recording (blocks until stopped)
defer portaudio.Terminate()
if err := audioRecorder.Record(-85, publisher); err != nil {
    log.Fatal("Recording failed:", err)
}
```

### Testing

```go
func TestAudioProcessing(t *testing.T) {
    // Create mock dependencies
    mockStream := mocks.NewMockAudioStream(1000)
    mockPublisher := mocks.NewMockPublisher()
    
    // Create testable recorder
    recorder := recorder.NewTestableAudioRecorder(
        44100, 1000, 
        mocks.CreateMockStreamFactory(mockStream))
    
    // Test recording
    err := recorder.Record(-80, mockPublisher)
    
    // Verify results
    assert.True(t, mockPublisher.GetPublishedCount() > 0)
}
```

## Configuration

- **Sample Rate**: 44.1 kHz (configurable)
- **Chunk Size**: 100ms audio chunks (4410 samples)
- **Threshold**: Volume threshold in dB (-100 to 0)
- **Audio Format**: 32-bit float PCM, mono

## Running

### Prerequisites

```bash
# Install Go dependencies
go mod tidy

# Start RabbitMQ (if using message queue features)
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management
```

### Start Application

```bash
# Run the audio recording system
go run .

# Run tests
go test ./...

# Run with coverage
go test ./... -cover
```

## Development

### Adding New Features

1. Define interfaces in `interfaces/`
2. Implement production code in respective packages
3. Create mocks in `mocks/` for testing
4. Write comprehensive unit tests
5. Add integration tests as needed

### Best Practices

- Use dependency injection for testability
- Keep interfaces small and focused
- Write tests first for new features
- Handle errors gracefully
- Use meaningful variable names

## Audio Pipeline

```
Audio Input → Volume Detection → Threshold Check → Publish → RabbitMQ → File Writer → WAV Files
```

1. **Audio Capture**: PortAudio captures audio from default input device
2. **Processing**: Calculate RMS volume and convert to decibels
3. **Filtering**: Only publish samples above volume threshold
4. **Publishing**: Send audio data through RabbitMQ
5. **Storage**: Consumer writes audio samples to WAV files

## Project Structure

```
client/
├── main.go                    # Application entry point
├── integration_test.go        # Integration tests
├── interfaces/
│   └── interfaces.go          # Interface definitions
├── recorder/
│   ├── recorder.go           # Audio recording implementation
│   └── testable_recorder_test.go  # Unit tests
├── mocks/
│   └── mocks.go              # Test mocks
├── file_writer/
│   └── write.go              # WAV file generation
└── rabbitmq/
    └── ...                   # Message queue integration
```

This architecture provides a clean, maintainable, and thoroughly tested audio recording system.