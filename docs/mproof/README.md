# Formal Verification of QB-Network (Hidden Lake) Anonymity in Lean 4

[![Lean 4 Formal Verification](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml/badge.svg)](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml)

<p align="left">
	<strong>English</strong> | <a href="README_RU.md">Русский</a>
</p>

Machine-checked formal proof of computational anonymity, traffic indistinguishability, broadcast termination, deduplicated multi-tick relay security, PoW throughput resilience, transport-layer metadata privacy, and guaranteed delivery under bounded DoS for the **QB-net / Hidden Lake** protocol (*Queue-Based Problem*), implemented in the **Lean 4** interactive theorem prover using the **Mathlib** library.

---

## 1. Overview and Project Architecture

The Hidden Lake protocol ensures network participant anonymity and reliable message delivery through a combination of five mechanisms:
1. **Constant-Rate Traffic & PoW Noise Pool (`fRandPool`):** At every tick $T$, a node transmits one packet of fixed length $L$ bits satisfying Proof-of-Work (`hasValidPoW`) — either a real message from `mainQueue` or precomputed PoW noise from `randPool`.
2. **Bounded Queue with Overflow Dropping (`ErrQueueLimit`):** When the maximum queue capacity `maxCap` is reached, new messages are dropped locally without altering external network behavior.
3. **Blind Broadcast with Deduplication (`seen`):** Packets contain no plaintext recipient identifiers, are broadcast directly across all edges in the network graph (bypassing transit QB-queues), and are cached (`seen`) to prevent infinite routing loops and filter duplicate relays.
4. **Hidden Adaptive Request–Response Binding (`Payload64`):** The correlation between requests (`isResponse = false`, `headAction`) and adaptive replies (`isResponse = true`) is concealed inside the encrypted payload.
5. **Transport-Layer Framing & Edge Filtering (`WireFrame` / `puzzle.Verify`):** Packets are wrapped in static HTTP/TLS transport frames (`POST /adapter/produce`) and filtered by PoW validity and channel buffer capacity (`canDeliver`) at adapter boundaries.

### File Structure
* `Mproof/QBnet.lean` — formal node model, computational cryptographic primitives (`IND$-CPA` + `IK-CPA` + `hasValidPoW`), network graph, inductive path definitions (`IsPath`, `IsUncongestedPath`), symbolic multi-tick relay & combined active MITM/DoS simulation (`PacketId`, `ActiveAdversary`, `CombinedAdversary`), asynchronous jitter & timing model (`TimedPacket`, `NetworkTimingProfile`), PoW throughput budget (`TimedNodeState`), transport framing (`WireFrame`), and proofs of all **18 theorem groups (24 theorems in total)**.
* `Mproof.lean` — verification script that imports the `QBnet` module and verifies the absence of unproven placeholders (`sorry`) via `#print axioms`.

---

## 2. Threat Model

The proofs are constructed against a **global active/adaptive/insider adversary** with the following capabilities:
* **Global Network Eavesdropping:** The adversary observes all packets transmitted across all edges of the network at every tick for all $N$ nodes, including repeated ciphertexts generated during flooding and static transport headers (`WireFrame`).
* **Adaptive Workload & Reply Control:** The adversary can trigger arbitrary dynamic application message-sending schedules (`Schedule`, `AdaptiveNetworkSchedule`) dependent on prior intercepted traffic history, inducing activity bursts and queue overflows (`maxCap`).
* **Node Compromise (Insider Adversary):** The adversary may control an arbitrary subset of network nodes, possess their decryption keys (`corruptedKeys`), and attempt to decrypt every intercepted packet.
* **Combined Active Network Manipulation & DoS (MITM / Dolev–Yao):** The adversary may intercept, selectively drop, arbitrarily delay, replay, and inject forged PoW-valid spam ciphertexts into both external network adapters and compromised local applications (`ActiveAdversary`, `CombinedAdversary`) to induce `ErrQueueLimit` or adapter channel buffer overflows (`canDeliver`).
* **Arbitrary Network Topology:** The connection graph among $N$ nodes (`NetworkGraph N`) may contain arbitrary cycles.
* **Timing Side-Channels & Network/OS Jitter:** The adversary records exact microsecond/nanosecond arrival timestamps (`TimedPacket`) for every transmitted packet across all nodes, attempting to correlate random network latency or OS scheduling jitter (`NetworkTimingProfile`) with message origination.

