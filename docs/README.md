## Quick start

__Step 1__. Install and Run HLH=composite (composite of HL services). 

```bash
# Terminal 1 (install & run hlh-composite):
$ go install github.com/number571/hidden-lake/cmd/hlh/hlh-composite@latest
$ hlh-composite --network std-network-tcp-cfg0 # Run HLK, HLA=tcp, HLS=notifier, HLS=publisher, HLS=filesharer ###
```

> The list of networks can be found here: [networks.yml](../build/networks.yml).

__Step 2__. Install and Run HLC=web (HL client). 

```bash
# Terminal 2 (install & run hlc-web):
$ go install github.com/number571/hidden-lake/cmd/hlc/hlc-web@latest
$ hlc-web
```

__Step 3__. Generate a secret and share it with a friend.

```bash
# 1. Create a secret (password with a high entropy)
# 2. Send secret to a friend
# 3. Add secret to a friend's list
```

## For developers

The Hidden Lake anonymous network can be supplemented with new functions and features in several ways:
1. `High-level` method. Write applications and adapters through a microservice architecture. With this method, you can write services in any convenient programming language or technology - you just need to adhere to the `HLS API` / `HLK API`. [Examples](../examples).
2. `Middle-level` method. Use the `pkg/network` package, which is located inside the Hidden Lake project. With this method, you can write applications without using the microservice architecture, but at the same time you gain a dependency on the Go programming language. [Examples](../pkg/network/examples).
3. `Low-level` method. Use the `go-peer` library. With this method, you can significantly customize the behavior and internals of the network, including the ability to eliminate traffic anonymization, leaving only E2E encryption. This approach should be chosen only if compatibility with the Hidden Lake anonymous network specification is not required. [Examples](https://github.com/number571/go-peer/tree/master/pkg/anonymity/qb/examples).
