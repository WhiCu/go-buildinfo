---
title: Build metadata
sidebar_position: 5
---

# Build metadata, linker flags и версия

Пакет `internal/buildinfo` объединяет значения, встроенные в бинарный файл при компиляции, и метаданные, которые Go добавляет в исполняемый файл. HTTP-сервис возвращает результат `Collect()` в `GET /`.

## Поля

| JSON-поле | Источник |
| --- | --- |
| `service_name` | `ServiceName`, по умолчанию `slotify` |
| `version` | `Version`, по умолчанию `dev` |
| `commit` | `Commit`; по умолчанию `none`, тогда используется `vcs.revision`, если он присутствует |
| `build_date` | `BuildDate`, по умолчанию `unknown` |
| `go_version` | `GoVersion` из `runtime/debug.ReadBuildInfo` |
| `vcs_modified` | Значение `vcs.modified` из Go build info; `true`, если рабочее дерево было изменено |

Значения `ServiceName`, `Version`, `Commit` и `BuildDate` — package-level переменные и могут быть переопределены Go linker option `-X`. Если сборочная информация Go недоступна, поля `go_version` и `vcs_modified` остаются пустой строкой и `false` соответственно.

## Передача значений через linker flags

Для этого проекта используйте полные имена переменных:

```text
github.com/whicu/buildinfo/internal/buildinfo.ServiceName
github.com/whicu/buildinfo/internal/buildinfo.Version
github.com/whicu/buildinfo/internal/buildinfo.Commit
github.com/whicu/buildinfo/internal/buildinfo.BuildDate
```

Пример сборки из корня репозитория в POSIX shell:

```sh
go build -o ./bin/buildinfo \
  -ldflags "\
    -X github.com/whicu/buildinfo/internal/buildinfo.ServiceName=buildinfo \
    -X github.com/whicu/buildinfo/internal/buildinfo.Version=1.2.3 \
    -X github.com/whicu/buildinfo/internal/buildinfo.Commit=$(git rev-parse --short HEAD) \
    -X github.com/whicu/buildinfo/internal/buildinfo.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  ./cmd
```

В PowerShell командную подстановку оболочки замените предварительным вычислением значений:

```powershell
$commit = git rev-parse --short HEAD
$buildDate = (Get-Date).ToUniversalTime().ToString("yyyy-MM-dd'T'HH:mm:ss'Z'")
$ldflags = "-X github.com/whicu/buildinfo/internal/buildinfo.ServiceName=buildinfo -X github.com/whicu/buildinfo/internal/buildinfo.Version=1.2.3 -X github.com/whicu/buildinfo/internal/buildinfo.Commit=$commit -X github.com/whicu/buildinfo/internal/buildinfo.BuildDate=$buildDate"
New-Item -ItemType Directory -Force bin | Out-Null
go build -o .\bin\buildinfo.exe -ldflags $ldflags .\cmd
```

Передавайте простые значения без пробелов: `-X` задаёт строковую переменную на этапе линковки. Формат даты в примерах — UTC, `YYYY-MM-DDTHH:MM:SSZ`.

## Метаданные Go VCS

При сборке из Git-репозитория Go обычно записывает revision и состояние рабочего дерева в собственную build information. Если `Commit` равен `none`, `Collect` подставляет `vcs.revision`; явно заданный через linker flags коммит имеет приоритет. Версия Go берётся из той же build information. Для воспроизводимого определения `vcs.modified` собирайте приложение из Git checkout и не отключайте запись VCS-информации (`-buildvcs`).

Поля сервиса не являются криптографически подтверждёнными данными: значения linker flags и build information отражают параметры процесса сборки.

## Docker-сборка

`Dockerfile` передаёт `SERVICE_NAME`, `VERSION`, `COMMIT` и `BUILD_DATE` в Go linker через `-ldflags`. Те же значения записываются в OCI labels `org.opencontainers.image.title`, `version`, `revision` и `created`. При ручной сборке Dockerfile использует значения по умолчанию `go-buildinfo`, `dev`, `none` и `unknown`; CI задаёт значения из имени образа, Git ref, SHA коммита и времени сборки.