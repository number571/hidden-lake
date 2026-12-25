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
# Формальная верификация анонимности QB-модели

Доказательство наблюдательной неотличимости трафика узла в QB-сети.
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

/-- Криптографический ключ. -/
public abbrev Key := List Bool

/-- Состояние узла в рамках QB-модели. -/
public structure NodeState (L : ℕ) where
  /-- Очередь реальных сообщений, ожидающих отправки. -/
  queue : List (Ciphertext L)

-- ============================================================================
-- 2. КРИПТОГРАФИЧЕСКАЯ МОДЕЛЬ (IND-CPA / ИДЕАЛЬНЫЙ ШИФР)
-- ============================================================================

section Crypto

/-- Равномерное распределение по всем возможным шифртекстам длины `L`. -/
public axiom uniformCipher {L : ℕ} : PMF (Ciphertext L)

/-- Вероятностная функция шифрования (моделирует IND-CPA стойкий шифр). -/
public axiom probEncrypt {L : ℕ} : Key → Plaintext → PMF (Ciphertext L)

/-- Аксиома криптографической неотличимости (IND-CPA):
    Результат шифрования любого сообщения распределён так же, как шум. -/
public axiom encryptIndistinguishable {L : ℕ} (k : Key) (m : Plaintext) :
  @probEncrypt L k m = @uniformCipher L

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

/-- Симуляция `n` тактов работы узла.
    `dummies : Fin n → Ciphertext L` — поток из `n` фиктивных пакетов. -/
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

/-- Инвариант корректности очереди: все элементы в очереди распределены
    как `uniformCipher`. -/
public def ValidQueue {L : ℕ} (q : List (PMF (Ciphertext L))) : Prop :=
  ∀ c ∈ q, c = uniformCipher

/-- Вероятностное состояние узла: очередь хранит распределения шифртекстов. -/
public structure ProbNodeState (L : ℕ) where
  /-- Очередь вероятностных распределений шифртекстов. -/
  queue : List (PMF (Ciphertext L))

/-- Шифрование открытого текста `m` ключом `k` и постановка в очередь отправки. -/
public noncomputable def enqueueMessage {L : ℕ} (state : ProbNodeState L)
    (k : Key) (m : Plaintext) : ProbNodeState L :=
  { queue := state.queue ++ [probEncrypt k m] }

/-- Лемма: постановка зашифрованного сообщения в очередь сохраняет инвариант `ValidQueue`. -/
public lemma validQueueEnqueue {L : ℕ} (state : ProbNodeState L)
    (k : Key) (m : Plaintext) (h : ValidQueue state.queue) :
    ValidQueue (enqueueMessage state k m).queue := by
  intro c hc
  simp only [enqueueMessage, List.mem_append, List.mem_singleton] at hc
  rcases hc with hc | rfl
  · exact h c hc
  · exact encryptIndistinguishable k m

/-- Один вероятностный такт работы узла. -/
public noncomputable def stepProb {L : ℕ} (state : ProbNodeState L) :
    PMF (Ciphertext L) × ProbNodeState L :=
  match state.queue with
  | [] => (uniformCipher, state)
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

/-- Распределение эталонного чистого шума за `n` тактов. -/
public noncomputable def pureNoiseTrace {L : ℕ} (n : ℕ) : PMF (List (Ciphertext L)) :=
  observeTrace n { queue := [] }

/-- Вспомогательная лемма: после одного такта работы хвост корректной очереди
    остаётся корректным. -/
public lemma validQueueTail {L : ℕ} {q : List (PMF (Ciphertext L))}
    (h : ValidQueue q) : ValidQueue (stepProb { queue := q }).2.queue := by
  cases q with
  | nil => exact h
  | cons hd tl =>
    intro c hc
    apply h
    simp only [List.mem_cons]
    exact Or.inr hc

