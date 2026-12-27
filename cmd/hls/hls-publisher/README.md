# HLS=publisher

> Hidden Lake Service (Publisher)

<img src="images/hls_publisher_logo.png" alt="hls_publisher_logo.png"/>

The `Hidden Lake Service (Publisher)` is a publisher based on the core of an anonymous network with theoretically provable anonymity of HLK. A feature of this publisher is the provision of anonymity of the fact of transactions (pushing, loading) text messages.

> More information about HLS=publisher in the [habr.com/ru/post/701488](https://habr.com/ru/post/701488/ "Habr HLS=publisher")

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hls/hls-publisher@latest
```

## How it works

Most of the code is a call to API functions from the HLK kernel. Thanks to this approach, implicit authorization of users is formed from the state of the anonymizing service.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hls/hls-publisher

> [INFO] 2023/06/03 15:30:31 HLS=publisher is running...
> ...
```

Open ports `9551` (HTTP, internal) and `9552` (HTTP, incoming).
Creates [`./hls-publisher.yml`](./hls-publisher.yml) and `./hls-publisher.db` files.

## Running options

```bash
$ hls-publisher --path /root
# path = path to config and database files
```

## Example

The example will involve (as well as in HLK) five nodes `node1_hlm, node2_hlm` and `middle_hla_tcp_1, middle_hla_tcp_2, middle_hla_tcp_3`. The three `HLA=tcp` nodes are only needed for communication between `node1_hlm` and `node2_hlm` nodes. Each of the remaining ones is a combination of HLK and HLS=publisher, where HLS=publisher plays the role of an application and services (as it was depicted in `Figure 3` HLK readme).

Build and run nodes
```bash
$ cd examples/publisher/routing
$ make
```

Than run commands
```bash
### Terminal 1 ###
$ cd examples/publisher
$ make request-test-listen
### Terminal 2 ###
$ cd examples/publisher
$ ARG='"hello, world!"' make request-test-push-remote
```

## HLS/HLK API

### 1. /push

- `200` - return index
- `202` - message already exist in database
- `400` - invalid input params (uid, body)
- `405` - invalid method (not POST)
- `409` - failed read HTTP request body
- `500` - load/push from database
- `502` - get aliasName HLK

```json
// header request size = (8 + 71) = 79B
// body request size can be = (116 - 79) = 37B
// INFORMATION: uid = random chars from [go-peer/pkg/crypto/random/random.go]
[uint32]{"m":"POST","h":"hls-publisher","p":"/push?uid=0000000000000000000000"}[uint32][body]
[body]=<bytes>

// header response size = (8 + 9) = 17B
// body response size can be = (116 - 17 - 20) = 79B
[uint32]{"c":200}[uint32][body]
[body]=<numeric-uint64>
```

### 2. /load

- `200` - return data of message
- `400` - invalid input params (uid, nid, pub)
- `404` - message by (uid, nid) not found
- `405` - invalid method (not GET)
- `500` - load from database
- `502` - get aliasName HLK

```json
// header request size = (8 + 80) = 88B
// body request size can be = (116 - 88) = 28B
[uint32]{"m":"GET","h":"hls-publisher","p":"/load?uid=0000000000000000000000&pub=false"}[uint32][body]
[body]=<null>
// | OR
// header request size = (8 + 78) = 86B
// body request size can be = (116 - 86) = 30B
[uint32]{"m":"GET","h":"hls-publisher","p":"/load?nid=18446744073709551615&pub=false"}[uint32][body]
[body]=<null>
// : min(28, 30) = 28B

// header response size = (8 + 54) = 62B
// body response size can be = (116 - 62) = 54B
[uint32]{"c":200,"v":{"M-S":"1","M-I":"18446744073709551615"}}[uint32][body]
[body]=<bytes>
// | OR
// header response size = (8 + 56) = 64B
// body response size can be = (116 - 64) = 52B
[uint32]{"c":200,"v":{"M-S":"1","M-I":"0000000000000000000000"}}[uint32][body]
[body]=<bytes>
// : min(54, 52) = 52B
```

### 3. /size

- `200` - return count of messages
- `400` - invalid input params (pub)
- `405` - invalid method (not GET)
- `500` - count of messages > max_uint32
- `502` - get aliasName HLK

```json
// header request size = (8 + 53) = 61B
// body request size can be = (116 - 61) = 55B
[uint32]{"m":"GET","h":"hls-publisher","p":"/size?pub=false"}[uint32][body]
[body]=<null>

// header response size = (8 + 9) = 17B
// body response size can be = (116 - 17 - 20) = 79B
[uint32]{"c":200}[uint32][body]
[body]=<numeric-uint64>
```

## HLS API

```
1. GET          /api/index          | params = [] 
                                    |> description = get name of service
2. GET/POST     /api/msgbox/push    | params = ["friend":string,"uid":?string,"remote":?uint8,"pub":?bool]
                                    |> description = get limit message size / send message to box
3. GET          /api/msgbox/load    | params = ["friend":string,"nid":?uint64,"uid":?string,"remote":?uint8,"pub":?bool]
                                    |> description = get message from box by index / uid
4. GET          /api/msgbox/size    | params = ["friend":string,"remote":?uint8,"pub":?bool]
                                    |> description = get count of messages in the box
5. GET          /api/msgbox/listen  | params = ["sid":string]
                                    |> description = try get message from friends with longpoll method 
```

### 1. /api/index

- `200` - return "hidden-lake-service=publisher"

#### 1.1. GET Request

```bash
curl -i -X GET http://localhost:9551/api/index
```

#### 1.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Fri, 16 Jan 2026 18:54:07 GMT
Content-Length: 29

hidden-lake-service=publisher
```

### 2. /api/msgbox/push

- `200` - return limit size (GET) or timestamp (POST)
- `201` - return timestamp of created message (without remote / without wait response)
- `202` - message already registered and delivered
- `208` - message in the fetch process
- `400` - invalid input params (friend, uid, remote, pub, body)
- `405` - invalid method (not GET, POST)
- `409` - failed read HTTP request body
- `418` - got bad response from node
- `500` - load/push/recv message into database
- `502` - failed send request / request was sent but no response was received (HLK side)

#### 2.1. GET Request

```bash
curl -i -X GET "http://localhost:9551/api/msgbox/push"
```

#### 2.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Mon, 07 Dec 2026 22:37:46 GMT
Content-Length: 4

3525
```

#### 2.2. POST Request

```bash
curl -i -X POST "http://localhost:9551/api/msgbox/push?friend=Bob&remote=1" --data 'hello, world!'
```

#### 2.2. POST Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Hls-Publisher-Message-Nid: 0
Hls-Publisher-Message-Uid: LJXskJM6lULj2Lt9HP87K8
Date: Mon, 07 Dec 2026 22:40:00 GMT
Content-Length: 19

2026-12-07 22:39:53
```

### 3. /api/msgbox/load

- `200` - return message from database / node
- `400` - invalid input params (friend, nid, uid, remote, pub)
- `404` - message not found in database
- `405` - invalid method (not GET)
- `415` - unsupported remote type (2)
- `418` - got bad response from node
- `500` - load/push message from/to database
- `502` - request was sent but no response was received

#### 3.1. GET Request

```bash
curl -i -X GET "http://localhost:9551/api/msgbox/load?friend=Bob&nid=0"
```

#### 3.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Hls-Publisher-Message-Nid: 0
Date: Mon, 07 Dec 2026 22:40:52 GMT
Content-Length: 90

{"h":{"s":3,"u":"LJXskJM6lULj2Lt9HP87K8"},"b":{"d":"aGVsbG8sIHdvcmxkIQ==","t":1796683193}}
```

### 4. /api/msgbox/size

- `200` - return count of messages
- `400` - invalid input params (friend, remote, pub)
- `405` - invalid method (not GET)
- `415` - unsupported remote type (2)
- `418` - invalid response from node
- `502` - request was sent but no response was received

#### 4.1. GET Request

```bash
curl -i -X GET "http://localhost:9551/api/msgbox/size?friend=Bob"
```

#### 4.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Fri, 16 Jan 2026 18:56:08 GMT
Content-Length: 1

1
```

### 5. /api/msgbox/listen

- `200` - return message from broker
- `204` - no messages in consumer
- `405` - invalid method (not GET)
- `406` - limit of registered subscribers
- `500` - invalid type of message container

#### 5.1. GET Request

```bash
curl -i -X GET "http://localhost:9551/api/msgbox/listen?sid=some_application_id"
```

#### 5.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Hls-Publisher-Friend-Name: Alice
Hls-Publisher-Message-Nid: 1
Hls-Publisher-Message-Uid: irwy-cZIcXCrbwiERNMT-3
Date: Mon, 07 Dec 2026 22:42:29 GMT
Content-Length: 43

{"d":"aGVsbG8sIHdvcmxkIQ==","t":1796683345}
```
