import logging
from dataclasses import dataclass
from typing import Optional, Tuple

import numpy as np
from scipy.optimize import OptimizeResult, least_squares  # type: ignore

# Configure logger
logger = logging.getLogger(__name__)
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s: %(message)s")


speed_of_sound_m_per_s = 343.0  # Speed of sound in air at 20 degrees Celsius in meters per second


def sound_travels_in(time_ms: int | float) -> float:
    """
    Calculates the distance in meters that sound travels in a given time in air at 20°C.

    Args:
        time_ms (int): Time in milliseconds.

    Returns:
        float: Distance in meters.
    """
    time_s = time_ms / 1000.0
    distance_m = time_s * speed_of_sound_m_per_s
    logger.debug(f"Calculated distance: {distance_m} m for time {time_ms} ms")
    return distance_m


@dataclass
class SoundEvent:
    x: float
    y: float
    timestamp: int


def find_time_and_location_of_sound_event(
    signals: list[SoundEvent],
    speed_of_sound: float = 343.0,
) -> Optional[SoundEvent]:
    """
    Estimate the location (x, y) and time (timestamp in milliseconds) when the sound event occurred,
    given a list of Signal objects.

    Args:
        signals (list[Signal]): List of signals with known positions and timestamps.
        speed_of_sound (float): Speed of sound in meters per second (default: 343.0).

    Returns:
        Optional[SoundEventEstimate]: Estimated event location and time, or None if not enough signals.
    """
    if len(signals) < 2:
        logger.warning("At least two signals are required for multilateration.")
        return None

    signals_sorted: list[SoundEvent] = sorted(signals, key=lambda signal: signal.timestamp)
    reference_time: int = signals_sorted[0].timestamp

    listener_coordinates: list[Tuple[float, float]] = [(signal.x, signal.y) for signal in signals_sorted]
    time_differences: list[float] = [signal.timestamp - reference_time for signal in signals_sorted]

    def residuals(variables: np.ndarray) -> list[float]:
        x: float = variables[0]
        y: float = variables[1]
        event_time: float = variables[2]
        return [
            float(event_time + np.linalg.norm([x - xi, y - yi]) / speed_of_sound - time_difference)
            for (xi, yi), time_difference in zip(listener_coordinates, time_differences)
        ]

    initial_x: float = float(np.mean([coordinate[0] for coordinate in listener_coordinates]))
    initial_y: float = float(np.mean([coordinate[1] for coordinate in listener_coordinates]))
    initial_event_time: float = float(min(time_differences))

    result: OptimizeResult = least_squares(residuals, [initial_x, initial_y, initial_event_time])  # type: ignore
    estimated_x: float = float(result.x[0])  # type: ignore
    estimated_y: float = float(result.x[1])  # type: ignore
    estimated_event_time: float = float(result.x[2])  # type: ignore
    timestamp_ms = int(reference_time - abs(estimated_event_time / 1000))
    return SoundEvent(estimated_x, estimated_y, timestamp_ms)
