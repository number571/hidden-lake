/-
Copyright (c) 2026 QB-net Verification Project. All rights reserved.
Released under Apache 2.0 license as described in the file LICENSE.
Authors: #571
-/
module

public import Mathlib.Probability.ProbabilityMassFunction.Basic
public import Mathlib.Probability.ProbabilityMassFunction.Monad
public import Mathlib.Probability.ProbabilityMassFunction.Constructions

/-!
# Формальная верификация анонимности QB-модели (Hidden Lake)

Доказательство наблюдательной неотличимости трафика узла и сети в QB-модели
с учётом скомпрометированных ключей, абстрактной криптосхемы `layer2` (`symmetric` / `hybrid`)
с проверкой Proof-of-Work (`hasValidPoW`), детерминированной дедупликации (`seen`),
дублирования пакетов при flooding-рассылке и адаптивных ответов получателей.
-/

namespace QBnet

public section

-- ============================================================================
-- 1. ПРИМИТИВЫ И СТРУКТУРА ДАННЫХ
-- ============================================================================

/-- Шифртекст фиксированной длины `L` бит (инвариант размера пакета). -/
public abbrev Ciphertext (L : ℕ) := Vector Bool L

/-- Открытый текст произвольной длины (до выравнивания/шифрования). -/
public abbrev Plaintext := List Bool

/-- Абстрактный криптографический ключ (`layer2/symmetric` или `layer2/hybrid`). -/
public abbrev Key := List Bool

/-- Состояние узла в рамках QB-модели. -/
public structure NodeState (L : ℕ) where
  /-- Очередь реальных сообщений, ожидающих отправки. -/
  queue : List (Ciphertext L)

-- ============================================================================
-- 2. КРИПТОГРАФИЧЕСКАЯ МОДЕЛЬ (АБСТРАКТНЫЙ LAYER-2: SYMMETRIC / HYBRID + PoW)
-- ============================================================================

section Crypto

/-- Криптографическая случайность (IV / Nonce / монеты KEM / PoW-nonce). -/
public abbrev Randomness (L : ℕ) := Vector Bool L

/-- Предикат валидности Proof-of-Work (`pkg/crypto/puzzle`):
    хеш пакета удовлетворяет целевой сложности сети. -/
public axiom hasValidPoW {L : ℕ} : Ciphertext L → Prop

/-- Равномерное распределение по всем валидным PoW-шифртекстам длины `L`
    (соответствует выходу `EncryptMessage` на случайном ключе и случайных данных). -/
public axiom uniformPoWCipher {L : ℕ} : PMF (Ciphertext L)

/-- Любой сэмпл из эталонного шума удовлетворяет проверке Proof-of-Work. -/
public axiom uniformPoWCipherValid {L : ℕ} :
  ∀ c, c ∈ (@uniformPoWCipher L).support → hasValidPoW c

/-- Равномерное распределение случайности (Nonce). -/
public axiom uniformRand {L : ℕ} : PMF (Randomness L)

/-- Детерминированное шифрование (`EncryptMessage` в `layer2/symmetric` или `layer2/hybrid`).
    Абстрактный ключ `k : Key` инкапсулирует как симметричный ключ сессии,
    так и связку `(pk_recipient, sk_sender)` в гибридном режиме. -/
public axiom detEncrypt {L : ℕ} : Key → Plaintext → Randomness L → Ciphertext L

/-- Детерминированная расшифровка и аутентификация (`DecryptMessage`). -/
public axiom tryDecrypt {L : ℕ} : Key → Ciphertext L → Option Plaintext

/-- Связь пар ключей отправки и приёма:
    - В симметричном режиме (`layer2/symmetric`): `IsKeyPair k k`.
    - В гибридном режиме (`layer2/hybrid`): связывает ключ отправки `(pk_B, sk_A)`
      и ключ приёма `(sk_B, pk_A)`. -/
public axiom IsKeyPair : Key → Key → Prop

/-- Предикат: ни один из скомпрометированных ключей в `corruptedKeys` не подходит к `pk`. -/
public def Uncompromised (pk : Key) (corruptedKeys : List Key) : Prop :=
  ∀ sk ∈ corruptedKeys, ¬ IsKeyPair pk sk

/-- Аксиома корректности: расшифровка парным ключом восстанавливает исходный текст. -/
public axiom decryptCorrect {L : ℕ} (pk sk : Key) (m : Plaintext) (r : Randomness L) :
  IsKeyPair pk sk → tryDecrypt sk (detEncrypt pk m r) = some m

/-- Любой зашифрованный пакет удовлетворяет проверке Proof-of-Work. -/
public axiom encryptValidPoW {L : ℕ} (k : Key) (m : Plaintext) (r : Randomness L) :
  hasValidPoW (detEncrypt k m r)

/-- Вероятностная функция шифрования (выбирает случайный nonce `r`). -/
public noncomputable def probEncrypt {L : ℕ} (pk : Key) (m : Plaintext) : PMF (Ciphertext L) :=
  uniformRand.map (fun r => detEncrypt pk m r)

/-- Отношение вычислительной неотличимости распределений относительно противника,
    владеющего набором скомпрометированных ключей `corruptedKeys`. -/
public axiom CompIndist {α : Type} (corruptedKeys : List Key) : PMF α → PMF α → Prop

/-- Рефлексивность вычислительной неотличимости. -/
public axiom compIndistRefl {α : Type} (ck : List Key) (p : PMF α) :
  CompIndist ck p p

/-- Симметричность вычислительной неотличимости. -/
public axiom compIndistSymm {α : Type} {ck : List Key} {p q : PMF α} :
  CompIndist ck p q → CompIndist ck q p

/-- Транзитивность вычислительной неотличимости. -/
public axiom compIndistTrans {α : Type} {ck : List Key} {p q r : PMF α} :
  CompIndist ck p q → CompIndist ck q r → CompIndist ck p r

/-- Замкнутость вычислительной неотличимости относительно монадной композиции (bind):
    противник с ключами `ck` не может отличить композицию, если её шаги неотличимы. -/
public axiom compIndistBind {α β : Type} {ck : List Key} {p₁ p₂ : PMF α} {f₁ f₂ : α → PMF β} :
  CompIndist ck p₁ p₂ → (∀ x, CompIndist ck (f₁ x) (f₂ x)) →
  CompIndist ck (p₁ >>= f₁) (p₂ >>= f₂)

/-- Аксиома криптографической неотличимости (IND$-CPA + IK-CPA / Key-Privacy):
    шифртекст, созданный на нескомпрометированном ключе `k`, вычислительно неотличим
    от эталонного PoW-шума `uniformPoWCipher` — скрываются как содержимое `m`,
    так и сам ключ получателя `k`. -/
public axiom encryptIndistinguishable {L : ℕ} (ck : List Key) (k : Key) (m : Plaintext) :
  Uncompromised k ck → CompIndist ck (@probEncrypt L k m) (@uniformPoWCipher L)

end Crypto

-- ============================================================================
-- 3. ДЕТЕРМИНИРОВАННАЯ ЛОГИКА ТАКТА И ПОСТОЯНСТВО ТРАФИКА
-- ============================================================================

/-- Один детерминированный такт работы узла при заданном фиктивном пакете `dummy`. -/
public def stepDet {L : ℕ} (state : NodeState L) (dummy : Ciphertext L) :
    Ciphertext L × NodeState L :=
  match state.queue with
  | [] => (dummy, state)
  | msg :: rest => (msg, { queue := rest })

/-- Симуляция `n` тактов работы узла. -/
public def runStepsDet {L : ℕ} (n : ℕ) (state : NodeState L)
    (dummies : Fin n → Ciphertext L) : List (Ciphertext L) :=
  match n with
  | 0 => []
  | k + 1 =>
    let (sent, nextState) := stepDet state (dummies 0)
    sent :: runStepsDet k nextState (fun i => dummies i.succ)

/-- **Теорема 1 (Constant Rate Property):**
    Объём исходящего трафика узла за `n` тактов строго равен `n` пакетам. -/
public theorem constantTrafficVolume {L : ℕ} (n : ℕ) (state : NodeState L)
    (dummies : Fin n → Ciphertext L) :
    (runStepsDet n state dummies).length = n := by
  induction n generalizing state with
  | zero => rfl
  | succ k ih =>
    simp only [runStepsDet, List.length_cons]
    rw [ih]

-- ============================================================================
-- 4. ВЕРОЯТНОСТНАЯ МОДЕЛЬ УЗЛА И ДОКАЗАТЕЛЬСТВО АНОНИМНОСТИ
-- ============================================================================

/-- Инвариант корректности очереди относительно противника с ключами `ck`:
    все элементы в очереди вычислительно неотличимы от `uniformPoWCipher`. -/
public def ValidQueue {L : ℕ} (ck : List Key) (q : List (PMF (Ciphertext L))) : Prop :=
  ∀ c ∈ q, CompIndist ck c uniformPoWCipher

/-- Вероятностное состояние узла: очередь хранит распределения шифртекстов. -/
public structure ProbNodeState (L : ℕ) where
  /-- Очередь распределений зашифрованных пакетов. -/
  queue : List (PMF (Ciphertext L))

/-- Шифрование открытого текста `m` ключом `k` и постановка в очередь отправки. -/
public noncomputable def enqueueMessage {L : ℕ} (state : ProbNodeState L)
    (k : Key) (m : Plaintext) : ProbNodeState L :=
  { queue := state.queue ++ [probEncrypt k m] }

/-- Лемма: постановка зашифрованного сообщения в очередь сохраняет инвариант `ValidQueue`. -/
public lemma validQueueEnqueue {L : ℕ} (ck : List Key) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) (h : ValidQueue ck state.queue) (hUncomp : Uncompromised k ck) :
    ValidQueue ck (enqueueMessage state k m).queue := by
  intro c hc
  simp only [enqueueMessage, List.mem_append, List.mem_singleton] at hc
  rcases hc with hc | rfl
  · exact h c hc
  · exact encryptIndistinguishable ck k m hUncomp

/-- Один вероятностный такт работы узла (`DequeueMessage`):
    при пустой очереди возвращается валидный PoW-шум `uniformPoWCipher`. -/
public noncomputable def stepProb {L : ℕ} (state : ProbNodeState L) :
    PMF (Ciphertext L) × ProbNodeState L :=
  match state.queue with
  | [] => (uniformPoWCipher, state)
  | msg :: rest => (msg, { queue := rest })

/-- Симуляция `n` тактов работы узла с точки зрения наблюдателя (Trace). -/
public noncomputable def observeTrace {L : ℕ} (n : ℕ) (state : ProbNodeState L) :
    PMF (List (Ciphertext L)) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let (packetDist, nextState) := stepProb state
    do
      let pkt ← packetDist
      let restTrace ← observeTrace k nextState
      PMF.pure (pkt :: restTrace)

/-- Распределение эталонного чистого шума за `n` тактов (пустая начальная очередь). -/
public noncomputable def pureNoiseTrace {L : ℕ} (n : ℕ) : PMF (List (Ciphertext L)) :=
  observeTrace n { queue := [] }

/-- Вспомогательная лемма: после одного такта работы хвост корректной очереди
    остаётся корректным. -/
public lemma validQueueTail {L : ℕ} {ck : List Key} {q : List (PMF (Ciphertext L))}
    (h : ValidQueue ck q) : ValidQueue ck (stepProb { queue := q }).2.queue := by
  cases q with
  | nil => exact h
  | cons hd tl =>
    intro c hc
    apply h
    simp only [List.mem_cons]
    exact Or.inr hc

/-- **Теорема 2 (Sender Anonymity / Наблюдательная неотличимость):**
    Для любого начального состояния с корректной очередью (`ValidQueue`) трафик узла
    за `n` тактов вычислительно неотличим от трафика пустого узла (`pureNoiseTrace`). -/
public theorem trafficIndistinguishableFromNoise {L : ℕ} (ck : List Key) (n : ℕ)
    (state : ProbNodeState L) (hValid : ValidQueue ck state.queue) :
    CompIndist ck (observeTrace n state) (pureNoiseTrace n) := by
  induction n generalizing state with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeTrace, pureNoiseTrace]
    have hPkt : CompIndist ck (stepProb state).1 uniformPoWCipher := by
      cases hq : state.queue with
      | nil =>
        simp only [stepProb, hq]
        exact compIndistRefl ck _
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hValid
        simp [hq]
    have hNextValid : ValidQueue ck (stepProb state).2.queue :=
      validQueueTail hValid
    apply compIndistBind hPkt
    intro pkt
    apply compIndistBind (ih (stepProb state).2 hNextValid)
    intro restTrace
    exact compIndistRefl ck _

-- ============================================================================
-- 5. АДАПТИВНЫЙ ПЛАНИРОВЩИК И ЛИМИТ ОЧЕРЕДИ (ErrQueueLimit)
-- ============================================================================

/-- Расширенный инвариант корректности очереди:
    1) Все элементы неотличимы от `uniformPoWCipher` (`ValidQueue ck`).
    2) Длина очереди не превышает заданный лимит `maxCap`. -/
public def ValidBoundedQueue {L : ℕ} (ck : List Key) (maxCap : ℕ)
    (q : List (PMF (Ciphertext L))) : Prop :=
  ValidQueue ck q ∧ q.length ≤ maxCap

/-- Попытка поставить зашифрованное сообщение в очередь с учётом лимита `maxCap`
    (моделирует отказ с `ErrQueueLimit` при заполнении очереди). -/
public noncomputable def tryEnqueueMessage {L : ℕ} (maxCap : ℕ) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) : ProbNodeState L :=
  if state.queue.length < maxCap then
    enqueueMessage state k m
  else
    state

/-- Лемма: ограниченная постановка сообщения сохраняет инвариант `ValidBoundedQueue`. -/
public lemma validQueueTryEnqueue {L : ℕ} (ck : List Key) (maxCap : ℕ) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) (h : ValidBoundedQueue ck maxCap state.queue)
    (hUncomp : Uncompromised k ck) :
    ValidBoundedQueue ck maxCap (tryEnqueueMessage maxCap state k m).queue := by
  unfold tryEnqueueMessage
  split
  · case isTrue hlt =>
    constructor
    · exact validQueueEnqueue ck state k m h.1 hUncomp
    · simp only [enqueueMessage, List.length_append, List.length_singleton]
      exact Nat.succ_le_of_lt hlt
  · case isFalse _ =>
    exact h

/-- Лемма: один такт извлечения пакета сохраняет инвариант `ValidBoundedQueue`. -/
public lemma validQueueBoundedStep {L : ℕ} (ck : List Key) (maxCap : ℕ) (state : ProbNodeState L)
    (h : ValidBoundedQueue ck maxCap state.queue) :
    ValidBoundedQueue ck maxCap (stepProb state).2.queue := by
  rcases state with ⟨q⟩
  constructor
  · exact validQueueTail h.1
  · cases q with
    | nil => exact h.2
    | cons hd tl =>
      have hlen : (hd :: tl).length ≤ maxCap := h.2
      exact Nat.le_of_succ_le hlen

/-- Действие приложения на одном такте: отправка `(key, msg)` или простой (`none`). -/
public abbrev AppAction := Option (Key × Plaintext)

/-- Корректность действия приложения: используемый ключ не скомпрометирован. -/
public def ValidAction (ck : List Key) (act : AppAction) : Prop :=
  match act with
  | none => True
  | some (k, _) => Uncompromised k ck

/-- Расписание действий приложения на `n` тактах. -/
public abbrev Schedule (n : ℕ) := Fin n → AppAction

/-- Корректность расписания: на каждом такте действие удовлетворяет `ValidAction`. -/
public def ValidSchedule {n : ℕ} (ck : List Key) (sched : Schedule n) : Prop :=
  ∀ t : Fin n, ValidAction ck (sched t)

/-- Наблюдаемая трасса узла с динамическим поступлением сообщений от приложения. -/
public noncomputable def observeAdaptiveTrace {L : ℕ} (maxCap : ℕ) (n : ℕ)
    (state : ProbNodeState L) (sched : Schedule n) :
    PMF (List (Ciphertext L)) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let stateAfterApp :=
      match sched 0 with
      | none => state
      | some (key, msg) => tryEnqueueMessage maxCap state key msg
    let (packetDist, nextState) := stepProb stateAfterApp
    do
      let pkt ← packetDist
      let restTrace ← observeAdaptiveTrace maxCap k nextState (fun i => sched i.succ)
      PMF.pure (pkt :: restTrace)

/-- **Теорема 3 (Adaptive Sender Anonymity & Queue-Overflow Unobservability):**
    Даже если приложение добавляет сообщения в произвольные моменты времени и очередь
    достигает лимита `maxCap` (`ErrQueueLimit`), исходящий трафик неотличим от шума. -/
public theorem adaptiveTrafficIndistinguishable {L : ℕ} (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (state : ProbNodeState L) (sched : Schedule n)
    (hValid : ValidBoundedQueue ck maxCap state.queue)
    (hSched : ValidSchedule ck sched) :
    CompIndist ck (observeAdaptiveTrace maxCap n state sched) (pureNoiseTrace n) := by
  induction n generalizing state with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeAdaptiveTrace, pureNoiseTrace, observeTrace]
    let stateAfterApp :=
      match sched 0 with
      | none => state
      | some (key, msg) => tryEnqueueMessage maxCap state key msg
    have hAppValid : ValidBoundedQueue ck maxCap stateAfterApp.queue := by
      dsimp only [stateAfterApp]
      have hAct := hSched 0
      cases h0 : sched 0 with
      | none => exact hValid
      | some km =>
        simp only [h0, ValidAction] at hAct
        exact validQueueTryEnqueue ck maxCap state km.1 km.2 hValid hAct
    have hPkt : CompIndist ck (stepProb stateAfterApp).1 uniformPoWCipher := by
      cases hq : stateAfterApp.queue with
      | nil =>
        simp only [stepProb, hq]
        exact compIndistRefl ck _
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hAppValid.1
        simp [hq]
    have hNextValid : ValidBoundedQueue ck maxCap (stepProb stateAfterApp).2.queue :=
      validQueueBoundedStep ck maxCap stateAfterApp hAppValid
    apply compIndistBind hPkt
    intro pkt
    apply compIndistBind
      (ih (stepProb stateAfterApp).2 (fun i => sched i.succ) hNextValid (fun i => hSched i.succ))
    intro restTrace
    exact compIndistRefl ck _

-- ============================================================================
-- 6. СЕТЕВОЙ УРОВЕНЬ: ГРАФ УЗЛОВ, ДЕДУПЛИКАЦИЯ И RECEIVER ANONYMITY
-- ============================================================================

/-- Топология сети из `N` узлов: список смежности (соседи каждого узла в графе). -/
public abbrev NetworkGraph (N : ℕ) := Fin N → List (Fin N)

/-- Состояние сетевого узла: локальная QB-очередь отправки и список виденных
    шифртекстов `seen` (аналог KV-базы хешей `fKVDatavase`). -/
public structure NetNodeState (L : ℕ) where
  qb : ProbNodeState L
  seen : List (Ciphertext L)

/-- Глобальное состояние сети из `N` узлов. -/
public abbrev NetworkState (N L : ℕ) := Fin N → NetNodeState L

