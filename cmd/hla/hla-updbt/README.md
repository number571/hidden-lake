# HLA=udpbt

> Hidden Lake Adapter (UDPBT)

<img src="images/hla_udpbt_logo.png" alt="hla_udpbt_logo.png"/>

The `Hidden Lake Adapter (UDPBT)` allows adapt HL traffic based on the TCP protocol.

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hla/hla-udpbt@latest
```

## How it works

HLA=udpbt uses `go-peer` (pkg/network) implementation.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hla/hla-udpbt

> [INFO] 2023/06/03 15:30:31 HLA=udpbt is running...
> ...
```

Open port `9501` (UDP, external), `9502` (HTTP, internal).
Creates [`./hla-udpbt.yml`](./hla-udpbt.yml) file.

## Running options

```bash
$ hla-udpbt --path /root --network xxx
# path    = path to config
# network = use network configuration from networks.yml
```
