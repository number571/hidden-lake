# HLA=udpdht

> Hidden Lake Adapter (UDPDHT)

<img src="images/hla_udpdht_logo.png" alt="hla_udpdht_logo.png"/>

The `Hidden Lake Adapter (UDPDHT)` adapts HL traffic over Bittorrent/DHT protocol & UDP hole punching method.

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hla/hla-udpdht@latest
```

## Requirements

1. Router without the Symmetric NAT option enabled

## How it works

HLA=udpdht uses [github.com/anacrolix/dht/v2](https://github.com/anacrolix/dht "dht") library.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hla/hla-udpdht

> [INFO] 2023/06/03 15:30:31 HLA=udpdht is running...
> ...
```

Open port `9501` (UDP, external), `9502` (HTTP, internal).
Creates [`./hla-udpdht.yml`](./hla-udpdht.yml) and `./hla-udpdht.db` (if database_enabled=true) files.

## Running options

```bash
$ hla-udpdht --path /root --network xxx
# path    = path to config
# network = use network configuration from networks.yml
```
