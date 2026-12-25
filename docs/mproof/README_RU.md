# Формальная верификация анонимности QB-сети (Hidden Lake) на Lean 4

[![Lean 4 Formal Verification](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml/badge.svg)](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml)

<p align="left">
	<a href="README.md">English</a> | <strong>Русский</strong>
</p>


Машинно-проверяемое формальное доказательство вычислительной анонимности, неразличимости трафика, завершаемости рассылки, безопасности многотактовой ретрансляции с дедупликацией, устойчивости вычислительного бюджета PoW, приватности метаданных транспортного уровня и гарантированной доставки в условиях ограниченного DoS для протокола **QB-net / Hidden Lake** (*Queue-Based Problem*), выполненное в интерактивном доказателе теорем **Lean 4** с использованием библиотеки **Mathlib**.

---

## 1. Обзор и архитектура проекта

Протокол Hidden Lake обеспечивает анонимность участников сети и надёжную доставку сообщений за счёт комбинации пяти механизмов:
1. **Постоянный битрейт и пул PoW-шума (`fRandPool`):** на каждом такте $T$ узел отправляет пакет фиксированной длины $L$ бит, удовлетворяющий проверке Proof-of-Work (`hasValidPoW`) — либо полезное сообщение из `mainQueue`, либо предвычисленный PoW-шум из `randPool`.
2. **Ограниченная очередь с отбросом при перегрузке (`ErrQueueLimit`):** при достижении максимальной ёмкости `maxCap` новые сообщения отбрасываются локально без изменения внешнего сетевого поведения.
3. **Слепая широковещательная рассылка с дедупликацией (`seen`):** пакеты не содержат открытых идентификаторов получателя, ретранслируются напрямую по всем рёбрам графа сети (минуя транзитные QB-очереди) и кэшируются (`seen`) для предотвращения бесконечных циклов и фильтрации дубликатов.
4. **Скрытая адаптивная связка «запрос–ответ» (`Payload64`):** корреляция запросов (`isResponse = false`, `headAction`) и адаптивных ответов (`isResponse = true`) скрыта внутри зашифрованной полезной нагрузки.
5. **Транспортная упаковка и фильтрация на границе адаптеров (`WireFrame` / `puzzle.Verify`):** пакеты оборачиваются в статические HTTP/TLS-кадры (`POST /adapter/produce`) и фильтруются по валидности PoW и пропускной способности буферов каналов (`canDeliver`).

### Структура файлов
* `Mproof/QBnet.lean` — формальная модель узла, вычислительные криптографические примитивы (`IND$-CPA` + `IK-CPA` + `hasValidPoW`), сетевой граф, индуктивные определения путей (`IsPath`, `IsUncongestedPath`), символическая многотактовая симуляция ретрансляции и комбинированного MITM/DoS-противника (`PacketId`, `ActiveAdversary`, `CombinedAdversary`), модель асинхронного джиттера и тайминг-атак (`TimedPacket`, `NetworkTimingProfile`), модель вычислительного бюджета PoW (`TimedNodeState`), транспортные кадры (`WireFrame`), а также доказательства всех **18 групп теорем (всего 24 теоремы)**.
* `Mproof.lean` — проверочный скрипт, импортирующий модуль `QBnet` и верифицирующий отсутствие незакрытых заглушек (`sorry`) через `#print axioms`.

---

## 2. Модель угроз (Threat Model)

