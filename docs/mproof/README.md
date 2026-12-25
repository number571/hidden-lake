# Formal Verification of QB-Network (Hidden Lake) Anonymity in Lean 4

[![Lean 4 Formal Verification](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml/badge.svg)](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml)

<p align="left">
	<strong>English</strong> | <a href="README_RU.md">Русский</a>
</p>

Machine-checked formal proof of computational anonymity, traffic indistinguishability, broadcast termination, deduplicated multi-tick relay security, and guaranteed delivery for the **QB-net / Hidden Lake** protocol (*Queue-Based Problem*), implemented in the **Lean 4** interactive theorem prover using the **Mathlib** library.

---

## 1. Overview and Project Architecture

The Hidden Lake protocol ensures network participant anonymity and reliable message delivery through a combination of four mechanisms:
1. **Constant-Rate Traffic:** At every tick $T$, a node transmits exactly one packet of fixed length $L$ bits — either a real message from its queue or cryptographic noise.
2. **Bounded Queue with Overflow Dropping (`ErrQueueLimit`):** When the maximum queue capacity `maxCap` is reached, new messages are dropped locally without altering external network behavior.
3. **Blind Broadcast with Deduplication (`seen`):** Packets contain no plaintext recipient identifiers, are broadcast to all neighbors in the network graph, and are cached (`seen`) to prevent infinite routing loops and filter duplicate relays.
4. **Hidden Adaptive Request–Response Binding (`Payload64`):** The correlation between requests (`isResponse = false`, `headAction`) and adaptive replies (`isResponse = true`) is concealed inside the encrypted payload.

### File Structure
* `Mproof/QBnet.lean` — formal node model, computational cryptographic primitives (`IND$-CPA` + `IK-CPA`), network graph, inductive path definition (`IsPath`), symbolic multi-tick relay & active MITM simulation (`PacketId`, `ActiveAdversary`), asynchronous jitter & timing model (`TimedPacket`, `NetworkTimingProfile`), and proofs of all 16 theorem groups (17 theorems in total).
* `Mproof.lean` — verification script that imports the `QBnet` module and verifies the absence of unproven placeholders (`sorry`) via `#print axioms`.

---

## 2. Threat Model

The proofs are constructed against a **global active/adaptive/insider adversary** with the following capabilities:
* **Global Network Eavesdropping:** The adversary observes all packets transmitted across all edges of the network at every tick for all $N$ nodes, including repeated ciphertexts generated during flooding.
* **Adaptive Workload & Reply Control:** The adversary can trigger arbitrary dynamic application message-sending schedules (`Schedule`, `AdaptiveNetworkSchedule`) dependent on prior intercepted traffic history, inducing activity bursts and queue overflows (`maxCap`).
* **Node Compromise (Insider Adversary):** The adversary may control an arbitrary subset of network nodes, possess their decryption keys (`corruptedKeys`), and attempt to decrypt every intercepted packet.
* **Active Network Manipulation (MITM / Dolev–Yao):** The adversary may intercept, selectively drop, arbitrarily delay, replay, and inject forged or spam ciphertexts into node queues (`ActiveAdversary`) to induce `ErrQueueLimit` overflows.
* **Arbitrary Network Topology:** The connection graph among $N$ nodes (`NetworkGraph N`) may contain arbitrary cycles.
* **Timing Side-Channels & Network/OS Jitter:** The adversary records exact microsecond/nanosecond arrival timestamps (`TimedPacket`) for every transmitted packet across all nodes, attempting to correlate random network latency or OS scheduling jitter (`NetworkTimingProfile`) with message origination.

---

## 3. Axiomatic Base

All proofs have been verified to be free of extraneous axioms (`sorryAx`). Aside from the standard Lean 4 kernel axioms (`propext`, `Classical.choice`, `Quot.sound`), the model relies on explicit cryptographic primitives capturing **IND$-CPA** (ciphertext indistinguishability from uniform random strings) and **IK-CPA** (Key-Privacy):

| Axiom | Type | Meaning in the Model |
| :--- | :--- | :--- |
| `uniformCipher` | `PMF (Ciphertext L)` | Uniform probability distribution over the set of ciphertexts of fixed length $L$ bits. |
| `uniformRand` | `PMF (Randomness L)` | Uniform probability distribution over cryptographic nonces/IVs of length $L$ bits. |
| `detEncrypt` | `Key → Plaintext → Randomness L → Ciphertext L` | Deterministic encryption algorithm parameterized by a nonce `r`. |
| `tryDecrypt` | `Key → Ciphertext L → Option Plaintext` | Deterministic local decryption attempt using a node's key. |
| `IsKeyPair` | `Key → Key → Prop` | Relation linking encryption and decryption keys (symmetric or asymmetric mode). |
| `decryptCorrect` | `IsKeyPair pk sk → tryDecrypt sk (detEncrypt pk m r) = some m` | Correctness of decryption with a matching key pair. |
| `CompIndist` | `List Key → PMF α → PMF α → Prop` | Computational indistinguishability relation relative to an adversary holding `corruptedKeys` (with reflexivity, symmetry, transitivity, and monadic bind closure `compIndistBind`). |
| `encryptIndistinguishable` | `Uncompromised k ck → CompIndist ck (probEncrypt k m) uniformCipher` | **IND$-CPA + IK-CPA Axiom:** Encryption under any uncompromised key `k` is computationally indistinguishable from uniform noise, hiding both plaintext `m` and recipient key `k`. |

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
'QBnet.trafficIndistinguishableFromNoise' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.uniformCipher, Quot.sound]
'QBnet.adaptiveTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.networkTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.receiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.adaptiveNetworkUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.adaptiveRequestResponseUnlinkable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.tryDecrypt, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.insiderReceiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.tryDecrypt, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.floodingTerminates' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.floodingReachesPath' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.guaranteedDelivery' depends on axioms: [propext, Classical.choice, QBnet.IsKeyPair, QBnet.decryptCorrect, QBnet.detEncrypt, QBnet.tryDecrypt, Quot.sound]
'QBnet.boundedQueueAdmission' depends on axioms: [propext]
'QBnet.dedupRelayTickUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.globalFloodingIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.globalFloodingReceiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.compIndistSymm, QBnet.compIndistTrans, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.activeAdversaryUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
'QBnet.timedNetworkUnobservable' depends on axioms: [propext, Classical.choice, QBnet.CompIndist, QBnet.compIndistBind, QBnet.compIndistRefl, QBnet.detEncrypt, QBnet.encryptIndistinguishable, QBnet.uniformCipher, QBnet.uniformRand, Quot.sound]
```
