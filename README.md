<img src="images/hl_logo.png" alt="hl_logo.png"/>

<h2>
	<p align="center">
    	<strong>
        	Theoretically Provable Anonymous Network
   		</strong>
	</p>
	<p align="center">
        <a href="https://github.com/topics/golang">
        	<img src="https://img.shields.io/github/go-mod/go-version/number571/hidden-lake" alt="Go" />
		</a>
        <a href="https://github.com/number571/hidden-lake/releases">
        	<img src="https://img.shields.io/github/v/release/number571/hidden-lake.svg" alt="Release" />
		</a>
        <a href="https://github.com/number571/hidden-lake/blob/master/LICENSE">
        	<img src="https://img.shields.io/github/license/number571/hidden-lake.svg" alt="License" />
		</a>
        <a href="https://github.com/number571/hidden-lake/actions">
        	<img src="https://github.com/number571/hidden-lake/actions/workflows/build.yml/badge.svg" alt="Build" />
		</a>
		<a href="https://github.com/number571/hidden-lake/blob/629bbca6e6bed8961175e8722efb62e575343971/Makefile#L76">
        	<img src="test/result/badge_coverage.svg" alt="Coverage" />
		</a>
        <a href="https://pkg.go.dev/github.com/number571/hidden-lake?status.svg">
        	<img src="https://godoc.org/github.com/number571/hidden-lake?status.svg" alt="GoDoc" />
		</a>
        <a href="https://github.com/number571/go-peer">
        	<img src="https://raw.githubusercontent.com/number571/go-peer/refs/heads/master/images/go-peer_badge.svg" alt="Go-Peer" />
		</a>
	</p>
    <p align="center">
        <a href="https://goreportcard.com/report/github.com/number571/hidden-lake">
        	<img src="https://goreportcard.com/badge/github.com/number571/hidden-lake" alt="GoReportCard" />
		</a>
        <a href="https://github.com/number571/hidden-lake/pulse">
        	<img src="https://img.shields.io/github/commit-activity/m/number571/hidden-lake" alt="Activity" />
		</a>
		<a href="https://github.com/number571/hidden-lake/commits/master">
        	<img src="https://img.shields.io/github/last-commit/number571/hidden-lake.svg" alt="Commits" />
		</a>
        <a href="https://github.com/number571/hidden-lake/blob/b27339aa283eb137e680a9ca6a04391e7960510a/Makefile#L107">
        	<img src="test/result/badge_codelines.svg" alt="Code Lines" />
		</a>
        <a href="https://img.shields.io/github/languages/code-size/number571/hidden-lake.svg">
        	<img src="https://img.shields.io/github/languages/code-size/number571/hidden-lake.svg" alt="CodeSize" />
		</a>
        <a href="https://img.shields.io/github/downloads/number571/hidden-lake/total.svg">
        	<img src="https://img.shields.io/github/downloads/number571/hidden-lake/total.svg" alt="Downloads" />
		</a>
    </p>
    <p align="center">
		<a href="https://github.com/danoctavian/awesome-anti-censorship">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Anti-Censorship" />
		</a>
        <a href="https://github.com/croqaz/awesome-decentralized">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Decentralized" />
		</a>
		<a href="https://github.com/gdamdam/awesome-decentralized-web">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Decentralized-Web" />
		</a>
        <a href="https://github.com/redecentralize/alternative-internet">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Alternative-Internet" />
		</a>
		<a href="https://habr.com/ru/users/Number571/articles/">
        	<img src="https://img.shields.io/badge/habr-629FBC.svg?&style=for-the-badge&logo=habr&logoColor=white" alt="Habr" />
		</a>
		<a href="https://t.me/+9Kcxr8NyeU8zZDZi">
        	<img src="https://img.shields.io/badge/Telegram-2CA5E0?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram" />
		</a>
    </p>
	About project
</h2>

<p align="left">
	<strong>English</strong> | <a href="README_RU.md">Русский</a>
</p>

> [!IMPORTANT]
> The project is being actively developed, the implementation of some details may change over time. More information about the changes can be obtained from the [CHANGELOG.md](CHANGELOG.md) file.

The `Hidden Lake` is an anonymous network built on a `microservice` architecture. At the heart of HL is the core - `HLK` (service), which generates anonymizing (queue based) traffic and combines many other services (`HLS=filesharer`, `HLS=notifier` and etc). Thus, Hidden Lake is not a whole and monolithic solution, but a composition of several combined services. The HL is a `friend-to-friend` (F2F) network, which means building trusted communications. Due to this approach, members of the HL network can avoid `spam` in their direction, as well as `possible attacks` if vulnerabilities are found in the code.