Доказательства построены для **глобального активного адаптивного/инсайдерского противника**, обладающего следующими возможностями:
* **Глобальное прослушивание сети:** противник видит все передаваемые по сети пакеты на всех рёбрах графа на каждом такте работы всех $N$ узлов, включая повторяющиеся шифртексты при flooding-рассылке и статические заголовки транспортного уровня (`WireFrame`).
* **Адаптивное управление нагрузкой и ответами:** противник может инициировать произвольные динамические графики отправки сообщений (`Schedule`, `AdaptiveNetworkSchedule`), зависящие от всей предыдущей истории перехваченного трафика, провоцировать всплески активности и переполнения очередей (`maxCap`).
* **Компрометация части узлов (Insider Adversary):** противник может контролировать произвольное подмножество узлов сети, владеть их приватными ключами (`corruptedKeys`) и пытаться расшифровать каждый перехваченный пакет.
* **Комбинированное активное вмешательство и DoS (MITM / Dolev–Yao):** противник может перехватывать, выборочно отбрасывать, произвольно задерживать, повторно воспроизводить и инжектировать валидные по PoW спам-пакеты как по внешним сетевым каналам адаптеров, так и через скомпрометированные локальные приложения (`ActiveAdversary`, `CombinedAdversary`), провоцируя переполнения `ErrQueueLimit` и буферов каналов (`canDeliver`).
* **Произвольная топология сети:** граф соединений между $N$ узлами (`NetworkGraph N`) может содержать произвольные циклы.
* **Атаки по побочным каналам времени и джиттер (Timing Side-Channels):** противник фиксирует точные временные метки (`TimedPacket`) появления каждого пакета в канале связи, пытаясь сопоставить случайные сетевые задержки и джиттер планировщика ОС (`NetworkTimingProfile`) с фактом отправки полезного сообщения.

---

## 3. Аксиоматическая база

Все доказательства проверены на отсутствие посторонних аксиом (`sorryAx`). Помимо стандартных аксиом ядра Lean 4 (`propext`, `Classical.choice`, `Quot.sound`), в модели используются явные криптографические примитивы, формализующие **IND$-CPA** (неотличимость шифртекста от равномерного шума) и **IK-CPA** (Key-Privacy — скрытие ключа получателя):

| Аксиома | Тип | Смысл в модели |
| :--- | :--- | :--- |
| `hasValidPoW` | `Ciphertext L → Prop` | Предикат валидности Proof-of-Work (`pkg/crypto/puzzle`): хеш пакета удовлетворяет целевой сложности сети. |
| `uniformPoWCipher` | `PMF (Ciphertext L)` | Равномерное распределение вероятностей на множестве валидных по PoW шифртекстов фиксированной длины $L$ бит. |
| `uniformPoWCipherValid` | `c ∈ uniformPoWCipher.support → hasValidPoW c` | Любой сэмпл из эталонного шума удовлетворяет проверке Proof-of-Work. |
| `uniformRand` | `PMF (Randomness L)` | Равномерное распределение вероятностей криптографической случайности (Nonce / IV) длины $L$ бит. |
| `detEncrypt` | `Key → Plaintext → Randomness L → Ciphertext L` | Детерминированная функция шифрования при заданном nonce `r`. |
| `tryDecrypt` | `Key → Ciphertext L → Option Plaintext` | Детерминированная попытка локальной расшифровки пакета ключом узла. |
| `IsKeyPair` | `Key → Key → Prop` | Предикат связи ключей шифрования и расшифровки (симметричный или гибридный режим). |
| `decryptCorrect` | `IsKeyPair pk sk → tryDecrypt sk (detEncrypt pk m r) = some m` | Корректность расшифровки парным ключом. |
| `encryptValidPoW` | `hasValidPoW (detEncrypt k m r)` | Любой зашифрованный пакет удовлетворяет проверке Proof-of-Work. |
| `CompIndist` | `List Key → PMF α → PMF α → Prop` | Отношение вычислительной неотличимости распределений относительно противника с набором ключей `corruptedKeys` (рефлексивность, симметричность, транзитивность и замкнутость относительно монадной композиции `compIndistBind`). |
| `encryptIndistinguishable` | `Uncompromised k ck → CompIndist ck (probEncrypt k m) uniformPoWCipher` | **Аксиома IND$-CPA + IK-CPA:** шифртекст, созданный на любом нескомпрометированном ключе `k`, вычислительно неотличим от валидного по PoW равномерного шума — скрываются как открытый текст `m`, так и ключ получателя `k`. |

*(Примечание: теоремы 1, 8, 9 и 10b доказаны **безусловно** и не зависят ни от одной криптографической аксиомы).*

---

## 4. Доказанные теоремы

### Локальный уровень узла
1. **`constantTrafficVolume` (Постоянство объёма трафика)**
   > За $n$ тактов работы узел отправляет в сеть строго $n$ пакетов длины $L$ бит независимо от заполненности своей очереди.
