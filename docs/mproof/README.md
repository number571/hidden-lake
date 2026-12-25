# Formal Verification of QB-Network (Hidden Lake) Anonymity in Lean 4

[![Lean 4 Formal Verification](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml/badge.svg)](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml)

<p align="left">
	<strong>English</strong> | <a href="README_RU.md">Русский</a>
</p>

Machine-checked formal proof of anonymity, traffic indistinguishability, broadcast termination, and guaranteed delivery properties for the **QB-net / Hidden Lake** protocol (*Queue-Based Problem*), implemented in the **Lean 4** interactive theorem prover using the **Mathlib** library.

---

## 1. Overview and Project Architecture

The Hidden Lake protocol ensures network participant anonymity and reliable message delivery through a combination of four mechanisms:
1. **Constant-Rate Traffic:** At every tick T, a node transmits exactly one packet of fixed length L bits — either a real message from its queue or cryptographic noise.
2. **Bounded Queue with Overflow Dropping (`ErrQueueLimit`):** When the maximum queue capacity `maxCap` is reached, new messages are dropped locally without altering external network behavior.
3. **Blind Broadcast with Deduplication:** Packets contain no plaintext recipient identifiers, are broadcast to all neighbors in the network graph, and are cached (`seen`) to prevent infinite routing loops.
4. **Hidden Request–Response Binding (`Payload64`):** The correlation between requests (`Fetch`) and responses (`Response`) is concealed inside the encrypted payload.

### File Structure
* `Mproof/QBnet.lean` — formal node model, cryptographic primitives, network graph, inductive path definition (`IsPath`), and proofs of all 10 theorems.
* `Mproof.lean` — verification script that imports the `QBnet` module and verifies the absence of unproven placeholders (`sorry`) via `#print axioms`.

---

## 2. Threat Model

The proofs are constructed against a **global active/insider adversary** with the following capabilities:
* **Global Network Eavesdropping:** The adversary observes all packets transmitted across the network at every tick for all N nodes.
* **Adaptive Workload Control:** The adversary can trigger arbitrary application message-sending schedules (`Schedule`), inducing activity bursts and queue overflows (`maxCap`).
* **Node Compromise (Insider Adversary):** The adversary may control an arbitrary subset of network nodes, possess their decryption keys (`corruptedKeys`), and attempt to decrypt every intercepted packet.
* **Arbitrary Network Topology:** The connection graph among N nodes (`NetworkGraph N`) may contain arbitrary cycles.

---

## 3. Axiomatic Base

All proofs have been verified to be free of extraneous axioms (`sorryAx`). Aside from the standard Lean 4 kernel axioms (`propext`, `Classical.choice`, `Quot.sound`), the model relies on only 5 explicit cryptographic primitives:

| Axiom | Type | Meaning in the Model |
| :--- | :--- | :--- |
| `uniformCipher` | `PMF (Ciphertext L)` | Uniform probability distribution over the set of ciphertexts of fixed length L bits. |
| `probEncrypt` | `Key → Plaintext → PMF (Ciphertext L)` | Probabilistic encryption function (models the Layer 2 cryptographic stack). |
| `encryptIndistinguishable` | `probEncrypt k m = uniformCipher` | **Indistinguishability Axiom:** The ciphertext of any message encrypted under an honest key is indistinguishable from uniform noise. |
| `tryDecrypt` | `Key → Ciphertext L → Option Plaintext` | Attempt to locally decrypt a packet using a node's key. |
| `decryptCorrect` | `c ∈ (probEncrypt pk m).support → tryDecrypt sk c = some m` | Correctness of decryption using a key pair `(pk, sk)` in asymmetric mode or a shared secret key (`pk = sk`) in `symmetric` mode. |

*(Note: Theorems 1, 8, and 9 are proven **unconditionally** and do not depend on any cryptographic axioms).*

---

## 4. Proven Theorems

### Local Node Level
1. **`constantTrafficVolume` (Constant-Rate Traffic Volume)**
   > Over n ticks of operation, a node sends strictly n packets of length L bits into the network, regardless of its queue occupancy.
