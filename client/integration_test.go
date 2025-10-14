package main

import (
	"client/mocks"
	"client/recorder"
	"testing"
	"time"
)

func TestAudioRecordingIntegration(t *testing.T) {
	// Test the integration between recorder and publisher
	t.Run("full recording pipeline", func(t *testing.T) {
		// Arrange
		chunkSize := 1000
		amplitude := float32(0.5) // Loud enough to trigger threshold
		mockStream := mocks.NewMockLoudAudioStream(chunkSize, amplitude)
		mockStream.SetMaxReads(3)
		mockPublisher := mocks.NewMockPublisher()

		audioRecorder := recorder.NewTestableAudioRecorder(
			44100,
			chunkSize,
			mocks.CreateMockStreamFactory(mockStream),
		)

		// Act - run with timeout
		done := make(chan error, 1)
		go func() {
			done <- audioRecorder.Record(-80, mockPublisher)
		}()

		select {
		case err := <-done:
			// Assert
			if err == nil {
				t.Error("Expected error when max reads exceeded")
			}

			// Check that samples were published
			if mockPublisher.GetPublishedCount() == 0 {
				t.Error("Expected samples to be published")
			}

			// Verify sample data integrity
			samples := mockPublisher.GetLastPublishedSamples()
			if len(samples) != chunkSize {
				t.Errorf("Expected %d samples, got %d", chunkSize, len(samples))
			}

		case <-time.After(2 * time.Second):
			t.Error("Integration test timed out")
		}
	})
}

// Benchmark tests
func BenchmarkAudioRecorder_Record(b *testing.B) {
	chunkSize := 4410 // Realistic chunk size
	mockStream := mocks.NewMockAudioStream(chunkSize)
	mockStream.SetMaxReads(1) // Single read for benchmark
	mockPublisher := mocks.NewMockPublisher()

	audioRecorder := recorder.NewTestableAudioRecorder(
		44100,
		chunkSize,
		mocks.CreateMockStreamFactory(mockStream),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mockStream = mocks.NewMockAudioStream(chunkSize)
		mockStream.SetMaxReads(1)
		audioRecorder = recorder.NewTestableAudioRecorder(
			44100,
			chunkSize,
			mocks.CreateMockStreamFactory(mockStream),
		)
		audioRecorder.Record(-80, mockPublisher)
	}
}

func BenchmarkCalcRMS(b *testing.B) {
	samples := make([]float32, 4410) // Realistic chunk size
	for i := range samples {
		samples[i] = float32(i) / float32(len(samples)) // Some test data
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder.CalcRMS(samples)
	}
}