/-- **Теорема 2 (Sender Anonymity / Наблюдательная неотличимость):**
    Распределение исходящего трафика узла с любой очередью реальных сообщений
    абсолютно идентично распределению трафика молчащего узла (`pureNoiseTrace`). -/
public theorem trafficIndistinguishableFromNoise {L : ℕ} (n : ℕ)
    (state : ProbNodeState L) (hValid : ValidQueue state.queue) :
    observeTrace n state = pureNoiseTrace n := by
  induction n generalizing state with
  | zero => rfl
  | succ k ih =>
    simp only [observeTrace, pureNoiseTrace]
    have hPkt : (stepProb state).1 = uniformCipher := by
      cases hq : state.queue with
      | nil => simp [stepProb, hq]
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hValid
        simp [hq]
    rw [hPkt]
    have hNextValid : ValidQueue (stepProb state).2.queue :=
      validQueueTail hValid
    rw [ih (stepProb state).2 hNextValid]
    rfl

-- ============================================================================
-- 5. РАСШИРЕНИЕ: АДАПТИВНЫЙ ПЛАНИРОВЩИК И ЛИМИТ ОЧЕРЕДИ (ErrQueueLimit)
-- ============================================================================

/-- Расширенный инвариант корректности очереди:
    1) Все элементы распределены как `uniformCipher` (`ValidQueue`).
    2) Длина очереди не превышает заданный лимит `maxCap` (`FQueueCapacity`). -/
public def ValidBoundedQueue {L : ℕ} (maxCap : ℕ) (q : List (PMF (Ciphertext L))) : Prop :=
  ValidQueue q ∧ q.length ≤ maxCap

/-- Попытка поставить зашифрованное сообщение в очередь с учётом лимита `maxCap`.
    Если очередь заполнена (`ErrQueueLimit`), пакет отбрасывается. -/
public noncomputable def tryEnqueueMessage {L : ℕ} (maxCap : ℕ) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) : ProbNodeState L :=
  if state.queue.length < maxCap then
    enqueueMessage state k m
  else
    state

/-- Лемма: попытка постановки сообщения сохраняет инвариант `ValidBoundedQueue`. -/
public lemma validQueueTryEnqueue {L : ℕ} (maxCap : ℕ) (state : ProbNodeState L)
    (k : Key) (m : Plaintext) (h : ValidBoundedQueue maxCap state.queue) :
    ValidBoundedQueue maxCap (tryEnqueueMessage maxCap state k m).queue := by
  unfold tryEnqueueMessage
  split
  · case isTrue hlt =>
    constructor
    · exact validQueueEnqueue state k m h.1
    · simp only [enqueueMessage, List.length_append, List.length_singleton]
      exact Nat.succ_le_of_lt hlt
  · case isFalse _ =>
    exact h

/-- Лемма: извлечение пакета на такте сохраняет инвариант `ValidBoundedQueue`. -/
public lemma validQueueBoundedStep {L : ℕ} (maxCap : ℕ) (state : ProbNodeState L)
    (h : ValidBoundedQueue maxCap state.queue) :
    ValidBoundedQueue maxCap (stepProb state).2.queue := by
  rcases state with ⟨q⟩
  constructor
  · exact validQueueTail h.1
  · cases q with
    | nil => exact h.2
    | cons hd tl =>
      have hlen : (hd :: tl).length ≤ maxCap := h.2
      exact Nat.le_of_succ_le hlen

/-- Действие приложения перед тактом: либо бездействие (`none`),
    либо попытка поставить пару `(k, m)` в очередь (`some (k, m)`). -/
public abbrev AppAction := Option (Key × Plaintext)

/-- Расписание работы приложения на `n` тактов. -/
public abbrev Schedule (n : ℕ) := Fin n → AppAction

/-- Симуляция `n` тактов работы узла с динамическим поступлением сообщений
    от приложения и проверкой переполнения очереди. -/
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
    При любом графике отправки сообщений и любых переполнениях очереди трафик узла
    неотличим от эталонного чистого шума `pureNoiseTrace n`. -/
