---
title: CI/CD
sidebar_position: 6
---

# CI/CD: GitHub Actions, Docker и деплой

Автоматизация находится в `.github/workflows/`. Основной workflow `ci.yaml` запускается при push, pull request и по расписанию каждый понедельник в `00:00 UTC`. Параллельно он ограничивает повторные запуски для одной ветки и отменяет устаревший прогон.

## Проверки

Сначала задача `changes` определяет, затронут ли Go-код, `go.mod`, `go.sum` или `Dockerfile`. При изменениях кода запускаются:

- `lint` — `golangci-lint`;
- `test` — `go test -race -coverprofile=coverage.out ./...` (кроме push в default branch);
- `vuln` — `govulncheck ./...`;
- `sast` — анализ Go-кода через CodeQL;
- `secrets` — поиск секретов Gitleaks.

Результаты покрытия загружаются в Codecov. В workflow также есть финальная задача уведомлений в Telegram и summary запуска в GitHub Actions.

Отдельный `docs.yaml` устанавливает Node.js 22, выполняет `npm ci` и `npm run build` в `docs-site/` для изменений сайта, pull request и ручного запуска. Успешная сборка публикуется в GitHub Pages при push в default branch; pull request только проверяет сборку.

## Публикация Docker-образа

При push в default branch или push тега вида `v*` запускается переиспользуемый workflow `docker-build.yaml`. Он собирает multi-stage образ из `Dockerfile`, публикует его в Docker Hub и добавляет теги ветки/версии, `sha-<полный SHA>` и `latest` для default branch. В linker flags передаются имя сервиса, версия, полный SHA и время сборки; OCI labels формирует `docker/metadata-action`.

Для публикации настройте в репозитории:

| Тип | Имя | Назначение |
| --- | --- | --- |
| Variable | `SERVICE_NAME` | Имя образа, передаваемое reusable workflow |
| Variable | `DOCKERHUB_USERNAME` | Пользователь Docker Hub |
| Secret | `DOCKERHUB_TOKEN` | Токен для входа в Docker Hub |

Workflow пытается создать GitHub Release для push тега `v*` после успешной сборки образа.

## Деплой приложения

После push основной workflow вызывает `deploy.yaml` для матрицы окружений:

| Окружение | Ветка |
| --- | --- |
| `dev` | `develop` |
| `test` | `staging` |
| `prod` | default branch репозитория |

Переиспользуемый deploy workflow запускается только на self-hosted runner с labels `linux`, `deploy` и именем окружения (`dev`, `test` или `prod`). Он скачивает образ `sha-<полный SHA>`, заменяет контейнер с именем сервиса и публикует порт `8080` на host port `8080`.

Обратите внимание на условия текущей конфигурации: `deploy` зависит от `docker-build`, а сборка образа ограничена default branch и тегами `v*`. Поэтому ветки `develop` и `staging` из матрицы сами по себе не запускают публикацию образа, от которой зависит деплой. Кроме того, `docker-build` зависит от `test`, который пропускается на default branch. В GitHub Actions зависимые задачи с пропущенной prerequisite-задачей обычно также пропускаются; проверьте эти условия, если ожидаете автоматическую публикацию или деплой.

## Секреты и переменные для уведомлений

Для завершения основной CI-задачи `notify` также требуются секреты `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID`. Для загрузки покрытия используется `CODECOV_TOKEN`. Значения задаются в GitHub Actions secrets; не храните токены в репозитории.