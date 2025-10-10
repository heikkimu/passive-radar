# Passive Radar
[![codecov](https://codecov.io/github/heikkimu/passive-radar/branch/master/graph/badge.svg?token=1AHFXPLVOV)](https://codecov.io/github/heikkimu/passive-radar)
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

![Sound location estimation](./docs/sound_locator.svg)