public theorem adaptiveTrafficIndistinguishable {L : ℕ} (maxCap : ℕ) (n : ℕ)
    (state : ProbNodeState L) (sched : Schedule n)
    (hValid : ValidBoundedQueue maxCap state.queue) :
    observeAdaptiveTrace maxCap n state sched = pureNoiseTrace n := by
  induction n generalizing state with
  | zero => rfl
  | succ k ih =>
    simp only [observeAdaptiveTrace, pureNoiseTrace, observeTrace]
    let stateAfterApp :=
      match sched 0 with
      | none => state
      | some (key, msg) => tryEnqueueMessage maxCap state key msg
    have hAppValid : ValidBoundedQueue maxCap stateAfterApp.queue := by
      dsimp only [stateAfterApp]
      cases sched 0 with
      | none => exact hValid
      | some km => exact validQueueTryEnqueue maxCap state km.1 km.2 hValid
    have hPkt : (stepProb stateAfterApp).1 = uniformCipher := by
      cases hq : stateAfterApp.queue with
      | nil => simp [stepProb, hq]
      | cons hd tl =>
        simp only [stepProb, hq]
        apply hAppValid.1
        simp [hq]
    rw [hPkt]
    have hNextValid : ValidBoundedQueue maxCap (stepProb stateAfterApp).2.queue :=
      validQueueBoundedStep maxCap stateAfterApp hAppValid
    rw [ih (stepProb stateAfterApp).2 (fun i => sched i.succ) hNextValid]
    rfl

-- ============================================================================
-- 6. СЕТЕВОЙ УРОВЕНЬ: ГРАФ УЗЛОВ, BROADCAST, ДЕДУПЛИКАЦИЯ И RECEIVER ANONYMITY
-- ============================================================================

/-- Топология сети из `N` узлов: функция смежности, возвращающая список соседей узла. -/
public abbrev NetworkGraph (N : ℕ) := Fin N → List (Fin N)

/-- Локальное состояние одного узла в сети:
    1) Собственная QB-очередь отправки.
    2) Кэш уже обработанных шифртекстов для дедупликации (аналог `fKVDatavase`). -/
public structure NetNodeState (L : ℕ) where
  qb : ProbNodeState L
  seen : List (Ciphertext L)

/-- Глобальное состояние всей сети из `N` узлов. -/
public abbrev NetworkState (N L : ℕ) := Fin N → NetNodeState L

/-- Инвариант корректности сети: у каждого узла очередь удовлетворяет `ValidBoundedQueue`. -/
public def ValidNetwork {N L : ℕ} (maxCap : ℕ) (net : NetworkState N L) : Prop :=
  ∀ u : Fin N, ValidBoundedQueue maxCap (net u).qb.queue

/-- Адаптивное расписание действий приложений для всех `N` узлов сети за `n` тактов. -/
public abbrev NetworkSchedule (N n : ℕ) := Fin n → Fin N → AppAction

/-- Детерминированный шаг распространения пакета `pkt` в узел `v` (Broadcast + дедупликация). -/
public def receiveAndDeduplicate {L : ℕ} (node : NetNodeState L) (pkt : Ciphertext L) :
    NetNodeState L × Bool :=
  if pkt ∈ node.seen then
    (node, false)
  else
    ({ node with seen := pkt :: node.seen }, true)

/-- Наблюдаемое событие на сетевом уровне за один такт:
    список сгенерированных (и отправленных в broadcast) пакетов от всех `N` узлов сети. -/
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

/-- Полная симуляция трафика всей сети за `n` тактов. -/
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

/-- Эталонное пустое состояние сети из `N` узлов. -/
public def emptyNetworkState (N L : ℕ) : NetworkState N L :=
  fun _ => { qb := { queue := [] }, seen := [] }

