from asyncio.log import logger
import asyncio
from typing import Any

from dataclasses import dataclass
from faststream import FastStream, Logger
from faststream.rabbit import RabbitBroker
from faststream.rabbit import RabbitQueue, RabbitExchange, ExchangeType, QueueType
import numpy as np
from pathlib import Path
import wave

# Create broker and app
broker = RabbitBroker("amqp://heikki:heikki@192.168.49.2:31672/")
app = FastStream(broker)

@dataclass
class AudioPayload:
    location: str
    samples: list[float]
    timestamp: int
    sample_rate: int

@broker.subscriber(
    RabbitQueue(
        "incoming_audio",
        durable=True,
        routing_key="#",
        queue_type=QueueType.QUORUM
    ),
    exchange=RabbitExchange(
        "ingester",
        type=ExchangeType.TOPIC,
        durable=True
    )
)

async def process_audio_data(
        payload: AudioPayload,
        logger: Logger
    ) -> None:
        """Process incoming audio data and publish results"""
        logger.info(f"{payload.location=}, {payload.timestamp=}, {len(payload.samples)=}, {payload.sample_rate=}")
        # Convert samples to audio file

        # Create output directory if it doesn't exist
        output_dir = Path("audio_output")
        output_dir.mkdir(exist_ok=True)

        # Create filename based on location and timestamp
        filename = output_dir / f"{payload.location}_{payload.timestamp}.wav"

        # Convert samples to numpy array and write to WAV file
        audio_data = np.array(payload.samples, dtype=np.float32)
        # Write WAV file using wave module (Python standard library)
        
        # Convert float32 samples to int16 for WAV format
        audio_int16 = (audio_data * 32767).astype(np.int16)
        
        with wave.open(str(filename), 'wb') as wav_file:
            wav_file.setnchannels(1)  # Mono audio
            wav_file.setsampwidth(2)  # 2 bytes for int16
            wav_file.setframerate(payload.sample_rate)
            wav_file.writeframes(audio_int16.tobytes())

        logger.info(f"Saved audio to {filename}")

def append_file(filename: str, data: Any) -> None:
    """Append data to a file"""
    with open(filename, 'a') as f:
        f.write(f"{data}\n")

if __name__ == "__main__":
    asyncio.run(app.run())