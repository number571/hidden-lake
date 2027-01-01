<img src="images/hl_logo.png" alt="hl_logo.png"/>

<h2>
	<p align="center">
    	<strong>
        	Теоретически доказуемая анонимная сеть
   		</strong>
	</p>
	<p align="center">
        <a href="https://github.com/topics/golang">
        	<img src="https://img.shields.io/github/go-mod/go-version/number571/hidden-lake" alt="Go" />
		</a>
        <a href="https://github.com/number571/hidden-lake/releases">
        	<img src="https://img.shields.io/github/v/release/number571/hidden-lake.svg" alt="Release" />
		</a>
        <a href="https://github.com/number571/hidden-lake/blob/master/LICENSE">
        	<img src="https://img.shields.io/github/license/number571/hidden-lake.svg" alt="License" />
		</a>
        <a href="https://github.com/number571/hidden-lake/actions">
        	<img src="https://github.com/number571/hidden-lake/actions/workflows/build.yml/badge.svg" alt="Build" />
		</a>
		<a href="https://github.com/number571/hidden-lake/blob/629bbca6e6bed8961175e8722efb62e575343971/Makefile#L76">
        	<img src="test/result/badge_coverage.svg" alt="Coverage" />
		</a>
        <a href="https://pkg.go.dev/github.com/number571/hidden-lake?status.svg">
        	<img src="https://godoc.org/github.com/number571/hidden-lake?status.svg" alt="GoDoc" />
		</a>
        <a href="https://github.com/number571/go-peer">
        	<img src="https://raw.githubusercontent.com/number571/go-peer/refs/heads/master/images/go-peer_badge.svg" alt="Go-Peer" />
		</a>
	</p>
    <p align="center">
        <a href="https://goreportcard.com/report/github.com/number571/hidden-lake">
        	<img src="https://goreportcard.com/badge/github.com/number571/hidden-lake" alt="GoReportCard" />
		</a>
        <a href="https://github.com/number571/hidden-lake/pulse">
        	<img src="https://img.shields.io/github/commit-activity/m/number571/hidden-lake" alt="Activity" />
		</a>
		<a href="https://github.com/number571/hidden-lake/commits/master">
        	<img src="https://img.shields.io/github/last-commit/number571/hidden-lake.svg" alt="Commits" />
		</a>
        <a href="https://github.com/number571/hidden-lake/blob/b27339aa283eb137e680a9ca6a04391e7960510a/Makefile#L107">
        	<img src="test/result/badge_codelines.svg" alt="Code Lines" />
		</a>
        <a href="https://img.shields.io/github/languages/code-size/number571/hidden-lake.svg">
        	<img src="https://img.shields.io/github/languages/code-size/number571/hidden-lake.svg" alt="CodeSize" />
		</a>
        <a href="https://img.shields.io/github/downloads/number571/hidden-lake/total.svg">
        	<img src="https://img.shields.io/github/downloads/number571/hidden-lake/total.svg" alt="Downloads" />
		</a>
    </p>
    <p align="center">
		<a href="https://github.com/danoctavian/awesome-anti-censorship">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Anti-Censorship" />
		</a>
        <a href="https://github.com/croqaz/awesome-decentralized">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Decentralized" />
		</a>
		<a href="https://github.com/gdamdam/awesome-decentralized-web">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Awesome-Decentralized-Web" />
		</a>
        <a href="https://github.com/redecentralize/alternative-internet">
        	<img src="https://awesome.re/mentioned-badge.svg" alt="Alternative-Internet" />
		</a>
		<a href="https://habr.com/ru/users/Number571/articles/">
        	<img src="https://img.shields.io/badge/habr-629FBC.svg?&style=for-the-badge&logo=habr&logoColor=white" alt="Habr" />
		</a>
		<a href="https://t.me/+9Kcxr8NyeU8zZDZi">
        	<img src="https://img.shields.io/badge/Telegram-2CA5E0?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram" />
		</a>
    </p>
	About project