2. **`trafficIndistinguishableFromNoise` (Базовая анонимность отправителя / Sender Anonymity)**
   > Распределение вероятностей исходящего трафика узла с любой корректной начальной очередью сообщений вычислительно неотличимо (`CompIndist ck`) от распределения трафика молчащего узла (`pureNoiseTrace`).
3. **`adaptiveTrafficIndistinguishable` (Адаптивная анонимность и скрытие переполнений)**
   > Даже при произвольном динамическом расписании поступления сообщений от приложения (`Schedule`) и любых переполнениях очереди (`tryEnqueueMessage`, отброс пакетов при `length ≥ maxCap`), внешний наблюдатель не может отличить трафик узла от чистого шума.

### Сетевой уровень, адаптивные ответы и устойчивость к инсайдерам
4. **`networkTrafficIndistinguishable` (Глобальная ненаблюдаемость сети)**
   > Совместное распределение трафика всей сети из $N$ узлов при произвольных расписаниях всех участников вычислительно неотличимо от распределения полностью молчащей сети (`silentNetworkTrace`).
5. **`receiverAnonymity` (Анонимность получателя / Receiver Anonymity)**
   > Для глобального наблюдателя сети сценарий, в котором отправитель $A$ шифрует сообщение ключом нескомпрометированного получателя $B$ ($k_B$), вычислительно неотличим от сценария отправки нескомпрометированному получателю $C$ ($k_C$).
6. **`adaptiveNetworkUnobservable` (6a: Адаптивная ненаблюдаемость сети)**
   > Даже если приложения динамически принимают решения об отправке пакетов, опираясь на расшифровку ранее прошедшего по сети трафика (`AdaptiveNetworkSchedule`), общий трафик сети остаётся вычислительно неотличимым от чистого шума.
7. **`adaptiveRequestResponseUnlinkable` (6b: Адаптивная несвязываемость запросов и ответов)**
   > Наблюдатель не может отличить ситуацию, когда Боб прослушивает эфир, расшифровывает своим ключом $sk_B$ запрос Алисы `Payload64` (`reqId`) и адаптивно отправляет ответ (`isResponse = true`, `reqId`) на ключ $k_A$ на такте 1, от ситуации, когда Боб вообще не отвечает.
8. **`insiderReceiverAnonymity` (7: Устойчивость к компрометации узлов)**
   > Даже если противник владеет ключами от произвольного множества скомпрометированных узлов (`corruptedKeys`) и пытается расшифровать ими каждый перехваченный пакет на каждом такте, анонимность получателя между честными узлами $B$ и $C$ сохраняется полностью.

### Корректность маршрутизации, живучесть и многотактовый flooding
9. **`floodingTerminates` (8: Завершаемость broadcast-рассылки / Safety)**
   > В любой сети из $N$ узлов с произвольными циклами распространение пакета с дедупликацией (`seen`) гарантированно завершается (`frontier = ∅`) не более чем за $N$ шагов, полностью исключая бесконечные штормы ретрансляции.
10. **`floodingReachesPath` (9: Достижимость по пути длины $k$)**
    > Если в графе сети $G$ существует направленный путь `IsPath G origin target k` длины $k$ от отправителя `origin` к узлу `target`, то не позднее шага $k$ пакет гарантированно достигнет `target` (`target ∈ (runFlood G origin k).visited`).
11. **`guaranteedDelivery` (10a: Гарантированная доставка и расшифровка / Liveness)**
    > Для любого достижимого получателя `target` (путь длины $k \le N$) пакет гарантированно достигнет адресата не более чем за $N$ шагов ретрансляции и будет успешно расшифрован его ключом `sk_target`.
12. **`boundedQueueAdmission` (10b: Гарантия приёма в ограниченную очередь)**
    > Если текущая заполненность очереди узла строго меньше `maxCap`, входящее сообщение гарантированно принимается в очередь без возникновения ошибки переполнения `ErrQueueLimit`.
13. **`dedupRelayTickUnobservable` (11: Ненаблюдаемость однотактовой ретрансляции с дедупликацией)**
    > Даже при дублировании конкретных шифртекстов по всем исходящим рёбрам графа $G$ и их детерминированной фильтрации через кэш `seen` у соседей, наблюдаемый эфир за такт ретрансляции вычислительно неотличим от полностью молчащей сети.