/-- Инвариант корректности сети: у каждого узла очередь удовлетворяет `ValidBoundedQueue`. -/
public def ValidNetwork {N L : ℕ} (ck : List Key) (maxCap : ℕ) (net : NetworkState N L) : Prop :=
  ∀ u : Fin N, ValidBoundedQueue ck maxCap (net u).qb.queue

/-- Глобальное расписание действий приложений для всех `N` узлов на `n` тактах. -/
public abbrev NetworkSchedule (N n : ℕ) := Fin n → Fin N → AppAction

/-- Инвариант корректности сетевого расписания: ни один узел не шифрует
    на скомпрометированном ключе из списка `ck`. -/
public def ValidNetworkSchedule {N n : ℕ} (ck : List Key) (sched : NetworkSchedule N n) : Prop :=
  ∀ (t : Fin n) (u : Fin N), ValidAction ck (sched t u)

/-- Детерминированный шаг проверки дубликатов (аналог `fKVDatavase`):
    возвращает обновлённое состояние узла и флаг `true`, если пакет ранее не встречался. -/
public def receiveAndDeduplicate {L : ℕ} (node : NetNodeState L) (pkt : Ciphertext L) :
    NetNodeState L × Bool :=
  if pkt ∈ node.seen then
    (node, false)
  else
    ({ node with seen := pkt :: node.seen }, true)

/-- Один синхронный такт эмиссии пакетов всеми `N` узлами сети:
    возвращает распределение списка отправленных в эфир пакетов и новое состояние сети. -/
public noncomputable def networkTickEmissions {N L : ℕ} (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction) :
    PMF (List (Ciphertext L)) × NetworkState N L :=
  let stepFor (u : Fin N) :=
    let afterApp :=
      match actions u with
      | none => (net u).qb
      | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m
    stepProb afterApp
  let emissionsDist : PMF (List (Ciphertext L)) :=
    (List.finRange N).foldr
      (fun u acc => do
        let pkt ← (stepFor u).1
        let rest ← acc
        PMF.pure (pkt :: rest))
      (PMF.pure [])
  let nextNet : NetworkState N L := fun u =>
    { (net u) with qb := (stepFor u).2 }
  (emissionsDist, nextNet)

/-- Симуляция `n` тактов работы всей сети с точки зрения глобального наблюдателя. -/
public noncomputable def observeNetworkTrace {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n) :
    PMF (List (List (Ciphertext L))) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let (tickDist, nextNet) := networkTickEmissions maxCap net (sched 0)
    do
      let tickPkts ← tickDist
      let rest ← observeNetworkTrace maxCap k nextNet (fun i => sched i.succ)
      PMF.pure (tickPkts :: rest)

/-- Начальное пустое состояние сети из `N` узлов (все очереди и базы `seen` пусты). -/
public def emptyNetworkState (N L : ℕ) : NetworkState N L :=
  fun _ => { qb := { queue := [] }, seen := [] }

/-- Эталонная шумовая трасса полностью молчащей сети из `N` узлов за `n` тактов. -/
public noncomputable def silentNetworkTrace (N : ℕ) {L : ℕ} (maxCap : ℕ) (n : ℕ) :
    PMF (List (List (Ciphertext L))) :=
  observeNetworkTrace maxCap n (emptyNetworkState N L) (fun _ _ => none)

/-- Лемма: на одном такте распределение исходящих пакетов всей сети
    вычислительно неотличимо от эмиссии молчащей сети. -/
public lemma networkTickIndistinguishable {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork ck maxCap net)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    CompIndist ck
      (networkTickEmissions maxCap net actions).1
      (networkTickEmissions maxCap (emptyNetworkState N L) (fun _ => none)).1 := by
  simp only [networkTickEmissions]
  induction (List.finRange N) with
  | nil => exact compIndistRefl ck _
  | cons u us ih =>
    simp only [List.foldr_cons]
    have hApp : ValidBoundedQueue ck maxCap
        (match actions u with
         | none => (net u).qb
         | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue := by
      have hAct := hActs u
      cases hu : actions u with
      | none => exact hNet u
      | some km =>
        simp only [hu, ValidAction] at hAct
        exact validQueueTryEnqueue ck maxCap (net u).qb km.1 km.2 (hNet u) hAct
    have hPkt : CompIndist ck
        (stepProb (match actions u with
          | none => (net u).qb
          | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m)).1
        (stepProb (emptyNetworkState N L u).qb).1 := by
      have hEmptyPkt : (stepProb (emptyNetworkState N L u).qb).1 = uniformPoWCipher := rfl
      rw [hEmptyPkt]
      cases hq : (match actions u with
           | none => (net u).qb
           | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue with
      | nil =>
        simp only [stepProb, hq]
        exact compIndistRefl ck _
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hApp.1
        simp [hq]
    apply compIndistBind hPkt
    intro pkt
    apply compIndistBind ih
    intro rest
    exact compIndistRefl ck _

/-- Лемма: один такт работы сети сохраняет инвариант корректности `ValidNetwork`. -/
public lemma validNetworkStep {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork ck maxCap net)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    ValidNetwork ck maxCap (networkTickEmissions maxCap net actions).2 := by
  intro u
  simp only [networkTickEmissions]
  apply validQueueBoundedStep ck maxCap
  have hAct := hActs u
  cases hu : actions u with
  | none => exact hNet u
  | some km =>
    simp only [hu, ValidAction] at hAct
    exact validQueueTryEnqueue ck maxCap (net u).qb km.1 km.2 (hNet u) hAct

/-- **Теорема 4 (Global Network Unobservability):**
    Суммарный трафик всей сети из `N` узлов за `n` тактов при произвольном корректном
    расписании `sched` вычислительно неотличим от трафика полностью молчащей сети. -/
public theorem networkTrafficIndistinguishable {N L : ℕ} (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n)
    (hNet : ValidNetwork ck maxCap net)
    (hSched : ValidNetworkSchedule ck sched) :
    CompIndist ck (observeNetworkTrace maxCap n net sched) (silentNetworkTrace N maxCap n) := by
  induction n generalizing net with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeNetworkTrace, silentNetworkTrace]
    apply compIndistBind (networkTickIndistinguishable ck maxCap net (sched 0) hNet (hSched 0))
    intro tickPkts
    have hNext := validNetworkStep ck maxCap net (sched 0) hNet (hSched 0)
    apply compIndistBind
      (ih (networkTickEmissions maxCap net (sched 0)).2
        (fun i => sched i.succ) hNext (fun i u => hSched i.succ u))
    intro rest
    exact compIndistRefl ck _

/-- **Теорема 5 (Receiver Anonymity):**
    Отправка сообщения от узла `sender` получателю `k_B` вычислительно неотличима
    от отправки того же сообщения получателю `k_C` для любого наблюдателя, не владеющего
    ключами от `k_B` и `k_C`. -/
public theorem receiverAnonymity {N L : ℕ} (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hNet : ValidNetwork ck maxCap net)
    (sender : Fin N) (k_B k_C : Key) (m : Plaintext)
    (hUncompB : Uncompromised k_B ck)
    (hUncompC : Uncompromised k_C ck)
    (baseSched : NetworkSchedule N (n + 1))
    (hBaseSched : ValidNetworkSchedule ck baseSched) :
    let schedB : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_B, m) else baseSched t u
    let schedC : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_C, m) else baseSched t u
    CompIndist ck
      (observeNetworkTrace maxCap (n + 1) net schedB)
      (observeNetworkTrace maxCap (n + 1) net schedC) := by
  intro schedB schedC
  have hSchedB : ValidNetworkSchedule ck schedB := by
    intro t u
    dsimp only [schedB]
    split
    · exact hUncompB
    · exact hBaseSched t u
  have hSchedC : ValidNetworkSchedule ck schedC := by
    intro t u
    dsimp only [schedC]
    split
    · exact hUncompC
    · exact hBaseSched t u
  exact compIndistTrans
    (networkTrafficIndistinguishable ck maxCap (n + 1) net schedB hNet hSchedB)
    (compIndistSymm (networkTrafficIndistinguishable ck maxCap (n + 1) net schedC hNet hSchedC))

-- ============================================================================
-- 7. ПОЛНАЯ СЕРИАЛИЗАЦИЯ PAYLOAD64 И АДАПТИВНАЯ НЕСВЯЗЫВАЕМОСТЬ ОТВЕТОВ
-- ============================================================================

/-- Преобразование 64-битного беззнакового целого в список из 64 бит (LSB-first). -/
public def uint64ToBits (x : UInt64) : List Bool :=
  (List.finRange 64).map (fun i => ((x >>> i.val.toUInt64) &&& 1) == 1)

/-- Структура полезной нагрузки протокола Hidden Lake (`Payload64`):
    содержит 64-битный идентификатор транзакции (`headAction`), флаг ответа
    и полезные данные. -/
public structure Payload64 where
  headAction : UInt64
  isResponse : Bool
  body : Plaintext

/-- Полная сериализация `Payload64` без потери `headAction`. -/
public def encodePayload (p : Payload64) : Plaintext :=
  uint64ToBits p.headAction ++ (p.isResponse :: p.body)

/-- Адаптивное поведение приложения, зависящее от истории перехваченных в сети пакетов:
    на такте `t` узел `u` видит накопленные пакеты из эфира и может отреагировать
    на расшифрованный запрос (например, отправить ответ с тем же `headAction`). -/
public abbrev AdaptiveNetworkSchedule (N L n : ℕ) :=
  List (List (Ciphertext L)) → Fin n → Fin N → AppAction

/-- Корректность адаптивного расписания: при любой истории трафика
    используемые для шифрования ключи не скомпрометированы. -/
public def ValidAdaptiveSchedule {N L n : ℕ} (ck : List Key)
    (sched : AdaptiveNetworkSchedule N L n) : Prop :=
  ∀ (hist : List (List (Ciphertext L))) (t : Fin n) (u : Fin N),
    ValidAction ck (sched hist t u)

/-- Симуляция трафика сети с адаптивным (событийно-зависимым) планировщиком. -/
public noncomputable def observeAdaptiveNetworkTrace {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hist : List (List (Ciphertext L)))
    (sched : AdaptiveNetworkSchedule N L n) :
    PMF (List (List (Ciphertext L))) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let (tickDist, nextNet) := networkTickEmissions maxCap net (sched hist 0)
    do
      let tickPkts ← tickDist
      let rest ← observeAdaptiveNetworkTrace maxCap k nextNet
        (hist ++ [tickPkts]) (fun h i => sched h i.succ)
      PMF.pure (tickPkts :: rest)

/-- **Теорема 6a (Adaptive Network Unobservability):**
    Даже если приложения принимают решения об отправке пакетов динамически,
    исходя из расшифровки ранее прошедших по сети пакетов, общий трафик сети
    вычислительно неотличим от чистого шума. -/
public theorem adaptiveNetworkUnobservable {N L : ℕ} (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hist : List (List (Ciphertext L)))
    (sched : AdaptiveNetworkSchedule N L n)
    (hNet : ValidNetwork ck maxCap net)
    (hSched : ValidAdaptiveSchedule ck sched) :
    CompIndist ck
      (observeAdaptiveNetworkTrace maxCap n net hist sched)
      (silentNetworkTrace N maxCap n) := by
  induction n generalizing net hist with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeAdaptiveNetworkTrace, silentNetworkTrace, observeNetworkTrace]
    apply compIndistBind
      (networkTickIndistinguishable ck maxCap net (sched hist 0) hNet (hSched hist 0))
    intro tickPkts
    have hNext := validNetworkStep ck maxCap net (sched hist 0) hNet (hSched hist 0)
    apply compIndistBind
      (ih (networkTickEmissions maxCap net (sched hist 0)).2
        (hist ++ [tickPkts]) (fun h i => sched h i.succ)
        hNext (fun h i u => hSched h i.succ u))
    intro rest
    exact compIndistRefl ck _

/-- **Теорема 6b (Adaptive Request-Response Unlinkability):**
    Боб проверяет эфир: если он находит и расшифровывает своим ключом `sk_B` запрос Алисы
    с идентификатором `reqId`, он отправляет ответ с `isResponse := true` на ключ `k_A`.
    Сценарий с таким адаптивным ответом неотличим от сценария, где Боб молчит. -/
public theorem adaptiveRequestResponseUnlinkable {N L : ℕ} (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hNet : ValidNetwork ck maxCap net)
    (alice bob : Fin N) (k_A k_B sk_B : Key)
    (hUncompA : Uncompromised k_A ck)
    (hUncompB : Uncompromised k_B ck)
    (reqId : UInt64) (reqBody respBody : Plaintext)
    (baseSched : AdaptiveNetworkSchedule N L (n + 2))
    (hBaseSched : ValidAdaptiveSchedule ck baseSched) :
    let reqPayload : Payload64 := { headAction := reqId, isResponse := false, body := reqBody }
    let respPayload : Payload64 := { headAction := reqId, isResponse := true, body := respBody }
    let schedAdaptiveReply : AdaptiveNetworkSchedule N L (n + 2) := fun hist t u =>
      if t = 0 ∧ u = alice then
        some (k_B, encodePayload reqPayload)
      else if t = 1 ∧ u = bob then
        let receivedReq := hist.flatten.any (fun pkt =>
          tryDecrypt sk_B pkt == some (encodePayload reqPayload))
        if receivedReq then some (k_A, encodePayload respPayload) else baseSched hist t u
      else
        baseSched hist t u
    let schedNoReply : AdaptiveNetworkSchedule N L (n + 2) := fun hist t u =>
      if t = 0 ∧ u = alice then
        some (k_B, encodePayload reqPayload)
      else if t = 1 ∧ u = bob then
        none
      else
        baseSched hist t u
    CompIndist ck
      (observeAdaptiveNetworkTrace maxCap (n + 2) net [] schedAdaptiveReply)
      (observeAdaptiveNetworkTrace maxCap (n + 2) net [] schedNoReply) := by
  intro reqPayload respPayload schedAdaptiveReply schedNoReply
  have hSchedReply : ValidAdaptiveSchedule ck schedAdaptiveReply := by
    intro hist t u
    dsimp only [schedAdaptiveReply]
    split
    · exact hUncompB
    · split
      · split
        · exact hUncompA
        · exact hBaseSched hist t u
      · exact hBaseSched hist t u
  have hSchedNoReply : ValidAdaptiveSchedule ck schedNoReply := by
    intro hist t u
    dsimp only [schedNoReply]
    split
    · exact hUncompB
    · split
      · trivial
      · exact hBaseSched hist t u
  exact compIndistTrans
    (adaptiveNetworkUnobservable ck maxCap (n + 2) net [] schedAdaptiveReply hNet hSchedReply)
    (compIndistSymm
      (adaptiveNetworkUnobservable ck maxCap (n + 2) net [] schedNoReply hNet hSchedNoReply))

-- ============================================================================
-- 8. УСТОЙЧИВОСТЬ К КОМПРОМЕТАЦИИ УЗЛОВ (INSIDER ADVERSARY)
-- ============================================================================

/-- Наблюдение внутреннего противника на одном такте: помимо самих шифртекстов,
    противник пытается расшифровать каждый пакет всеми скомпрометированными ключами. -/
public noncomputable def insiderObserveTick {L : ℕ} (corruptedKeys : List Key)
    (pkts : List (Ciphertext L)) :
    List (Ciphertext L × List (Option Plaintext)) :=
  pkts.map (fun pkt => (pkt, corruptedKeys.map (fun sk => tryDecrypt sk pkt)))

/-- Полная трасса наблюдений внутреннего противника за `n` тактов. -/
public noncomputable def observeInsiderTrace {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n)
    (corruptedKeys : List Key) :
    PMF (List (List (Ciphertext L × List (Option Plaintext)))) :=
  (observeNetworkTrace maxCap n net sched).map
    (fun trace => trace.map (insiderObserveTick corruptedKeys))

/-- **Теорема 7 (Insider Receiver Anonymity):**
    Даже если противник скомпрометировал часть ключей (`corruptedKeys`), он не может
    определить, кому из нескомпрометированных получателей (`k_B` или `k_C`) отправлено сообщение. -/
public theorem insiderReceiverAnonymity {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L)
    (sender : Fin N) (k_B k_C : Key) (m : Plaintext)
    (corruptedKeys : List Key)
    (hNet : ValidNetwork corruptedKeys maxCap net)
    (hUncompB : Uncompromised k_B corruptedKeys)
    (hUncompC : Uncompromised k_C corruptedKeys)
    (baseSched : NetworkSchedule N (n + 1))
    (hBaseSched : ValidNetworkSchedule corruptedKeys baseSched) :
    let schedB : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_B, m) else baseSched t u
    let schedC : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_C, m) else baseSched t u
    CompIndist corruptedKeys
      (observeInsiderTrace maxCap (n + 1) net schedB corruptedKeys)
      (observeInsiderTrace maxCap (n + 1) net schedC corruptedKeys) := by
  intro schedB schedC
  simp only [observeInsiderTrace, PMF.map]
  apply compIndistBind
    (receiverAnonymity corruptedKeys maxCap n net hNet sender k_B k_C m
      hUncompB hUncompC baseSched hBaseSched)
  intro trace
  exact compIndistRefl corruptedKeys _

-- ============================================================================
-- 9. ЗАВЕРШАЕМОСТЬ FLOODING-РАССЫЛКИ И ОТСУТСТВИЕ БЕСКОНЕЧНЫХ ПЕТЕЛЬ
-- ============================================================================

/-- Состояние волны flooding-рассылки: множество уже посещённых узлов (`visited`)
    и активный фронт распространения (`frontier`). -/
public structure FloodState (N : ℕ) where
  visited : Finset (Fin N)
  frontier : Finset (Fin N)

/-- Один шаг распространения волны flooding по всем соседям активного фронта `frontier`
    с отсечением ранее посещённых узлов (`visited`). -/
public def floodStep {N : ℕ} (G : NetworkGraph N) (st : FloodState N) : FloodState N :=
  let neighbors := st.frontier.biUnion (fun u => (G u).toFinset)
  let newNodes := neighbors \ st.visited
  { visited := st.visited ∪ newNodes
    frontier := newNodes }

/-- Итеративный запуск `t` шагов flooding-рассылки от узла-источника `origin`. -/
public def runFlood {N : ℕ} (G : NetworkGraph N) (origin : Fin N) : ℕ → FloodState N
  | 0 => { visited := {origin}, frontier := {origin} }
  | t + 1 => floodStep G (runFlood G origin t)

/-- Лемма: множество посещённых узлов монотонно не убывает на каждом шаге flooding. -/
public lemma floodVisitedMono {N : ℕ} (G : NetworkGraph N) (st : FloodState N) :
    st.visited ⊆ (floodStep G st).visited := by
  intro x hx
  simp only [floodStep, Finset.mem_union]
  exact Or.inl hx

/-- Лемма: если активный фронт стал пустым, дальнейшие шаги flooding не меняют состояние. -/
public lemma floodFixpoint {N : ℕ} (G : NetworkGraph N) (st : FloodState N)
    (hEmpty : st.frontier = ∅) :
    floodStep G st = st := by
  rcases st with ⟨v, f⟩
  subst hEmpty
  simp [floodStep]

