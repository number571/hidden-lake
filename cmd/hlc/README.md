# HLC

> Hidden Lake Clients

<img src="images/hlc_logo.png" alt="hlc_logo.png"/>

`Hidden Lake Clients` are client applications with a ready-made interface for interacting with HLK/HLS.

## List of clients

1. [HLC=gui](hlc-gui) - GUI client written in Go &amp; Fyne
2. [HLC=tui](hlc-tui) - TUI client written in Go &amp; Bubbletea
3. [HLC=web](hlc-web) - Web GUI client written in Go

## Installation

It is necessary to replace `<client>` with an existing client in the list.

```bash
$ git clone --depth 1 https://github.com/number571/hidden-lake 
$ cd hidden-lake/cmd/hlc/hlc-<client>
$ go install .
```

> [!NOTE]
> The `HLA=web` client can be installed in the standard way for Go — using the `go install` command. This is possible because the client directly uses the dependencies of the main Hidden Lake module due to the absence of additional dependencies.
