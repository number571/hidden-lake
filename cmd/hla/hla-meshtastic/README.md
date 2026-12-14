# HLA=meshtastic

> Hidden Lake Adapter (Meshtastic)

<img src="images/hla_meshtastic_logo.png" alt="hla_meshtastic_logo.png"/>

The `Hidden Lake Adapter (Meshtastic)` allows adapt HL traffic based on the Meshtastic/LoRa protocol.

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hla/hla-meshtastic@latest
```

## Requirements

1. Connected Meshtastic/LoRa32 device via USB (Serial)

## How it works

HLA=meshtastic uses USB serial port for send/recv messages via Meshtastic/LoRa32 device. Uses protobufs [github.com/meshtastic/protobufs@v2.8.3](https://github.com/meshtastic/protobufs/tree/v2.8.3).

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hla/hla-meshtastic

> [INFO] 2023/06/03 15:30:31 HLA=meshtastic is running...
> ...
```

Open port `9502` (HTTP, internal).
Creates [`./hla-meshtastic.yml`](./hla-meshtastic.yml) and `./hla-meshtastic.db` (if database_enabled=true) files.

## Running options

```bash
$ hla-meshtastic --path /root --network xxx
# path    = path to config
# network = use network configuration from networks.yml
```
