---
title: Сборка и запуск
sidebar_position: 4
---

# Установка, сборка и запуск

Для локальной работы установите версию Go, указанную в `go.mod` (сейчас — Go `1.27.5`). Для контейнерного сценария также потребуется Docker.

## Запуск из исходников

Из корня репозитория выполните:

```sh
go run ./cmd
```

Сервер слушает `:8080`. Откройте `http://localhost:8080/` или запросите состояние:

```sh
curl http://localhost:8080/
curl http://localhost:8080/healthz
```

В PowerShell вместо `curl` можно использовать `Invoke-RestMethod`, например:

```powershell
Invoke-RestMethod http://localhost:8080/
```

Остановить сервер можно `Ctrl+C`. Также приложение обрабатывает `SIGTERM` и пытается завершить активные запросы в течение 10 секунд.

## Сборка бинарного файла

Простая сборка с настройками метаданных по умолчанию:

```sh
mkdir -p ./bin
go build -o ./bin/buildinfo ./cmd
```

На Windows задайте имя `.exe`:

```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -o .\bin\buildinfo.exe .\cmd
.\bin\buildinfo.exe
```

Значения версии, коммита и даты можно задать через `-ldflags`; синтаксис и значения по умолчанию описаны в разделе [метаданные сборки](./buildinfo.md).

## Запуск в Docker

Из корня репозитория соберите образ:

```sh
docker build \
  --build-arg SERVICE_NAME=buildinfo \
  --build-arg VERSION=1.2.3 \
  --build-arg COMMIT="$(git rev-parse --short HEAD)" \
  --build-arg BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -t buildinfo:1.2.3 .
```

Запустите контейнер:

```sh
docker run --rm -p 8080:8080 buildinfo:1.2.3
```

Для PowerShell вычислите значения заранее и используйте параметры с теми же именами:

```powershell
$commit = git rev-parse --short HEAD
$buildDate = (Get-Date).ToUniversalTime().ToString("yyyy-MM-dd'T'HH:mm:ss'Z'")
docker build --build-arg SERVICE_NAME=buildinfo --build-arg VERSION=1.2.3 --build-arg "COMMIT=$commit" --build-arg "BUILD_DATE=$buildDate" -t buildinfo:1.2.3 .
```

В образе открыт порт `8080`; runtime использует непривилегированного пользователя `nonroot`. Если у вас установлен [Task](https://taskfile.dev/), создайте каталог `bin` (см. команды выше), затем из корня проекта доступны задачи `task build`, `task test` и `task docker:build`. Задачи Docker описаны в `taskfile.yaml`.

## Проверка

Запустить тесты пакетов:

```sh
go test ./...
```