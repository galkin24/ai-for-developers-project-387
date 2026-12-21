# Правила для ИИ-агентов

Сервис бронирования звонков. Сценарий, стек и API описаны в [README.md](README.md).

## Устройство

```text
api/    TypeSpec-контракт (main.tsp) → OpenAPI (api/generated)
proto/  protobuf-контракт gRPC и http-gateway
server/ Go: gRPC + REST через grpc-gateway (cmd/api, internal/*, gen/)
web/    Vue 3 + Vite, SDK из OpenAPI в web/src/api/generated
```

## Команды

```bash
mise install && mise run install  # инструменты и зависимости
mise run server                   # бэкенд: REST :8080, gRPC :9090
mise run web                      # фронтенд :5173, /api проксируется на бэкенд
mise run gen                      # вся генерация: TypeSpec → OpenAPI → SDK и proto → Go
mise run check:server             # Go: golangci-lint, gofmt, go test
mise run check:web                # фронт: oxlint, oxfmt, vue-tsc, vitest, сборка
mise run check:release            # workflow (actionlint) и конфиг release-please (JSON-схема)
mise run e2e                      # браузерные сценарии Playwright против настоящего сервера
mise run check                    # все проверки, включая e2e (это же запускает CI)
mise run smoke                    # Docker-образ + Hurl-сценарии из smoke/ (нужен Docker, Hurl тоже из образа)
mise run fix                      # автоисправление форматирования и линтеров
```

## Правила

- Перед завершением изменения запусти `mise run check` и добейся зелёного результата.
- Генерируемые пути: `api/generated` (OpenAPI из `api/main.tsp`), `web/src/api/generated` (SDK из OpenAPI), `server/gen` (Go из `proto/`). Не редактируй их руками: меняй источник и запускай `mise run gen`, результат коммить. `mise run check` падает на изменённых и на новых незакоммиченных файлах в этих путях.
- Порядок изменения контракта: `api/main.tsp` и `proto/` → `mise run gen` → код сервера и фронтенда.
- Ошибки API — по ADR-0002 (`{code, message, fields?}`): gRPC-сервисы возвращают их через `server/internal/apierr`, а не `status.Error` напрямую.
- API-тесты бэкенда пиши через `server/internal/apitest`: он поднимает приложение в процессе и сверяет каждый ответ с `api/generated/openapi.yaml`.
- Браузерные сценарии (`web/e2e`) не подменяют ответы API (`page.route` и т. п. запрещены проверкой). Эндпоинта сброса нет: сценарий, который создаёт данные, работает в своём дне (`scenarioDay` из `web/e2e/support/days.ts`, реестр дней там же) или со своим Типом встречи.
- Не отключай правила линтеров, чтобы прошел билд. Исключение — узкое (путь и правило), с причиной и решением человека.
- Версии инструментов меняются только в `mise.toml` (Hurl — переменная `HURL_VERSION` в `[env]`, он запускается из Docker-образа) (и `package.json`/`go.mod` для зависимостей), не в отдельных скриптах.
  Исключение — `ARG GO_VERSION`/`NODE_VERSION`/`PNPM_VERSION` в `Dockerfile`: хостинг и проверка Хекслета собирают образ `docker build .` без аргументов, поэтому значения по умолчанию дублируют `mise.toml`. Меняешь версию в `mise.toml` — поменяй и в `Dockerfile`; `mise run check:docker` падает при расхождении.
- Скиллы из `.claude/skills` (набор mattpocock/skills) не правь руками: обновляй через `npx skills@latest update`, версии фиксирует `skills-lock.json`.
- Коммиты — по [Conventional Commits](https://www.conventionalcommits.org/ru/v1.0.0/): `<type>(<scope>): <описание>`, типы `feat`, `fix`, `docs`, `test`, `refactor`, `chore`, `ci`, `build`.
- Коммит реализации ссылается на тикет, который он закрывает: номер в скобках в конце описания, например `feat(web): запись на свободный слот (#28)`. Коммиты без тикета (служебные правки) номер не указывают.

## Agent skills

Установлен набор [mattpocock/skills](https://github.com/mattpocock/skills) (`.claude/skills`). Цикл: задача → спецификация (`/to-spec`) → тикеты (`/to-tickets`) → реализация (`/implement-spec`).

### Issue tracker

GitHub Issues репозитория `galkin24/ai-for-developers-project-387`, работа через `gh`. See `docs/agents/issue-tracker.md`.

### Агент в GitHub Actions

Тот же набор правил действует для агента OpenCode в `.github/workflows/opencode.yml` (вызов `/oc` или `/opencode` в комментарии, описание в README.md). На раннере скиллы лежат в `~/.agents/skills` (копия `.claude/skills`), задача — текст комментария, обсуждение читай через `gh issue view <n> --comments`. Комментарии публикуй через `gh` с `GH_TOKEN` по умолчанию, ветки и PR — токеном `AGENT_GITHUB_TOKEN` (`GH_TOKEN="$AGENT_GITHUB_TOKEN" gh pr create`).

- PR оформляй по `.github/pull_request_template.md`: заполни все разделы (связи, проверки с командами, ссылками на прогоны и SHA, риск, откат). Заголовок PR — по Conventional Commits: при squash он становится сообщением коммита.
- Критерии ревью — в `REVIEW.md`. Код и тесты должны им соответствовать до открытия PR.
- В pull request действует предел запусков агента (`RUN_LIMIT` в `opencode.yml`): исправляй всё, о чём просит комментарий, за один запуск.

### История первого проекта

Приложение перенесено из [`galkin24/ai-for-developers-project-386`](https://github.com/galkin24/ai-for-developers-project-386). Номера тикетов в коммитах, ADR и `GLOSSARY.md` до переноса (`#1`–`#41`) относятся к трекеру того репозитория, а не текущего:

- спецификация: [#19 «Календарь звонков — бронирование, Владелец и вход»](https://github.com/galkin24/ai-for-developers-project-386/issues/19) и [#1 «Главная страница»](https://github.com/galkin24/ai-for-developers-project-386/issues/1);
- карта проектирования и решения: [#8](https://github.com/galkin24/ai-for-developers-project-386/issues/8) (дочерние #9–#18);
- тикеты реализации: [#21–#39](https://github.com/galkin24/ai-for-developers-project-386/issues?q=is%3Aissue+label%3Aready-for-agent);
- ADR в `docs/adr/` и словарь `GLOSSARY.md` перенесены как есть.

### Triage labels

Метки по умолчанию: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: словарь в `GLOSSARY.md`, решения в `docs/adr/` (создаются по мере появления). See `docs/agents/domain.md`.
