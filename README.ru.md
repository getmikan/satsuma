<div align="center">

<img src=".github/assets/logo.svg" alt="Satsuma" width="120">

# Satsuma

**Root-прокси для Android 12–16 на ядре [Citrus](https://github.com/getmikan/Citrus): один модуль, одно приложение и блокировка, которая не выпускает выбранные приложения в сеть мимо прокси.**

[![Релиз](https://img.shields.io/github/v/release/getmikan/satsuma?color=f07a2e&label=релиз&include_prereleases&style=flat-square)](https://github.com/getmikan/satsuma/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/getmikan/satsuma/ci.yml?branch=main&label=CI&style=flat-square)](https://github.com/getmikan/satsuma/actions/workflows/ci.yml)
[![Android](https://img.shields.io/badge/Android-12--16-3ddc84?style=flat-square&logo=android&logoColor=white)](#установка)
[![Root](https://img.shields.io/badge/root-KernelSU%20%C2%B7%20APatch%20%C2%B7%20Magisk-f07a2e?style=flat-square)](#установка)
[![Лицензия](https://img.shields.io/badge/лицензия-GPL--3.0-2f9e6b?style=flat-square)](LICENSE)
[![Citrus](https://img.shields.io/badge/ядро-Citrus-9e8eff?style=flat-square)](https://github.com/getmikan/Citrus)

[English](README.md) · **Русский**

</div>

---

## Установка

Нужен Android 12–16 на arm64-v8a или armeabi-v7a и root через KernelSU, KernelSU Next, APatch или Magisk.

1. Скачайте `satsuma-module-vX.Y.Z.zip` из [последнего релиза](https://github.com/getmikan/satsuma/releases/latest).
2. Установите zip в root-менеджере (**Модули → Установить из хранилища**). Приложение лежит внутри zip и ставится само. KernelSU с hot install запускает Satsuma сразу; Magisk, APatch и старый KernelSU запускают её после перезагрузки.
3. Откройте приложение и разрешите ему root, когда оно спросит. Root нужен приложению только при запуске, чтобы получить у демона токен доступа; всё остальное идёт через демон.

Обновления модуля приходят через root-менеджер (у модуля есть `updateJson`) и привозят новое приложение. На KernelSU с [hot install](https://kernelsu.org/guide/module.html#hot-install) обновлению не нужна перезагрузка. На Magisk и APatch демон и ядро сразу переходят на новую версию, а скрипты модуля и WebUI меняются после перезагрузки. Модуль не ставит приложение версией ниже и не заменяет приложение, подписанное другим ключом (debug-сборку поверх релизной): он об этом пишет и не трогает приложение и его данные. `Satsuma-vX.Y.Z.apk` есть в каждом релизе, чтобы поставить приложение вручную.

## Почему Satsuma

<table>
<tr>
<td width="50%" valign="top">

### 🔀 Четыре способа перехвата
TPROXY, TUN, REDIRECT и MIXED. При старте Satsuma пробует каждую возможность ядра сама и не полагается на `/proc/config.gz`. Если TPROXY нет, включается REDIRECT. Режим меняется без перезагрузки.

</td>
<td width="50%" valign="top">

### 🔒 Anti-Leak Lock
Заблокированные приложения выходят в сеть только через прокси: с загрузки (блокировка встаёт до Zygote), при остановке, перезапуске, смене режима и падении ядра. IPv4 и IPv6, TCP, QUIC, DoT и DoH, рабочие профили и процессы SDK Runtime. Если netd или другой root-инструмент сбросит правила, Satsuma вернёт их при следующей проверке (раз в 10 с, на iptables раз в 30 с).

</td>
</tr>
<tr>
<td valign="top">

### 🧭 DNS всего устройства
Порт 53 всех процессов, включая netd, уходит в Citrus. Private DNS в автоматическом режиме переходит на порт 53, потому что DoT (853) отклоняется. В профиле `system` заменяется настоящими DNS-серверами сети, кэш сбрасывается при смене сети.

</td>
<td valign="top">

### 🛟 Защита от сбоев
Если ядро упало, Satsuma перезапускает его через 0,5, 2 и 5 секунд. Если оно продолжает падать, обычные приложения получают сеть напрямую, заблокированные остаются заблокированными. Обновление ядра, которое не поднялось, откатывается.

</td>
</tr>
<tr>
<td valign="top">

### 📱 По приложениям, пользователям и сетям
Через прокси идут все приложения, только выбранные или все, кроме выбранных, во всех пользователях и рабочих профилях. Устройства на раздаче проксируются или идут напрямую, Satsuma следит за точкой доступа, когда её включают и выключают. В доверенной домашней сети Wi-Fi прокси можно поставить на паузу или выпустить выбранные заблокированные приложения напрямую.

</td>
<td valign="top">

### 🍊 Внутри Citrus
Пресеты desync для сетей с DPI (разбиение TLS-записи, split, disorder, fake), группы-цепочки со здоровьем каждого звена, BitTorrent напрямую, профили, зашифрованные age, выбор корневых сертификатов, обновления ядра и геобаз с проверкой контрольных сумм.

</td>
</tr>
<tr>
<td valign="top">

### 🎛️ Приложение, дашборд и WebUI
Приложение на Compose с Material 3 Expressive и цветами обоев, на русском и английском: состояние, прокси, профили с YAML-редактором, приложения, живые соединения и логи. zashboard открывается прямо в приложении. Небольшой WebUI для KernelSU работает и без приложения.

</td>
<td valign="top">

### 🤖 Автоматизация
Плитка в быстрых настройках и Intent API для Tasker, MacroDroid и adb: старт, стоп, перезапуск, переключение и смена профиля. API выключен, пока вы его не включите, и каждый вызов требует 256-битный секрет.

</td>
</tr>
</table>

## Как это работает

```mermaid
flowchart LR
    APP[Приложение Satsuma] -- "JSON-RPC на 127.0.0.1:956<br>токен через su" --> D[satsumad<br>root-демон]
    CLI[KSU WebUI<br>satsumad ctl] -- admin.sock --> D
    D -- "запускает от 0:3005" --> C[Ядро Citrus]
    D -- "nftables или iptables<br>маршрутизация, блокировка" --> K[Ядро Linux]
    A[Приложения] --> K
    K -- "TPROXY 954 · REDIRECT 955<br>DNS 953 · TUN satsuma0" --> C
    APP -. "zashboard на 127.0.0.1:957" .-> C
```

Модуль запускает `satsumad` при загрузке. Демон поднимает блокировку до Zygote, запускает Citrus от uid 0 и gid 3005 (только этот трафик правила пропускают без изменений) и держит правила ядра, DNS и блокировку в соответствии с текущей сетью. Если закрыть приложение или остановить прокси, блокировка остаётся на месте.

## Режимы

| Режим | TCP | UDP | Что нужно |
|---|---|---|---|
| **TPROXY** | TPROXY | TPROXY | TPROXY в nftables или `xt_TPROXY` |
| **TUN** | `satsuma0` | `satsuma0` | `/dev/tun` или `/dev/net/tun` |
| **REDIRECT** | NAT redirect | QUIC отклоняется, и приложения переходят на TCP; остальной UDP идёт напрямую | любое ядро |
| **MIXED** | NAT redirect | `satsuma0` | `/dev/tun` или `/dev/net/tun` |

Правила ставятся через nftables по netlink; на ядрах без рабочего nftables через `iptables-restore`.

## Командная строка

Демон лежит в `/data/adb/satsuma/bin/satsumad`, запускать от root.

| Команда | Что делает |
|---|---|
| `satsumad ctl <метод> [params\|-]` | вызывает метод демона и печатает результат; `-` читает параметры из stdin, чтобы секреты не попадали в командную строку |
| `satsumad diag` | таблицы, правила, маршруты, порты и состояние демона |
| `satsumad recover-clean [--all]` | убирает оставшиеся правила прокси; `--all` снимает и блокировку |
| `satsumad early-guard` | поднимает блокировку при загрузке (модуль вызывает её в `post-fs-data`) |
| `satsumad auth-issue <пакет>` | выдаёт приложению токен доступа (приложение вызывает её через su) |
| `satsumad version` | версия и коммит |

## Безопасность

- Все локальные порты ниже 1024, где приложения не могут слушать: DNS 953, TPROXY 954, REDIRECT 955, канал приложения 956, контроллер Citrus 957. Ни одно приложение не займёт порт, пока он ненадолго свободен.
- Приложение получает 256-битный токен от `satsumad auth-issue` через su. Токен хранится только в памяти, и каждое соединение дополнительно сверяется с uid приложения через `NETLINK_SOCK_DIAG`.
- CLI и WebUI работают через `admin.sock` (права 0600, только uid 0).
- Citrus читает секрет контроллера из файла с правами 0600, не из командной строки. Секрет меняется при каждом старте ядра, WebSocket открываются по одноразовым тикетам.
- Секретов нет в логах, на `/sdcard` и в этом репозитории. Аудит безопасности со всеми находками и исправлениями: [docs/SECURITY_AUDIT.md](docs/SECURITY_AUDIT.md).

## Репозиторий

| Путь | Что там |
|---|---|
| `proto/satsuma/v1/` | контракт IPC (`ipc_schema.json`) и эталонные фикстуры, которые обе стороны обязаны читать и писать без потерь |
| `daemon/` | Go-модуль `github.com/getmikan/satsuma/daemon` (satsumad) |
| `module/` | модуль для KernelSU, APatch и Magisk: скрипты и WebUI |
| `app/` | Android-приложение (корень Gradle, модули `core/*` и `feature/*`) |
| `scripts/` | упаковка, проверка модуля, поиск секретов, проверка на устройстве |
| `docs/` | аудит безопасности |

На устройстве всё лежит в `/data/adb/satsuma` (`bin/`, `run/`, `state/`, `citrus/`), сам модуль в `/data/adb/modules/satsuma`.

## Сборка из исходников

Нужны Go 1.26, JDK 21, Android SDK (compile SDK 37), Node 24 для WebUI, Docker для тестов демона не на Linux и [just](https://github.com/casey/just) (необязательно: каждый рецепт это обычная команда).

```shell
just verify              # то же, что CI на pull request
just daemon-test         # gofmt, go vet и go test -race в Linux-контейнере
just daemon-integration  # сетевой движок на настоящем ядре, привилегированный контейнер
just app-test            # unit-тесты приложения
just app-build           # отладочный APK
just module-zip          # satsuma-module-v<версия>.zip
just device-verify       # сквозная проверка на рутованном устройстве через adb
```

`satsumad` для arm64 собирается с `GOOS=android`. Для armeabi-v7a это статический бинарник `GOOS=linux`: тулчейн Go не умеет линковать `android/arm` без cgo.

Тег `v*` подписывает APK в отдельной задаче без Gradle, собирает zip модуля с этим APK внутри и публикует оба файла вместе с `update.json`, списком изменений и `SHA256SUMS`. Debug-сборки (`satsuma-debug-apk` и `satsuma-module-v<версия>-ci.<запуск>.zip`, zip модуля с debug-APK, который скачивается сразу готовым к установке) CI оставляет только в артефактах запуска; в релиз они не попадают. Каждый debug-APK CI подписывает одним отладочным ключом из секрета репозитория `SATSUMA_DEBUG_KEYSTORE_BASE64`, поэтому новая CI-сборка ставится поверх прошлой и сохраняет данные приложения; debug-сборка не встаёт поверх релизной, а релизная поверх debug.

## ⛔ Форки и чужие сборки

> [!CAUTION]
> **Официальная Satsuma есть только здесь:** репозиторий `getmikan/satsuma` и его релизы, zip модуля и приложение, подписанное ключом Satsuma. Всё остальное не Satsuma, как бы оно ни называлось.
>
> **Проект Satsuma считает любой форк и любую сборку не из официальных источников потенциально небезопасными.** Satsuma работает от root и видит весь трафик устройства.
>
> **Официальные сборки можно проверить.** Каждый релиз собирается в CI из открытого кода этого репозитория и публикуется с `SHA256SUMS`, приложение подписано ключом Satsuma: Android ставит обновление поверх, только если у него та же подпись. Из чего собрана чужая сборка, знает только её автор.
>
> **Форк не получает наших обновлений.** Подписать релиз ключом Satsuma форк не может, поэтому исправления ошибок и уязвимостей до него доходят, только если их перенесёт автор форка.
>
> **Форки мы не поддерживаем.** Мы не проверяем их и не отвечаем за ошибки, уязвимости и потерю данных в них. Вопросы о чужих сборках в issues не рассматриваются.
>
> **Название не входит в лицензию.** GPL v3 даёт права на код, но не на название Satsuma и логотип (п. 7 GPL v3, подробнее в [NOTICE.md](NOTICE.md) и [TRADEMARK.md](TRADEMARK.md)). Форк должен называться по-другому, иметь свой application id и id модуля и не выдавать себя за Satsuma.

## Лицензия

Satsuma распространяется как свободная программа под [GNU GPL v3](LICENSE) с дополнительными условиями из [NOTICE.md](NOTICE.md): сохранять указание авторства, не выдавать изменённую версию за оригинал, права на название и логотип не передаются. Copyright (C) 2026 Miroshka and Mikan. В модуль входят [Citrus](https://github.com/getmikan/Citrus), форк [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0), и [zashboard](https://github.com/Zephyruso/zashboard) (MIT).

<div align="center">
<sub>Сделано с 🍊</sub>
</div>
