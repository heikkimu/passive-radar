from dataclasses import dataclass
import wave
import io
import numpy as np
from typing import Optional

@dataclass
class IngestData:
    x: float
    y: float
    audio_data: bytes
    sample_rate: int
    timestamp_ms: int
    duration_ms: int

def ingest(data: IngestData):
    pass

@dataclass
class ParseResult:
    sample_rate: int
    n_channels: int
    sample_width: int
    duration_ms: int
    audio_array: Optional[np.ndarray] = None

    def __repr__(self) -> str:
        return (f"ParseResult("
                f"sample_rate={self.sample_rate}, "
                f"n_channels={self.n_channels}, "
                f"sample_width={self.sample_width}, "
                f"duration_ms={self.duration_ms})")
    
    def to_json(self) -> dict[str, int | list[float] | None]:
        return {
            'sample_rate': self.sample_rate,
            'n_channels': self.n_channels,
            'sample_width': self.sample_width,
            'duration_ms': self.duration_ms,
            'audio_array': self.audio_array.tolist() if self.audio_array is not None else None
        }

def parse(sound: bytes) -> ParseResult:
    with wave.open(io.BytesIO(sound), 'rb') as wav:
        sample_rate = wav.getframerate()
        n_channels = wav.getnchannels()
        sample_width = wav.getsampwidth()
        n_frames = wav.getnframes()
        audio_data = wav.readframes(n_frames)
        duration_ms = round((n_frames / sample_rate) * 1000)  # Use round() instead of int()
    
    # Convert to numpy array for later analysis/visualization
    audio_array = frames_to_array(audio_data, sample_width)
        
    return ParseResult(
        sample_rate=sample_rate,
        n_channels=n_channels,
        sample_width=sample_width,
        duration_ms=duration_ms,
        audio_array=audio_array
    )

def frames_to_array(audio_data: bytes, sample_width: int) -> np.ndarray:
    """Convert audio bytes to numpy array for analysis and visualization"""
    
    if sample_width == 2:  # 16-bit (most common)
        audio_array = np.frombuffer(audio_data, dtype=np.int16)
        return audio_array.astype(np.float32) / 32768.0  # Normalize to [-1, 1]
    
    elif sample_width == 1:  # 8-bit
        audio_array = np.frombuffer(audio_data, dtype=np.uint8)
        return (audio_array.astype(np.float32) - 128) / 128.0
    
    elif sample_width == 4:  # 32-bit
        audio_array = np.frombuffer(audio_data, dtype=np.int32)
        return audio_array.astype(np.float32) / (2**31)
    
    else:
        raise ValueError(f"Unsupported sample width: {sample_width}")
