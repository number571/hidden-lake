# HLH

> Hidden Lake Helpers

<img src="images/hlh_logo.png" alt="hlh_logo.png"/>

`Hidden Lake Helpers` are helper applications that make existing services easier to use. Unlike other types of applications like `HLS` and `HLA`, helper applications are not necessarily services. They can be tool applications and perform only one narrow function (as `HLH=keyops`). Because of this, these applications may differ greatly and may not share common interface features or similar configuration files.

## List of helpers

1. [HLH=composite](hlh-composite) - runs many HL services as one application
2. [HLH=keyops](hlh-keyops) - generate / encapsulate / decapsulate key operations

## Installation

It is necessary to replace `<application>` with an existing helper in the list.

```bash
$ go install github.com/number571/hidden-lake/cmd/hlh/hlh-<application>@latest
```

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)
