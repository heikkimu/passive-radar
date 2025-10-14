package recorder

import (
	"client/mocks"
	"errors"
	"testing"
	"time"
)

func TestAudioRecorder_Record_WithValidThreshold(t *testing.T) {
	// Arrange
	chunkSize := 1000
	mockStream := mocks.NewMockAudioStream(chunkSize)
	mockStream.SetMaxReads(5) // Limit reads to avoid infinite loop in test
	mockPublisher := mocks.NewMockPublisher()

	recorder := NewTestableAudioRecorder(
		44100,
		chunkSize,
		mocks.CreateMockStreamFactory(mockStream),
	)

	// Act - run in goroutine with timeout to avoid hanging
	done := make(chan error, 1)
	go func() {
		done <- recorder.Record(-80, mockPublisher)
	}()

	select {
	case err := <-done:
		// Assert
		if err == nil {
			t.Error("Expected error when max reads exceeded, got nil")
		}
	case <-time.After(1 * time.Second):
		t.Error("Test timed out")
	}
}

func TestAudioRecorder_Record_WithInvalidThreshold(t *testing.T) {
	tests := []struct {
		name      string
		threshold int
		wantError bool
	}{
		{"positive threshold", 10, true},
		{"zero threshold", 0, true},
		{"too negative threshold", -101, true},
		{"valid negative threshold", -80, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			chunkSize := 1000
			mockStream := mocks.NewMockAudioStream(chunkSize)
			mockStream.SetMaxReads(1)
			mockPublisher := mocks.NewMockPublisher()

			recorder := NewTestableAudioRecorder(
				44100,
				chunkSize,
				mocks.CreateMockStreamFactory(mockStream),
			)

			// Act
			err := recorder.Record(tt.threshold, mockPublisher)

			// Assert
			if tt.wantError && err == nil {
				t.Errorf("Expected error for threshold %d, got nil", tt.threshold)
			}
			if !tt.wantError && err != nil && !contains(err.Error(), "max reads exceeded") {
				t.Errorf("Expected no validation error for threshold %d, got %v", tt.threshold, err)
			}
		})
	}
}

func TestAudioRecorder_Record_WithStreamErrors(t *testing.T) {
	tests := []struct {
		name        string
		setupStream func(*mocks.MockAudioStream)
		expectError string
	}{
		{
			name: "stream creation error",
			setupStream: func(stream *mocks.MockAudioStream) {
				// This test uses a factory that returns an error
			},
			expectError: "failed to create audio stream",
		},
		{
			name: "stream start error",
			setupStream: func(stream *mocks.MockAudioStream) {
				stream.SetErrors(nil, errors.New("start failed"), nil, nil)
			},
			expectError: "failed to start audio stream",
		},
		{
			name: "stream read error",
			setupStream: func(stream *mocks.MockAudioStream) {
				stream.SetErrors(errors.New("read failed"), nil, nil, nil)
			},
			expectError: "failed to read from audio stream",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			chunkSize := 1000
			mockPublisher := mocks.NewMockPublisher()

			var recorder *AudioRecorder
			if tt.name == "stream creation error" {
				recorder = NewTestableAudioRecorder(
					44100,
					chunkSize,
					mocks.CreateMockStreamFactoryWithError(errors.New("creation failed")),
				)
			} else {
				mockStream := mocks.NewMockAudioStream(chunkSize)
				tt.setupStream(mockStream)
				recorder = NewTestableAudioRecorder(
					44100,
					chunkSize,
					mocks.CreateMockStreamFactory(mockStream),
				)
			}

			// Act
			err := recorder.Record(-80, mockPublisher)

			// Assert
			if err == nil {
				t.Errorf("Expected error containing '%s', got nil", tt.expectError)
			} else if !contains(err.Error(), tt.expectError) {
				t.Errorf("Expected error containing '%s', got '%s'", tt.expectError, err.Error())
			}
		})
	}
}

