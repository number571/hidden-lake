# HLS

> Hidden Lake Services

<img src="images/hls_logo.png" alt="hls_logo.png"/>

`Hidden Lake Services` are applied applications that perform specific tasks.

## List of services

1. [HLS=notifier](hls-notifier) - send and recv notification bytes
2. [HLS=publisher](hls-publisher) - push and load publications by options
3. [HLS=filesharer](hls-filesharer) - view storage and download files 

## Scope of use / Limits

- Each service must be exposed through simple API calls
- Each service should be a function, not ready-made business logic
- Each service should not have a functions with an infinite loop
- Each service must have a clearly defined request/response sizes
- Each service must successfully work with a raw payload size of 144 bytes*

> [!NOTE]
> *The minimum possible ciphertext size in HL (by standart) is 200 bytes. Of these 200 bytes, 56 bytes are allocated to header data in a symmetric encryption scheme. This leaves 144 raw bytes available for applications. Of these 144 bytes, some amount is allocated for the HLS/HLK API headers bytes (method, host, path, head). The exact size of the header data should be considered on a service-by-service basis.

## Installation

It is necessary to replace `<service>` with an existing service in the list.

```bash
$ go install github.com/number571/hidden-lake/cmd/hls/hls-<service>@latest
```

## How it works

HLS are classic http servers. The `Hlk-Friend-Name` header received from HLK is always present in requests. The service may return the `Hlk-Response-Mode` header, indicating that the response must be sent (on/off). Services also have a limit on the size of messages sent = `payload_size_bytes` (HLK).

## Scheme

> [!NOTE]
> More information about scheme in research paper: [hidden_lake_anonymous_network.pdf](../../docs/hidden_lake_anonymous_network.pdf)

```
[CLIENT{HLS-API}] send(HLS-request)->  [{HLS-API}HLS{HLK-API}] send(HLK-request)->  [{HLK-API}HLK]
[CLIENT{HLS-API}] <-recv(HLS-response) [{HLS-API}HLS{HLK-API}] <-recv(HLK-response) [{HLK-API}HLK]

HLS-request  = <read the documentation for the service you need>
HLS-response = <read the documentation for the service you need>
HLK-request  = {"m":string,"h":string,"p":string,"v":map[string]string,"b":base64}
HLK-response = {"c":int,"v":map[string]string,"b":base64}
```

### Auth Token

Each service try load auth token from environment (include `.env` file) by `HL_AUTH_TOKEN` key. If the token is not found, a default value—an empty string—is assigned. If the token has been successfully loaded, requests to the services should be made by including this token in header `Hl-Auth-Token`.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hls/hls-<service>

> [INFO] 2024/12/29 03:40:06 HLS=<service> is started
> ...
```

Creates [`./hls-<service>.yml`](./hls-notifier/hls-notifier.yml) file (as example `notifier`). Also can create another files / directories (as example `hls-filesharer.stg` in `filesharer`)

## Running options

```bash
$ hls-<service> --path /root
# path    = path to config, database, key files
```