14. **`globalFloodingIndistinguishable` и `globalFloodingReceiverAnonymity` (12a и 12b: Многотактовая ненаблюдаемость асинхронного flooding и анонимность получателя)**
    > На протяжении произвольного числа тактов $n$, даже при мгновенной асинхронной ретрансляции транзитных пакетов каскадом по всем рёбрам графа $G$ (минуя локальные QB-очереди и с детерминированной фильтрацией дубликатов по `seen`), глобальный пассивный наблюдатель, фиксирующий каждую передачу на каждом ребре, не может отличить реальный многошаговый трафик от эталонной шумовой flooding-трассы, а также не может определить, общался ли отправитель $A$ с честным получателем $B$ ($k_B$) или $C$ ($k_C$).
15. **`activeAdversaryUnobservable` (13: Ненаблюдаемость при активной MITM-атаке и инъекции пакетов)**
    > Даже если активный адаптивный MITM-противник перехватывает, отбрасывает, задерживает, дублирует пакеты на любых рёбрах графа $G$ и инжектирует собственный спам-трафик в очереди узлов (провоцируя переполнение `ErrQueueLimit`), наблюдаемая им картина трафика остаётся вычислительно неотличимой от идеального мира, где все честные узлы передают исключительно случайный шум.
16. **`timedNetworkUnobservable` (14: Устойчивость к timing-атакам и сетевому/системному джиттеру)**
    > Даже при наличии случайных задержек планировщика ОС и сетевого джиттера (`NetworkTimingProfile`), когда глобальный наблюдатель фиксирует точные временные метки (`TimedPacket`) каждого пакета, совместное распределение пар `(шифртекст, временная метка)` вычислительно неотличимо от трассы молчащей сети с тем же профилем джиттера (при условии независимости времени обработки от содержимого очереди).
17. **`timedNodeIndistinguishableWhenProvisioned` (15: Пропускная способность PoW и неистощаемость пула шума)**
    > Если на каждом такте выполняется условие производительности CPU (`powBudget t ≥ 1`) и буфер шума ненулевой (`maxRandCap ≥ 1`), предвычисленный пул `fRandPool` никогда не истощается, паузы тикера (`none`) не возникают, а исходящий поток неотличим от непрерывного PoW-шума.
18. **`lossyNetworkPreservesValidEnv` и `conditionalDeliveryUncongested` (16a и 16b: Анонимность и условная доставка при переполнении буферов адаптеров)**
    > Потери пакетов из-за переполнения конечных буферов каналов адаптеров (`canDeliver = false`) не нарушают криптографическую неотличимость среды (`ValidEnv`), а доставка и расшифровка у получателя `target` гарантируются при наличии хотя бы одного ненагруженного пути (`IsUncongestedPath`) длины $k \le N$.
19. **`transportFrameIndistinguishable` и `transportFramePreservesPoW` (17a и 17b: Неотличимость метаданных транспортного уровня и валидность PoW)**
    > Оборачивание шифртекста в статический HTTP/TLS-кадр (`WireFrame`, `POST /adapter/produce`) сохраняет как валидность Proof-of-Work (`hasValidPoW`), так и вычислительную неотличимость от упакованного эталонного PoW-шума.
20. **`combinedAdversaryUnobservable` и `boundedFloodingDeliveryResilience` (18a и 18b: Устойчивость к комбинированному MITM + PoW-флуду и DoS)**
    > Даже при одновременных задержках, двухконтурных PoW-инъекциях (в сетевой и локальный контуры) и провоцировании переполнения буферов адаптеров реальный трафик остаётся неотличимым от шума; при этом если ёмкость буфера адаптера `chanCap` вмещает трафик честных узлов и ограниченный флуд противника (`N + maxAdvPoW ≤ chanCap`), доставка и расшифровка сообщения гарантированы.

---

## 5. Локальная сборка и проверка

Для проверки доказательств на локальной машине установите менеджер тулчейнов [elan](https://github.com/leanprover/elan) и выполните:

```bash
# 1. Скачать предкомпилированный кэш Mathlib (ускоряет сборку в ~20 раз)
lake exe cache get

# 2. Собрать проект и проверить все доказательства
lake build

# 3. Проверить список используемых аксиом
lake env lean Mproof.lean
```

### Ожидаемый вывод `#print axioms`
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