## Coverage map

<p align="center"><img width="100%" src="test/result/coverage_treemap.svg" alt="coverage_treemap.svg"/></p>

## Requirements

1. Go version `>= 1.26`

## Releases

All cmd programs are compiled for {`amd64`, `arm64`} ARCH and {`windows`, `linux`, `darwin`} OS as pattern = `appname_arch_os`. In total, one application is compiled into six versions. The entire list of releases can be found here: [github.com/number571/hidden-lake/releases](https://github.com/number571/hidden-lake/releases "releases"). 

## Dependencies

> [!NOTE]
> Only the dependencies of the main module are described.

1. Go library [github.com/number571/go-peer](https://github.com/number571/go-peer "go-peer")
2. Go library [go.bug.st/serial](https://go.bug.st/serial "serial")
3. Go library [google.golang.org/protobuf](https://google.golang.org/protobuf "protobuf")
4. Go library [github.com/anacrolix/dht/v2](https://github.com/anacrolix/dht "dht")
5. Go library [github.com/cretz/bine](https://github.com/cretz/bine "bine")

### Protobuf

In addition to the main list of imported packages, which are specified in the `go.mod` file, there are also packages obtained as a result of generation based on protobuf contracts. These contracts are generated on a specific/static version of the applications: `protoc=v36.1`, `protoc-gen-go=v1.36.12` and package versions. This makes it possible to compare the hash sums of downloaded contracts and existing generated packages to verify their authenticity.

1. Proto repository [github.com/meshtastic/protobufs@v2.8.3](https://github.com/meshtastic/protobufs/tree/v2.8.3)

### Makefile

There are a number of dependencies that are separate applications that provide additional information about the quality of the code or are used for code generation. These applications are not entered into the project, but are loaded via the `make install-deps` command. The list of applications is as follows:

1. golangci-lint [github.com/golangci/golangci-lint@v2.1.2](https://github.com/golangci/golangci-lint/tree/v2.1.2)
2. go-cover-treemap [github.com/nikolaydubina/go-cover-treemap@v1.4.2](https://github.com/nikolaydubina/go-cover-treemap/tree/v1.4.2)
3. protoc-gen-go [google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12](https://pkg.go.dev/google.golang.org/protobuf@v1.36.12/cmd/protoc-gen-go)

## How it works

> [!WARNING]
> The QB-problem does not hide your addresses (IP, PK) from other network participants, it hides the fact of your communication with its participants! If one of the subscribers (who was on the friends list) is compromised, the global observer will have information about your addresses and message history with this subscriber.
>
> If a friend is compromised, the global observer will also have the opportunity to carry out active observations, which will be related to measuring the size of your queue and identifying additional connections with other network participants. To avoid this, it is recommended to set the `qbp_consumers` parameter in `hlk.yml`, which will be `>=` the number of friends.

The Hidden Lake assigns the task of anonymity to the `QB-problem` (queue based).

<table>
<tr>
  <th>Actions within the QB-problem</th>
  <th>Figure QB-network with three nodes</th>
</tr>
<tr>
<td>
	<ol>
	  <li>Each message <b>m</b> is encrypted with the recipient's key <b>k</b>: <b>c = Ek(m)</b></li>
	  <li>Message <b>c</b> is sent during period <b>= T</b> to all network participants</li>
	  <li>The period <b>T</b> of one participant is independent of the periods <b>T1, T2, ..., Tn</b> of other participants</li>
	  <li>If there is no message for the period <b>T</b>, then a false message <b>v</b> is sent to the network without a recipient (with a random key <b>r</b>): <b>c = Er(v)</b></li>
	  <li>Each participant tries to decrypt the message they received from the network: <b>m = Dk(c)</b></li>
	</ol>
</td>
<td>
	<p align="left">----------------------------------------------------------------</p>
	<img src="images/hl_qbp.png" alt="hl_qbp.png"/>
	<p align="right">----------------------------------------------------------------</p>
</td>
</tr>
</table>

> [!NOTE]
> More information about Hidden Lake and QB-problem in white paper: [hidden_lake_anonymous_network.pdf](docs/hidden_lake_anonymous_network.pdf)

## List of applications

1. Kernel:
	* [HLK](cmd/hlk) - anonymizes traffic using the QB-problem
2. Helpers:
	* [HLH=keyops](cmd/hlh/hlh-keyops) - generate / encapsulate / decapsulate key operations
	* [HLH=composite](cmd/hlh/hlh-composite) - runs many HL services as one application
3. Clients:
	* [HLC=gui](cmd/hlc/hlc-gui) - GUI client written in Go &amp; Fyne
	* [HLC=tui](cmd/hlc/hlc-tui) - TUI client written in Go &amp; Bubbletea
	* [HLC=web](cmd/hlc/hlc-web) - Web GUI client written in Go
4. Services:
	* [HLS=notifier](cmd/hls/hls-notifier) - send and recv notification bytes
	* [HLS=publisher](cmd/hls/hls-publisher) - push and load publications by options
	* [HLS=filesharer](cmd/hls/hls-filesharer) - view storage and download files 
5. Adapters:
	* [HLA=tcp](cmd/hla/hla-tcp) - adapts HL traffic over TCP protocol
	* [HLA=tor](cmd/hla-tor) - adapts HL traffic over Tor network
	* [HLA=udpdht](cmd/hla/hla-udpdht) - adapts HL traffic over Bittorrent/DHT protocol & UDP hole punching method
	* [HLA=http](cmd/hla/hla-http) - adapts HL traffic over HTTP protocol
	* [HLA=https](cmd/hla/hla-https) - adapts HL traffic over HTTPS protocol
	* [HLA=meshtastic](cmd/hla/hla-meshtastic) - adapts HL traffic over Meshtastic/LoRa radio communication

## Build and run

> [!IMPORTANT]
> As an additional level of security, it is recommended to run the Hidden Lake anonymous network in a virtual machine. This will make it possible to secure the main execution environment if vulnerabilities are found in HL, and it will also hide the operation/interaction of HL services from the main execution environment.

Launching an anonymous network is primarily the launch of an `HLH=composite` application. You can edit the list of running services using the `hlh-composite.yml` file. There are two ways to run HLH=composite: from `source code` or from a `pre-built release`. 

### 1. Running from source code

```bash
$ go install github.com/number571/hidden-lake/cmd/hlh/hlh-composite@latest
$ hlh-composite
```

### 2. Running from pre-built release

```bash
$ wget https://github.com/number571/hidden-lake/releases/latest/download/hlh-composite_amd64_linux
$ chmod +x hlh-composite_amd64_linux
$ ./hlh-composite_amd64_linux
```

## Production

The HLK node is easily connected to the production environment through existing adapters. To do this, you just need to specify the `network` at startup. You can find them in the [networks.yml](build/networks.yml) file. 

```bash
$ hlh-composite --network std-network-tcp-cfg0
```

You can also create your own networks by copying the contents of the networks.yml file to the execution directory, renamed to `hl-networks.yml`. Further, the contents of this file can be overwritten or supplemented.

<p align="center"><img src="cmd/hlk/images/hlk_logger.gif" alt="hlk_logger.gif"/></p>

## Communication

> [!IMPORTANT]
> To ensure backward compatibility, the Hidden Lake network includes a hybrid encryption scheme (`crypto_scheme_type: hybrid`), which generates a private key file (`hlk.key`) and a public key file (`hlk.key.pub`). However, this scheme increases message size due to additional headers (approximately 4 KiB), making it unsuitable for environments with a low MTU or limited bandwidth (such as when using LoRa radio links or UDP-based data transmission protocols). Therefore, in practice, it is recommended to use the symmetric configuration (`crypto_scheme_type: symmetric`), which is set by default when launching `HLK`.

To communicate with other nodes in the network, you must first generate a secret key. This secret key must then be shared with the party you intend to communicate with. This initiates an F2F (node-to-node) "handshake," during which both sides explicitly establish a shared secret key. To add another party's key, you can either use the HLK API or simply edit the `hlk.yml` file and then restart the HLK application.

```bash
$ curl -X POST 'http://localhost:9572/api/config/friends' --data '["<name>", "<key>"]'
```

__Success__. Now you can start communicating! You can write your own applied services over `HLK/HLS API`, use simple `CLI` applications, for example [hlk-cli](cmd/hlk/client/hlk-cli/), [hls-notifier-cli](cmd/hls/hls-notifier/client/hls-notifier-cli/), [hls-filesharer-cli](cmd/hls/hls-filesharer/client/hls-filesharer-cli/), [hls-publisher-cli](cmd/hls/hls-publisher/client/hls-publisher-cli/) or simply use the existing client applications: [hlc-gui](cmd/hlc/hlc-gui/), [hlc-tui](cmd/hlc/hlc-tui/), and [hlc-web](cmd/hlc/hlc-web/).

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=number571/hidden-lake&type=Date)](https://star-history.com/#number571/hidden-lake&Date)

## License

Licensed under the MIT License. See [LICENSE](LICENSE) for the full license text.

**[⬆ back to top](#releases)**