2. **`trafficIndistinguishableFromNoise` (Basic Sender Anonymity)**
   > The probability distribution of outgoing traffic from a node with any valid initial message queue is strictly identical to the traffic distribution of a silent node (`pureNoiseTrace`).
3. **`adaptiveTrafficIndistinguishable` (Adaptive Anonymity & Queue-Overflow Unobservability)**
   > Even under an arbitrary dynamic application message schedule (`Schedule`) and arbitrary queue overflows (`tryEnqueueMessage`, dropping packets when `length ≥ maxCap`), an external observer cannot distinguish the node's traffic from pure noise.

### Network Level and Unlinkability
4. **`networkTrafficIndistinguishable` (Global Network Unobservability)**
   > The joint traffic distribution of the entire network of N nodes under arbitrary schedules for all participants is identical to that of a completely silent network (`silentNetworkTrace`).
5. **`receiverAnonymity` (Receiver Anonymity)**
   > To a global network observer, the scenario in which sender A encrypts a message under recipient B's key (\(k_B\)) has the exact same traffic distribution as sending to recipient C (\(k_C\)). The adversary's advantage is 0.
6. **`requestResponseUnlinkable` (Request–Response Unlinkability)**
   > An observer cannot distinguish the scenario where node B sends a reply (`isResponse = true`, `reqId`) at tick 1 to node A's request from tick 0, from the scenario where node B does not reply at all and emits dummy noise.
7. **`insiderReceiverAnonymity` (Resistance to Node Compromise)**
   > Even if an adversary possesses the keys of an arbitrary set of compromised nodes (`corruptedKeys`) and attempts to decrypt all network traffic with them, receiver anonymity between honest nodes B and C is fully preserved.

### Routing Correctness and Liveness (Safety & Liveness)
8. **`floodingTerminates` (Broadcast Termination / Safety)**
   > In any network of N nodes containing arbitrary cycles, packet propagation with deduplication (`seen`) is guaranteed to terminate (`frontier = ∅`) in at most N steps, completely preventing infinite broadcast storms.
9. **`floodingReachesPath` (Reachability Along a Path of Length k)**
   > If a directed path `IsPath G origin target k` of length k exists in the network graph G from sender `origin` to node `target`, the packet is guaranteed to reach `target` no later than step k (`target ∈ (runFlood G origin k).visited`).
10. **`guaranteedDelivery` (Guaranteed Delivery & Decryption / Liveness)**
    > For any reachable recipient `target` (via a path of length k ≤ N), the packet is guaranteed to reach the destination in at most N relay steps and be successfully decrypted with the recipient's key `sk_target`.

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
'QBnet.trafficIndistinguishableFromNoise' depends on axioms: [propext, Classical.choice, QBnet.uniformCipher, Quot.sound]
'QBnet.adaptiveTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.encryptIndistinguishable, QBnet.probEncrypt, QBnet.uniformCipher, Quot.sound]
'QBnet.networkTrafficIndistinguishable' depends on axioms: [propext, Classical.choice, QBnet.encryptIndistinguishable, QBnet.probEncrypt, QBnet.uniformCipher, Quot.sound]
'QBnet.receiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.encryptIndistinguishable, QBnet.probEncrypt, QBnet.uniformCipher, Quot.sound]
'QBnet.requestResponseUnlinkable' depends on axioms: [propext, Classical.choice, QBnet.encryptIndistinguishable, QBnet.probEncrypt, QBnet.uniformCipher, Quot.sound]
'QBnet.insiderReceiverAnonymity' depends on axioms: [propext, Classical.choice, QBnet.encryptIndistinguishable, QBnet.probEncrypt, QBnet.tryDecrypt, QBnet.uniformCipher, Quot.sound]
'QBnet.floodingTerminates' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.floodingReachesPath' depends on axioms: [propext, Classical.choice, Quot.sound]
'QBnet.guaranteedDelivery' depends on axioms: [propext, Classical.choice, QBnet.decryptCorrect, QBnet.probEncrypt, QBnet.tryDecrypt, Quot.sound]
```