</h2>

<p align="left">
	<a href="README.md">English</a> | <strong>Русский</strong>
</p>

> [!IMPORTANT]
> Проект активно разрабатывается, реализация некоторых деталей со временем может меняться. Более подробную информацию об изменениях можно найти в файле [CHANGELOG.md](CHANGELOG.md).

`Hidden Lake` — это анонимная сеть, построенная на `микросервисной` архитектуре. В основе HL лежит ядро — `HLK` (сервис), которое генерирует анонимизирующий трафик (на основе очередей) и объединяет множество других сервисов (`HLS=filesharer`, `HLS=notifier` и др.). Таким образом, Hidden Lake является не единым монолитным решением, а композицией нескольких объединённых сервисов. HL представляет собой сеть типа `friend-to-friend` (F2F, «друг-к-другу»), что подразумевает построение доверенных коммуникаций. Благодаря такому подходу участники сети HL могут избежать `спама` в свой адрес, а также `возможных атак` в случае обнаружения уязвимостей в коде.

## Карта покрытия тестами

<p align="center"><img width="100%" src="test/result/coverage_treemap.svg" alt="coverage_treemap.svg"/></p>

## Требования

1. Версия Go `>= 1.26`

## Релизы

Все консольные программы компилируются под архитектуры {`amd64`, `arm64`} и ОС {`windows`, `linux`, `darwin`} по шаблону `appname_arch_os`. В итоге одно приложение компилируется в шести версиях. Полный список релизов можно найти здесь: [github.com/number571/hidden-lake/releases](https://github.com/number571/hidden-lake/releases "releases"). 

## Зависимости

> [!NOTE]
> Описаны только зависимости основного модуля.

1. Go-библиотека [github.com/number571/go-peer](https://github.com/number571/go-peer "go-peer")
2. Go-библиотека [go.bug.st/serial](https://go.bug.st/serial "serial")
3. Go-библиотека [google.golang.org/protobuf](https://google.golang.org/protobuf "protobuf")
4. Go-библиотека [github.com/anacrolix/dht/v2](https://github.com/anacrolix/dht "dht")
5. Go-библиотека [github.com/cretz/bine](https://github.com/cretz/bine "bine")

### Protobuf

Помимо основного списка импортируемых пакетов, указанных в файле `go.mod`, существуют также пакеты, полученные путём генерации на основе protobuf-контрактов. Эти контракты генерируются на определённых/статических версиях утилит (`protoc=v36.1`, `protoc-gen-go=v1.36.12`) и пакетов. Это позволяет сравнивать хеш-суммы загруженных контрактов и существующих сгенерированных пакетов для проверки их подлинности.

1. Proto-репозиторий [github.com/meshtastic/protobufs@v2.8.3](https://github.com/meshtastic/protobufs/tree/v2.8.3)

### Makefile

Существует ряд зависимостей, представляющих собой отдельные приложения, которые предоставляют дополнительную информацию о качестве кода или используются для его генерации. Эти приложения не включены напрямую в проект, но загружаются с помощью команды `make install-deps`. Список приложений:

1. golangci-lint [github.com/golangci/golangci-lint@v2.1.2](https://github.com/golangci/golangci-lint/tree/v2.1.2)
2. go-cover-treemap [github.com/nikolaydubina/go-cover-treemap@v1.4.2](https://github.com/nikolaydubina/go-cover-treemap/tree/v1.4.2)
3. protoc-gen-go [google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12](https://pkg.go.dev/google.golang.org/protobuf@v1.36.12/cmd/protoc-gen-go)

## Как это работает

> [!WARNING]
> QB-задача не скрывает ваши адреса (IP, PK) от других участников сети — она скрывает сам факт вашего общения с ними! Если один из абонентов (находящийся в списке друзей) будет скомпрометирован, глобальный наблюдатель получит информацию о ваших адресах и истории переписки с этим абонентом.

> [!WARNING]
> Если друг скомпрометирован, глобальный наблюдатель также получит возможность проводить активные наблюдения, связанные с измерением размера вашей очереди и выявлением дополнительных связей с другими участниками сети. Чтобы избежать этого, рекомендуется задать параметр `qbp_consumers` в `hlk.yml` так, чтобы его значение было `>=` количеству друзей.

В Hidden Lake задача обеспечения анонимности сводится к решению `QB-задачи` (задача на базе очередей).

<table>
<tr>
  <th>Действия в рамках QB-задачи</th>
  <th>Схема QB-сети из трёх узлов</th>
</tr>
<tr>
<td>
	<ol>
	  <li>Каждое сообщение <b>m</b> шифруется ключом получателя <b>k</b>: <b>c = Ek(m)</b></li>
	  <li>Сообщение <b>c</b> отправляется в течение периода <b>= T</b> всем участникам сети</li>
	  <li>Период <b>T</b> одного участника не зависит от периодов <b>T1, T2, ..., Tn</b> других участников</li>
	  <li>Если за период <b>T</b> сообщений нет, в сеть отправляется фиктивное сообщение <b>v</b> без получателя (со случайным ключом <b>r</b>): <b>c = Er(v)</b></li>
	  <li>Каждый участник пытается расшифровать полученное из сети сообщение: <b>m = Dk(c)</b></li>
	</ol>
</td>
<td>
	<p align="left">----------------------------------------------------------------</p>
	<img src="images/hl_qbp.png" alt="hl_qbp.png"/>
	<p align="right">----------------------------------------------------------------</p>
</td>
</tr>
</table>

> [!NOTE]
> Подробнее о Hidden Lake и QB-задаче можно прочитать в исследовательской работе: [hidden_lake_anonymous_network.pdf](docs/hidden_lake_anonymous_network.pdf)

## Список приложений

1. Ядро (Kernel):
	* [HLK](cmd/hlk) - анонимизирует трафик с помощью QB-задачи
2. Вспомогательные утилиты (Helpers):
	* [HLH=keyops](cmd/hlh/hlh-keyops) - генерация / инкапсуляция / декапсуляция ключей
	* [HLH=composite](cmd/hlh/hlh-composite) - запускает множество сервисов HL в виде одного приложения
3. Клиенты (Clients):
	* [HLC=gui](cmd/hlc/hlc-gui) - GUI-клиент, написанный на Go &amp; Fyne
	* [HLC=tui](cmd/hlc/hlc-tui) - TUI-клиент, написанный на Go &amp; Bubbletea
	* [HLC=web](cmd/hlc/hlc-web) - WEB-клиент, написанный на Go
4. Сервисы (Services):
	* [HLS=notifier](cmd/hls/hls-notifier) - отправка и приём байтов уведомлений
	* [HLS=publisher](cmd/hls/hls-publisher) - публикация и загрузка материалов по параметрам
	* [HLS=filesharer](cmd/hls/hls-filesharer) - просмотр хранилища и загрузка файлов 
5. Адаптеры (Adapters):
	* [HLA=tcp](cmd/hla/hla-tcp) - адаптирует трафик HL поверх протокола TCP
	* [HLA=tor](cmd/hla/hla-tor) - адаптирует трафик HL поверх сети Tor
	* [HLA=udpdht](cmd/hla/hla-udpdht) - адаптирует трафик HL поверх протокола Bittorrent/DHT и метода пробития NAT (UDP hole punching)
	* [HLA=http](cmd/hla/hla-http) - адаптирует трафик HL поверх протокола HTTP
	* [HLA=https](cmd/hla/hla-https) - адаптирует трафик HL поверх протокола HTTPS
	* [HLA=meshtastic](cmd/hla/hla-meshtastic) - адаптирует трафик HL поверх радиосвязи Meshtastic/LoRa

## Сборка и запуск

> [!IMPORTANT]
> В качестве дополнительного уровня безопасности рекомендуется запускать анонимную сеть Hidden Lake в виртуальной машине. Это позволит обезопасить основную среду выполнения в случае обнаружения уязвимостей в HL, а также скроет работу и взаимодействие сервисов HL от основной системы.

Запуск анонимной сети — это прежде всего запуск приложения `HLH=composite`. Список запускаемых сервисов можно редактировать с помощью файла `hlh-composite.yml`. Запустить `HLH=composite` можно двумя способами: из `исходного кода` или из `готового релиза`. 

### 1. Запуск из исходного кода

```bash
$ go install github.com/number571/hidden-lake/cmd/hlh/hlh-composite@latest
$ hlh-composite
```

### 2. Запуск из готового релиза

```bash
$ wget https://github.com/number571/hidden-lake/releases/latest/download/hlh-composite_amd64_linux
$ chmod +x hlh-composite_amd64_linux
$ ./hlh-composite_amd64_linux
```

## Продакшен

Узел HLK легко подключается к продакшен-среде через существующие адаптеры. Для этого достаточно указать параметр `network` при запуске. Список доступных сетей можно найти в файле [networks.yml](build/networks.yml). 

```bash
$ hlh-composite --network std-network-tcp-cfg0
```

Вы также можете создавать собственные сети, скопировав содержимое файла `networks.yml` в рабочую директорию под именем `hl-networks.yml`. В дальнейшем содержимое этого файла можно перезаписывать или дополнять.

<p align="center"><img src="cmd/hlk/images/hlk_logger.gif" alt="hlk_logger.gif"/></p>

## Коммуникация

> [!IMPORTANT]
> Для обратной совместимости сеть Hidden Lake содержит гибридную схему шифрования (`crypto_scheme_type: hybrid`), при которой генерируются файл приватного ключа (`hlk.key`) и файл публичного ключа (`hlk.key.pub`). Однако эта схема увеличивает размер сообщений из-за накладных расходов на заголовки (~4 КиБ), что делает её неподходящей для сред с низким MTU или ограниченной пропускной способностью (таких как радиоканалы LoRa или транспорты на базе UDP). Поэтому на практике рекомендуется использовать симметричную конфигурацию (`crypto_scheme_type: symmetric`), которая устанавливается по умаолчанию при запуске `HLK`.

Для общения с другими узлами в сети необходимо сначала сгенерировать секретный ключ. Затем этим ключом нужно поделиться с собеседником, с которым вы планируете общаться. Это инициирует F2F-рукопожатие («узел-к-узлу»), в ходе которого обе стороны явно устанавливают общий секретный ключ. Чтобы добавить ключ собеседника, можно воспользоваться API HLK или просто отредактировать файл `hlk.yml`, после чего перезапустить приложение HLK.

```bash
$ curl -X POST 'http://localhost:9572/api/config/friends' --data '["<name>", "<key>"]'
```

__Готово__. Теперь можно начинать общение! Вы можете писать собственные прикладные сервисы поверх `HLK/HLS API`, использовать готовые `CLI`-приложения, например [hlk-cli](cmd/hlk/client/hlk-cli/), [hls-notifier-cli](cmd/hls/hls-notifier/client/hls-notifier-cli/), [hls-filesharer-cli](cmd/hls/hls-filesharer/client/hls-filesharer-cli/), [hls-publisher-cli](cmd/hls/hls-publisher/client/hls-publisher-cli/) или просто воспользоваться готовыми клиентскими приложениями: [hlc-gui](cmd/hlc/hlc-gui/), [hlc-tui](cmd/hlc/hlc-tui/), [hlc-web](cmd/hlc/hlc-web/). 

## Лицензия

Распространяется под лицензией MIT. Полный текст лицензии смотрите в файле [LICENSE](LICENSE).

**[⬆ наверх](#релизы)**