func TestAudioRecorder_Record_WithLoudAudio(t *testing.T) {
	// Arrange
	chunkSize := 1000
	amplitude := float32(0.5) // Should trigger threshold
	mockStream := mocks.NewMockLoudAudioStream(chunkSize, amplitude)
	mockStream.SetMaxReads(3) // Read a few chunks
	mockPublisher := mocks.NewMockPublisher()

	recorder := NewTestableAudioRecorder(
		44100,
		chunkSize,
		mocks.CreateMockStreamFactory(mockStream),
	)

	// Act
	recorder.Record(-80, mockPublisher) // This will error when max reads exceeded

	// Assert
	if mockPublisher.GetPublishedCount() == 0 {
		t.Error("Expected loud audio to trigger publishing, but no samples were published")
	}

	lastSamples := mockPublisher.GetLastPublishedSamples()
	if lastSamples == nil {
		t.Error("Expected published samples, got nil")
	}

	if len(lastSamples) != chunkSize {
		t.Errorf("Expected %d samples, got %d", chunkSize, len(lastSamples))
	}
}

func TestAudioRecorder_Record_WithQuietAudio(t *testing.T) {
	// Arrange
	chunkSize := 1000
	mockStream := mocks.NewMockAudioStream(chunkSize)
	mockStream.SetGenerateNoise(false) // Generate silence
	mockStream.SetMaxReads(3)
	mockPublisher := mocks.NewMockPublisher()

	recorder := NewTestableAudioRecorder(
		44100,
		chunkSize,
		mocks.CreateMockStreamFactory(mockStream),
	)

	// Act
	recorder.Record(-80, mockPublisher) // This will error when max reads exceeded

	// Assert - quiet audio should not trigger publishing
	if mockPublisher.GetPublishedCount() > 0 {
		t.Errorf("Expected quiet audio not to trigger publishing, but %d samples were published",
			mockPublisher.GetPublishedCount())
	}
}

func TestAudioRecorder_Record_WithPublisherError(t *testing.T) {
	// Arrange
	chunkSize := 1000
	amplitude := float32(0.5) // Should trigger threshold
	mockStream := mocks.NewMockLoudAudioStream(chunkSize, amplitude)
	mockStream.SetMaxReads(2)
	mockPublisher := mocks.NewMockPublisher()
	mockPublisher.SetPublishError(errors.New("publish failed"))

	recorder := NewTestableAudioRecorder(
		44100,
		chunkSize,
		mocks.CreateMockStreamFactory(mockStream),
	)

	// Act - should not fail even if publisher fails (it just logs)
	err := recorder.Record(-80, mockPublisher)

	// Assert - should still fail due to max reads, not publisher error
	if err == nil {
		t.Error("Expected error when max reads exceeded")
	}
	if !contains(err.Error(), "max reads exceeded") {
		t.Errorf("Expected 'max reads exceeded' error, got %v", err)
	}
}

func TestCalcRMS(t *testing.T) {
	tests := []struct {
		name      string
		samples   []float32
		expected  float64
		tolerance float64
	}{
		{
			name:      "silence",
			samples:   []float32{0, 0, 0, 0},
			expected:  0.0,
			tolerance: 1e-10,
		},
		{
			name:      "constant positive",
			samples:   []float32{1, 1, 1, 1},
			expected:  1.0,
			tolerance: 1e-10,
		},
		{
			name:      "constant negative",
			samples:   []float32{-1, -1, -1, -1},
			expected:  1.0,
			tolerance: 1e-10,
		},
		{
			name:      "mixed values",
			samples:   []float32{1, -1, 2, -2},
			expected:  1.5811388300841898, // sqrt((1+1+4+4)/4) = sqrt(2.5)
			tolerance: 1e-10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			result := CalcRMS(tt.samples)

			// Assert
			if abs(result-tt.expected) > tt.tolerance {
				t.Errorf("Expected RMS %f, got %f", tt.expected, result)
			}
		})
	}
}

// Helper functions
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr ||
		len(s) > len(substr) && s[len(s)-len(substr):] == substr ||
		findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
