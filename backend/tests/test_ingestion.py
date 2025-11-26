import io
import wave
import numpy as np
import pyaudio as pyaudio
from ingester.ingest import parse
import matplotlib.pyplot as plt
import warnings
import random


def test_parsing():
    # Speech and footstep pattern
    sound_pattern: list[tuple[int, int, float]] = generate_random_sounds(2200)

    duration = sum(dur for _, dur, _ in sound_pattern)
    wave = b''.join(create_sine_wave_wav(freq, dur, amp) for freq, dur, amp in sound_pattern)
   
    result = parse(create_wav_with_header(wave))

    assert result.sample_rate == 44100
    assert result.n_channels == 1
    assert abs(result.duration_ms - duration) < 25  # Allow 5ms tolerance

    # if(result.audio_array is not None):
    #     plot_audio_analysis(result.audio_array, result.sample_rate)
    # play(wave)


def plot_audio_analysis(audio: np.ndarray, sample_rate: int, output_file: str = 'audio_analysis.png'):
    """Plot waveform and spectrogram of audio data"""
    # Suppress the log10 warning for spectrogram
    with warnings.catch_warnings():
        warnings.simplefilter("ignore", RuntimeWarning)
        
        plt.figure(figsize=(12, 8)) # pyright: ignore[reportUnknownMemberType]
        
        # Plot waveform
        plt.subplot(2, 1, 1) # pyright: ignore[reportUnknownMemberType]
        time_axis = np.arange(len(audio)) / sample_rate
        plt.plot(time_axis, audio) # pyright: ignore[reportUnknownMemberType]
        plt.title('Audio Waveform') # pyright: ignore[reportUnknownMemberType]
        plt.xlabel('Time (s), samples: {}'.format(len(audio))) # pyright: ignore[reportUnknownMemberType]
        plt.ylabel('Amplitude') # pyright: ignore[reportUnknownMemberType]
        plt.grid(True) # pyright: ignore[reportUnknownMemberType]
        
        # Plot spectrogram with improved parameters
        plt.subplot(2, 1, 2) # pyright: ignore[reportUnknownMemberType]
        # Add small epsilon to avoid log10(0)
        plt.specgram( # pyright: ignore[reportUnknownMemberType]
            audio, 
            Fs=sample_rate, 
            NFFT=1024, 
            noverlap=512, 
            cmap='viridis'
        )
        plt.title('Spectrogram - Frequency Content Over Time') # pyright: ignore[reportUnknownMemberType]
        plt.xlabel('Time (s)') # pyright: ignore[reportUnknownMemberType]
        plt.ylabel('Frequency (Hz)') # pyright: ignore[reportUnknownMemberType]
        plt.colorbar(label='Power (dB)') # pyright: ignore[reportUnknownMemberType]
        plt.ylim(0, 1500)  # pyright: ignore[reportUnknownMemberType] # Focus on frequencies up to 1500Hz
        
        plt.tight_layout() # pyright: ignore[reportUnknownMemberType]
        plt.savefig(output_file, dpi=150, bbox_inches='tight') # pyright: ignore[reportUnknownMemberType]

    
def play(audio_data: bytes, sample_rate: int = 44100):
    p = pyaudio.PyAudio()
    stream = p.open(format=pyaudio.paInt16,
                    channels=1,
                    rate=sample_rate,
                    output=True)
    try:
        # Play in chunks to allow keyboard interrupt
        chunk_size = 1024
        for i in range(0, len(audio_data), chunk_size):
            stream.write(audio_data[i:i+chunk_size])
    except (KeyboardInterrupt, Exception):
        print("\nPlayback interrupted")
    finally:
        stream.stop_stream()
        stream.close()
        p.terminate()

def create_sine_wave_wav(frequency: int, duration_ms: int, amplitude: float, sample_rate: int = 44100) -> bytes:
    """Create a sine wave as raw audio data (int16 samples) without WAV header"""
    # Calculate exact number of samples needed for the duration
    num_samples = int((duration_ms / 1000.0) * sample_rate)
    
    # Create time array with exact number of samples
    t = np.arange(num_samples) / sample_rate
    
    wave_data = amplitude * np.sin(2 * np.pi * frequency * t)
    audio_data = (wave_data * 32767).astype(np.int16)
    return audio_data.tobytes()

def create_wav_with_header(audio_data: bytes, sample_rate: int = 44100) -> bytes:
    """Wrap raw audio data in a WAV file header"""
    wav_buffer = io.BytesIO()
    with wave.open(wav_buffer, 'wb') as wav_file:
        wav_file.setnchannels(1)  # mono
        wav_file.setsampwidth(2)  # 16-bit
        wav_file.setframerate(sample_rate)
        wav_file.writeframes(audio_data)
    
    wav_buffer.seek(0)
    return wav_buffer.getvalue()

def generate_random_sounds(number_of_sounds: int) -> list[tuple[int, int, float]]:
    """Generate a list of random sound patterns (frequency, duration_ms, amplitude)"""
    multiplier = 3000 / number_of_sounds
    sounds: list[tuple[int, int, float]] = []
    for _ in range(number_of_sounds):
        freq = random.randint(100, 1000)  # Frequency between 100Hz and 1000Hz
        dur = random.randint(1, int(multiplier))     # Duration between 1ms and 50ms
        amp = random.uniform(0.1, 1)     # Amplitude between 0.1 and 1
        sounds.append((freq, dur, amp))
    return sounds