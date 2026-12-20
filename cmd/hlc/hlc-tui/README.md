# HLC=tui

> Client for anonymous network «Hidden Lake» written in Go &amp; Bubbletea

## Installation

```bash
$ git clone --depth 1 https://github.com/number571/hidden-lake 
$ cd hidden-lake/cmd/hlc/hlc-tui
$ go install .
```

## How it works

The `HLC=tui` connects to four Hidden Lake services: HLK (kernel), HLS=notifier, HLS=publisher, HLS=filesharer. 

- To edit connections / friends lists, used API of the `HLK`
- To ping a friend, used API of the `HLS=notifier`
- To send a text message, used API of the `HLS=publisher `
- To send a file, used API of the `HLS=publisher + HLS=filesharer`

### About file transfer

1. The file is first uploaded to the local storage with HLS=filesharer
2. Then a link to this file is sent to the interlocutor using HLS=messenger
3. The interlocutor in turn downloads the file from the remote storage with HLS=filesharer

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Running options

```bash 
$ hlc-tui -k {{HLK-address}} -n {{HLS=notifier-address}} -p {{HLS=publisher-address}} -f {{HLS=filesharer-address}}
# [-k, --kernel]     = address of the HLK internal address (default localhost:9572)
# [-n, --notifier]   = address of the HLS=notifier internal address (default localhost:9591)
# [-p, --publisher]  = address of the HLS=publisher internal address (default localhost:9551)
# [-f, --filesharer] = address of the HLS=filesharer internal address (default localhost:9541)
```

> [!WARNING]
> Please do not connect to Hidden Lake services outside of the `localhost` environment if you are not sure about the security of your network. Connecting via a local network is not secure if the router is connected to a service provider. Moreover, it is not safe to connect to services from the global network (connect uses pure HTTP protocol)!