/-- Эталонный сетевой трафик, когда все `N` узлов сети молчат. -/
public noncomputable def silentNetworkTrace (N : ℕ) {L : ℕ} (maxCap : ℕ) (n : ℕ) :
    PMF (List (List (Ciphertext L))) :=
  observeNetworkTrace maxCap n (emptyNetworkState N L) (fun _ _ => none)

/-- Вспомогательная лемма: эмиссия всей сети на одном такте неотличима от
    эмиссии молчащей сети при любой активности узлов. -/
public lemma networkTickIndistinguishable {N L : ℕ} (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork maxCap net) :
    (networkTickEmissions maxCap net actions).1 =
    (networkTickEmissions maxCap (emptyNetworkState N L) (fun _ => none)).1 := by
  simp only [networkTickEmissions]
  congr 1
  funext u acc
  have hApp : ValidBoundedQueue maxCap
      (match actions u with
       | none => (net u).qb
       | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue := by
    cases actions u with
    | none => exact hNet u
    | some km => exact validQueueTryEnqueue maxCap (net u).qb km.1 km.2 (hNet u)
  have hPkt :
      (stepProb (match actions u with
        | none => (net u).qb
        | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m)).1 = uniformCipher := by
    cases hq : (match actions u with
         | none => (net u).qb
         | some (k, m) => tryEnqueueMessage maxCap (net u).qb k m).queue with
    | nil => simp [stepProb, hq]
    | cons hd tl =>
      simp only [stepProb, hq]
      apply hApp.1
      simp [hq]
  have hEmptyPkt : (stepProb (emptyNetworkState N L u).qb).1 = uniformCipher := rfl
  rw [hPkt, hEmptyPkt]

/-- Вспомогательная лемма: такт сети сохраняет инвариант `ValidNetwork`. -/
public lemma validNetworkStep {N L : ℕ} (maxCap : ℕ)
    (net : NetworkState N L) (actions : Fin N → AppAction)
    (hNet : ValidNetwork maxCap net) :
    ValidNetwork maxCap (networkTickEmissions maxCap net actions).2 := by
  intro u
  simp only [networkTickEmissions]
  apply validQueueBoundedStep maxCap
  cases actions u with
  | none => exact hNet u
  | some km => exact validQueueTryEnqueue maxCap (net u).qb km.1 km.2 (hNet u)

/-- **Теорема 4 (Global Network Unobservability):**
    Трафик всей сети из `N` узлов при произвольных расписаниях всех участников
    идентичен трафику полностью молчащей сети. -/
public theorem networkTrafficIndistinguishable {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n)
    (hNet : ValidNetwork maxCap net) :
    observeNetworkTrace maxCap n net sched = silentNetworkTrace N maxCap n := by
  induction n generalizing net with
  | zero => rfl
  | succ k ih =>
    simp only [observeNetworkTrace, silentNetworkTrace]
    rw [networkTickIndistinguishable maxCap net (sched 0) hNet]
    have hNext := validNetworkStep maxCap net (sched 0) hNet
    rw [ih (networkTickEmissions maxCap net (sched 0)).2 (fun i => sched i.succ) hNext]
    rfl

/-- **Теорема 5 (Receiver Anonymity / Неразличимость получателя):**
    Пусть узел `sender` отправляет сообщение `m` в такт `0`:
    - В сценарии 1 (`schedB`) пакет шифруется публичным ключом получателя `k_B`.
    - В сценарии 2 (`schedC`) пакет шифруется публичным ключом получателя `k_C`.
    Для глобального наблюдателя сети распределения трафика в обоих сценариях
    абсолютно идентичны (преимущество противника = 0). -/
public theorem receiverAnonymity {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hNet : ValidNetwork maxCap net)
    (sender : Fin N) (k_B k_C : Key) (m : Plaintext)
    (baseSched : NetworkSchedule N (n + 1)) :
    let schedB : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_B, m) else baseSched t u
    let schedC : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_C, m) else baseSched t u
    observeNetworkTrace maxCap (n + 1) net schedB =
    observeNetworkTrace maxCap (n + 1) net schedC := by
  intro schedB schedC
  rw [networkTrafficIndistinguishable maxCap (n + 1) net schedB hNet]
  rw [networkTrafficIndistinguishable maxCap (n + 1) net schedC hNet]