---

## 3. Axiomatic Base

All proofs have been verified to be free of extraneous axioms (`sorryAx`). Aside from the standard Lean 4 kernel axioms (`propext`, `Classical.choice`, `Quot.sound`), the model relies on explicit cryptographic primitives capturing **IND$-CPA** (ciphertext indistinguishability from uniform random strings) and **IK-CPA** (Key-Privacy):

| Axiom | Type | Meaning in the Model |
| :--- | :--- | :--- |
| `hasValidPoW` | `Ciphertext L → Prop` | Proof-of-Work validity predicate (`pkg/crypto/puzzle`): packet hash meets network target difficulty. |
| `uniformPoWCipher` | `PMF (Ciphertext L)` | Uniform probability distribution over valid-PoW ciphertexts of fixed length $L$ bits. |
| `uniformPoWCipherValid` | `c ∈ uniformPoWCipher.support → hasValidPoW c` | Every sample from reference noise satisfies Proof-of-Work verification. |
| `uniformRand` | `PMF (Randomness L)` | Uniform probability distribution over cryptographic nonces/IVs of length $L$ bits. |
| `detEncrypt` | `Key → Plaintext → Randomness L → Ciphertext L` | Deterministic encryption algorithm parameterized by a nonce `r`. |
| `tryDecrypt` | `Key → Ciphertext L → Option Plaintext` | Deterministic local decryption attempt using a node's key. |
| `IsKeyPair` | `Key → Key → Prop` | Relation linking encryption and decryption keys (symmetric or hybrid mode). |
| `decryptCorrect` | `IsKeyPair pk sk → tryDecrypt sk (detEncrypt pk m r) = some m` | Correctness of decryption with a matching key pair. |
| `encryptValidPoW` | `hasValidPoW (detEncrypt k m r)` | Every encrypted packet satisfies Proof-of-Work verification. |
| `CompIndist` | `List Key → PMF α → PMF α → Prop` | Computational indistinguishability relation relative to an adversary holding `corruptedKeys` (with reflexivity, symmetry, transitivity, and monadic bind closure `compIndistBind`). |
| `encryptIndistinguishable` | `Uncompromised k ck → CompIndist ck (probEncrypt k m) uniformPoWCipher` | **IND$-CPA + IK-CPA Axiom:** Encryption under any uncompromised key `k` is computationally indistinguishable from valid-PoW uniform noise, hiding both plaintext `m` and recipient key `k`. |

*(Note: Theorems 1, 8, 9, and 10b are proven **unconditionally** and do not depend on any cryptographic axioms).*

---

## 4. Proven Theorems

### Local Node Level
1. **`constantTrafficVolume` (Constant-Rate Traffic Volume)**
   > Over $n$ ticks of operation, a node sends strictly $n$ packets of length $L$ bits into the network, regardless of its queue occupancy.
2. **`trafficIndistinguishableFromNoise` (Basic Sender Anonymity)**
   > The probability distribution of outgoing traffic from a node with any valid initial message queue is computationally indistinguishable (`CompIndist ck`) from the traffic distribution of a silent node (`pureNoiseTrace`).
3. **`adaptiveTrafficIndistinguishable` (Adaptive Anonymity & Queue-Overflow Unobservability)**
   > Even under an arbitrary dynamic application message schedule (`Schedule`) and arbitrary queue overflows (`tryEnqueueMessage`, dropping packets when `length ≥ maxCap`), an external observer cannot distinguish the node's traffic from pure noise.

### Network Level, Adaptive Replies & Insider Security
4. **`networkTrafficIndistinguishable` (Global Network Unobservability)**
   > The joint traffic distribution of the entire network of $N$ nodes under arbitrary schedules for all participants is computationally indistinguishable from that of a completely silent network (`silentNetworkTrace`).
