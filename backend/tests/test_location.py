from time import time

from numpy import isclose

from calculate.location import SoundEvent, find_time_and_location_of_sound_event, sound_travels_in, speed_of_sound_m_per_s

tolerance = 5  # ms


def test_calculate_distance():
    assert 0.686 == sound_travels_in(time_ms=2)


def now_ms() -> int:
    return int(time() * 1000)


def test_find_c1_location_when_it_sends_beep_sound():
    # Sensor at 0,0 emits a sound, others will hear it 100ms later
    now = now_ms()
    sounds = [
        SoundEvent(0, 0, now),
        SoundEvent(sound_travels_in(100), 0, now + 100),
        SoundEvent(sound_travels_in(100) / 2, 29.715, now + 100),
    ]

    result = find_time_and_location_of_sound_event(sounds, speed_of_sound_m_per_s)
    assert result is not None
    assert isclose(result.x, 0, atol=1e-2)
    assert isclose(result.y, 0, atol=1e-2)

    assert tolerance > now - result.timestamp < tolerance  # e.g., tolerance = 100 ms


def test_find_out_when_sound_event_happened():
    # 3 sensors in a triangle, sound event in the middle
    now = now_ms()
    first_signal = SoundEvent(0, 0, now)
    second_signal = SoundEvent(sound_travels_in(100), 0, now)
    third_signal = SoundEvent(sound_travels_in(100) / 2, 29.715, now)

    result = find_time_and_location_of_sound_event([first_signal, second_signal, third_signal], speed_of_sound_m_per_s)
    assert result is not None
    assert now == result.timestamp
    assert isclose(result.x, 17.15)
    assert isclose(result.y, 9.9084)
