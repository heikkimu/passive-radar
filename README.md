# Passive Radar

## Overview

Passive radar uses an array of 3 or more microphones to locate sound sources. This can help track moving targets in your yard and automate devices such as lights or cameras.

The project is designed for extensibility. Possible future enhancements include:
- Integration with [Muuttolintujen kevät](http://jyu.fi/fi/tutkimus/muuttolintujen-kevat) to identify bird species and automate camera actions.
- Speech recognition for controlling peripherals via home assistant.
- Music recognition and other audio-based features.

## Hardware

**Client:**
- Low-cost computer or microcontroller (e.g., Raspberry Pi Pico)
- Omnidirectional microphone

**Server:**
- Raspberry Pi

## Architecture

### Hardware

```mermaid
graph TD
    Client1[Microphone 1]
    Client2[Microphone 2]
    Client3[Microphone 3]
    ClientN[Microphone N]
    Server[Raspberry Pi Server]
    Devices[Lights/Cameras/Other Devices]

    Client1 --> Server
    Client2 --> Server
    Client3 --> Server
    ClientN --> Server
    Server --> Devices
```

### Communication

```mermaid
graph TD
    Client[Client Go-lang]

    Client --> RabbitMQ
    RabbitMQ --> Server
    Server --> APIConsumer[API Consumer]
```

## Theory

### Sound source location

Client clocks are synced within one millisecond accuracy, making the location calculation reasonably accurate at 34 centimeters.

Each sensor is equipped with a microphone and is aware of its location x and y. Sensor locations are distributed with even spacing, for example 34.3 meters apart.

If sensor1 detects a notable sound at time t0, sensor2 at t1, and sensor3 at t3, the origin of the sound can be estimated.

After defining the origin time, circles are formed around sensors two and three. The radius for sensor two is speed of air times t2 minus origin time. The same applies for sensor three.

These circles intersect, usually at two points. The intersection closer to sensor one, which detected the sound first, is chosen.

Caveats:
If the sound source is outside the sensor array, accuracy will be reduced.

<svg width="600" height="490" viewBox="0 0 600 400">
    <!-- Sensors -->
    <circle cx="100" cy="100" r="10" fill="#3498db" />
    <text x="120" y="100" font-size="14" fill="#fff">Sensor 1 (t₀)</text>
    <circle cx="400" cy="200" r="10" fill="#e74c3c" />
    <text x="420" y="195" font-size="14" fill="#fff">Sensor 2 (t₁)</text>
    <circle cx="300" cy="320" r="10" fill="#2ecc71" />
    <text x="320" y="315" font-size="14" fill="#fff">Sensor 3 (t₂)</text>
    <!-- Circles with same radius -->
    <circle cx="400" cy="200" r="120" fill="none" stroke="#e74c3c" stroke-width="2" stroke-dasharray="6,4"/>
    <circle cx="300" cy="320" r="120" fill="none" stroke="#2ecc71" stroke-width="2" stroke-dasharray="6,4"/>
    <!-- Intersections -->
    <circle cx="280" cy="203" r="7" fill="red" />
    <circle cx="420" cy="318" r="7" fill="#f1c40f" />
    <!-- Closest intersection to Sensor 1 -->
    <line x1="100" y1="100" x2="280" y2="203" stroke="#34495e" stroke-width="2" stroke-dasharray="4,2"/>
    <text x="280" y="223" font-size="12" fill="#fff">Sound source</text>
</svg>