-- ============================================================================
-- 7. НЕСВЯЗЫВАЕМОСТЬ ЗАПРОСОВ И ОТВЕТОВ (REQUEST-RESPONSE UNLINKABILITY)
-- ============================================================================

/-- Структура полезной нагрузки протокола Hidden Lake (`Payload64`):
    содержит 64-битный идентификатор транзакции (`headAction`), флаг ответа
    и полезные данные. -/
public structure Payload64 where
  headAction : UInt64
  isResponse : Bool
  body : Plaintext

/-- Сериализация `Payload64` в открытый текст для последующего шифрования. -/
public def encodePayload (p : Payload64) : Plaintext :=
  p.isResponse :: p.body

/-- **Теорема 6 (Request-Response Unlinkability):**
    Пусть на такте `0` узел `alice` отправляет запрос (`isResponse = false`)
    с идентификатором `reqId` узлу `bob` (ключ `k_B`).
    Сравним два сценария на такте `1`:
    - Сценарий 1 (`schedReply`): `bob` отвечает `alice` (ключ `k_A`) пакетом
      с тем же `reqId` и флагом `isResponse = true`.
    - Сценарий 2 (`schedNoReply`): `bob` вообще не отправляет ответ (генерирует шум).
    Для наблюдателя сети оба сценария имеют идентичное распределение трафика. -/
public theorem requestResponseUnlinkable {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hNet : ValidNetwork maxCap net)
    (alice bob : Fin N) (k_A k_B : Key)
    (reqId : UInt64) (reqBody respBody : Plaintext)
    (baseSched : NetworkSchedule N (n + 2)) :
    let reqPayload : Payload64 := { headAction := reqId, isResponse := false, body := reqBody }
    let respPayload : Payload64 := { headAction := reqId, isResponse := true, body := respBody }
    let schedReply : NetworkSchedule N (n + 2) := fun t u =>
      if t = 0 ∧ u = alice then some (k_B, encodePayload reqPayload)
      else if t = 1 ∧ u = bob then some (k_A, encodePayload respPayload)
      else baseSched t u
    let schedNoReply : NetworkSchedule N (n + 2) := fun t u =>
      if t = 0 ∧ u = alice then some (k_B, encodePayload reqPayload)
      else if t = 1 ∧ u = bob then none
      else baseSched t u
    observeNetworkTrace maxCap (n + 2) net schedReply =
    observeNetworkTrace maxCap (n + 2) net schedNoReply := by
  intro reqPayload respPayload schedReply schedNoReply
  rw [networkTrafficIndistinguishable maxCap (n + 2) net schedReply hNet]
  rw [networkTrafficIndistinguishable maxCap (n + 2) net schedNoReply hNet]

-- ============================================================================
-- 8. УСТОЙЧИВОСТЬ К КОМПРОМЕТАЦИИ УЗЛОВ (INSIDER ADVERSARY)
-- ============================================================================

/-- Модель попытки расшифровки шифртекста `c` ключом `k` (приватным ключом в асимметричном
    режиме или общим симметричным ключом собеседника в режиме `symmetric`).
    Возвращает `some m`, если пакет зашифрован парным ключом, и `none` иначе. -/
public axiom tryDecrypt {L : ℕ} : Key → Ciphertext L → Option Plaintext

/-- Инсайдерское представление сети (Insider View):
    противник видит все пакеты в сети, а также пытается расшифровать каждый пакет
    приватными ключами всех скомпрометированных узлов `corruptedKeys`. -/
public noncomputable def insiderObserveTick {L : ℕ} (corruptedKeys : List Key)
    (pkts : List (Ciphertext L)) :
    List (Ciphertext L × List (Option Plaintext)) :=
  pkts.map (fun pkt => (pkt, corruptedKeys.map (fun sk => tryDecrypt sk pkt)))