5. **`receiverAnonymity` (Receiver Anonymity)**
   > To a global network observer, the scenario in which sender $A$ encrypts a message under uncompromised recipient $B$'s key ($k_B$) is computationally indistinguishable from sending to uncompromised recipient $C$ ($k_C$).
6. **`adaptiveNetworkUnobservable` (6a: Adaptive Network Unobservability)**
   > Even when applications dynamically decide when and what to send based on decrypting previously observed network traffic (`AdaptiveNetworkSchedule`), the overall network trace remains computationally indistinguishable from pure noise.
7. **`adaptiveRequestResponseUnlinkable` (6b: Adaptive Request–Response Unlinkability)**
   > An observer cannot distinguish the scenario where Bob monitors the network, decrypts Alice's `Payload64` request (`reqId`) with $sk_B$, and adaptively sends a reply (`isResponse = true`, `reqId`) under $k_A$ at tick 1, from the scenario where Bob remains silent.
8. **`insiderReceiverAnonymity` (7: Resistance to Node Compromise)**
   > Even if an adversary possesses the keys of an arbitrary set of compromised nodes (`corruptedKeys`) and attempts to decrypt every intercepted packet at every tick, receiver anonymity between honest nodes $B$ and $C$ is fully preserved.

### Routing Correctness, Liveness & Multi-Tick Flooding Relay
9. **`floodingTerminates` (8: Broadcast Termination / Safety)**
   > In any network of $N$ nodes containing arbitrary cycles, packet propagation with deduplication (`seen`) is guaranteed to terminate (`frontier = ∅`) in at most $N$ steps, completely preventing infinite broadcast storms.
10. **`floodingReachesPath` (9: Reachability Along a Path of Length $k$)**
    > If a directed path `IsPath G origin target k` of length $k$ exists in the network graph $G$ from sender `origin` to node `target`, the packet is guaranteed to reach `target` no later than step $k$ (`target ∈ (runFlood G origin k).visited`).
11. **`guaranteedDelivery` (10a: Guaranteed Delivery & Decryption / Liveness)**
    > For any reachable recipient `target` (via a path of length $k \le N$), the packet is guaranteed to reach the destination in at most $N$ relay steps and be successfully decrypted with the recipient's key `sk_target`.
12. **`boundedQueueAdmission` (10b: Bounded-Queue Admission Guarantee)**
    > Whenever a node's current queue length is strictly less than `maxCap`, an incoming message is guaranteed to be enqueued without triggering `ErrQueueLimit`.
13. **`dedupRelayTickUnobservable` (11: Single-Tick Dedup & Flooding Relay Unobservability)**
    > Even when identical concrete ciphertexts are duplicated across all outgoing edges of graph $G$ and deterministically filtered via each neighbor's `seen` cache, the single-tick network emission trace is computationally indistinguishable from a silent network.
14. **`globalFloodingIndistinguishable` & `globalFloodingReceiverAnonymity` (12a & 12b: Multi-Tick Asynchronous Flooding Unobservability & Receiver Anonymity)**
    > Across an arbitrary number of ticks $n$, even when transit relays propagate asynchronously across all edges of graph $G$ in a single cascade round (bypassing local QB-queues and deduplicating via `seen`), a global passive observer tracking exact repeated ciphertexts on every edge cannot distinguish real multi-hop traffic from ideal noise flooding, nor distinguish whether sender $A$ communicated with honest recipient $B$ ($k_B$) or $C$ ($k_C$).
15. **`activeAdversaryUnobservable` (13: Active MITM & Packet Injection Unobservability)**
    > Even when an active adaptive MITM adversary intercepts, drops, delays, replays packets across any edges of graph $G$, and injects arbitrary spam traffic into node queues to trigger `ErrQueueLimit` overflows, the observed network trace remains computationally indistinguishable from an ideal world where all honest nodes emit pure noise.
16. **`timedNetworkUnobservable` (14: Timing-Attack & Jitter Unobservability)**
    > Even when nodes experience random OS scheduling delays and network propagation jitter (`NetworkTimingProfile`) and a global observer records exact arrival timestamps (`TimedPacket`) for every packet, the joint `(ciphertext, timestamp)` trace remains computationally indistinguishable from a silent network with the same jitter profile, provided jitter is data-independent.
