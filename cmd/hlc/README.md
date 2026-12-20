# HLC

> Hidden Lake Clients

<img src="images/hlc_logo.png" alt="hlc_logo.png"/>

`Hidden Lake Clients` are client applications with a ready-made interface for interacting with HLK/HLS.

## List of clients

1. [HLC=gui](hlc-gui) - client written in Go &amp; Fyne
2. [HLC=tui](hlc-tui) - client written in Go &amp; Bubbletea

## Installation

It is necessary to replace `<client>` with an existing client in the list.

```bash
$ git clone --depth 1 https://github.com/number571/hidden-lake 
$ cd hidden-lake/cmd/hlc/hlc-<client>
$ go install .
```