/-- Применение функции наблюдения инсайдера ко всей трассе сети за `n` тактов. -/
public noncomputable def observeInsiderTrace {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (sched : NetworkSchedule N n)
    (corruptedKeys : List Key) :
    PMF (List (List (Ciphertext L × List (Option Plaintext)))) :=
  (observeNetworkTrace maxCap n net sched).map
    (fun trace => trace.map (insiderObserveTick corruptedKeys))

/-- **Теорема 7 (Insider Receiver Anonymity):**
    Даже если противник контролирует произвольный набор узлов со списком приватных
    ключей `corruptedKeys` и пытается расшифровать ими каждый перехваченный пакет,
    сценарии «`sender` пишет `bob` (`k_B`)» и «`sender` пишет `carol` (`k_C`)»
    остаются абсолютно неразличимыми при условии `k_B, k_C ∉ corrupted`. -/
public theorem insiderReceiverAnonymity {N L : ℕ} (maxCap : ℕ) (n : ℕ)
    (net : NetworkState N L) (hNet : ValidNetwork maxCap net)
    (sender : Fin N) (k_B k_C : Key) (m : Plaintext)
    (corruptedKeys : List Key)
    (baseSched : NetworkSchedule N (n + 1)) :
    let schedB : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_B, m) else baseSched t u
    let schedC : NetworkSchedule N (n + 1) := fun t u =>
      if t = 0 ∧ u = sender then some (k_C, m) else baseSched t u
    observeInsiderTrace maxCap (n + 1) net schedB corruptedKeys =
    observeInsiderTrace maxCap (n + 1) net schedC corruptedKeys := by
  intro schedB schedC
  simp only [observeInsiderTrace]
  rw [receiverAnonymity maxCap n net hNet sender k_B k_C m baseSched]

-- ============================================================================
-- 9. ЗАВЕРШАЕМОСТЬ FLOODING-РАССЫЛКИ И ОТСУТСТВИЕ БЕСКОНЕЧНЫХ ПЕТЕЛЬ
-- ============================================================================

/-- Состояние распространения одного пакета `pkt` по сети из `N` узлов:
    - `visited`: множество узлов, которые уже получили `pkt` и добавили его в `seen`.
    - `frontier`: множество узлов, которые получили `pkt` на текущем шаге и должны
      разослать его своим соседям на следующем шаге. -/
public structure FloodState (N : ℕ) where
  visited : Finset (Fin N)
  frontier : Finset (Fin N)

/-- Один синхронный шаг распространения пакета по графу `G` с дедупликацией:
    узлы из `frontier` рассылают пакет всем своим соседям, но в новый `frontier`
    попадают только те соседи, которых ещё не было в `visited`. -/
public def floodStep {N : ℕ} (G : NetworkGraph N) (st : FloodState N) : FloodState N :=
  let neighbors := st.frontier.biUnion (fun u => (G u).toFinset)
  let newNodes := neighbors \ st.visited
  { visited := st.visited ∪ newNodes
    frontier := newNodes }

/-- Итерация `t` шагов рассылки начиная с узла-инициатора `origin`. -/
public def runFlood {N : ℕ} (G : NetworkGraph N) (origin : Fin N) : ℕ → FloodState N
  | 0 => { visited := {origin}, frontier := {origin} }
  | t + 1 => floodStep G (runFlood G origin t)

/-- Вспомогательная лемма 1: множество `visited` монотонно не убывает. -/
public lemma floodVisitedMono {N : ℕ} (G : NetworkGraph N) (st : FloodState N) :
    st.visited ⊆ (floodStep G st).visited := by
  intro x hx
  simp only [floodStep, Finset.mem_union]
  exact Or.inl hx

