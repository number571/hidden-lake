# HLS=filesharer

> Hidden Lake Service (Filesharer)

<img src="images/hls_filesharer_logo.png" alt="hls_filesharer_logo.png"/>

The `Hidden Lake Service (Filesharer)` is a file sharing service based on the anonymous network core (HLK) with theoretically provable anonymity. A feature of this file sharing service is the anonymity of the fact of transactions (file downloads), taking into account the existence of a global observer.

> More information about HLS=filesharer in the [habr.com/ru/articles/789968](https://habr.com/ru/articles/789968/ "Habr HLS=filesharer")

## Installation

```bash
$ go install github.com/number571/hidden-lake/cmd/hls/hls-filesharer@latest
```

## How it works

Most of the code is a call to API functions from the HLK kernel. Thanks to this approach, implicit authorization of users is formed from the state of the anonymizing service. Unlike applications such as HLK and HLS=notifier, the HLS=filesharer application does not have a database. Instead, the storage is used, represented by the usual `hls-filesharer.stg` directory.

File transfer is limited by the bandwidth of HLK itself. If we take into account that the packet generation period is `5 seconds`, then it will take about 10 seconds to complete the request-response cycle. HLK also limits the size of transmitted packets. If we assume that the limit is `8KiB`, taking into account the existing ~4KiB headers, then the transfer rate is defined as `4KiB/10s` or `410B/1s`.

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Build and run

Default build and run

```bash 
$ go run ./cmd/hls/hls-filesharer

> [INFO] 2023/06/03 15:30:31 HLS=filesharer is running...
> ...
```

Open ports `9541` (HTTP, internal) and `9542` (HTTP, incoming).
Creates [`./hls-filesharer.yml`](./hls-filesharer.yml) and `./hls-filesharer.stg` files.
The directory `hls-filesharer.stg` stores all shared/loaded files. 

## Running options

```bash
$ hls-filesharer --path /root
# path = path to config and storage
```

## Example

The example will involve two nodes `node1_hlf, node2_hlf` and three repeaters `middle_hla_tcp_1, middle_hla_tcp_2, middle_hla_tcp_3`. Both nodes are a combination of HLK and HLS=filesharer, where HLS=filesharer plays the role of an application and services (as shown in `Figure 3` of the HLK readme). The three remaining nodes are used only for the successful connection of the two main nodes. In other words, `HLA=tcp` nodes are traffic relay nodes.

Build and run nodes
```bash
$ cd examples/filesharer/routing
$ make
```

Than run command
```bash
$ cd examples/filesharer
$ make request-test-download-file
```

Got response
```json
{"c":200,"b":"WyJleGFtcGxlLnR4dCIsImltYWdlLmpwZyJd"}
```

## HLS/HLK API

### 1. /info

- `200` - return file info
- `400` - invalid input params (name, pub)
- `404` - file not found
- `405` - invalid method (not GET)
- `500` - load file / info
- `502` - get aliasName HLK

```json
// header request size = (8 + 60) = 68B
// body request size (with query params) can be = (144 - 68) = 76B
// INFORMATION: file_name_size<=76B (limit)
// RECOMMENDATION: file_name_size<=32B
[uint32]{"m":"GET","h":"hls-filesharer","p":"/info?name=&pub=false"}[uint32][body]

// header response size = (8 + 9) = 17B
// body response size (for file name) can be = (144 - 17 - 80) = 47B
// INFORMATION: hash = trim(sha384) -> size(20B)
// INFORMATION: file_name_size<=47B (limit)
// RECOMMENDATION: file_name_size<=32B
[uint32]{"c":200}[uint32][body]
[body]={"n":"","s":18446744073709551616,"h":"0000000000000000000000000000000000000000"}
```

### 2. /list

- `200` - return list of file names
- `400` - invalid input params (page, pub)
- `405` - invalid method (not GET)
- `500` - load list of files
- `502` - get aliasName HLK

```json
// header request size = (8 + 63) = 71B
// body request size (with query params) can be = (144 - 71) = 73B
[uint32]{"m":"GET","h":"hls-filesharer","p":"/list?page=999&pub=false"}[uint32][body]

// header response size = (8 + 27) = 35B
// body response size (with list of JSON strings) can be = (144 - 35 - 2) = 107B
//  where '2'=brackets='[]' in the JSON format
// RECOMMENDATION: pages_count<=999 (limit: 3*999=2997 files for one private/public storage)
// RECOMMENDATION: page_offset=3
// RECOMMENDATION: file_name_size<=32B
// : ( [3] * ([32] + 2 + 1) - 1 = 104 < [107] ) where '2'=escapes='""', '1'=comma=',' in the JSON format
[uint32]{"c":200,"v":{"P-C":"999"}}[uint32][body]
[body]=<list[string]>
```

### 3. /load

- `200` - return chunk of file
- `400` - invalid input params (name, chunk, pub)
- `404` - file not found
- `405` - invalid method (not GET)
- `411` - invalid file chunk number
- `500` - open file, load file chunk
- `502` - get aliasName HLK, get limit size on load from HLK

```json
// header request size = (8 + 87) = 95B
// body request size (with query params) can be = (144 - 95) = 49B
// INFORMATION: file_name_size<=49B (limit)
// RECOMMENDATION: file_name_size<=32B
[uint32]{"m":"GET","h":"hls-filesharer","p":"/load?name=&chunk=18446744073709551616&pub=false"}[uint32][body]

// header response size = (8 + 40) = 48B
// body response size can be = (144 - 48) = 96B
// INFORMATION: hash = trim(sha384) -> size(8B)
[uint32]{"c":200,"v":{"F-H":"0000000000000000"}}[uint32][body]
[body]=<bytes>
```

## HLS API

```
1. GET                  /api/index              | params = []
                                                |> description = get name of service
2. GET                  /api/remote/list        | params = ["friend":string,"page":uint64,"pub":?bool]
                                                |> description = get list of files from storage
3. GET                  /api/remote/list/proc   | params = []
                                                |> description = get list of file download processes
4. GET, DELETE          /api/remote/file        | params = ["friend":string,"name":string,"pub":?bool]
                                                |> description = download / delete file content by name
5. GET, DELETE          /api/remote/file/proc   | params = ["friend":string,"name":string,"pub":?bool]
                                                |> description = view / cancel file download process
6. GET                  /api/remote/file/info   | params = ["friend":string,"name":string,"pub":?bool]
                                                |> description = get info of the file by name
7. GET                  /api/local/list         | params = ["friend":?string,"page":uint64]
                                                |> description = get list of files from storage
8. GET, POST, DELETE    /api/local/file         | params = ["friend":?string,"name":string]
                                                |> description = download / upload / delete file content by name
9. GET                  /api/local/file/info    | params = ["friend":?string,"name":string]
                                                |> description = get info of the file by name
```

### 1. /api/index

- `200` - return "hidden-lake-service=filesharer"

#### 1.1. GET Request

```bash
curl -i -X GET http://localhost:9541/api/index
```

#### 1.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Fri, 16 Jan 2026 21:24:23 GMT
Content-Length: 30

hidden-lake-service=filesharer
```

### 2. /api/remote/list

- `200` - return list of files
- `400` - invalid input params (friend, page, pub)
- `405` - invalid method (not GET)
- `418` - invalid response from node
- `502` - fetch request HLK

#### 2.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/remote/list?friend=Bob&page=0&pub=false"
```

#### 2.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Date: Fri, 16 Jan 2026 21:25:00 GMT
Hls-Filesharer-Pages-Count: 1
Content-Length: 27

["example.txt","image.jpg"]
```

### 3. /api/remote/list/proc

- `200` - download process info list
- `405` - invalid method (not GET)

#### 3.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/remote/list/proc"
```

#### 3.1. GET Response

```
HTTP/1.1 200 OK
Date: Mon, 19 Jan 2026 08:05:06 GMT
Content-Length: 41
Content-Type: application/json; charset=utf-8

[{"n":"example.txt","f":"Bob","p":false}]
```

### 4. /api/remote/file

- `200` - return file content / delete file
- `202` - download process already exist 
- `400` - invalid input params (friend, name, pub)
- `404` - file not found (on DELETE)
- `405` - invalid method (not GET, DELETE)
- `418` - invalid response from node
- `500` - mkdir storage, remove file, build/read stream, open file
- `502` - fetch request HLK

#### 4.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/remote/file?friend=Bob&name=example.txt&pub=false"
```

#### 4.1. GET Response

```
HTTP/1.1 200 OK
Hls-Filesharer-In-Process: -
Date: Mon, 19 Jan 2026 08:05:06 GMT
Content-Length: 14
Content-Type: text/plain; charset=utf-8

hello, world!
```

#### 4.2. DELETE Request

```bash
curl -i -X DELETE "http://localhost:9541/api/remote/file?friend=Bob&name=example.txt&pub=false"
```

#### 4.2. DELETE Response

```
HTTP/1.1 200 OK
Date: Mon, 19 Jan 2026 08:05:06 GMT
Content-Length: 20
Content-Type: text/plain; charset=utf-8

success: delete file
```

### 5. /api/remote/file/proc

- `200` - download process info / cancel download
- `400` - invalid input params (friend, name, pub)
- `404` - process not found
- `405` - invalid method (not GET, DELETE)

#### 5.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/remote/file/proc?friend=Bob&name=example.txt&pub=false"
```

#### 5.1. GET Response

```
HTTP/1.1 200 OK
Date: Sun, 01 Feb 2026 16:11:23 GMT
Content-Length: 69
Content-Type: application/json; charset=utf-8

{"k":{"n":"example.txt","f":"Bob","p":false},"v":{"i":0,"d":0,"s":0}}
```

#### 5.2. DELETE Request

```bash
curl -i -X DELETE "http://localhost:9541/api/remote/file/proc?friend=Alice&name=example.txt&pub=false"
```

#### 5.2. DELETE Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Sun, 01 Feb 2026 16:15:34 GMT
Content-Length: 24

success: cancel download
```

### 6. /api/remote/file/info

- `200` - return file info
- `400` - invalid input params (friend, name, pub)
- `405` - invalid method (not GET)
- `418` - invalid response from node
- `502` - fetch request HLK

#### 6.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/remote/file/info?friend=Bob&name=example.txt&pub=false"
```

#### 6.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Date: Fri, 16 Jan 2026 21:25:55 GMT
Content-Length: 82

{"n":"example.txt","s":14,"h":"7d0c64e050a2c31cd2d5266b2923ca51b95e97e2"}
```

### 7. /api/local/list

- `200` - return list of files
- `400` - invalid input params (friend, page)
- `405` - invalid method (not GET)
- `500` - get list of files

#### 7.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/local/list?friend=&page=0"
```

#### 7.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Date: Sun, 01 Feb 2026 16:09:56 GMT
Hls-Filesharer-Pages-Count: 1
Content-Length: 27

["example.txt","image.jpg"]
```

### 8. /api/local/file

- `200` - return file content / delete file / upload file
- `400` - invalid input params (friend, name)
- `404` - file not found
- `405` - invalid method (not GET, POST, DELETE)
- `409` - file already exist on write
- `500` - mkdir, create/open/remove file

#### 8.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/local/file?friend=&name=example.txt"
```

#### 8.1. GET Response

```
HTTP/1.1 200 OK
Date: Sun, 01 Feb 2026 16:11:23 GMT
Content-Length: 14
Content-Type: text/plain; charset=utf-8

hello, world!
```

#### 8.2. POST Request

```bash
curl -i -X POST "http://localhost:9541/api/local/file?friend=Alice&name=example.txt" --data 'hello, world!'
```

#### 8.2. POST Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Sun, 01 Feb 2026 16:12:18 GMT
Content-Length: 20

success: upload file
```

#### 8.3. DELETE Request

```bash
curl -i -X DELETE "http://localhost:9541/api/local/file?friend=Alice&name=example.txt"
```

#### 8.3. DELETE Response

```
HTTP/1.1 200 OK
Content-Type: text/plain
Date: Sun, 01 Feb 2026 16:15:34 GMT
Content-Length: 20

success: delete file
```

### 9. /api/local/file/info

- `200` - return file info
- `400` - invalid input params (friend, name)
- `404` - file not found
- `405` - invalid method (not GET)
- `500` - open/read file

#### 9.1. GET Request

```bash
curl -i -X GET "http://localhost:9541/api/local/file/info?friend=&name=example.txt"
```

#### 9.1. GET Response

```
HTTP/1.1 200 OK
Content-Type: application/json
Date: Sun, 01 Feb 2026 16:17:12 GMT
Content-Length: 73

{"n":"example.txt","s":14,"h":"7d0c64e050a2c31cd2d5266b2923ca51b95e97e2"}
```