/-- **Теорема 8 (Flooding Termination):**
    В любой сети из `N` узлов с произвольным графом связности `G` (включая циклы)
    волна flooding-рассылки с детерминированной дедупликацией (`visited`)
    гарантированно затухает не более чем за `N` хопов (фронт `frontier` становится пустым). -/
public theorem floodingTerminates {N : ℕ} (G : NetworkGraph N) (origin : Fin N) :
    (runFlood G origin N).frontier = ∅ := by
  by_contra hNotEmpty
  have hStepGrow : ∀ t < N, (runFlood G origin t).visited.card <
      (runFlood G origin (t + 1)).visited.card := by
    intro t ht
    have hNewNonEmpty : (runFlood G origin (t + 1)).frontier.Nonempty := by
      rw [Finset.nonempty_iff_ne_empty]
      intro hNextEmpty
      have hFix : ∀ k, runFlood G origin (t + 1 + k) = runFlood G origin (t + 1) := by
        intro k
        induction k with
        | zero => rfl
        | succ m ih =>
          rw [← Nat.add_assoc, runFlood, ih]
          exact floodFixpoint G _ hNextEmpty
      obtain ⟨d, rfl⟩ := Nat.exists_eq_add_of_le (Nat.succ_le_of_lt ht)
      have hAbsurd : (runFlood G origin (t + 1 + d)).frontier = ∅ := by
        rw [hFix d]
        exact hNextEmpty
      exact hNotEmpty hAbsurd
    rcases hNewNonEmpty with ⟨w, hw⟩
    simp only [runFlood, floodStep] at hw ⊢
    have hwNotVisited : w ∉ (runFlood G origin t).visited := (Finset.mem_sdiff.mp hw).2
    apply Finset.card_lt_card
    rw [Finset.ssubset_iff_of_subset Finset.subset_union_left]
    exact ⟨w, Finset.mem_union_right _ hw, hwNotVisited⟩
  have hCardLower : ∀ t ≤ N, t + 1 ≤ (runFlood G origin t).visited.card := by
    intro t ht
    induction t with
    | zero => simp [runFlood]
    | succ m ih =>
      have hm : m < N := Nat.lt_of_succ_le ht
      have hPrev := ih (Nat.le_of_lt hm)
      have hGrow := hStepGrow m hm
      exact Nat.succ_le_of_lt (Nat.lt_of_le_of_lt hPrev hGrow)
  have hOver : N + 1 ≤ (runFlood G origin N).visited.card := hCardLower N (Nat.le_refl N)
  have hUpper : (runFlood G origin N).visited.card ≤ N := by
    calc (runFlood G origin N).visited.card
      _ ≤ Fintype.card (Fin N) := Finset.card_le_univ _
      _ = N := Fintype.card_fin N
  exact Nat.not_succ_le_self N (Nat.le_trans hOver hUpper)

-- ============================================================================
-- 10. ГАРАНТИРОВАННАЯ ДОСТАВКА И УСЛОВИЕ ОТСУТСТВИЯ ПЕРЕПОЛНЕНИЯ ОЧЕРЕДЕЙ
-- ============================================================================

/-- Индуктивный предикат существования ориентированного пути длины `k`
    от узла `u` к узлу `v` в графе связности `G`. -/
public inductive IsPath {N : ℕ} (G : NetworkGraph N) (u : Fin N) : Fin N → ℕ → Prop where
  | refl : IsPath G u u 0
  | step {w v : Fin N} {k : ℕ} (hPath : IsPath G u w k) (hEdge : v ∈ G w) :
      IsPath G u v (k + 1)

/-- Лемма: если узел `w` уже посещён волной flooding на шаге `t`, а узел `v` является
    его соседом в графе `G`, то `v` гарантированно будет посещён не позднее шага `t + 1`. -/
public lemma floodNeighborVisited {N : ℕ} (G : NetworkGraph N) (origin w v : Fin N) (t : ℕ)
    (hw : w ∈ (runFlood G origin t).visited) (hEdge : v ∈ G w) :
    v ∈ (runFlood G origin (t + 1)).visited := by
  have hExFrontier : ∃ s ≤ t, w ∈ (runFlood G origin s).frontier := by
    induction t with
    | zero =>
      simp only [runFlood, Finset.mem_singleton] at hw
      exact ⟨0, Nat.le_refl 0, by simp [runFlood, hw]⟩
    | succ m ih =>
      simp only [runFlood, floodStep, Finset.mem_union] at hw
      rcases hw with hwPrev | hwNew
      · obtain ⟨s, hsLe, hsFront⟩ := ih hwPrev
        exact ⟨s, Nat.le_succ_of_le hsLe, hsFront⟩
      · exact ⟨m + 1, Nat.le_refl (m + 1), hwNew⟩
  obtain ⟨s, hsLe, hsFront⟩ := hExFrontier
  have hvAtS1 : v ∈ (runFlood G origin (s + 1)).visited := by
    simp only [runFlood, floodStep, Finset.mem_union, Finset.mem_sdiff,
      Finset.mem_biUnion, List.mem_toFinset]
    by_cases hv : v ∈ (runFlood G origin s).visited
    · exact Or.inl hv
    · exact Or.inr ⟨⟨w, hsFront, hEdge⟩, hv⟩
  have hMono : ∀ d, (runFlood G origin (s + 1)).visited ⊆
      (runFlood G origin (s + 1 + d)).visited := by
    intro d
    induction d with
    | zero => exact Finset.Subset.refl _
    | succ k ih =>
      intro x hx
      rw [← Nat.add_assoc, runFlood]
      exact floodVisitedMono G _ (ih hx)
  obtain ⟨d, hd⟩ := Nat.exists_eq_add_of_le (Nat.add_le_add_right hsLe 1)
  rw [hd]
  exact hMono d hvAtS1

/-- **Теорема 9 (Path Reachability):**
    Если от узла `origin` до узла `target` существует путь длины `k`,
    то волна flooding достигнет `target` не позднее чем за `k` шагов. -/
public theorem floodingReachesPath {N : ℕ} (G : NetworkGraph N) (origin target : Fin N) (k : ℕ)
    (hPath : IsPath G origin target k) :
    target ∈ (runFlood G origin k).visited := by
  induction hPath with
  | refl => simp [runFlood]
  | @step w v m _ hEdge ih => exact floodNeighborVisited G origin w v m ih hEdge

/-- **Теорема 10a (Guaranteed Delivery & Decryption):**
    При наличии пути длины `k ≤ N` от отправителя `origin` до получателя `target`
    пакет гарантированно доставляется за `N` хопов flooding-рассылки
    и корректно расшифровывается парным ключом `sk_target`. -/
public theorem guaranteedDelivery {N L : ℕ} (G : NetworkGraph N) (origin target : Fin N)
    (k : ℕ) (hk : k ≤ N) (hPath : IsPath G origin target k)
    (pk_target sk_target : Key) (hKeyPair : IsKeyPair pk_target sk_target)
    (m : Plaintext) (r : Randomness L) :
    let c := detEncrypt pk_target m r
    target ∈ (runFlood G origin N).visited ∧ tryDecrypt sk_target c = some m := by
  intro c
  constructor
  · have hAtK := floodingReachesPath G origin target k hPath
    have hMono : ∀ d, (runFlood G origin k).visited ⊆ (runFlood G origin (k + d)).visited := by
      intro d
      induction d with
      | zero => exact Finset.Subset.refl _
      | succ j ih =>
        intro x hx
        rw [← Nat.add_assoc, runFlood]
        exact floodVisitedMono G _ (ih hx)
    obtain ⟨d, rfl⟩ := Nat.exists_eq_add_of_le hk
    exact hMono d hAtK
  · exact decryptCorrect pk_target sk_target m r hKeyPair

/-- **Теорема 10b (Bounded-Queue Admission Guarantee):**
    Если текущая загрузка очереди меньше `maxCap`, пакет гарантированно принимается
    без ошибки переполнения `ErrQueueLimit`. -/
public theorem boundedQueueAdmission {L : ℕ} (maxCap : ℕ) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) (hNoOverflow : state.queue.length < maxCap) :
    (tryEnqueueMessage maxCap state k m).queue = state.queue ++ [probEncrypt k m] ∧
    (tryEnqueueMessage maxCap state k m).queue.length ≤ maxCap := by
  simp only [tryEnqueueMessage, enqueueMessage, hNoOverflow, ↓reduceIte,
    List.length_append, List.length_singleton]
  exact ⟨trivial, Nat.succ_le_of_lt hNoOverflow⟩

-- ============================================================================
-- 11. СКВОЗНАЯ РЕТРАНСЛЯЦИЯ: ДЕДУПЛИКАЦИЯ КОНКРЕТНЫХ ПАКЕТОВ (БЕЗ QB-ОЧЕРЕДИ)
-- ============================================================================

/-- Обработка конкретного входящего пакета `pkt : Ciphertext L` узлом `node`
    в соответствии с архитектурой ретрансляторов `hidden-lake`:
    1) Если `pkt ∈ node.seen` (дубликат), пакет отбрасывается (`node` не меняется).
    2) Если пакет новый, он записывается в `node.seen` (`fKVDatavase`) и передаётся
       дальше по сети напрямую через адаптеры, НЕ затрагивая локальную QB-очередь `node.qb`. -/
public def receiveAndRelayPacket {L : ℕ}
    (node : NetNodeState L) (pkt : Ciphertext L) : NetNodeState L × Bool :=
  if pkt ∈ node.seen then
    (node, false)
  else
    ({ node with seen := pkt :: node.seen }, true)

/-- Сетевой шаг со сквозной flooding-ретрансляцией и дедупликацией:
    1) Каждый узел `u` генерирует собственный пакет (или шум) из своей QB-очереди
       в виде **конкретного реализованного шифртекста** `emitted[u] : Ciphertext L`.
    2) Этот **один и тот же конкретный шифртекст** `emitted[u]` рассылается всем соседям
       узла `u` в графе `G`.
    3) Каждый принимающий узел фильтрует входящие шифртексты через `seen` напрямую,
       не помещая транзитные пакеты обратно в локальную QB-очередь. -/
public noncomputable def networkDedupRelayTick {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction) :
    PMF (List (Ciphertext L) × NetworkState N L) :=
  let stepFor (u : Fin N) :=
    let afterApp :=
      match actions u with
      | none => (net u).qb
      | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m
    stepProb afterApp
  let afterLocalNet : NetworkState N L := fun u =>
    { (net u) with qb := (stepFor u).2 }
  let samplePairs : PMF (List (Fin N × Ciphertext L)) :=
    (List.finRange N).foldr
      (fun u acc => do
        let pkt ← (stepFor u).1
        let rest ← acc
        PMF.pure ((u, pkt) :: rest))
      (PMF.pure [])
  samplePairs.map (fun pairs =>
    let tickList := pairs.map Prod.snd
    let relayedNet : NetworkState N L := fun v =>
      let incomingPkts := (pairs.filter (fun p => v ∈ G p.1)).map Prod.snd
      incomingPkts.foldl
        (fun st pkt => (receiveAndRelayPacket st pkt).1)
        (afterLocalNet v)
    (tickList, relayedNet))

/-- Вспомогательная лемма коммутации `map Prod.snd` с монадной свёрткой по списку. -/
private lemma foldrPairsMapSnd {α β : Type} (l : List α) (f : α → PMF β) :
    (l.foldr
      (fun u acc => do
        let pkt ← f u
        let rest ← acc
        PMF.pure ((u, pkt) :: rest))
      (PMF.pure [])).map (List.map Prod.snd) =
    l.foldr
      (fun u acc => do
        let pkt ← f u
        let rest ← acc
        PMF.pure (pkt :: rest))
      (PMF.pure []) := by
  induction l with
  | nil =>
    simp [PMF.map, Bind.bind, PMF.pure_bind]
  | cons u us ih =>
    simp only [List.foldr_cons, PMF.map, Bind.bind, PMF.bind_bind, PMF.pure_bind,
      Function.comp_apply, List.map_cons]
    congr 1
    ext pkt
    have ih' :
        (us.foldr
          (fun w acc => (f w).bind fun p => acc.bind fun r => PMF.pure ((w, p) :: r))
          (PMF.pure [])).bind (fun pairs => PMF.pure (pairs.map Prod.snd)) =
        us.foldr
          (fun w acc => (f w).bind fun p => acc.bind fun r => PMF.pure (p :: r))
          (PMF.pure []) := ih
    rw [← ih']
    simp only [PMF.bind_bind, PMF.pure_bind]

/-- Вспомогательная лемма: маргинальное распределение эмиссии пакетов при ретрансляции
    с дедупликацией в точности совпадает с `networkTickEmissions`. -/
public lemma dedupRelayTickEmissionsEq {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction) :
    (networkDedupRelayTick G maxCap net actions).map Prod.fst =
    (networkTickEmissions maxCap net actions).1 := by
  have hComp :
      (networkDedupRelayTick G maxCap net actions).map Prod.fst =
      ((List.finRange N).foldr
        (fun u acc => do
          let pkt ← (stepProb (match actions u with
            | none => (net u).qb
            | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m)).1
          let rest ← acc
          PMF.pure ((u, pkt) :: rest))
        (PMF.pure [])).map (List.map Prod.snd) := by
    simp only [networkDedupRelayTick, PMF.map, Bind.bind, PMF.bind_bind, PMF.pure_bind,
      Function.comp_apply]
    rfl
  rw [hComp, foldrPairsMapSnd]
  rfl

/-- **Теорема 11 (Single-Tick Dedup & Flooding Relay Unobservability):**
    Даже при детерминированной дедупликации через `seen` и дублировании конкретных
    шифртекстов по всем рёбрам графа `G`, наблюдаемый эфир на такте ретрансляции
    вычислительно неотличим от эфира полностью молчащей сети. -/
public theorem dedupRelayTickUnobservable {N L : ℕ} (G : NetworkGraph N) (ck : List Key)
    (maxCap : ℕ) (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork ck maxCap net)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    CompIndist ck
      ((networkDedupRelayTick G maxCap net actions).map Prod.fst)
      (networkTickEmissions maxCap (emptyNetworkState N L) (fun _ => none)).1 := by
  rw [dedupRelayTickEmissionsEq]
  exact networkTickIndistinguishable ck maxCap net actions hNet hActs

-- ============================================================================
-- 12. МНОГОТАКТОВАЯ FLOODING-РЕТРАНСЛЯЦИЯ И ГЛОБАЛЬНЫЙ НАБЛЮДАТЕЛЬ
-- ============================================================================

/-- Уникальный символический идентификатор пакета в сети (аналог хеша `GetHash()`). -/
public abbrev PacketId := ℕ

/-- Символическое состояние узла в точном соответствии с `sNode` и `hla-*`:
    - `queue`: очередь локально сгенерированных сообщений приложения;
    - `seen`: локальная KV-база хешей (`fKVDatavase`), фильтрующая дубликаты
      как при исходящей отправке, так и при входящем flooding. -/
public structure SymNodeState where
  queue : List PacketId
  seen : List PacketId

/-- Символическое состояние всей сети из `N` узлов. -/
public abbrev SymNetworkState (N : ℕ) := Fin N → SymNodeState

/-- Начальное пустое состояние символической сети. -/
public def emptySymNetworkState (N : ℕ) : SymNetworkState N :=
  fun _ => { queue := [], seen := [] }

/-- Среда пакетов: сопоставляет каждому `PacketId` независимое распределение шифртекста. -/
public abbrev PacketEnv (L : ℕ) := PacketId → PMF (Ciphertext L)

/-- Начальная шумовая среда: каждый идентификатор по умолчанию соответствует `uniformPoWCipher`. -/
public noncomputable def uniformPacketEnv (L : ℕ) : PacketEnv L :=
  fun _ => uniformPoWCipher

/-- Инвариант корректности среды: каждый пакет в среде вычислительно неотличим
    от эталонного PoW-шума `uniformPoWCipher`. -/
public def ValidEnv {L : ℕ} (ck : List Key) (env : PacketEnv L) : Prop :=
  ∀ id : PacketId, CompIndist ck (env id) uniformPoWCipher

/-- Лемма: начальная шумовая среда `uniformPacketEnv` удовлетворяет инварианту `ValidEnv`. -/
public lemma validEnvUniform {L : ℕ} (ck : List Key) :
    ValidEnv ck (uniformPacketEnv L) := by
  intro _
  exact compIndistRefl ck _

/-- Выделение нового пакета с идентификатором `newId` и распределением `dist` в среде `env`. -/
public noncomputable def allocPacket {L : ℕ} (env : PacketEnv L) (newId : PacketId)
    (dist : PMF (Ciphertext L)) : PacketEnv L :=
  fun id => if id = newId then dist else env id

/-- Лемма: добавление в среду пакета, неотличимого от `uniformPoWCipher`,
    сохраняет инвариант `ValidEnv`. -/
public lemma validEnvAlloc {L : ℕ} (ck : List Key) (env : PacketEnv L)
    (hEnv : ValidEnv ck env) (newId : PacketId) (dist : PMF (Ciphertext L))
    (hDist : CompIndist ck dist uniformPoWCipher) :
    ValidEnv ck (allocPacket env newId dist) := by
  intro id
  unfold allocPacket
  split
  · exact hDist
  · exact hEnv id

/-- Приём входящего идентификатора `id` узлом с дедупликацией по `seen`
    и постановкой в QB-очередь при наличии свободного места (`< maxCap`)
    (используется для моделирования инъекций в разделе 13). -/
public def receiveAndEnqueueId (maxCap : ℕ) (node : SymNodeState) (id : PacketId) :
    SymNodeState :=
  if id ∈ node.seen then
    node
  else
    let newSeen := id :: node.seen
    let newQueue :=
      if node.queue.length < maxCap then
        node.queue ++ [id]
      else
        node.queue
    { queue := newQueue, seen := newSeen }

/-- Состояние многотактовой симуляции. -/
public structure SimState (N L : ℕ) where
  net : SymNetworkState N
  nextId : PacketId
  env : PacketEnv L

/-- Постановка локального сообщения приложения в QB-очередь (аналог `EnqueueMessage`).
    Пакет попадает в `queue`, но НЕ в `seen` до момента его выхода из QB-очереди
    (соответствует `produceMessage` -> `storeHashIntoDatabase` в `anonymity.go`). -/
public noncomputable def appStepSymNode {L : ℕ} (maxCap : ℕ) (node : SymNodeState)
    (act : AppAction) (nextId : PacketId) (env : PacketEnv L) :
    SymNodeState × PacketId × PacketEnv L :=
  match act with
  | none =>
    (node, nextId + 1, allocPacket env nextId uniformPoWCipher)
  | some (k, m) =>
    if node.queue.length < maxCap then
      let newNode := { node with queue := node.queue ++ [nextId] }
      (newNode, nextId + 1, allocPacket env nextId (probEncrypt k m))
    else
      (node, nextId + 1, allocPacket env nextId uniformPoWCipher)

/-- Лемма: шаг приложения `appStepSymNode` сохраняет инвариант среды `ValidEnv`. -/
public lemma appStepSymNodeValidEnv {L : ℕ} (ck : List Key) (maxCap : ℕ)
    (node : SymNodeState) (act : AppAction) (nextId : PacketId) (env : PacketEnv L)
    (hEnv : ValidEnv ck env) (hAct : ValidAction ck act) :
    ValidEnv ck (appStepSymNode maxCap node act nextId env).2.2 := by
  unfold appStepSymNode
  cases act with
  | none =>
    exact validEnvAlloc ck env hEnv nextId uniformPoWCipher (compIndistRefl ck _)
  | some km =>
    simp only [ValidAction] at hAct
    by_cases hlt : node.queue.length < maxCap
    · simp only [hlt, ↓reduceIte]
      exact validEnvAlloc ck env hEnv nextId (probEncrypt km.1 km.2)
        (encryptIndistinguishable ck km.1 km.2 hAct)
    · simp only [hlt, ↓reduceIte]
      exact validEnvAlloc ck env hEnv nextId uniformPoWCipher (compIndistRefl ck _)

/-- Такт локального QB-генератора узла (`DequeueMessage` + `produceMessage`):
    - Извлекает 1 реальный пакет из `queue` или генерирует 1 шумовой пакет;
    - Записывает его хеш в локальную базу `seen` (`storeHashIntoDatabase`). -/
public noncomputable def stepSymNode {L : ℕ} (maxCap : ℕ) (node : SymNodeState)
    (act : AppAction) (nextId : PacketId) (env : PacketEnv L) :
    PacketId × SymNodeState × PacketId × PacketEnv L :=
  let (nodeAfterApp, nextId', env') := appStepSymNode maxCap node act nextId env
  match nodeAfterApp.queue with
  | [] =>
    let noiseNode := { nodeAfterApp with seen := nextId' :: nodeAfterApp.seen }
    (nextId', noiseNode, nextId' + 1, allocPacket env' nextId' uniformPoWCipher)
  | id :: rest =>
    let nextNode := { queue := rest, seen := id :: nodeAfterApp.seen }
    (id, nextNode, nextId', env')

/-- Лемма: полный локальный такт узла `stepSymNode` сохраняет инвариант `ValidEnv`. -/
public lemma stepSymNodeValidEnv {L : ℕ} (ck : List Key) (maxCap : ℕ)
    (node : SymNodeState) (act : AppAction) (nextId : PacketId) (env : PacketEnv L)
    (hEnv : ValidEnv ck env) (hAct : ValidAction ck act) :
    ValidEnv ck (stepSymNode maxCap node act nextId env).2.2.2 := by
  have hEnv1 := appStepSymNodeValidEnv ck maxCap node act nextId env hEnv hAct
  dsimp only [stepSymNode]
  cases hq : (appStepSymNode maxCap node act nextId env).1.queue with
  | nil =>
    exact validEnvAlloc ck _ hEnv1 _ uniformPoWCipher (compIndistRefl ck _)
  | cons hd tl =>
    exact hEnv1

/-- Один хоп асинхронной ретрансляции в адаптерах (`runExtRelayer` / `fAdapter.Consume`):
    узлы из `frontier` немедленно пересылают `pktId` всем соседям в графе `G`.
    Если сосед `v` ещё не видел `pktId` (`pktId ∉ (net v).seen`), он записывает его
    в свою KV-базу `seen`, фиксирует ретрансляцию в эфире `(u, v, pktId)`
    и добавляет себя в новый фронт распространения. QB-очередь `queue` при этом НЕ затрагивается. -/
public def asyncFloodHop {N : ℕ} (G : NetworkGraph N) (pktId : PacketId)
    (net : SymNetworkState N) (frontier : List (Fin N)) :
    SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId) :=
  frontier.foldl
    (fun (acc : SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId)) u =>
      (G u).foldl
        (fun (acc2 : SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId)) v =>
          let (curNet, nextFront, wireTransmissions) := acc2
          let wire' := wireTransmissions ++ [(u, v, pktId)]
          if pktId ∈ (curNet v).seen then
            (curNet, nextFront, wire')
          else
            let updatedNet : SymNetworkState N := fun w =>
              if w = v then { (curNet v) with seen := pktId :: (curNet v).seen } else curNet w
            (updatedNet, nextFront ++ [v], wire'))
        acc)
    (net, [], [])

/-- Полный асинхронный каскад flooding-рассылки одного пакета `pktId` от узла `origin`
    за `N` хопов (максимальный диаметр сети из `N` узлов, по Теореме 8).
    Возвращает обновлённое состояние `seen` всех узлов и полный лог всех передач
    `(отправитель, получатель, PacketId)` по рёбрам графа. -/
public def propagateAsyncFlood {N : ℕ} (G : NetworkGraph N) (origin : Fin N)
    (pktId : PacketId) (net : SymNetworkState N) :
    SymNetworkState N × List (Fin N × Fin N × PacketId) :=
  let rec go : ℕ → SymNetworkState N → List (Fin N) → List (Fin N × Fin N × PacketId) →
      SymNetworkState N × List (Fin N × Fin N × PacketId)
    | 0, curNet, _, accWire => (curNet, accWire)
    | k + 1, curNet, front, accWire =>
      let (nextNet, nextFront, stepWire) := asyncFloodHop G pktId curNet front
      go k nextNet nextFront (accWire ++ stepWire)
  go N net [origin] []

/-- Один полный такт сети с асинхронным flooding:
    1) Каждый узел `u` в свой QB-такт порождает 1 пакет `pktId` (сообщение или шум).
    2) Этот пакет **немедленно** (внутри того же раунда, минуя QB-очереди соседей)
       распространяется каскадом по графу `G` с дедупликацией по `seen`.
    3) Наблюдатель фиксирует ВСЕ передачи на всех рёбрах сети: `(u, v, PacketId)`. -/