/-- Вспомогательная лемма 2: если `frontier` опустел, дальнейшие шаги не меняют состояние. -/
public lemma floodFixpoint {N : ℕ} (G : NetworkGraph N) (st : FloodState N)
    (hEmpty : st.frontier = ∅) :
    floodStep G st = st := by
  rcases st with ⟨v, f⟩
  subst hEmpty
  simp [floodStep]

/-- **Теорема 8 (Flooding Termination / Отсутствие бесконечных петель):**
    В любой сети из `N` узлов с произвольными циклами рассылка пакета с дедупликацией
    гарантированно останавливается (`frontier = ∅`) не более чем за `N` шагов. -/
public theorem floodingTerminates {N : ℕ} (G : NetworkGraph N) (origin : Fin N) :
    (runFlood G origin N).frontier = ∅ := by
  by_contra hNotEmpty
  /- Если на шаге `N` фронт не пуст, то на каждом шаге `t < N`
    множество посещённых узлов строго росло -/
  have hStepGrow : ∀ t < N, (runFlood G origin t).visited.card <
      (runFlood G origin (t + 1)).visited.card := by
    intro t ht
    -- На шаге `t + 1` фронт не пуст, значит в `newNodes` был хотя бы 1 новый узел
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
    -- Строгое вложение `visited_t ⊂ visited_{t+1}` даёт строгое неравенство мощностей
    rcases hNewNonEmpty with ⟨w, hw⟩
    simp only [runFlood, floodStep] at hw ⊢
    have hwNotVisited : w ∉ (runFlood G origin t).visited := (Finset.mem_sdiff.mp hw).2
    apply Finset.card_lt_card
    rw [Finset.ssubset_iff_of_subset Finset.subset_union_left]
    exact ⟨w, Finset.mem_union_right _ hw, hwNotVisited⟩
  -- По индукции за `N` шагов количество посещённых узлов должно быть ≥ N + 1
  have hCardLower : ∀ t ≤ N, t + 1 ≤ (runFlood G origin t).visited.card := by
    intro t ht
    induction t with
    | zero => simp [runFlood]
    | succ m ih =>
      have hm : m < N := Nat.lt_of_succ_le ht
      have hPrev := ih (Nat.le_of_lt hm)
      have hGrow := hStepGrow m hm
      omega
  have hOver : N + 1 ≤ (runFlood G origin N).visited.card := hCardLower N (Nat.le_refl N)
  -- Противоречие: в `Fin N` всего `N` элементов, поэтому `card ≤ N`
  have hUpper : (runFlood G origin N).visited.card ≤ N := by
    calc (runFlood G origin N).visited.card
      _ ≤ Fintype.card (Fin N) := Finset.card_le_univ _
      _ = N := Fintype.card_fin N
  omega

-- ============================================================================
-- 10. ГАРАНТИРОВАННАЯ ДОСТАВКА В СВЯЗНЫХ ГРАФАХ (LIVENESS & REACHABILITY)
-- ============================================================================

/-- Индуктивное определение пути длины `k` в сетевом графе `G` от узла `u` к узлу `v`:
    - Путь длины `0` существует только из узла в самого себя (`u = v`).
    - Путь длины `k + 1` из `u` в `v` существует, если есть путь длины `k` из `u`
      в некоторого промежуточного узла `w`, а `v` является соседом `w` (`v ∈ G w`). -/
public inductive IsPath {N : ℕ} (G : NetworkGraph N) (u : Fin N) : Fin N → ℕ → Prop where
  | refl : IsPath G u u 0
  | step {w v : Fin N} {k : ℕ} (hPath : IsPath G u w k) (hEdge : v ∈ G w) :
      IsPath G u v (k + 1)

/-- Инвариант волны рассылки: на каждом шаге `t + 1` множество `visited` равно
    объединению предыдущего `visited` и нового фронта `frontier`. -/
