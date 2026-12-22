# HLA=tor

> Hidden Lake Adapter (Tor)

<img src="images/hla_tor_logo.png" alt="hla_tor_logo.png"/>

The `Hidden Lake Adapter (Tor)` allows adapt HL traffic over Tor network.

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hla/hla-tor@latest
```

## Requirements

1. Installed `tor` package

```bash
# ubuntu / debian
sudo apt update && sudo apt install -y tor

# darwin
brew install tor

# windows 
## download from https://download.torproject.org/tor/
## and edit `tor_exe_path` field in the hla-tor.yml
```

## How it works

HLA=tor uses [github.com/cretz/bine](https://github.com/cretz/bine "bine") library.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hla/hla-tor

> [INFO] 2023/06/03 15:30:31 HLA=tor is running...
> ...
```

Open port `9502` (HTTP, internal).
Creates [`./hla-tor.yml`](./hla-tor.yml), `./hla-tor.db` (if database_enabled=true), `./hla-tor.key`, `./hla-tor.key.id `files and `./hla-tor.dir` dir.

## Running options

```bash
$ hla-tor --path /root --network xxx
# path    = path to config
# network = use network configuration from networks.yml
```
