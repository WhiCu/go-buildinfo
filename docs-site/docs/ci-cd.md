---
title: CI/CD
sidebar_position: 6
---

# CI/CD: GitHub Actions, Docker и деплой

Автоматизация находится в `.github/workflows/`. Основной workflow `ci.yaml` запускается при push, pull request и по расписанию каждый понедельник в `00:00 UTC`. Параллельно он ограничивает повторные запуски для одной ветки и отменяет устаревший прогон.

Пайплайн выполняется на `ubuntu-latest`. Файлы `docker-build.yaml`, `deploy.yaml` и `notify.yaml` объявлены как reusable workflows через `workflow_call` — это механизм повторного использования GitHub Actions вместо GitLab `include`/`extends`. Порядок jobs задаётся через `needs`, а окружения деплоя — через `strategy.matrix`. Используются GitHub contexts (`github.*`), repository variables (`vars.*`) и secrets (`secrets.*`).

## Проверки

Сначала задача `changes` определяет, затронуты ли Go-файлы, `go.mod`, `go.sum` или `Dockerfile`. При изменениях этих файлов запускаются:

- `lint` — `golangci-lint`, настроенный в `.golangci.yml`;
- `test` — `go test -race -shuffle=on -coverprofile=coverage.out ./...`;
- `vuln` — `govulncheck ./...`;
- `sast` — анализ Go-кода через CodeQL;
- `secrets` — поиск секретов Gitleaks.

Тесты запускаются на каждом push и pull request во всех ветках, кроме `master`; плановый запуск выполняется и на `master`. Для pull request `golangci-lint-action` публикует новые замечания как annotations в GitHub Checks, а покрытие загружается в Codecov. По расписанию и при push тега проверки кода запускаются независимо от результата фильтра изменений.

Образ приложения — сборочный артефакт: reusable workflow публикует его в Docker Hub с тегом `sha-<полный SHA>`, а deploy получает этот тег и скачивает тот же образ. Сборка документации использует `upload-pages-artifact`, а deploy job публикует переданный Pages artifact. Финальная задача `notify` отправляет статус и результаты jobs в Telegram в Markdown и записывает summary в GitHub Actions.

Отдельный `docs.yaml` устанавливает Node.js 22, выполняет `npm ci` и `npm run build` в `docs-site/` при изменениях сайта или самого workflow, для pull request и ручного запуска. Успешная сборка публикуется в GitHub Pages при push в default branch; pull request только проверяет сборку.

## Публикация Docker-образа

При изменении кода и push в default branch, `develop`, `staging` или при push тега вида `v*` запускается переиспользуемый workflow `docker-build.yaml`. Он собирает multi-stage образ из `Dockerfile`, публикует его в Docker Hub и добавляет теги ветки/версии, `sha-<полный SHA>` и `latest` для default branch. В linker flags передаются имя сервиса, версия, полный SHA и время сборки; OCI labels формирует `docker/metadata-action`.

Для публикации настройте в репозитории:

| Тип | Имя | Назначение |
| --- | --- | --- |
| Variable | `SERVICE_NAME` | Имя образа, передаваемое reusable workflow |
| Variable | `DOCKERHUB_USERNAME` | Пользователь Docker Hub |
| Secret | `DOCKERHUB_TOKEN` | Токен для входа в Docker Hub |

Workflow создаёт GitHub Release для push тега `v*` после успешной сборки образа.

## Деплой приложения

После push основной workflow вызывает `deploy.yaml` для матрицы окружений, если переменная `ENABLE_DEPLOY` установлена в `true`:

| Окружение | Ветка |
| --- | --- |
| `dev` | `develop` |
| `test` | `staging` |
| `prod` | default branch репозитория |

Переиспользуемый deploy workflow запускается только на self-hosted runner с labels `linux`, `deploy` и именем окружения (`dev`, `test` или `prod`). Он скачивает образ `sha-<полный SHA>`, заменяет контейнер с именем сервиса и публикует порт `8080` на host port `8080`. Для каждой ветки выполняется только соответствующая ей задача матрицы.

## Секреты и переменные для уведомлений

Для завершения основной CI-задачи `notify` также требуются секреты `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID`. Для загрузки покрытия используется `CODECOV_TOKEN`. Значения задаются в GitHub Actions secrets; не храните токены в репозитории.