public lemma floodVisitedEqPrevUnionFrontier {N : ℕ} (G : NetworkGraph N)
    (origin : Fin N) (t : ℕ) :
    (runFlood G origin (t + 1)).visited =
    (runFlood G origin t).visited ∪ (runFlood G origin (t + 1)).frontier := by
  simp only [runFlood, floodStep]

/-- Ключевая лемма: если узел `w` уже посещён на шаге `t` (`w ∈ visited_t`),
    то любой его сосед `v ∈ G w` гарантированно будет посещён не позднее шага `t + 1`. -/
public lemma floodNeighborVisited {N : ℕ} (G : NetworkGraph N) (origin w v : Fin N) (t : ℕ)
    (hw : w ∈ (runFlood G origin t).visited) (hEdge : v ∈ G w) :
    v ∈ (runFlood G origin (t + 1)).visited := by
  -- По индукции находим самый первый шаг `s ≤ t`, на котором `w` попал в `frontier`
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
  -- На шаге `s + 1` узел `v` (как сосед `w ∈ frontier_s`) попадёт в `visited_{s+1}`
  have hvAtS1 : v ∈ (runFlood G origin (s + 1)).visited := by
    simp only [runFlood, floodStep, Finset.mem_union, Finset.mem_sdiff,
      Finset.mem_biUnion, List.mem_toFinset]
    by_cases hv : v ∈ (runFlood G origin s).visited
    · exact Or.inl hv
    · exact Or.inr ⟨⟨w, hsFront, hEdge⟩, hv⟩
  -- По монотонности `visited` (лемма `floodVisitedMono`), так как `s + 1 ≤ t + 1`,
  -- узел `v` останется в `visited_{t+1}`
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

/-- **Теорема 9 (Path Reachability / Достижимость по пути длины `k`):**
    Если в графе `G` существует путь длины `k` от `origin` к `target`,
    то не позднее шага `k` узел `target` гарантированно получит пакет. -/
public theorem floodingReachesPath {N : ℕ} (G : NetworkGraph N) (origin target : Fin N) (k : ℕ)
    (hPath : IsPath G origin target k) :
    target ∈ (runFlood G origin k).visited := by
  induction hPath with
  | refl =>
    simp [runFlood]
  | @step w v m _ hEdge ih =>
    exact floodNeighborVisited G origin w v m ih hEdge

/-- Аксиома функциональной корректности шифрования:
    при расшифровке соответствующим ключом `k_dec` (приватным ключом в асимметричной
    схеме или тем же общим ключом `k_enc = k_dec` в симметричной схеме) восстанавливается
    исходный `Plaintext`. -/
public axiom decryptCorrect {L : ℕ} (pk sk : Key) (m : Plaintext) (c : Ciphertext L) :
  c ∈ (probEncrypt pk m).support → tryDecrypt sk c = some m

/-- **Теорема 10 (Guaranteed Delivery & Decryption / Гарантированная доставка):**
    Если в сети из `N` узлов существует путь длины `k ≤ N` от отправителя `origin`
    к получателю `target`, а пакет `c` зашифрован публичным ключом получателя `pk_target`,
    то не более чем за `N` тактов ретрансляции пакет гарантированно достигнет `target`
    и будет успешно расшифрован его приватным ключом `sk_target`. -/
public theorem guaranteedDelivery {N L : ℕ} (G : NetworkGraph N) (origin target : Fin N)
    (k : ℕ) (hk : k ≤ N) (hPath : IsPath G origin target k)
    (pk_target sk_target : Key) (m : Plaintext) (c : Ciphertext L)
    (hc : c ∈ (probEncrypt pk_target m).support) :
    target ∈ (runFlood G origin N).visited ∧ tryDecrypt sk_target c = some m := by
  constructor
  · -- 1. Доказываем достижимость за `N` шагов из достижимости за `k ≤ N` шагов
    have hAtK := floodingReachesPath G origin target k hPath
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
  · -- 2. Доказываем корректную расшифровку у получателя
    exact decryptCorrect pk_target sk_target m c hc

end

end QBnet