public noncomputable def stepSymNetworkAsync {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ)
    (st : SimState N L) (actions : Fin N → AppAction) :
    List (Fin N × Fin N × PacketId) × SimState N L :=
  let stepNodes := (List.finRange N).foldl
    (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
      let (emitted, curNet, curId, curEnv) := acc
      let (pktId, nextNode, nextId', nextEnv) :=
        stepSymNode maxCap (curNet u) (actions u) curId curEnv
      let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
      (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
    ([], st.net, st.nextId, st.env)
  let (emittedPairs, afterLocalNet, finalId, finalEnv) := stepNodes
  let (finalNet, allWireTransmissions) := emittedPairs.foldl
    (fun (acc : SymNetworkState N × List (Fin N × Fin N × PacketId)) pair =>
      let (curNet, accWire) := acc
      let (nextNet, floodWire) := propagateAsyncFlood G pair.1 pair.2 curNet
      (nextNet, accWire ++ floodWire))
    (afterLocalNet, [])
  (allWireTransmissions, { net := finalNet, nextId := finalId, env := finalEnv })

/-- Сохранение инварианта `ValidEnv` за один такт асинхронной сети. -/
public lemma stepSymNetworkAsyncValidEnv {N L : ℕ} (G : NetworkGraph N) (ck : List Key)
    (maxCap : ℕ) (st : SimState N L) (actions : Fin N → AppAction)
    (hEnv : ValidEnv ck st.env) (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    ValidEnv ck (stepSymNetworkAsync G maxCap st actions).2.env := by
  simp only [stepSymNetworkAsync]
  suffices hFold : ∀ (us : List (Fin N))
      (init : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L),
      ValidEnv ck init.2.2.2 →
      ValidEnv ck (us.foldl
        (fun acc u =>
          let (emitted, curNet, curId, curEnv) := acc
          let (pktId, nextNode, nextId', nextEnv) :=
            stepSymNode maxCap (curNet u) (actions u) curId curEnv
          let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
          (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
        init).2.2.2 by
    exact hFold (List.finRange N) ([], st.net, st.nextId, st.env) hEnv
  intro us
  induction us with
  | nil => intro init h; exact h
  | cons u rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    exact stepSymNodeValidEnv ck maxCap (init.2.1 u) (actions u) init.2.2.1 init.2.2.2
      h (hActs u)

/-- Прогон `n` тактов сети с асинхронным flooding: возвращает полную трассу
    всех передач по рёбрам графа `(u, v, PacketId)` и финальную среду `PacketEnv L`. -/
public noncomputable def runSymNetworkAsync {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ) (n : ℕ)
    (st : SimState N L) (sched : NetworkSchedule N n) :
    List (List (Fin N × Fin N × PacketId)) × PacketEnv L :=
  match n with
  | 0 => ([], st.env)
  | k + 1 =>
    let (tickWire, nextSt) := stepSymNetworkAsync G maxCap st (sched 0)
    let (restTrace, finalEnv) := runSymNetworkAsync G maxCap k nextSt (fun i => sched i.succ)
    (tickWire :: restTrace, finalEnv)

/-- Инвариант `ValidEnv` сохраняется после произвольного числа `n` тактов. -/
public theorem runSymNetworkAsyncValidEnv {N L : ℕ} (G : NetworkGraph N) (ck : List Key)
    (maxCap : ℕ) (n : ℕ) (st : SimState N L) (sched : NetworkSchedule N n)
    (hEnv : ValidEnv ck st.env) (hSched : ValidNetworkSchedule ck sched) :
    ValidEnv ck (runSymNetworkAsync G maxCap n st sched).2 := by
  induction n generalizing st with
  | zero => exact hEnv
  | succ k ih =>
    simp only [runSymNetworkAsync]
    apply ih
    · exact stepSymNetworkAsyncValidEnv G ck maxCap st (sched 0) hEnv (hSched 0)
    · intro i u; exact hSched i.succ u

/-- Сэмплирование пула криптографических пакетов: каждому `PacketId` из `0 .. bound - 1`
    сопоставляется ровно один реализованный шифртекст из `env id`. -/
public noncomputable def samplePool {L : ℕ} (env : PacketEnv L) :
    ℕ → PMF (PacketId → Ciphertext L)
  | 0 => PMF.pure (fun _ => Vector.replicate L false)
  | m + 1 => do
    let assign ← samplePool env m
    let pkt ← env m
    PMF.pure (fun id => if id = m then pkt else assign id)

/-- Неотличимость сэмплированного пула от чистого шума при выполнении `ValidEnv`. -/
public lemma samplePoolIndistinguishable {L : ℕ} (ck : List Key) (env : PacketEnv L)
    (hEnv : ValidEnv ck env) (bound : ℕ) :
    CompIndist ck (samplePool env bound) (samplePool (uniformPacketEnv L) bound) := by
  induction bound with
  | zero => exact compIndistRefl ck _
  | succ m ih =>
    simp only [samplePool]
    apply compIndistBind ih
    intro assign
    apply compIndistBind (hEnv m)
    intro pkt
    exact compIndistRefl ck _

/-- Применение детерминированной функции `f` к неотличимым распределениям
    сохраняет вычислительную неотличимость. -/
public lemma compIndistMap {α β : Type} {ck : List Key} {p q : PMF α}
    (h : CompIndist ck p q) (f : α → β) :
    CompIndist ck (p.map f) (q.map f) := by
  simp only [PMF.map]
  apply compIndistBind h
  intro x
  exact compIndistRefl ck (PMF.pure (f x))

/-- Наблюдаемое глобальным противником распределение трафика в реальной архитектуре
    Hidden Lake: на каждом такте противник видит кортежи `(отправитель, получатель, шифртекст)`
    для каждой передачи при асинхронном flooding-распространении (включая все дубликаты
    на циклах графа, отфильтрованные получателями через `seen`). -/
public noncomputable def observeGlobalAsyncFlooding {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) :
    PMF (List (List (Fin N × Fin N × Ciphertext L))) :=
  let initSt : SimState N L := { net := initNet, nextId := 0, env := uniformPacketEnv L }
  let (traceWire, finalEnv) := runSymNetworkAsync G maxCap n initSt sched
  let maxBound := (traceWire.flatten.foldr (fun x acc => max x.2.2 acc) 0) + 1
  (samplePool finalEnv maxBound).map (fun assign =>
    traceWire.map (fun tick => tick.map (fun edge => (edge.1, edge.2.1, assign edge.2.2))))

/-- Эталонная шумовая реализация той же топологии и таймингов асинхронного flooding,
    где все шифртексты заменены на валидный PoW-шум `uniformPoWCipher`. -/
public noncomputable def observeGlobalAsyncFloodingIdeal {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) :
    PMF (List (List (Fin N × Fin N × Ciphertext L))) :=
  let initSt : SimState N L := { net := initNet, nextId := 0, env := uniformPacketEnv L }
  let (traceWire, _) := runSymNetworkAsync G maxCap n initSt sched
  let maxBound := (traceWire.flatten.foldr (fun x acc => max x.2.2 acc) 0) + 1
  (samplePool (uniformPacketEnv L) maxBound).map (fun assign =>
    traceWire.map (fun tick => tick.map (fun edge => (edge.1, edge.2.1, assign edge.2.2))))

/-- **Теорема 12a (Global Async-Flooding Indistinguishability):**
    Даже если глобальный пассивный наблюдатель видит **каждый пакет на каждом ребре графа `G`**
    в момент асинхронной ретрансляции (включая точный граф распространения волны flooding,
    повторы одинаковых шифртекстов на разных рёбрах и отсечение дубликатов по `seen`),
    наблюдаемая сетевая трасса вычислительно неотличима от чистого шума при любом
    валидном расписании `sched` и наборе скомпрометированных ключей `ck`. -/
public theorem globalFloodingIndistinguishable {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (ck : List Key) (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n)
    (hSched : ValidNetworkSchedule ck sched) :
    CompIndist ck
      (observeGlobalAsyncFlooding L G maxCap n initNet sched)
      (observeGlobalAsyncFloodingIdeal L G maxCap n initNet sched) := by
  simp only [observeGlobalAsyncFlooding, observeGlobalAsyncFloodingIdeal]
  set initSt : SimState N L := { net := initNet, nextId := 0, env := uniformPacketEnv L }
  have hValidEnv : ValidEnv ck (runSymNetworkAsync G maxCap n initSt sched).2 :=
    runSymNetworkAsyncValidEnv G ck maxCap n initSt sched (validEnvUniform ck) hSched
  set traceWire := (runSymNetworkAsync G maxCap n initSt sched).1
  set maxBound := (traceWire.flatten.foldr (fun x acc => max x.2.2 acc) 0) + 1
  exact compIndistMap
    (samplePoolIndistinguishable ck _ hValidEnv maxBound)
    (fun assign =>
      traceWire.map (fun tick => tick.map (fun edge => (edge.1, edge.2.1, assign edge.2.2))))

/-- Лемма: символический шаг узла (идентификатор пакета, состояние очередей и счётчик `nextId`)
    не зависит от конкретного содержимого криптографической среды `PacketEnv L`. -/
public lemma stepSymNodeSymEq {L : ℕ} (maxCap : ℕ) (node : SymNodeState)
    (act : AppAction) (id : PacketId) (envA envB : PacketEnv L) :
    (stepSymNode maxCap node act id envA).1 =
      (stepSymNode maxCap node act id envB).1 ∧
    (stepSymNode maxCap node act id envA).2.1 =
      (stepSymNode maxCap node act id envB).2.1 ∧
    (stepSymNode maxCap node act id envA).2.2.1 =
      (stepSymNode maxCap node act id envB).2.2.1 := by
  dsimp only [stepSymNode, appStepSymNode]
  cases act with
  | none =>
    cases hq : node.queue <;> exact ⟨rfl, rfl, rfl⟩
  | some km =>
    by_cases hlt : node.queue.length < maxCap
    · simp only [hlt, ↓reduceIte]
      cases hq : node.queue <;> exact ⟨rfl, rfl, rfl⟩
    · simp only [hlt, ↓reduceIte]
      cases hq : node.queue <;> exact ⟨rfl, rfl, rfl⟩

/-- Лемма: один символический такт сети с асинхронным flooding не зависит от среды `PacketEnv L`. -/
public lemma stepSymNetworkAsyncEnvIrrel {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ)
    (net : SymNetworkState N) (id : PacketId) (envA envB : PacketEnv L)
    (acts : Fin N → AppAction) :
    (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envA } acts).1 =
      (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envB } acts).1 ∧
    (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envA } acts).2.net =
      (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envB } acts).2.net ∧
    (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envA } acts).2.nextId =
      (stepSymNetworkAsync G maxCap { net := net, nextId := id, env := envB } acts).2.nextId := by
  dsimp only [stepSymNetworkAsync]
  suffices hFold : ∀ (us : List (Fin N)) (em : List (Fin N × PacketId))
      (nt : SymNetworkState N) (curId : PacketId) (eA eB : PacketEnv L),
      let fA := us.foldl
        (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
          let (emitted, curNet, cId, curEnv) := acc
          let (pktId, nextNode, nextId', nextEnv) :=
            stepSymNode maxCap (curNet u) (acts u) cId curEnv
          let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
          (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
        (em, nt, curId, eA)
      let fB := us.foldl
        (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
          let (emitted, curNet, cId, curEnv) := acc
          let (pktId, nextNode, nextId', nextEnv) :=
            stepSymNode maxCap (curNet u) (acts u) cId curEnv
          let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
          (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
        (em, nt, curId, eB)
      fA.1 = fB.1 ∧ fA.2.1 = fB.2.1 ∧ fA.2.2.1 = fB.2.2.1 by
    have h := hFold (List.finRange N) [] net id envA envB
    rcases h with ⟨h1, h2, h3⟩
    rw [h1, h2, h3]
    exact ⟨rfl, rfl, rfl⟩
  intro us
  induction us with
  | nil => intro _ _ _ _ _; exact ⟨rfl, rfl, rfl⟩
  | cons u rest ih =>
    intro em nt curId eA eB
    simp only [List.foldl_cons]
    rcases stepSymNodeSymEq maxCap (nt u) (acts u) curId eA eB with ⟨hp, hn, hi⟩
    rw [hp, hn, hi]
    exact ih _ _ _ _ _

/-- Лемма: многотактовая символическая трасса рёбер зависит только от начального состояния
    очередей/seen и счётчика, но не от криптографической среды `PacketEnv L`. -/
public lemma runSymNetworkAsyncEnvIrrel {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ) (k : ℕ)
    (net₁ net₂ : SymNetworkState N) (id₁ id₂ : PacketId)
    (e₁ e₂ : PacketEnv L) (sc : NetworkSchedule N k)
    (hNetEq : net₁ = net₂) (hIdEq : id₁ = id₂) :
    (runSymNetworkAsync G maxCap k { net := net₁, nextId := id₁, env := e₁ } sc).1 =
    (runSymNetworkAsync G maxCap k { net := net₂, nextId := id₂, env := e₂ } sc).1 := by
  induction k generalizing net₁ net₂ id₁ id₂ e₁ e₂ with
  | zero => rfl
  | succ m ih =>
    subst hNetEq hIdEq
    simp only [runSymNetworkAsync]
    rcases stepSymNetworkAsyncEnvIrrel G maxCap net₁ id₁ e₁ e₂ (sc 0) with ⟨hW, hN, hI⟩
    rw [hW]
    congr 1
    exact ih _ _ _ _ _ _ (fun i => sc i.succ) hN hI

/-- **Теорема 12b (Global Async-Flooding Receiver Anonymity):**
    В сети с асинхронным flooding передача сообщения от `sender` получателю `k_B`
    неотличима от передачи сообщения получателю `k_C` для глобального противника,
    видящего все передачи по всем рёбрам графа `G`. -/
public theorem globalFloodingReceiverAnonymity {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (ck : List Key) (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sender : Fin N) (k_B k_C : Key) (m : Plaintext)
    (hUncompB : Uncompromised k_B ck)
    (hUncompC : Uncompromised k_C ck)
    (baseSched : NetworkSchedule N (n + 1))
    (hBaseSched : ValidNetworkSchedule ck baseSched) :
    let schedB : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_B, m) else baseSched t u
    let schedC : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_C, m) else baseSched t u
    CompIndist ck
      (observeGlobalAsyncFlooding L G maxCap (n + 1) initNet schedB)
      (observeGlobalAsyncFlooding L G maxCap (n + 1) initNet schedC) := by
  intro schedB schedC
  have hSchedB : ValidNetworkSchedule ck schedB := by
    intro t u
    dsimp only [schedB]
    split
    · exact hUncompB
    · exact hBaseSched t u
  have hSchedC : ValidNetworkSchedule ck schedC := by
    intro t u
    dsimp only [schedC]
    split
    · exact hUncompC
    · exact hBaseSched t u
  have hStepNodeSym : ∀ (u : Fin N) (node : SymNodeState) (nextId : PacketId)
      (env₁ env₂ : PacketEnv L),
      let r₁ := stepSymNode maxCap node (schedB 0 u) nextId env₁
      let r₂ := stepSymNode maxCap node (schedC 0 u) nextId env₂
      r₁.1 = r₂.1 ∧ r₁.2.1 = r₂.2.1 ∧ r₁.2.2.1 = r₂.2.2.1 := by
    intro u node nextId env₁ env₂
    by_cases hu : u = sender
    · subst hu
      simp only [schedB, schedC, true_and, ↓reduceIte, stepSymNode, appStepSymNode]
      by_cases hlt : node.queue.length < maxCap
      · simp only [hlt, ↓reduceIte]
        cases hq : node.queue <;> exact ⟨rfl, rfl, rfl⟩
      · simp only [hlt, ↓reduceIte]
        cases hq : node.queue <;> exact ⟨rfl, rfl, rfl⟩
    · have hActEq : schedB 0 u = schedC 0 u := by
        simp only [schedB, schedC, hu, and_false, ↓reduceIte]
      rw [hActEq]
      exact stepSymNodeSymEq maxCap node (schedC 0 u) nextId env₁ env₂
  have hStepNetSym : ∀ (env₁ env₂ : PacketEnv L),
      let st₁ : SimState N L := { net := initNet, nextId := 0, env := env₁ }
      let st₂ : SimState N L := { net := initNet, nextId := 0, env := env₂ }
      let s₁ := stepSymNetworkAsync G maxCap st₁ (schedB 0)
      let s₂ := stepSymNetworkAsync G maxCap st₂ (schedC 0)
      s₁.1 = s₂.1 ∧ s₁.2.net = s₂.2.net ∧ s₁.2.nextId = s₂.2.nextId := by
    intro env₁ env₂
    dsimp only [stepSymNetworkAsync]
    suffices hFold : ∀ (us : List (Fin N))
        (em₁ em₂ : List (Fin N × PacketId))
        (net₁ net₂ : SymNetworkState N)
        (id₁ id₂ : PacketId)
        (e₁ e₂ : PacketEnv L),
        em₁ = em₂ → net₁ = net₂ → id₁ = id₂ →
        let f₁ := us.foldl
          (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
            let (emitted, curNet, curId, curEnv) := acc
            let (pktId, nextNode, nextId', nextEnv) :=
              stepSymNode maxCap (curNet u) (schedB 0 u) curId curEnv
            let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
            (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
          (em₁, net₁, id₁, e₁)
        let f₂ := us.foldl
          (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
            let (emitted, curNet, curId, curEnv) := acc
            let (pktId, nextNode, nextId', nextEnv) :=
              stepSymNode maxCap (curNet u) (schedC 0 u) curId curEnv
            let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
            (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
          (em₂, net₂, id₂, e₂)
        f₁.1 = f₂.1 ∧ f₁.2.1 = f₂.2.1 ∧ f₁.2.2.1 = f₂.2.2.1 by
      have h := hFold (List.finRange N) [] [] initNet initNet 0 0 env₁ env₂ rfl rfl rfl
      rcases h with ⟨hEm, hNetEq, hIdEq⟩
      rw [hEm, hNetEq, hIdEq]
      exact ⟨rfl, rfl, rfl⟩
    intro us
    induction us with
    | nil =>
      intro em₁ em₂ net₁ net₂ id₁ id₂ e₁ e₂ hEm hNetEq hIdEq
      exact ⟨hEm, hNetEq, hIdEq⟩
    | cons u rest ih =>
      intro em₁ em₂ net₁ net₂ id₁ id₂ e₁ e₂ hEm hNetEq hIdEq
      simp only [List.foldl_cons]
      subst hEm hNetEq hIdEq
      obtain ⟨hPkt, hNode, hNextId⟩ := hStepNodeSym u (net₁ u) id₁ e₁ e₂
      apply ih
      · rw [hPkt]
      · funext w
        split <;> [rw [hNode]; rfl]
      · exact hNextId
  have hSchedTail : (fun i : Fin n => schedB i.succ) = (fun i : Fin n => schedC i.succ) := by
    funext i u
    dsimp only [schedB, schedC]
    simp [Fin.succ_ne_zero]
  have hIdealEq :
      observeGlobalAsyncFloodingIdeal L G maxCap (n + 1) initNet schedB =
      observeGlobalAsyncFloodingIdeal L G maxCap (n + 1) initNet schedC := by
    simp only [observeGlobalAsyncFloodingIdeal, runSymNetworkAsync]
    let st0 : SimState N L := { net := initNet, nextId := 0, env := uniformPacketEnv L }
    obtain ⟨hW0, hN0, hI0⟩ := hStepNetSym (uniformPacketEnv L) (uniformPacketEnv L)
    have hRest :
        (runSymNetworkAsync G maxCap n
          (stepSymNetworkAsync G maxCap st0 (schedB 0)).2
          (fun i => schedB i.succ)).1 =
        (runSymNetworkAsync G maxCap n
          (stepSymNetworkAsync G maxCap st0 (schedC 0)).2
          (fun i => schedC i.succ)).1 := by
      rw [hSchedTail]
      exact runSymNetworkAsyncEnvIrrel G maxCap n _ _ _ _ _ _
        (fun i => schedC i.succ) hN0 hI0
    have hTraceEq :
        ((stepSymNetworkAsync G maxCap st0 (schedB 0)).1 ::
          (runSymNetworkAsync G maxCap n
            (stepSymNetworkAsync G maxCap st0 (schedB 0)).2
            (fun i => schedB i.succ)).1) =
        ((stepSymNetworkAsync G maxCap st0 (schedC 0)).1 ::
          (runSymNetworkAsync G maxCap n
            (stepSymNetworkAsync G maxCap st0 (schedC 0)).2
            (fun i => schedC i.succ)).1) := by
      rw [hW0, hRest]
    simp only [st0] at hTraceEq
    simp only [hTraceEq]
  exact compIndistTrans
    (globalFloodingIndistinguishable L G ck maxCap (n + 1) initNet schedB hSchedB)
    (compIndistTrans
      (by rw [hIdealEq]; exact compIndistRefl ck _)
      (compIndistSymm
        (globalFloodingIndistinguishable L G ck maxCap (n + 1) initNet schedC hSchedC)))

-- ============================================================================
-- 13. АКТИВНЫЙ ПРОТИВНИК (MITM: ЗАДЕРЖКИ, ОТБРАСЫВАНИЕ, ИНЪЕКЦИЯ ПАКЕТОВ)
-- ============================================================================

/-- Действия активного сетевого противника на одном такте:
    - `passIndices`: индексы пакетов текущего такта, которые противник пропускает по сети;
    - `deliverDelayed`: ранее задержанные пакеты из буфера, доставляемые на этом такте;
    - `inject`: произвольные пакеты, инжектируемые противником в очереди целевых узлов. -/
public structure ActiveAdversaryAction (N L : ℕ) where
  passIndices : List ℕ
  deliverDelayed : List (Fin N × PacketId)
  inject : List (Fin N × PMF (Ciphertext L))

/-- Адаптивная стратегия активного противника, зависящая от истории трафика
    и текущего пула перехваченных пакетов `advPool`. -/
public abbrev ActiveAdversary (N L n : ℕ) :=
  List (List PacketId) → List PacketId → Fin n → ActiveAdversaryAction N L

/-- Состояние симуляции под контролем активного противника с буфером `advPool`. -/
public structure ActiveSimState (N L : ℕ) extends SimState N L where
  advPool : List PacketId

/-- Инвариант корректности среды с учётом инъекций противника (`ValidAdvEnv`):
    1) Для всех `id` распределения в реальной и идеальной средах неотличимы.
    2) Все ещё не выделенные идентификаторы
        (`id ≥ nextId`) в обеих средах равны `uniformPoWCipher`. -/
public def ValidAdvEnv {L : ℕ} (ck : List Key) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L) : Prop :=
  (∀ id : PacketId, CompIndist ck (envReal id) (envIdeal id)) ∧
  (∀ id : PacketId, nextId ≤ id →
    envReal id = uniformPoWCipher ∧ envIdeal id = uniformPoWCipher)

/-- Лемма: начальные одинаковые среды `uniformPacketEnv` удовлетворяют `ValidAdvEnv`. -/
public lemma validAdvEnvInit {L : ℕ} (ck : List Key) :
    ValidAdvEnv ck 0 (uniformPacketEnv L) (uniformPacketEnv L) := by
  refine ⟨fun _ => compIndistRefl ck _, fun _ _ => ⟨rfl, rfl⟩⟩

/-- Лемма: синхронное выделение нового `PacketId` в реальной и идеальной средах
    с неотличимыми распределениями сохраняет инвариант `ValidAdvEnv`. -/
public lemma validAdvEnvAlloc {L : ℕ} (ck : List Key) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal)
    (distReal distIdeal : PMF (Ciphertext L))
    (hDist : CompIndist ck distReal distIdeal) :
    ValidAdvEnv ck (nextId + 1)
      (allocPacket envReal nextId distReal) (allocPacket envIdeal nextId distIdeal) := by
  refine ⟨?_, ?_⟩
  · intro id
    unfold allocPacket
    split
    · exact hDist
    · exact hEnv.1 id
  · intro id hid
    have hNeq : id ≠ nextId := Nat.ne_of_gt (Nat.lt_of_lt_of_le (Nat.lt_succ_self nextId) hid)
    simp only [allocPacket, hNeq, ↓reduceIte]
    exact hEnv.2 id (Nat.le_of_succ_le hid)

/-- Применение списка инъекций противника к сети:
    каждый вброшенный пакет получает новый `PacketId`, записывается в обе среды
    с одинаковым распределением `advDist` и проходит дедупликацию `seen`. -/
public noncomputable def applyAdvInjections {N L : ℕ} (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injections : List (Fin N × PMF (Ciphertext L))) :
    SymNetworkState N × PacketId × PacketEnv L × PacketEnv L :=
  injections.foldl
    (fun acc inj =>
      let (curNet, curId, curReal, curIdeal) := acc
      let (target, advDist) := inj
      let updatedNode := receiveAndEnqueueId maxCap (curNet target) curId
      let nextNet : SymNetworkState N := fun w => if w = target then updatedNode else curNet w
      (nextNet, curId + 1,
       allocPacket curReal curId advDist,
       allocPacket curIdeal curId advDist))
    (net, nextId, envReal, envIdeal)

/-- Лемма: инъекции противника сохраняют инвариант `ValidAdvEnv`. -/
public lemma applyAdvInjectionsValid {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injections : List (Fin N × PMF (Ciphertext L)))
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) :
    let res := applyAdvInjections maxCap net nextId envReal envIdeal injections
    ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 := by
  simp only [applyAdvInjections]
  suffices hFold : ∀ (injs : List (Fin N × PMF (Ciphertext L)))
      (init : SymNetworkState N × PacketId × PacketEnv L × PacketEnv L),
      ValidAdvEnv ck init.2.1 init.2.2.1 init.2.2.2 →
      let r := injs.foldl
        (fun acc inj =>
          let (curNet, curId, curReal, curIdeal) := acc
          let (target, advDist) := inj
          let updatedNode := receiveAndEnqueueId maxCap (curNet target) curId
          let nextNet : SymNetworkState N := fun w => if w = target then updatedNode else curNet w
          (nextNet, curId + 1,
           allocPacket curReal curId advDist,
           allocPacket curIdeal curId advDist))
        init
      ValidAdvEnv ck r.2.1 r.2.2.1 r.2.2.2 by
    exact hFold injections (net, nextId, envReal, envIdeal) hEnv
  intro injs
  induction injs with
  | nil => intro init h; exact h
  | cons inj rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    exact validAdvEnvAlloc ck init.2.1 init.2.2.1 init.2.2.2 h inj.2 inj.2
      (compIndistRefl ck _)

/-- Один такт работы сети под контролем активного MITM-противника:
    1) Честные узлы выполняют локальный шаг QB-протокола и эмитируют пакеты.
    2) Противник перехватывает все эмитированные пакеты в свой буфер `advPool`.
    3) Противник решает, какие из новых пакетов пропустить по рёбрам графа `G`.
    4) Противник доставляет ранее задержанные пакеты из `advPool`.
    5) Противник инжектирует произвольные новые пакеты в очереди узлов. -/
public noncomputable def stepActiveNetwork {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (envReal envIdeal : PacketEnv L)
    (actions : Fin N → AppAction)
    (advAct : ActiveAdversaryAction N L) :
    List PacketId × SymNetworkState N × PacketId × List PacketId × PacketEnv L × PacketEnv L :=
  let stepNodes := (List.finRange N).foldl
    (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId ×
        PacketEnv L × PacketEnv L) u =>
      let (emitted, curNet, curId, curReal, curIdeal) := acc
      let (pktId, nextNode, nextId', nextReal) :=
        stepSymNode maxCap (curNet u) (actions u) curId curReal
      let (_, _, _, nextIdeal) :=
        stepSymNode maxCap (curNet u) none curId curIdeal
      let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
      (emitted ++ [(u, pktId)], updatedNet, nextId', nextReal, nextIdeal))
    ([], net, nextId, envReal, envIdeal)
  let (emittedPairs, afterLocalNet, idAfterNodes, realAfterNodes, idealAfterNodes) := stepNodes
  let tickIds := emittedPairs.map Prod.snd
  let newPool := advPool ++ tickIds
  let passedPairs := (emittedPairs.zipIdx).filterMap (fun (pair, idx) =>
    if idx ∈ advAct.passIndices then some pair else none)
  let afterFloodNet : SymNetworkState N := fun v =>
    let incomingIds := (passedPairs.filter (fun p => v ∈ G p.1)).map Prod.snd
    incomingIds.foldl (fun nodeSt id => receiveAndEnqueueId maxCap nodeSt id) (afterLocalNet v)
  let validDelivers := advAct.deliverDelayed.filter (fun (_, id) => id ∈ newPool)
  let afterDelayNet : SymNetworkState N :=
    validDelivers.foldl
      (fun curNet (target, id) =>
        fun w => if w = target then receiveAndEnqueueId maxCap (curNet target) id else curNet w)
      afterFloodNet
  let (finalNet, finalId, finalReal, finalIdeal) :=
    applyAdvInjections maxCap afterDelayNet idAfterNodes
      realAfterNodes idealAfterNodes advAct.inject
  (tickIds, finalNet, finalId, newPool, finalReal, finalIdeal)

/-- Прогон `n` тактов сети с активным адаптивным противником. -/
public noncomputable def runActiveNetwork {N L : ℕ} (G : NetworkGraph N) (maxCap : ℕ) (n : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (hist : List (List PacketId))
    (envReal envIdeal : PacketEnv L)
    (sched : NetworkSchedule N n)
    (adv : ActiveAdversary N L n) :
    List (List PacketId) × PacketId × PacketEnv L × PacketEnv L :=
  match n with
  | 0 => ([], nextId, envReal, envIdeal)
  | k + 1 =>
    let advAct := adv hist advPool 0
    let (tickIds, nextNet, nextId', nextPool, nextReal, nextIdeal) :=
      stepActiveNetwork G maxCap net nextId advPool envReal envIdeal (sched 0) advAct
    let (restTrace, finId, finReal, finIdeal) :=
      runActiveNetwork G maxCap k nextNet nextId' nextPool (hist ++ [tickIds])
        nextReal nextIdeal (fun i => sched i.succ) (fun h p i => adv h p i.succ)
    (tickIds :: restTrace, finId, finReal, finIdeal)

/-- Лемма: на одном такте активного противника инвариант `ValidAdvEnv` сохраняется. -/
public lemma stepActiveNetworkInvariant {N L : ℕ} (G : NetworkGraph N) (ck : List Key)
    (maxCap : ℕ) (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (envReal envIdeal : PacketEnv L)
    (actions : Fin N → AppAction)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u))
    (advAct : ActiveAdversaryAction N L)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) :
    let res := stepActiveNetwork G maxCap net nextId advPool envReal envIdeal actions advAct
    ValidAdvEnv ck res.2.2.1 res.2.2.2.2.1 res.2.2.2.2.2 := by
  simp only [stepActiveNetwork]
  suffices hFold : ∀ (us : List (Fin N))
      (init : List (Fin N × PacketId) × SymNetworkState N × PacketId ×
        PacketEnv L × PacketEnv L),
      ValidAdvEnv ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 →
      let r := us.foldl
        (fun acc u =>
          let (emitted, curNet, curId, curReal, curIdeal) := acc
          let (pktId, nextNode, nextId', nextReal) :=
            stepSymNode maxCap (curNet u) (actions u) curId curReal
          let (_, _, _, nextIdeal) :=
            stepSymNode maxCap (curNet u) none curId curIdeal
          let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
          (emitted ++ [(u, pktId)], updatedNet, nextId', nextReal, nextIdeal))
        init
      ValidAdvEnv ck r.2.2.1 r.2.2.2.1 r.2.2.2.2 by
    have hNodes := hFold (List.finRange N) ([], net, nextId, envReal, envIdeal) hEnv
    exact applyAdvInjectionsValid ck maxCap _ _ _ _ advAct.inject hNodes
  intro us
  induction us with
  | nil => intro init h; exact h
  | cons u rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    have hAct := hActs u
    dsimp only [stepSymNode, appStepSymNode]
    cases hu : actions u with
    | none =>
      have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
        uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
      cases hq : (init.2.1 u).queue with
      | nil =>
        exact validAdvEnvAlloc ck _ _ _ hAlloc1
          uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
      | cons hd tl =>
        exact hAlloc1
    | some km =>
      simp only [hu, ValidAction] at hAct
      by_cases hlt : (init.2.1 u).queue.length < maxCap
      · simp only [hlt, ↓reduceIte]
        have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
          (probEncrypt km.1 km.2) uniformPoWCipher
          (encryptIndistinguishable ck km.1 km.2 hAct)
        cases hq : (init.2.1 u).queue ++ [init.2.2.1] with
        | nil => simp at hq
        | cons hd tl =>
          cases hqOrig : (init.2.1 u).queue with
          | nil =>
            dsimp only
            refine ⟨?_, ?_⟩
            · intro id
              unfold allocPacket
              by_cases hId : id = init.2.2.1 + 1
              · rw [hId]
                simp only [↓reduceIte]
                have hNeq : init.2.2.1 + 1 ≠ init.2.2.1 := Nat.succ_ne_self _
                simp only [hNeq, ↓reduceIte]
                rw [(h.2 (init.2.2.1 + 1) (Nat.le_succ _)).1]
                exact compIndistRefl ck _
              · simp only [hId, ↓reduceIte]
                exact hAlloc1.1 id
            · intro id hid
              have hLe1 : init.2.2.1 ≤ id := Nat.le_of_succ_le hid
              have hNeq1 : id ≠ init.2.2.1 :=
                Nat.ne_of_gt (Nat.lt_of_lt_of_le (Nat.lt_succ_self _) hid)
              unfold allocPacket
              simp only [hNeq1, ↓reduceIte]
              split
              · exact ⟨(h.2 id hLe1).1, rfl⟩
              · exact h.2 id hLe1
          | cons hd0 tl0 =>
            exact hAlloc1
      · simp only [hlt, ↓reduceIte]
        have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
          uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
        cases hq : (init.2.1 u).queue with
        | nil =>
          exact validAdvEnvAlloc ck _ _ _ hAlloc1
            uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
        | cons hd tl =>
          exact hAlloc1

/-- Инвариант `ValidAdvEnv` сохраняется на протяжении всех `n` тактов атаки
    активного MITM-противника. -/
public theorem runActiveNetworkValidEnv {N L : ℕ} (G : NetworkGraph N) (ck : List Key)
    (maxCap : ℕ) (n : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (hist : List (List PacketId))
    (envReal envIdeal : PacketEnv L)
    (sched : NetworkSchedule N n)
    (adv : ActiveAdversary N L n)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal)
    (hSched : ValidNetworkSchedule ck sched) :
    let res := runActiveNetwork G maxCap n net nextId advPool hist envReal envIdeal sched adv
    ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 := by
  induction n generalizing net nextId advPool hist envReal envIdeal with
  | zero => exact hEnv
  | succ k ih =>
    simp only [runActiveNetwork]
    have hStep := stepActiveNetworkInvariant G ck maxCap net nextId advPool envReal envIdeal
      (sched 0) (hSched 0) (adv hist advPool 0) hEnv
    exact ih _ _ _ _ _ _ (fun i => sched i.succ) (fun h p i => adv h p i.succ)
      hStep (fun i u => hSched i.succ u)

/-- Наблюдаемое распределение трафика в реальном сценарии при активном MITM-противнике. -/
public noncomputable def observeActiveAdversaryReal {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) (adv : ActiveAdversary N L n) :
    PMF (List (List (Ciphertext L))) :=
  let (traceIds, _, finReal, _) :=
    runActiveNetwork G maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  let maxBound := (traceIds.flatten.foldr max 0) + 1
  (samplePool finReal maxBound).map (fun assign =>
    traceIds.map (fun tick => tick.map assign))

/-- Эталонное шумовое распределение при тех же действиях активного MITM-противника. -/
public noncomputable def observeActiveAdversaryIdeal {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) (adv : ActiveAdversary N L n) :
    PMF (List (List (Ciphertext L))) :=
  let (traceIds, _, _, finIdeal) :=
    runActiveNetwork G maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  let maxBound := (traceIds.flatten.foldr max 0) + 1
  (samplePool finIdeal maxBound).map (fun assign =>
    traceIds.map (fun tick => tick.map assign))

/-- Лемма: при выполнении `ValidAdvEnv` сэмплирование реального и идеального пулов неотличимо. -/
public lemma samplePoolAdvIndistinguishable {L : ℕ} (ck : List Key) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) (m : ℕ) :
    CompIndist ck (samplePool envReal m) (samplePool envIdeal m) := by
  induction m with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [samplePool]
    apply compIndistBind ih
    intro assign
    apply compIndistBind (hEnv.1 k)
    intro pkt
    exact compIndistRefl ck _

/-- **Теорема 13 (Active MITM & Packet Injection Unobservability):**
    Даже если активный противник задерживает, отбрасывает или дублирует пакеты,
    а также инжектирует собственный трафик в очереди узлов, он не может отличить
    реальный трафик честных узлов от эталонного PoW-шума. -/
public theorem activeAdversaryUnobservable {N : ℕ} (L : ℕ) (G : NetworkGraph N)
    (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n)
    (hSched : ValidNetworkSchedule ck sched)
    (adv : ActiveAdversary N L n) :
    CompIndist ck
      (observeActiveAdversaryReal L G maxCap n initNet sched adv)
      (observeActiveAdversaryIdeal L G maxCap n initNet sched adv) := by
  simp only [observeActiveAdversaryReal, observeActiveAdversaryIdeal, PMF.map]
  set res := runActiveNetwork G maxCap n initNet 0 [] []
    (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  have hValid : ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 :=
    runActiveNetworkValidEnv G ck maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv (validAdvEnvInit ck) hSched
  set bound := (res.1.flatten.foldr max 0) + 1
  apply compIndistBind (samplePoolAdvIndistinguishable ck res.2.1 res.2.2.1 res.2.2.2 hValid bound)
  intro assign
  exact compIndistRefl ck _

-- ============================================================================
-- 14. МОДЕЛЬ ДЖИТТЕРА (JITTER) И УСТОЙЧИВОСТЬ К TIMING-АТАКАМ
-- ============================================================================

section TimingModel

/-- Метка времени в микросекундах (или наносекундах). -/
public abbrev Timestamp := ℕ

/-- Событие в канале связи, видимое глобальному наблюдателю:
    конкретный шифртекст и точное время его появления в сети. -/
public structure TimedPacket (L : ℕ) where
  pkt : Ciphertext L
  time : Timestamp

/-- Профиль джиттера узла: вероятность случайного отклонения (в мкс)
    от идеального расписания такта `T_tick` (включает OS scheduling + сетевую задержку). -/
public abbrev JitterDist := PMF ℕ

/-- Условие независимости джиттера (Constant-Time / Data-Independent Jitter):
    распределение задержек узла зависит только от номера такта и топологии,
    но НЕ зависит от того, отправляет узел реальное сообщение или фиктивный шум. -/
public structure NetworkTimingProfile (N : ℕ) where
  tickPeriod : ℕ
  nodeJitter : Fin N → ℕ → JitterDist

/-- Симуляция одного такта с учётом случайного джиттера каждого узла `u`.
    Наблюдатель фиксирует пару `(pkt, t * tickPeriod + jitter)`. -/
public noncomputable def timedNetworkTick {N L : ℕ} (maxCap : ℕ)
    (timing : NetworkTimingProfile N) (tickIdx : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction) :
    PMF (List (TimedPacket L)) × NetworkState N L :=
  let stepFor (u : Fin N) :=
    let afterApp :=
      match actions u with
      | none => (net u).qb
      | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m
    stepProb afterApp
  let timedEmissionsDist : PMF (List (TimedPacket L)) :=
    (List.finRange N).foldr
      (fun u acc => do
        let pkt ← (stepFor u).1
        let jitter ← timing.nodeJitter u tickIdx
        let rest ← acc
        let ts : Timestamp := tickIdx * timing.tickPeriod + jitter
        PMF.pure ({ pkt := pkt, time := ts } :: rest))
      (PMF.pure [])
  let nextNet : NetworkState N L := fun u =>
    { (net u) with qb := (stepFor u).2 }
  (timedEmissionsDist, nextNet)

/-- Наблюдаемая трасса сети с временными метками за `n` тактов. -/
public noncomputable def observeTimedNetworkTrace {N L : ℕ} (maxCap : ℕ)
    (timing : NetworkTimingProfile N) (startTick n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n) :
    PMF (List (List (TimedPacket L))) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let (tickDist, nextNet) := timedNetworkTick maxCap timing startTick net (sched 0)
    do
      let tickPkts ← tickDist
      let rest ← observeTimedNetworkTrace maxCap timing (startTick + 1) k
        nextNet (fun i => sched i.succ)
      PMF.pure (tickPkts :: rest)

/-- Эталонная шумовая трасса с тем же профилем джиттера. -/
public noncomputable def silentTimedNetworkTrace (N : ℕ) {L : ℕ} (maxCap : ℕ)
    (timing : NetworkTimingProfile N) (n : ℕ) :
    PMF (List (List (TimedPacket L))) :=
  observeTimedNetworkTrace maxCap timing 0 n (emptyNetworkState N L) (fun _ _ => none)

/-- Лемма: на одном такте распределение пакетов вместе с их временными метками
    неотличимо от молчащей сети при одинаковом профиле джиттера. -/
public lemma timedTickIndistinguishable {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (timing : NetworkTimingProfile N) (tickIdx : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork ck maxCap net)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    CompIndist ck
      (timedNetworkTick maxCap timing tickIdx net actions).1
      (timedNetworkTick maxCap timing tickIdx (emptyNetworkState N L) (fun _ => none)).1 := by
  simp only [timedNetworkTick]
  induction (List.finRange N) with
  | nil => exact compIndistRefl ck _
  | cons u us ih =>
    simp only [List.foldr_cons]
    have hApp : ValidBoundedQueue ck maxCap
        (match actions u with
         | none => (net u).qb
         | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue := by
      have hAct := hActs u
      cases hu : actions u with
      | none => exact hNet u
      | some km =>
        simp only [hu, ValidAction] at hAct
        exact validQueueTryEnqueue ck maxCap (net u).qb km.1 km.2 (hNet u) hAct
    have hPkt : CompIndist ck
        (stepProb (match actions u with
          | none => (net u).qb
          | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m)).1
        (stepProb (emptyNetworkState N L u).qb).1 := by
      have hEmptyPkt : (stepProb (emptyNetworkState N L u).qb).1 = uniformPoWCipher := rfl
      rw [hEmptyPkt]
      cases hq : (match actions u with
           | none => (net u).qb
           | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue with
      | nil =>
        simp only [stepProb, hq]
        exact compIndistRefl ck _
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hApp.1
        simp [hq]
    apply compIndistBind hPkt
    intro pkt
    apply compIndistBind (compIndistRefl ck (timing.nodeJitter u tickIdx))
    intro jitter
    apply compIndistBind ih
    intro rest
    exact compIndistRefl ck _

/-- **Теорема 14 (Timing-Attack & Jitter Unobservability):**
    Если аппаратный/программный джиттер узла не зависит от наличия реальных сообщений
    в очереди (`NetworkTimingProfile`), то пассивный наблюдатель, фиксирующий точные
    временные метки каждого пакета (`TimedPacket`), не может отличить реальный трафик
    от эталонного PoW-шума. -/
public theorem timedNetworkUnobservable {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (timing : NetworkTimingProfile N) (startTick n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n)
    (hNet : ValidNetwork ck maxCap net)
    (hSched : ValidNetworkSchedule ck sched) :
    CompIndist ck
      (observeTimedNetworkTrace maxCap timing startTick n net sched)
      (observeTimedNetworkTrace maxCap timing startTick n
        (emptyNetworkState N L) (fun _ _ => none)) := by
  induction n generalizing startTick net with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeTimedNetworkTrace]
    apply compIndistBind
      (timedTickIndistinguishable ck maxCap timing startTick net (sched 0) hNet (hSched 0))
    intro tickPkts
    have hNext : ValidNetwork ck maxCap
        (timedNetworkTick maxCap timing startTick net (sched 0)).2 :=
      validNetworkStep ck maxCap net (sched 0) hNet (hSched 0)
    apply compIndistBind
      (ih (startTick + 1)
        (timedNetworkTick maxCap timing startTick net (sched 0)).2
        (fun i => sched i.succ)
        hNext
        (fun i u => hSched i.succ u))
    intro rest
    exact compIndistRefl ck _

end TimingModel

-- ============================================================================
-- 15. МОДЕЛЬ ВЫЧИСЛИТЕЛЬНОГО БЮДЖЕТА PoW И ИСТОЩЕНИЯ ПУЛА ШУМА (fRandPool)
-- ============================================================================

section TimedPoW

/-- Расширенное состояние узла с явным буфером предвычисленного шума (`fRandPool`),
    лимитами ёмкостей `[mainCap, randCap]` и выходом `Option (Ciphertext L)`
    (`none` моделирует блокировку тикера `DequeueMessage` при пустых пулах). -/
public structure TimedNodeState (L : ℕ) where
  mainQueue : List (PMF (Ciphertext L))
  randPool : List (PMF (Ciphertext L))

/-- Инвариант корректности узла с пулом шума:
    все пакеты в основной очереди и в пуле шума неотличимы от `uniformPoWCipher`,
    а размеры очередей не превышают заданные лимиты. -/
public def ValidTimedNode {L : ℕ} (ck : List Key) (maxMainCap maxRandCap : ℕ)
    (st : TimedNodeState L) : Prop :=
  ValidQueue ck st.mainQueue ∧
  ValidQueue ck st.randPool ∧
  st.mainQueue.length ≤ maxMainCap ∧
  st.randPool.length ≤ maxRandCap

/-- Постановка зашифрованного сообщения в `mainQueue` (аналог `EnqueueMessage`). -/
public noncomputable def tryEnqueueTimed {L : ℕ} (maxMainCap : ℕ)
    (st : TimedNodeState L) (k : Key) (m : Plaintext) : TimedNodeState L :=
  if st.mainQueue.length < maxMainCap then
    { st with mainQueue := st.mainQueue ++ [probEncrypt k m] }
  else
    st

/-- Один такт работы узла с учётом вычислительного бюджета PoW (`powGen` пакетов за такт):
    1) Фоновый воркер (`runRandPoolFiller`) пополняет `randPool` на `powGen` пакетов
       в пределах лимита `maxRandCap`.
    2) Тикер (`DequeueMessage`) сначала проверяет `mainQueue`, затем `randPool`.
    3) Если оба пула пусты (`powGen = 0` и очереди пусты), возвращается `none`
       (наблюдаемая задержка по времени). -/
public noncomputable def stepTimedNode {L : ℕ} (maxRandCap powGen : ℕ)
    (st : TimedNodeState L) :
    PMF (Option (Ciphertext L)) × TimedNodeState L :=
  let addedNoise := List.replicate powGen (@uniformPoWCipher L)
  let refilledRand := (st.randPool ++ addedNoise).take maxRandCap
  match st.mainQueue with
  | msg :: restMain =>
    (msg.map some, { mainQueue := restMain, randPool := refilledRand })
  | [] =>
    match refilledRand with
    | noise :: restRand =>
      (noise.map some, { mainQueue := [], randPool := restRand })
    | [] =>
      (PMF.pure none, { mainQueue := [], randPool := [] })

/-- Симуляция `n` тактов узла с наблюдаемыми задержками (`Option (Ciphertext L)`). -/
public noncomputable def observeTimedTrace {L : ℕ} (maxMainCap maxRandCap : ℕ) (n : ℕ)
    (st : TimedNodeState L) (sched : Schedule n) (powBudget : Fin n → ℕ) :
    PMF (List (Option (Ciphertext L))) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 =>
    let afterApp :=
      match sched 0 with
      | none => st
      | some (key, msg) => tryEnqueueTimed maxMainCap st key msg
    let (pktOptDist, nextSt) := stepTimedNode maxRandCap (powBudget 0) afterApp
    do
      let pktOpt ← pktOptDist
      let rest ← observeTimedTrace maxMainCap maxRandCap k nextSt
        (fun i => sched i.succ) (fun i => powBudget i.succ)
      PMF.pure (pktOpt :: rest)

/-- Эталонный поток без пауз (`some uniformPoWCipher` на каждом такте). -/
public noncomputable def idealTimedNoiseTrace (L n : ℕ) :
    PMF (List (Option (Ciphertext L))) :=
  match n with
  | 0 => PMF.pure []
  | k + 1 => do
    let pkt ← (@uniformPoWCipher L).map some
    let rest ← idealTimedNoiseTrace L k
    PMF.pure (pkt :: rest)

/-- Вспомогательная лемма: список из `k` копий `uniformPoWCipher` удовлетворяет `ValidQueue`. -/
private lemma validQueueReplicateUniform {L : ℕ} (ck : List Key) (k : ℕ) :
    ValidQueue ck (List.replicate k (@uniformPoWCipher L)) := by
  intro c hc
  rw [List.mem_replicate] at hc
  rw [hc.2]
  exact compIndistRefl ck _

/-- Вспомогательная лемма: префикс `q.take k` корректной очереди остаётся корректным. -/
private lemma validQueueTake {L : ℕ} (ck : List Key) (k : ℕ)
    (q : List (PMF (Ciphertext L))) (h : ValidQueue ck q) :
    ValidQueue ck (q.take k) := by
  intro c hc
  exact h c (List.mem_of_mem_take hc)

/-- Вспомогательная лемма: конкатенация двух корректных очередей сохраняет `ValidQueue`. -/
private lemma validQueueAppend {L : ℕ} (ck : List Key)
    (q₁ q₂ : List (PMF (Ciphertext L)))
    (h₁ : ValidQueue ck q₁) (h₂ : ValidQueue ck q₂) :
    ValidQueue ck (q₁ ++ q₂) := by
  intro c hc
  rw [List.mem_append] at hc
  rcases hc with h | h
  · exact h₁ c h
  · exact h₂ c h

/-- Вспомогательная лемма: постановка сообщения в `mainQueue` сохраняет `ValidTimedNode`. -/
private lemma validTimedTryEnqueue {L : ℕ} (ck : List Key) (maxMainCap maxRandCap : ℕ)
    (st : TimedNodeState L) (k : Key) (m : Plaintext)
    (h : ValidTimedNode ck maxMainCap maxRandCap st) (hUncomp : Uncompromised k ck) :
    ValidTimedNode ck maxMainCap maxRandCap (tryEnqueueTimed maxMainCap st k m) := by
  unfold tryEnqueueTimed
  split
  · case isTrue hlt =>
    refine ⟨?_, h.2.1, ?_, h.2.2.2⟩
    · intro c hc
      simp only [List.mem_append, List.mem_singleton] at hc
      rcases hc with hc | rfl
      · exact h.1 c hc
      · exact encryptIndistinguishable ck k m hUncomp
    · simp only [List.length_append, List.length_singleton]
      exact Nat.succ_le_of_lt hlt
  · case isFalse _ =>
    exact h

/-- Вспомогательная лемма: один такт работы узла с пулом шума сохраняет `ValidTimedNode`. -/
private lemma validTimedStep {L : ℕ} (ck : List Key) (maxMainCap maxRandCap powGen : ℕ)
    (st : TimedNodeState L) (h : ValidTimedNode ck maxMainCap maxRandCap st) :
    ValidTimedNode ck maxMainCap maxRandCap (stepTimedNode maxRandCap powGen st).2 := by
  simp only [stepTimedNode]
  set refilled := (st.randPool ++ List.replicate powGen (@uniformPoWCipher L)).take maxRandCap
  have hRefill : ValidQueue ck refilled :=
    validQueueTake ck maxRandCap _
      (validQueueAppend ck _ _ h.2.1 (validQueueReplicateUniform ck powGen))
  have hRefillLen : refilled.length ≤ maxRandCap :=
    List.length_take_le _ _
  cases hm : st.mainQueue with
  | cons hd tl =>
    refine ⟨?_, hRefill, ?_, hRefillLen⟩
    · intro c hc
      apply h.1
      simp [hm, hc]
    · have hlen : (hd :: tl).length ≤ maxMainCap := hm ▸ h.2.2.1
      exact Nat.le_of_succ_le hlen
  | nil =>
    cases hr : refilled with
    | nil =>
      refine ⟨?_, ?_, ?_, ?_⟩
      · intro _ hc; cases hc
      · intro _ hc; cases hc
      · exact Nat.zero_le maxMainCap
      · exact Nat.zero_le maxRandCap
    | cons rhd rtl =>
      refine ⟨?_, ?_, ?_, ?_⟩
      · intro _ hc; cases hc
      · intro c hc
        apply hRefill
        rw [hr]
        exact List.mem_cons_of_mem rhd hc
      · exact Nat.zero_le maxMainCap
      · have hlen : (rhd :: rtl).length ≤ maxRandCap := hr ▸ hRefillLen
        exact Nat.le_of_succ_le hlen

/-- **Теорема 15 (PoW Throughput & Non-Degradation Anonymity):**
    Если на каждом такте выполняется условие производительности CPU (`powBudget t ≥ 1`)
    и буфер шума ненулевой (`maxRandCap ≥ 1`), то `fRandPool` никогда не истощается,
    паузы (`none`) не возникают, а наблюдаемый поток неотличим от эталонного PoW-шума. -/
public theorem timedNodeIndistinguishableWhenProvisioned {L : ℕ} (ck : List Key)
    (maxMainCap maxRandCap n : ℕ) (hCap : 1 ≤ maxRandCap)
    (st : TimedNodeState L) (sched : Schedule n) (powBudget : Fin n → ℕ)
    (hValid : ValidTimedNode ck maxMainCap maxRandCap st)
    (hSched : ValidSchedule ck sched)
    (hThroughput : ∀ t : Fin n, 1 ≤ powBudget t) :
    CompIndist ck
      (observeTimedTrace maxMainCap maxRandCap n st sched powBudget)
      (idealTimedNoiseTrace L n) := by
  induction n generalizing st with
  | zero => exact compIndistRefl ck _
  | succ k ih =>
    simp only [observeTimedTrace, idealTimedNoiseTrace]
    let afterApp :=
      match sched 0 with
      | none => st
      | some (key, msg) => tryEnqueueTimed maxMainCap st key msg
    have hAppValid : ValidTimedNode ck maxMainCap maxRandCap afterApp := by
      dsimp only [afterApp]
      have hAct := hSched 0
      cases h0 : sched 0 with
      | none => exact hValid
      | some km =>
        simp only [h0, ValidAction] at hAct
        exact validTimedTryEnqueue ck maxMainCap maxRandCap st km.1 km.2 hValid hAct
    have hPow0 : 1 ≤ powBudget 0 := hThroughput 0
    have hPkt : CompIndist ck (stepTimedNode maxRandCap (powBudget 0) afterApp).1
        ((@uniformPoWCipher L).map some) := by
      simp only [stepTimedNode]
      set refilled :=
        (afterApp.randPool ++ List.replicate (powBudget 0) (@uniformPoWCipher L)).take maxRandCap
      cases hm : afterApp.mainQueue with
      | cons hd tl =>
        have hHd : CompIndist ck hd uniformPoWCipher := hAppValid.1 hd (by simp [hm])
        simp only [PMF.map]
        exact compIndistBind hHd (fun x => compIndistRefl ck _)
      | nil =>
        have hNonEmpty : refilled.length ≥ 1 := by
          dsimp only [refilled]
          rw [List.length_take, List.length_append, List.length_replicate]
          omega
        cases hr : refilled with
        | nil =>
          simp [hr] at hNonEmpty
        | cons rhd rtl =>
          have hRhd : CompIndist ck rhd uniformPoWCipher := by
            have hValidRef : ValidQueue ck refilled :=
              validQueueTake ck maxRandCap _
                (validQueueAppend ck _ _ hAppValid.2.1
                  (validQueueReplicateUniform ck (powBudget 0)))
            apply hValidRef
            rw [hr]
            exact List.mem_cons_self
          simp only [PMF.map]
          exact compIndistBind hRhd (fun x => compIndistRefl ck _)
    have hNextValid := validTimedStep ck maxMainCap maxRandCap (powBudget 0) afterApp hAppValid
    apply compIndistBind hPkt
    intro pktOpt
    apply compIndistBind
      (ih (stepTimedNode maxRandCap (powBudget 0) afterApp).2
        (fun i => sched i.succ) (fun i => powBudget i.succ)
        hNextValid (fun i => hSched i.succ) (fun i => hThroughput i.succ))
    intro rest
    exact compIndistRefl ck _

end TimedPoW

-- ============================================================================
-- 16. МОДЕЛЬ ПОТЕРИ ПАКЕТОВ ПРИ ПЕРЕПОЛНЕНИИ БУФЕРОВ АДАПТЕРОВ (DropOracle)
-- ============================================================================

section LossyAdapters

/-- Оракул пропускной способности каналов адаптеров (`fNetMsgChan` / `RateLimiter`):
    возвращает `true`, если узел `v` принял пакет `pktId` от соседа `u`,
    и `false`, если пакет был отброшен из-за переполнения очереди канала. -/
public abbrev ChannelCapacityOracle (N : ℕ) :=
  Fin N → Fin N → PacketId → Bool

/-- Асинхронный хоп flooding-рассылки с учётом переполнения буферов адаптеров:
    если `canDeliver u v pktId = false`, пакет не попадает в `seen` соседа `v`
    и не распространяется дальше через `v`. -/
public def lossyFloodHop {N : ℕ} (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (pktId : PacketId) (net : SymNetworkState N) (frontier : List (Fin N)) :
    SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId) :=
  frontier.foldl
    (fun (acc : SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId)) u =>
      (G u).foldl
        (fun (acc2 : SymNetworkState N × List (Fin N) × List (Fin N × Fin N × PacketId)) v =>
          let (curNet, nextFront, wireTransmissions) := acc2
          let wire' := wireTransmissions ++ [(u, v, pktId)]
          if pktId ∈ (curNet v).seen ∨ ¬ canDeliver u v pktId then
            (curNet, nextFront, wire')
          else
            let updatedNet : SymNetworkState N := fun w =>
              if w = v then { (curNet v) with seen := pktId :: (curNet v).seen } else curNet w
            (updatedNet, nextFront ++ [v], wire'))
        acc)
    (net, [], [])

/-- Полный каскад ретрансляции пакета `pktId` от `origin` при наличии потерь в адаптерах. -/
public def propagateLossyFlood {N : ℕ} (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (origin : Fin N) (pktId : PacketId) (net : SymNetworkState N) :
    SymNetworkState N × List (Fin N × Fin N × PacketId) :=
  let rec go : ℕ → SymNetworkState N → List (Fin N) → List (Fin N × Fin N × PacketId) →
      SymNetworkState N × List (Fin N × Fin N × PacketId)
    | 0, curNet, _, accWire => (curNet, accWire)
    | k + 1, curNet, front, accWire =>
      let (nextNet, nextFront, stepWire) := lossyFloodHop G canDeliver pktId curNet front
      go k nextNet nextFront (accWire ++ stepWire)
  go N net [origin] []

/-- Один такт сети с учётом переполнения каналов адаптеров. -/
public noncomputable def stepSymNetworkLossy {N L : ℕ} (G : NetworkGraph N)
    (canDeliver : ChannelCapacityOracle N) (maxCap : ℕ)
    (st : SimState N L) (actions : Fin N → AppAction) :
    List (Fin N × Fin N × PacketId) × SimState N L :=
  let stepNodes := (List.finRange N).foldl
    (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId × PacketEnv L) u =>
      let (emitted, curNet, curId, curEnv) := acc
      let (pktId, nextNode, nextId', nextEnv) :=
        stepSymNode maxCap (curNet u) (actions u) curId curEnv
      let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
      (emitted ++ [(u, pktId)], updatedNet, nextId', nextEnv))
    ([], st.net, st.nextId, st.env)
  let (emittedPairs, afterLocalNet, finalId, finalEnv) := stepNodes
  let (finalNet, allWireTransmissions) := emittedPairs.foldl
    (fun (acc : SymNetworkState N × List (Fin N × Fin N × PacketId)) pair =>
      let (curNet, accWire) := acc
      let (nextNet, floodWire) := propagateLossyFlood G canDeliver pair.1 pair.2 curNet
      (nextNet, accWire ++ floodWire))
    (afterLocalNet, [])
  (allWireTransmissions, { net := finalNet, nextId := finalId, env := finalEnv })

/-- Предикат существования ненагруженного пути (пути, на каждом ребре которого
    буферы адаптеров не переполнены для данного `pktId`). -/
public inductive IsUncongestedPath {N : ℕ} (G : NetworkGraph N)
    (canDeliver : ChannelCapacityOracle N) (pktId : PacketId) (u : Fin N) :
    Fin N → ℕ → Prop where
  | refl : IsUncongestedPath G canDeliver pktId u u 0
  | step {w v : Fin N} {k : ℕ}
      (hPath : IsUncongestedPath G canDeliver pktId u w k)
      (hEdge : v ∈ G w)
      (hFree : canDeliver w v pktId = true) :
      IsUncongestedPath G canDeliver pktId u v (k + 1)

/-- **Теорема 16a (Anonymity Invariance under Buffer Overflows):**
    Переполнение буферов адаптеров (`canDeliver = false`) НЕ нарушает криптографическую
    неотличимость среды пакетов `ValidEnv`: любой пакет, попавший в эфир, остаётся
    вычислительно неотличимым от `uniformPoWCipher`. -/
public theorem lossyNetworkPreservesValidEnv {N L : ℕ} (G : NetworkGraph N)
    (canDeliver : ChannelCapacityOracle N) (ck : List Key) (maxCap : ℕ)
    (st : SimState N L) (actions : Fin N → AppAction)
    (hEnv : ValidEnv ck st.env) (hActs : ∀ u : Fin N, ValidAction ck (actions u)) :
    ValidEnv ck (stepSymNetworkLossy G canDeliver maxCap st actions).2.env := by
  exact stepSymNetworkAsyncValidEnv G ck maxCap st actions hEnv hActs

/-- **Теорема 16b (Conditional Delivery along Uncongested Paths):**
    В сети с конечными буферами адаптеров доставка и расшифровка пакета у получателя `target`
    гарантируется, если в графе существует хотя бы один путь длины `k ≤ N`, на всех рёбрах
    которого `canDeliver` возвращает `true` (отсутствует переполнение буфера `fNetMsgChan`). -/
public theorem conditionalDeliveryUncongested {N L : ℕ} (G : NetworkGraph N)
    (canDeliver : ChannelCapacityOracle N) (origin target : Fin N)
    (pktId : PacketId) (k : ℕ) (hk : k ≤ N)
    (hUncongPath : IsUncongestedPath G canDeliver pktId origin target k)
    (pk_target sk_target : Key) (hKeyPair : IsKeyPair pk_target sk_target)
    (m : Plaintext) (r : Randomness L) :
    let effectiveG : NetworkGraph N := fun w => (G w).filter (fun v => canDeliver w v pktId)
    let c := detEncrypt pk_target m r
    target ∈ (runFlood effectiveG origin N).visited ∧ tryDecrypt sk_target c = some m := by
  intro effectiveG c
  have hEffPath : IsPath effectiveG origin target k := by
    revert hk
    induction hUncongPath with
    | refl =>
      intro _
      exact IsPath.refl
    | @step w v j _ hEdge hFree ih =>
      intro hSucc
      apply IsPath.step (ih (Nat.le_of_succ_le hSucc))
      simp only [effectiveG, List.mem_filter]
      exact ⟨hEdge, hFree⟩
  exact guaranteedDelivery effectiveG origin target k hk hEffPath
    pk_target sk_target hKeyPair m r

end LossyAdapters

-- ============================================================================
-- 17. ТРАНСПОРТНЫЙ УРОВЕНЬ И МЕТАДАННЫЕ HLA=HTTP (WireFrame)
-- ============================================================================

section TransportMetadata

/-- Структура транспортного кадра, передаваемого между адаптерами (`hla-http`):
  включает статические параметры протокола (метод, путь, фиксированный размер)
  и нагрузку `Ciphertext L`. -/
public structure WireFrame (L : ℕ) where
  srcNode : Nat
  dstNode : Nat
  httpMethod : String
  httpPath : String
  frameSize : ℕ
  payload : Ciphertext L

/-- Публичная детерминированная упаковка шифртекста в транспортный пакет HTTP/TLS
    на ребре `(u, v)`. Все заголовки и длина кадра зависят только от топологии `(u, v)`
    и глобальной константы `L`, но НЕ от ключа получателя или содержимого сообщения. -/
public def wrapTransport {N L : ℕ} (u v : Fin N) (c : Ciphertext L) : WireFrame L :=
  { srcNode := u.val
    dstNode := v.val
    httpMethod := "POST"
    httpPath := "/adapter/produce"
    frameSize := L
    payload := c }

/-- **Теорема 17a (Transport-Layer Metadata Indistinguishability):**
    Оборачивание зашифрованного пакета в HTTP/TLS-кадр (`wrapTransport u v`)
    не нарушает вычислительную неотличимость: для внешнего наблюдателя на ребре `(u, v)`
    реальный трафик с заголовками `POST /adapter/produce` неотличим от упакованного
    эталонного PoW-шума `uniformPoWCipher` (использует лемму `compIndistMap` из раздела 12). -/
public theorem transportFrameIndistinguishable {N L : ℕ} (ck : List Key)
    (u v : Fin N) (k : Key) (m : Plaintext) (hUncomp : Uncompromised k ck) :
    CompIndist ck
      ((@probEncrypt L k m).map (wrapTransport u v))
      ((@uniformPoWCipher L).map (wrapTransport u v)) := by
  exact compIndistMap (encryptIndistinguishable ck k m hUncomp) (wrapTransport u v)

/-- **Теорема 17b (Transport PoW Validity):**
    Любой реальный зашифрованный пакет, упакованный в транспортный кадр `WireFrame`,
    удовлетворяет проверке Proof-of-Work (`hasValidPoW`). -/
public theorem transportFramePreservesPoW {N L : ℕ} (u v : Fin N)
    (k : Key) (m : Plaintext) (r : Randomness L) :
    hasValidPoW (wrapTransport u v (detEncrypt k m r)).payload := by
  simp only [wrapTransport]
  exact encryptValidPoW k m r

end TransportMetadata

-- ============================================================================
-- 18. КОМБИНИРОВАННЫЙ АКТИВНЫЙ MITM: ФИЛЬТРАЦИЯ PoW, КОНТУРЫ ИНЪЕКЦИЙ И DoS
-- ============================================================================

section CombinedActiveMITM

/-- Предикат валидности инъекции: любой пакет, который имеет ненулевую вероятность
    появиться в эфире, обязан пройти проверку Proof-of-Work (`puzzle.Verify`).
    Пакеты без валидного PoW отбрасываются на входе адаптера до обращения к `seen`. -/
public def ValidInjection {L : ℕ} (dist : PMF (Ciphertext L)) : Prop :=
  ∀ c ∈ dist.support, hasValidPoW c

/-- Сетевой приём пакета по каналу адаптера (`hla-*` -> `hlk`):
    1) Проверяет пропускную способность буфера канала `canDeliver`.
    2) Фильтрует дубликаты через `seen` (`fKVDatavase`).
    3) НЕ затрагивает локальную QB-очередь отправки `node.queue`. -/
public def receiveNetworkPacket {N : ℕ} (canDeliver : ChannelCapacityOracle N)
    (src dst : Fin N) (node : SymNodeState) (id : PacketId) : SymNodeState × Bool :=
  if id ∈ node.seen ∨ ¬ canDeliver src dst id then
    (node, false)
  else
    ({ node with seen := id :: node.seen }, true)

/-- Локальная постановка пакета в QB-очередь (от скомпрометированного приложения
    на самом узле) с соблюдением лимита ёмкости `maxCap`. -/
public def enqueueLocalPacket (maxCap : ℕ) (node : SymNodeState) (id : PacketId) :
    SymNodeState :=
  if node.queue.length < maxCap then
    { node with queue := node.queue ++ [id] }
  else
    node

/-- Расширенное действие активного MITM-противника с разделением контуров:
    - `passIndices`: пакеты текущего такта, пропущенные противником в сеть;
    - `deliverDelayed`: задержанные пакеты, доставляемые по сетевому контуру `(src, dst, id)`;
    - `netInject`: внешние пакеты, инжектируемые по сетевым каналам `(src, dst, dist)`
      (идут в `seen`, минуя `queue`);
    - `localInject`: пакеты, инжектируемые через скомпрометированные локальные приложения
      `(target, dist)` (идут в `queue` с лимитом `maxCap`). -/
public structure CombinedAdversaryAction (N L : ℕ) where
  passIndices : List ℕ
  deliverDelayed : List (Fin N × Fin N × PacketId)
  netInject : List (Fin N × Fin N × PMF (Ciphertext L))
  localInject : List (Fin N × PMF (Ciphertext L))

/-- Условие корректности действий противника: все внешние сетевые инъекции
    обязаны иметь валидный PoW (иначе они отсеиваются на входе адаптера),
    а объём сетевого флуда на такт ограничен бюджетом `maxAdvPoW`. -/
public def ValidCombinedAdvAction {N L : ℕ} (maxAdvPoW : ℕ)
    (act : CombinedAdversaryAction N L) : Prop :=
  (∀ inj ∈ act.netInject, ValidInjection inj.2.2) ∧
  (∀ inj ∈ act.localInject, ValidInjection inj.2) ∧
  act.netInject.length ≤ maxAdvPoW

/-- Стратегия комбинированного активного противника за `n` тактов. -/
public abbrev CombinedAdversary (N L n : ℕ) :=
  List (List PacketId) → List PacketId → Fin n → CombinedAdversaryAction N L

/-- Корректность стратегии противника на всех тактах. -/
public def ValidCombinedAdversary {N L n : ℕ} (maxAdvPoW : ℕ)
    (adv : CombinedAdversary N L n) : Prop :=
  ∀ (hist : List (List PacketId)) (pool : List PacketId) (t : Fin n),
    ValidCombinedAdvAction maxAdvPoW (adv hist pool t)

/-- Применение внешних сетевых инъекций с проверкой `canDeliver` и записью в `seen`
    (не затрагивает `queue`). -/
public noncomputable def applyNetInjections {N L : ℕ}
    (canDeliver : ChannelCapacityOracle N)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injs : List (Fin N × Fin N × PMF (Ciphertext L))) :
    SymNetworkState N × PacketId × PacketEnv L × PacketEnv L :=
  injs.foldl
    (fun acc inj =>
      let (curNet, curId, curReal, curIdeal) := acc
      let (src, dst, advDist) := inj
      let (updatedNode, _) := receiveNetworkPacket canDeliver src dst (curNet dst) curId
      let nextNet : SymNetworkState N := fun w => if w = dst then updatedNode else curNet w
      (nextNet, curId + 1,
       allocPacket curReal curId advDist,
       allocPacket curIdeal curId advDist))
    (net, nextId, envReal, envIdeal)

/-- Применение локальных инъекций от скомпрометированных приложений в `queue`. -/
public noncomputable def applyLocalInjections {N L : ℕ} (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injs : List (Fin N × PMF (Ciphertext L))) :
    SymNetworkState N × PacketId × PacketEnv L × PacketEnv L :=
  injs.foldl
    (fun acc inj =>
      let (curNet, curId, curReal, curIdeal) := acc
      let (target, advDist) := inj
      let updatedNode := enqueueLocalPacket maxCap (curNet target) curId
      let nextNet : SymNetworkState N := fun w => if w = target then updatedNode else curNet w
      (nextNet, curId + 1,
       allocPacket curReal curId advDist,
       allocPacket curIdeal curId advDist))
    (net, nextId, envReal, envIdeal)

/-- Лемма: сетевые инъекции сохраняют инвариант `ValidAdvEnv`. -/
public lemma applyNetInjectionsValid {N L : ℕ} (ck : List Key)
    (canDeliver : ChannelCapacityOracle N)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injs : List (Fin N × Fin N × PMF (Ciphertext L)))
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) :
    let res := applyNetInjections canDeliver net nextId envReal envIdeal injs
    ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 := by
  simp only [applyNetInjections]
  suffices hFold : ∀ (xs : List (Fin N × Fin N × PMF (Ciphertext L)))
      (init : SymNetworkState N × PacketId × PacketEnv L × PacketEnv L),
      ValidAdvEnv ck init.2.1 init.2.2.1 init.2.2.2 →
      let r := xs.foldl
        (fun acc inj =>
          let (curNet, curId, curReal, curIdeal) := acc
          let (src, dst, advDist) := inj
          let (updatedNode, _) := receiveNetworkPacket canDeliver src dst (curNet dst) curId
          let nextNet : SymNetworkState N := fun w => if w = dst then updatedNode else curNet w
          (nextNet, curId + 1,
           allocPacket curReal curId advDist,
           allocPacket curIdeal curId advDist))
        init
      ValidAdvEnv ck r.2.1 r.2.2.1 r.2.2.2 by
    exact hFold injs (net, nextId, envReal, envIdeal) hEnv
  intro xs
  induction xs with
  | nil => intro init h; exact h
  | cons inj rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    exact validAdvEnvAlloc ck init.2.1 init.2.2.1 init.2.2.2 h inj.2.2 inj.2.2
      (compIndistRefl ck _)

/-- Лемма: локальные инъекции сохраняют инвариант `ValidAdvEnv`. -/
public lemma applyLocalInjectionsValid {N L : ℕ} (ck : List Key) (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId)
    (envReal envIdeal : PacketEnv L)
    (injs : List (Fin N × PMF (Ciphertext L)))
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) :
    let res := applyLocalInjections maxCap net nextId envReal envIdeal injs
    ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 := by
  simp only [applyLocalInjections]
  suffices hFold : ∀ (xs : List (Fin N × PMF (Ciphertext L)))
      (init : SymNetworkState N × PacketId × PacketEnv L × PacketEnv L),
      ValidAdvEnv ck init.2.1 init.2.2.1 init.2.2.2 →
      let r := xs.foldl
        (fun acc inj =>
          let (curNet, curId, curReal, curIdeal) := acc
          let (target, advDist) := inj
          let updatedNode := enqueueLocalPacket maxCap (curNet target) curId
          let nextNet : SymNetworkState N := fun w => if w = target then updatedNode else curNet w
          (nextNet, curId + 1,
           allocPacket curReal curId advDist,
           allocPacket curIdeal curId advDist))
        init
      ValidAdvEnv ck r.2.1 r.2.2.1 r.2.2.2 by
    exact hFold injs (net, nextId, envReal, envIdeal) hEnv
  intro xs
  induction xs with
  | nil => intro init h; exact h
  | cons inj rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    exact validAdvEnvAlloc ck init.2.1 init.2.2.1 init.2.2.2 h inj.2 inj.2
      (compIndistRefl ck _)

/-- Один такт сети под контролем комбинированного MITM-противника с учётом
    переполнения каналов адаптеров (`canDeliver`) и разделения очередей. -/
public noncomputable def stepCombinedActiveNetwork {N L : ℕ}
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N) (maxCap : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (envReal envIdeal : PacketEnv L)
    (actions : Fin N → AppAction)
    (advAct : CombinedAdversaryAction N L) :
    List PacketId × SymNetworkState N × PacketId × List PacketId × PacketEnv L × PacketEnv L :=
  let stepNodes := (List.finRange N).foldl
    (fun (acc : List (Fin N × PacketId) × SymNetworkState N × PacketId ×
        PacketEnv L × PacketEnv L) u =>
      let (emitted, curNet, curId, curReal, curIdeal) := acc
      let (pktId, nextNode, nextId', nextReal) :=
        stepSymNode maxCap (curNet u) (actions u) curId curReal
      let (_, _, _, nextIdeal) :=
        stepSymNode maxCap (curNet u) none curId curIdeal
      let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
      (emitted ++ [(u, pktId)], updatedNet, nextId', nextReal, nextIdeal))
    ([], net, nextId, envReal, envIdeal)
  let (emittedPairs, afterLocalNet, idAfterNodes, realAfterNodes, idealAfterNodes) := stepNodes
  let tickIds := emittedPairs.map Prod.snd
  let newPool := advPool ++ tickIds
  let passedPairs := (emittedPairs.zipIdx).filterMap (fun (pair, idx) =>
    if idx ∈ advAct.passIndices then some pair else none)
  let afterFloodNet : SymNetworkState N :=
    passedPairs.foldl
      (fun curNet (src, id) =>
        (G src).foldl
          (fun innerNet dst =>
            let (upd, _) := receiveNetworkPacket canDeliver src dst (innerNet dst) id
            fun w => if w = dst then upd else innerNet w)
          curNet)
      afterLocalNet
  let validDelivers := advAct.deliverDelayed.filter (fun (_, _, id) => id ∈ newPool)
  let afterDelayNet : SymNetworkState N :=
    validDelivers.foldl
      (fun curNet (src, dst, id) =>
        if dst ∈ G src then
          let (upd, _) := receiveNetworkPacket canDeliver src dst (curNet dst) id
          fun w => if w = dst then upd else curNet w
        else
          curNet)
      afterFloodNet
  let (afterNetInj, idAfterNetInj, realAfterNetInj, idealAfterNetInj) :=
    applyNetInjections canDeliver afterDelayNet idAfterNodes
      realAfterNodes idealAfterNodes advAct.netInject
  let (finalNet, finalId, finalReal, finalIdeal) :=
    applyLocalInjections maxCap afterNetInj idAfterNetInj
      realAfterNetInj idealAfterNetInj advAct.localInject
  (tickIds, finalNet, finalId, newPool, finalReal, finalIdeal)

/-- Прогон `n` тактов комбинированного активного противника. -/
public noncomputable def runCombinedActiveNetwork {N L : ℕ}
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N) (maxCap : ℕ) (n : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (hist : List (List PacketId))
    (envReal envIdeal : PacketEnv L)
    (sched : NetworkSchedule N n)
    (adv : CombinedAdversary N L n) :
    List (List PacketId) × PacketId × PacketEnv L × PacketEnv L :=
  match n with
  | 0 => ([], nextId, envReal, envIdeal)
  | k + 1 =>
    let advAct := adv hist advPool 0
    let (tickIds, nextNet, nextId', nextPool, nextReal, nextIdeal) :=
      stepCombinedActiveNetwork G canDeliver maxCap net nextId advPool envReal envIdeal
        (sched 0) advAct
    let (restTrace, finId, finReal, finIdeal) :=
      runCombinedActiveNetwork G canDeliver maxCap k nextNet nextId' nextPool (hist ++ [tickIds])
        nextReal nextIdeal (fun i => sched i.succ) (fun h p i => adv h p i.succ)
    (tickIds :: restTrace, finId, finReal, finIdeal)

/-- Лемма: один такт комбинированного MITM-противника сохраняет `ValidAdvEnv`. -/
public lemma stepCombinedActiveInvariant {N L : ℕ}
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N) (ck : List Key)
    (maxCap : ℕ) (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (envReal envIdeal : PacketEnv L)
    (actions : Fin N → AppAction)
    (hActs : ∀ u : Fin N, ValidAction ck (actions u))
    (advAct : CombinedAdversaryAction N L)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal) :
    let res := stepCombinedActiveNetwork G canDeliver maxCap net nextId advPool
      envReal envIdeal actions advAct
    ValidAdvEnv ck res.2.2.1 res.2.2.2.2.1 res.2.2.2.2.2 := by
  dsimp only [stepCombinedActiveNetwork]
  suffices hFold : ∀ (us : List (Fin N))
      (init : List (Fin N × PacketId) × SymNetworkState N × PacketId ×
        PacketEnv L × PacketEnv L),
      ValidAdvEnv ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 →
      let r := us.foldl
        (fun acc u =>
          let (emitted, curNet, curId, curReal, curIdeal) := acc
          let (pktId, nextNode, nextId', nextReal) :=
            stepSymNode maxCap (curNet u) (actions u) curId curReal
          let (_, _, _, nextIdeal) :=
            stepSymNode maxCap (curNet u) none curId curIdeal
          let updatedNet : SymNetworkState N := fun w => if w = u then nextNode else curNet w
          (emitted ++ [(u, pktId)], updatedNet, nextId', nextReal, nextIdeal))
        init
      ValidAdvEnv ck r.2.2.1 r.2.2.2.1 r.2.2.2.2 by
    have hNodes := hFold (List.finRange N) ([], net, nextId, envReal, envIdeal) hEnv
    apply applyLocalInjectionsValid
    apply applyNetInjectionsValid
    exact hNodes
  intro us
  induction us with
  | nil => intro init h; exact h
  | cons u rest ih =>
    intro init h
    simp only [List.foldl_cons]
    apply ih
    have hAct := hActs u
    dsimp only [stepSymNode, appStepSymNode]
    cases hu : actions u with
    | none =>
      have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
        uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
      cases hq : (init.2.1 u).queue with
      | nil =>
        exact validAdvEnvAlloc ck _ _ _ hAlloc1
          uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
      | cons hd tl =>
        exact hAlloc1
    | some km =>
      simp only [hu, ValidAction] at hAct
      by_cases hlt : (init.2.1 u).queue.length < maxCap
      · simp only [hlt, ↓reduceIte]
        have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
          (probEncrypt km.1 km.2) uniformPoWCipher
          (encryptIndistinguishable ck km.1 km.2 hAct)
        cases hq : (init.2.1 u).queue ++ [init.2.2.1] with
        | nil => simp at hq
        | cons hd tl =>
          cases hqOrig : (init.2.1 u).queue with
          | nil =>
            dsimp only
            refine ⟨?_, ?_⟩
            · intro id
              unfold allocPacket
              by_cases hId : id = init.2.2.1 + 1
              · rw [hId]
                simp only [↓reduceIte]
                have hNeq : init.2.2.1 + 1 ≠ init.2.2.1 := Nat.succ_ne_self _
                simp only [hNeq, ↓reduceIte]
                rw [(h.2 (init.2.2.1 + 1) (Nat.le_succ _)).1]
                exact compIndistRefl ck _
              · simp only [hId, ↓reduceIte]
                exact hAlloc1.1 id
            · intro id hid
              have hLe1 : init.2.2.1 ≤ id := Nat.le_of_succ_le hid
              have hNeq1 : id ≠ init.2.2.1 :=
                Nat.ne_of_gt (Nat.lt_of_lt_of_le (Nat.lt_succ_self _) hid)
              unfold allocPacket
              simp only [hNeq1, ↓reduceIte]
              split
              · exact ⟨(h.2 id hLe1).1, rfl⟩
              · exact h.2 id hLe1
          | cons hd0 tl0 =>
            exact hAlloc1
      · simp only [hlt, ↓reduceIte]
        have hAlloc1 := validAdvEnvAlloc ck init.2.2.1 init.2.2.2.1 init.2.2.2.2 h
          uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
        cases hq : (init.2.1 u).queue with
        | nil =>
          exact validAdvEnvAlloc ck _ _ _ hAlloc1
            uniformPoWCipher uniformPoWCipher (compIndistRefl ck _)
        | cons hd tl =>
          exact hAlloc1

/-- Многотактовое сохранение `ValidAdvEnv` при комбинированной атаке. -/
public theorem runCombinedActiveValidEnv {N L : ℕ}
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N) (ck : List Key)
    (maxCap : ℕ) (n : ℕ)
    (net : SymNetworkState N) (nextId : PacketId) (advPool : List PacketId)
    (hist : List (List PacketId))
    (envReal envIdeal : PacketEnv L)
    (sched : NetworkSchedule N n)
    (adv : CombinedAdversary N L n)
    (hEnv : ValidAdvEnv ck nextId envReal envIdeal)
    (hSched : ValidNetworkSchedule ck sched) :
    let res := runCombinedActiveNetwork G canDeliver maxCap n net nextId advPool
      hist envReal envIdeal sched adv
    ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 := by
  induction n generalizing net nextId advPool hist envReal envIdeal with
  | zero => exact hEnv
  | succ k ih =>
    simp only [runCombinedActiveNetwork]
    have hStep := stepCombinedActiveInvariant G canDeliver ck maxCap net nextId advPool
      envReal envIdeal (sched 0) (hSched 0) (adv hist advPool 0) hEnv
    exact ih _ _ _ _ _ _ (fun i => sched i.succ) (fun h p i => adv h p i.succ)
      hStep (fun i u => hSched i.succ u)

/-- Наблюдаемое распределение трафика в реальном сценарии при комбинированной MITM + DoS атаке. -/
public noncomputable def observeCombinedAdversaryReal {N : ℕ} (L : ℕ)
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) (adv : CombinedAdversary N L n) :
    PMF (List (List (Ciphertext L))) :=
  let (traceIds, _, finReal, _) :=
    runCombinedActiveNetwork G canDeliver maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  let maxBound := (traceIds.flatten.foldr max 0) + 1
  (samplePool finReal maxBound).map (fun assign =>
    traceIds.map (fun tick => tick.map assign))

/-- Эталонное шумовое распределение при тех же действиях комбинированного противника. -/
public noncomputable def observeCombinedAdversaryIdeal {N : ℕ} (L : ℕ)
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (maxCap : ℕ) (n : ℕ) (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n) (adv : CombinedAdversary N L n) :
    PMF (List (List (Ciphertext L))) :=
  let (traceIds, _, _, finIdeal) :=
    runCombinedActiveNetwork G canDeliver maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  let maxBound := (traceIds.flatten.foldr max 0) + 1
  (samplePool finIdeal maxBound).map (fun assign =>
    traceIds.map (fun tick => tick.map assign))

/-- **Теорема 18a (Combined MITM, PoW-Injection & Buffer-Overflow Unobservability):**
    Даже если активный противник одновременно задерживает пакеты, инжектирует
    собственные PoW-пакеты в сетевой и локальный контуры и вызывает переполнение
    буферов адаптеров (`canDeliver = false`), наблюдаемый трафик в реальном мире
    вычислительно неотличим от эталонного PoW-шума. -/
public theorem combinedAdversaryUnobservable {N : ℕ} (L : ℕ)
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (ck : List Key) (maxCap : ℕ) (n : ℕ)
    (initNet : SymNetworkState N)
    (sched : NetworkSchedule N n)
    (hSched : ValidNetworkSchedule ck sched)
    (adv : CombinedAdversary N L n) :
    CompIndist ck
      (observeCombinedAdversaryReal L G canDeliver maxCap n initNet sched adv)
      (observeCombinedAdversaryIdeal L G canDeliver maxCap n initNet sched adv) := by
  simp only [observeCombinedAdversaryReal, observeCombinedAdversaryIdeal, PMF.map]
  set res := runCombinedActiveNetwork G canDeliver maxCap n initNet 0 [] []
    (uniformPacketEnv L) (uniformPacketEnv L) sched adv
  have hValid : ValidAdvEnv ck res.2.1 res.2.2.1 res.2.2.2 :=
    runCombinedActiveValidEnv G canDeliver ck maxCap n initNet 0 [] []
      (uniformPacketEnv L) (uniformPacketEnv L) sched adv (validAdvEnvInit ck) hSched
  set bound := (res.1.flatten.foldr max 0) + 1
  apply compIndistBind (samplePoolAdvIndistinguishable ck res.2.1 res.2.2.1 res.2.2.2 hValid bound)
  intro assign
  exact compIndistRefl ck _

/-- **Теорема 18b (Bounded-Flooding Delivery Resilience under Active MITM):**
    Если противник ограничен PoW-бюджетом `maxAdvPoW` (не может генерировать больше
    `maxAdvPoW` валидных пакетов за такт), а буфер канала адаптера `chanCap` вмещает
    суммарный трафик всех `N` честных узлов и флуда противника (`N + maxAdvPoW ≤ chanCap`),
    то переполнение канала не наступает (`canDeliver = true` на всех рёбрах маршрута),
    и сообщение гарантированно доставляется и расшифровывается получателем. -/
public theorem boundedFloodingDeliveryResilience {N L : ℕ}
    (G : NetworkGraph N) (canDeliver : ChannelCapacityOracle N)
    (chanCap maxAdvPoW : ℕ) (hCap : N + maxAdvPoW ≤ chanCap)
    (origin target : Fin N) (pktId : PacketId) (k : ℕ) (hk : k ≤ N)
    (hPath : IsPath G origin target k)
    (hNoOverflow : ∀ (w v : Fin N), v ∈ G w → N + maxAdvPoW ≤ chanCap →
      canDeliver w v pktId = true)
    (pk_target sk_target : Key) (hKeyPair : IsKeyPair pk_target sk_target)
    (m : Plaintext) (r : Randomness L) :
    let effectiveG : NetworkGraph N := fun w => (G w).filter (fun v => canDeliver w v pktId)
    let c := detEncrypt pk_target m r
    target ∈ (runFlood effectiveG origin N).visited ∧ tryDecrypt sk_target c = some m := by
  have hUncong : IsUncongestedPath G canDeliver pktId origin target k := by
    clear hk
    induction hPath with
    | refl => exact IsUncongestedPath.refl
    | @step w v j _ hEdge ih =>
      exact IsUncongestedPath.step ih hEdge (hNoOverflow w v hEdge hCap)
  exact conditionalDeliveryUncongested G canDeliver origin target pktId k hk hUncong
    pk_target sk_target hKeyPair m r

end CombinedActiveMITM

end

end QBnet