17. **`timedNodeIndistinguishableWhenProvisioned` (15: PoW Throughput & Non-Degradation Anonymity)**
    > When a node's CPU PoW generation budget satisfies `powBudget t ≥ 1` per tick and `maxRandCap ≥ 1`, the precomputed noise pool `fRandPool` never depletes, ticker stalls (`none`) never occur, and the output stream remains computationally indistinguishable from ideal continuous PoW noise.
18. **`lossyNetworkPreservesValidEnv` & `conditionalDeliveryUncongested` (16a & 16b: Anonymity & Conditional Delivery under Adapter Buffer Overflows)**
    > Packet drops caused by finite adapter channel buffers (`canDeliver = false`) preserve global cryptographic indistinguishability (`ValidEnv`), while delivery and decryption at `target` remain guaranteed whenever at least one uncongested path (`IsUncongestedPath`) of length $k \le N$ exists.
19. **`transportFrameIndistinguishable` & `transportFramePreservesPoW` (17a & 17b: Transport-Layer Metadata Indistinguishability & PoW Validity)**
    > Wrapping encrypted packets in static HTTP/TLS transport frames (`WireFrame`, `POST /adapter/produce`) preserves both Proof-of-Work validity (`hasValidPoW`) and computational indistinguishability from framed uniform PoW noise.
20. **`combinedAdversaryUnobservable` & `boundedFloodingDeliveryResilience` (18a & 18b: Combined MITM + PoW-Flooding Unobservability & Delivery Resilience)**
    > Against a combined active adversary performing delays, dual-contour PoW injections (network & local), and buffer-overflow DoS, network traffic remains indistinguishable from noise; furthermore, when adapter buffer capacity `chanCap` accommodates honest traffic plus bounded adversarial PoW flood (`N + maxAdvPoW ≤ chanCap`), message delivery and decryption are guaranteed.

---

## 5. Local Build and Verification

To verify the proofs locally, install the [elan](https://github.com/leanprover/elan) toolchain manager and run:

```bash
# 1. Download precompiled Mathlib cache (speeds up build by ~20x)
lake exe cache get

# 2. Build the project and verify all proofs
lake build

# 3. Inspect the list of axioms used
lake env lean Mproof.lean
```

### Expected `#print axioms` Output
```text
'QBnet.constantTrafficVolume' depends on axioms: [propext]
'QBnet.trafficIndistinguishableFromNoise' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.uniformPoWCipher, Quot.sound]
'QBnet.adaptiveTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.networkTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.receiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.adaptiveNetworkUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.adaptiveRequestResponseUnlinkable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.tryDecrypt, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.insiderReceiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.tryDecrypt, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.floodingTerminates' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.floodingReachesPath' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.guaranteedDelivery' depends on axioms: [propext, Classical.choice, QBnet.IsKeyPair, QBnet.decryptCorrect, QBnet.detEncrypt, QBnet.tryDecrypt, Quot.sound]
'QBnet.boundedQueueAdmission' depends on axioms: [propext]
'QBnet.dedupRelayTickUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.globalFloodingIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.globalFloodingReceiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.activeAdversaryUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.timedNetworkUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.timedNodeIndistinguishableWhenProvisioned' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.lossyNetworkPreservesValidEnv' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.conditionalDeliveryUncongested' depends on axioms: [propext, Classical.choice, QBnet.IsKeyPair, QBnet.decryptCorrect, QBnet.detEncrypt, QBnet.tryDecrypt, Quot.sound]
'QBnet.transportFrameIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.transportFramePreservesPoW' depends on axioms: [propext, QBnet.detEncrypt, QBnet.encryptValidPoW, QBnet.hasValidPoW]
'QBnet.combinedAdversaryUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformPoWCipher, QBnet.uniformRand, Quot.sound]
'QBnet.boundedFloodingDeliveryResilience' depends on axioms: [propext, Classical.choice, QBnet.IsKeyPair, QBnet.decryptCorrect, QBnet.detEncrypt, QBnet.tryDecrypt, Quot.sound]
```
