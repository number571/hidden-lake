# Формальная верификация анонимности QB-сети (Hidden Lake) на Lean 4

[![Lean 4 Formal Verification](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml/badge.svg)](https://github.com/number571/hidden-lake/actions/workflows/lean-verify.yml)

<p align="left">
	<a href="README.md">English</a> | <strong>Русский</strong>
</p>

Машинно-проверяемое формальное доказательство свойств анонимности, неразличимости трафика, завершаемости рассылки и гарантированной доставки для протокола **QB-net / Hidden Lake** (*Queue-Based Problem*), выполненное в интерактивном доказателе теорем **Lean 4** с использованием библиотеки **Mathlib**.

---

## 1. Обзор и архитектура проекта

Протокол Hidden Lake обеспечивает анонимность участников сети и надёжную доставку сообщений за счёт комбинации четырёх механизмов:
1. **Постоянный битрейт (Constant-Rate Traffic):** на каждом такте T узел отправляет ровно один пакет фиксированной длины L бит — либо полезное сообщение из очереди, либо криптографический шум.
2. **Ограниченная очередь с отбросом при перегрузке (`ErrQueueLimit`):** при достижении максимальной ёмкости `maxCap` новые сообщения отбрасываются локально без изменения внешнего сетевого поведения.
3. **Слепая широковещательная рассылка с дедупликацией (`Blind Broadcast + Deduplication`):** пакеты не содержат открытых идентификаторов получателя, рассылаются всем соседям по графу сети и кэшируются (`seen`) для предотвращения бесконечных циклов.
4. **Скрытая связка «запрос–ответ» (`Payload64`):** корреляция запросов (`Fetch`) и ответов (`Response`) скрыта внутри зашифрованной полезной нагрузки.

### Структура файлов
* `Mproof/QBnet.lean` — формальная модель узла, криптографические примитивы, сетевой граф, индуктивное определение путей (`IsPath`) и доказательства всех 10 теорем.
* `Mproof.lean` — проверочный скрипт, импортирующий модуль `QBnet` и верифицирующий отсутствие незакрытых заглушек (`sorry`) через `#print axioms`.

---

## 2. Модель угроз (Threat Model)

Доказательства построены для **глобального активного/инсайдерского наблюдателя**, обладающего следующими возможностями:
* **Глобальное прослушивание сети:** противник видит все передаваемые по сети пакеты на каждом такте работы всех N узлов.
* **Адаптивное управление нагрузкой:** противник может инициировать произвольные графики отправки сообщений (`Schedule`) со стороны приложений, провоцировать всплески активности и переполнения очередей (`maxCap`).
* **Компрометация части узлов (Insider Adversary):** противник может контролировать произвольное подмножество узлов сети, владеть их приватными ключами (`corruptedKeys`) и пытаться расшифровать каждый перехваченный пакет.
* **Произвольная топология сети:** граф соединений между N узлами (`NetworkGraph N`) может содержать произвольные циклы.

---

## 3. Аксиоматическая база

Все доказательства проверены на отсутствие посторонних аксиом (`sorryAx`). Помимо стандартных аксиом ядра Lean 4 (`propext`, `Classical.choice`, `Quot.sound`), в модели используются только 5 явных криптографических примитивов:

| Аксиома | Тип | Смысл в модели |
| :--- | :--- | :--- |
| `uniformCipher` | `PMF (Ciphertext L)` | Равномерное распределение вероятностей на множестве шифртекстов фиксированной длины L бит. |
| `probEncrypt` | `Key → Plaintext → PMF (Ciphertext L)` | Вероятностная функция шифрования (моделирует стек Layer 2). |
| `encryptIndistinguishable` | `probEncrypt k m = uniformCipher` | **Аксиома неразличимости:** шифртекст любого сообщения для честного ключа неотличим от равномерного шума. |
| `tryDecrypt` | `Key → Ciphertext L → Option Plaintext` | Функция попытки локальной расшифровки пакета приватным ключом узла. |
| `decryptCorrect` | `c ∈ (probEncrypt pk m).support → tryDecrypt sk c = some m` | Корректность расшифровки парными ключами `(pk, sk)` в асимметричном режиме или общим секретным ключом (`pk = sk`) в режиме `symmetric`. |

*(Примечание: теоремы 1, 8 и 9 доказаны **безусловно** и не зависят ни от одной криптографической аксиомы).*

---

## 4. Доказанные теоремы

### Локальный уровень узла
1. **`constantTrafficVolume` (Постоянство объёма трафика)**
   > За n тактов работы узел отправляет в сеть строго n пакетов длины L бит независимо от заполненности своей очереди.
2. **`trafficIndistinguishableFromNoise` (Базовая анонимность отправителя / Sender Anonymity)**
   > Распределение вероятностей исходящего трафика узла с любой корректной начальной очередью сообщений абсолютно идентично распределению трафика молчащего узла (`pureNoiseTrace`).
3. **`adaptiveTrafficIndistinguishable` (Адаптивная анонимность и скрытие переполнений)**
   > Даже при произвольном динамическом расписании поступления сообщений от приложения (`Schedule`) и любых переполнениях очереди (`tryEnqueueMessage`, отброс пакетов при `length ≥ maxCap`), внешний наблюдатель не может отличить трафик узла от чистого шума.

### Сетевой уровень и несвязываемость
4. **`networkTrafficIndistinguishable` (Глобальная ненаблюдаемость сети)**
   > Совместное распределение трафика всей сети из N узлов при произвольных расписаниях всех участников идентично распределению полностью молчащей сети (`silentNetworkTrace`).
5. **`receiverAnonymity` (Анонимность получателя / Receiver Anonymity)**
   > Для глобального наблюдателя сети сценарий, в котором отправитель A шифрует сообщение ключом получателя B (\(k_B\)), имеет в точности то же распределение трафика, что и сценарий отправки получателю C (\(k_C\)). Преимущество противника равно 0.
6. **`requestResponseUnlinkable` (Несвязываемость запросов и ответов)**
   > Наблюдатель не может отличить ситуацию, когда узел B на такте 1 отправляет ответ (`isResponse = true`, `reqId`) на запрос узла A от такта 0, от ситуации, когда узел B вообще не отвечает и отправляет фиктивный шум.
7. **`insiderReceiverAnonymity` (Устойчивость к компрометации узлов)**
   > Даже если противник владеет ключами от произвольного множества скомпрометированных узлов (`corruptedKeys`) и пытается расшифровать ими весь сетевой трафик, анонимность получателя между честными узлами B и C сохраняется полностью.

### Корректность и живучесть маршрутизации (Safety & Liveness)
8. **`floodingTerminates` (Завершаемость broadcast-рассылки / Safety)**
   > В любой сети из N узлов с произвольными циклами распространение пакета с дедупликацией (`seen`) гарантированно завершается (`frontier = ∅`) не более чем за N шагов, полностью исключая бесконечные штормы ретрансляции.
9. **`floodingReachesPath` (Достижимость по пути длины k)**
   > Если в графе сети G существует направленный путь `IsPath G origin target k` длины k от отправителя `origin` к узлу `target`, то не позднее шага k пакет гарантированно достигнет `target` (`target ∈ (runFlood G origin k).visited`).
10. **`guaranteedDelivery` (Гарантированная доставка и расшифровка / Liveness)**
    > Для любого достижимого получателя `target` (путь длины k ≤ N) пакет гарантированно достигнет адресата не более чем за N шагов ретрансляции и будет успешно расшифрован его ключом `sk_target`.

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
