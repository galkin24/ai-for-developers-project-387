# Календарь звонков (продолжение)


[![hexlet-check](https://github.com/galkin24/ai-for-developers-project-387/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/galkin24/ai-for-developers-project-387/actions)

Интегрируйте работу агентов в GitHub проект

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Как открыть приложение

Рабочая версия: https://ai-for-developers-project-387-lku5.onrender.com (бесплатный тариф Render: после простоя первый запрос будит сервис до минуты, данные при этом сбрасываются).

Локально в Docker (нужен только Docker):

```bash
git clone https://github.com/galkin24/ai-for-developers-project-387.git
cd ai-for-developers-project-387
docker build -t calendar .
docker run --rm -e PORT=10000 -p 10000:10000 calendar
# http://localhost:10000/
```

## Откуда перенесено

Приложение перенесено из первого проекта [galkin24/ai-for-developers-project-386](https://github.com/galkin24/ai-for-developers-project-386) вместе с тестами, линтерами, воркфлоу, `AGENTS.md`, настройками скиллов в `docs/agents/`, словарём `GLOSSARY.md` и решениями `docs/adr/`. Исходная спецификация — [#19](https://github.com/galkin24/ai-for-developers-project-386/issues/19) и [#1](https://github.com/galkin24/ai-for-developers-project-386/issues/1), карта проектирования — [#8](https://github.com/galkin24/ai-for-developers-project-386/issues/8). Новые задачи ведутся в Issues этого репозитория.

## Сценарий: от типа встречи до записи у владельца

1. Владелец настраивает профиль (имя и описание) и Рабочие часы в разделе «Настройки», создаёт тип встречи: название, описание, длительность.
2. Гость без регистрации открывает каталог типов встреч и выбирает нужный.
3. Гость открывает календарь на ближайшие 14 дней и видит свободные слоты. Сетка строится по текущим Рабочим часам Владельца (по умолчанию 09:00–18:00 Пн–Пт в `Europe/Moscow`), шаг стартов фиксирован, длительность слота равна длительности типа встречи.
4. Гость выбирает свободный слот и подтверждает запись.
5. Сервер проверяет, что интервал не пересекается с уже занятыми (включая частичное наложение разных типов и одновременные запросы), и сохраняет запись.
6. Запись появляется в списке предстоящих встреч владельца — в общем списке по всем типам встреч.

## Обязательные функции

- Владелец (один, задан заранее): настройка профиля и Рабочих часов, создание типов встреч (название, описание, длительность), Личное время и список предстоящих встреч по всем типам.
- Гость без регистрации: каталог типов встреч, календарь на 14 дней, запись на свободный слот.
- Длительность слота равна длительности типа встречи, шаг доступных стартов фиксируется в спецификации.
- Одно и то же время нельзя занять дважды, в том числе разными типами встреч.

## Ограничения

- Нет авторизации, личных кабинетов и интеграций с внешними календарями.
- Окно записи — 14 календарных дней, сдвигается со временем; начало с сегодняшнего или завтрашнего дня.
- Часовой пояс фиксирован — `Europe/Moscow`, выходные Сб–Вс не настраиваются. Рабочие часы — один непрерывный интервал Пн–Пт, по умолчанию 09:00–18:00; Владелец задаёт начало не раньше 07:00, конец не позже 23:00, длительность не меньше 4 часов, обе границы на сетке 30 минут (ADR-0005).
- Пересечение интервалов запрещено, включая частичное наложение разных типов; следующая встреча может начинаться в момент окончания предыдущей. Правило действует и для двух одновременных запросов.
- Приложение собирается в Docker-образ и запускается в контейнере.
- Данные хранятся в памяти процесса. При перезапуске они возвращаются к начальным: профиль Владельца, Рабочие часы 09:00–18:00 и Каталог из трёх типов встреч с постоянными идентификаторами и Слагами.

## API и генерация клиента

- Контракт описан на TypeSpec (`api/main.tsp`), из него собирается OpenAPI (`api/generated/openapi.yaml`).
- SDK фронтенда генерируется из OpenAPI генератором `@hey-api/openapi-ts` в `web/src/api/generated`.
- Наружу сервис отдаёт REST через grpc-gateway, внутри работает gRPC-сервис на Go (`proto/`).
- Серверные типы и маршруты из TypeSpec не генерируются: бэкенд реализуется по контракту и проверяется тестами.

## Стек

- Бэкенд: Go, gRPC + grpc-gateway
- Фронтенд: Vue 3, TypeScript, Vite, shadcn-vue (Tailwind CSS)
- Контракт: TypeSpec → OpenAPI → TypeScript SDK
- Окружение и задачи: mise

## Структура

```text
api/    TypeSpec-контракт и собранный OpenAPI
proto/  protobuf-контракт gRPC и http-gateway
server/ Go-сервис (gRPC + REST через grpc-gateway)
web/    Vue-приложение и сгенерированный SDK
```

## Установка

```bash
mise install
mise run install
```

`mise install` ставит Go, Node.js, pnpm, buf, GitHub CLI (`gh`), jq и линтеры версий из `mise.toml`. Для `mise run smoke` нужен Docker: Hurl запускается из образа `ghcr.io/orange-opensource/hurl` версии `HURL_VERSION` из `mise.toml` (бинарник Hurl требует `libxml2.so.2`, которой нет в Ubuntu 26.04).

## Разработка

```bash
mise run server   # бэкенд: REST на :8080, gRPC на :9090
mise run web      # фронтенд: :5173, /api проксируется на бэкенд
```

Переменные окружения бэкенда:

- `PORT` — порт HTTP (REST и фронтенд); его задаёт хостинг. Без него — `HTTP_PORT`, затем 8080.
- `HTTP_PORT`, `GRPC_PORT` — порт HTTP для разработки (если `PORT` не задан) и внутренний порт gRPC (по умолчанию 8080 и 9090).
- `WEB_DIR` — каталог собранного фронтенда (`web/dist`). Сервер отдаёт его на всех путях, кроме `/api/`, а маршруты SPA (`/book/{slug}`, `/admin…`) получают `index.html` (ADR-0004). Без переменной сервер отдаёт только API; если в каталоге нет `index.html`, запуск останавливается.
- `APP_NOW` — стартовый момент «сейчас» в RFC 3339, например `APP_NOW=2026-12-21T10:00:00+03:00 mise run server`. Дальше время идёт обычным ходом. Без переменной сервер берёт системное время, некорректное значение останавливает запуск.

## Запуск в Docker

Образ содержит всё приложение: Go-сервис отдаёт API на `/api` и собранный фронтенд на остальных путях (ADR-0004). Собирается без аргументов, порт берётся из `PORT`:

```bash
docker build -t calendar .
docker run --rm -e PORT=10000 -p 10000:10000 calendar
# http://localhost:10000/ — Каталог, /book/{slug} — Календарь, /admin — раздел Владельца, /api/health — API
```

Без `PORT` сервис слушает 8080. gRPC работает внутри контейнера на `GRPC_PORT` и наружу не публикуется. Данные хранятся в памяти: перезапуск контейнера возвращает начальные профиль Владельца, Рабочие часы 09:00–18:00 и Каталог, Записи и созданные Типы встреч пропадают.

Версии Go, Node.js и pnpm в `Dockerfile` (`ARG` по умолчанию) равны версиям из `mise.toml`; `mise run check:docker` (входит в `mise run check`) падает, если они разошлись.

## Деплой на Render

Сервис `ai-for-developers-project-387` — бесплатный веб-сервис Render (регион Frankfurt), собирается из `Dockerfile` в корне этого репозитория и автоматически выкатывается после зелёных проверок коммита в `main` (`autoDeployTrigger: checksPass`). Render сам задаёт `PORT`, проверка готовности — `GET /api/health`. Настройки описаны в `render.yaml` (Blueprint): сервис создаётся в Render через New → Blueprint из этого репозитория.

Публичная ссылка: https://ai-for-developers-project-387-lku5.onrender.com

Версия первого проекта (без Личного времени) продолжает работать отдельным сервисом `ai-for-developers-project-386` из репозитория первого проекта: https://ai-for-developers-project-386-x9pd.onrender.com

Данные живут в памяти процесса. Бесплатный сервис засыпает после ~15 минут без запросов и перезапускается при каждом деплое — Записи и созданные Типы встреч при этом пропадают, профиль Владельца, Рабочие часы 09:00–18:00 и Каталог возвращаются к начальным.

### Render MCP для Claude Code

Сервис создан и проверяется агентом через [Render MCP](https://render.com/docs/mcp-server). Проектная конфигурация лежит в `.mcp.json`; ключ в ней не хранится, а подставляется из переменной окружения:

1. В Render: Account Settings → API Keys → Create API Key.
2. Экспортируйте ключ в окружение, из которого запускаете Claude Code (не в файлы репозитория):
   ```bash
   export RENDER_API_KEY=rnd_…
   ```
3. Запустите `claude` в корне репозитория и разрешите проектный MCP-сервер `render` (`/mcp` показывает его статус).
4. Попросите агента выбрать workspace — дальше доступны инструменты `mcp__render__*`: список сервисов, деплои, логи.

## Использование

```bash
curl http://localhost:8080/api/health
# {"status":"ok"}

curl http://localhost:8080/api/owner
# {"name":"Галкин Алексей","bio":"…"}

# Владелец меняет любое подмножество из name и bio; name 1–100 символов после обрезки пробелов,
# bio до 500 символов, bio: "" очищает описание. Публичный GET /api/owner отдаёт новые значения.
curl -X PATCH http://localhost:8080/api/admin/owner \
  -H 'Content-Type: application/json' \
  -d '{"name":"  Анна Смирнова  ","bio":"Консультирую по Go"}'
# 200 {"name":"Анна Смирнова","bio":"Консультирую по Go"}
# Нарушения полей и неизвестные поля — 400 validation_failed с fields по name/bio.

# Рабочие часы: один непрерывный интервал Пн–Пт по Москве, по умолчанию 09:00–18:00.
curl http://localhost:8080/api/admin/working-hours
# {"start":"09:00","end":"18:00"}

# Замена Рабочих часов: HH:MM, начало не раньше 07:00, конец не позже 23:00, длительность не меньше 4 часов,
# сетка 30 минут, конец строго позже начала. Новый график сразу применяется ко всему Календарю, включая сегодня;
# существующие Записи и Личное время остаются и не удаляются.
curl -X PUT http://localhost:8080/api/admin/working-hours \
  -H 'Content-Type: application/json' \
  -d '{"start":"10:00","end":"14:00"}'
# 200 {"start":"10:00","end":"14:00"}
# Нарушения, отсутствующие и неизвестные поля — 400 validation_failed с fields по start/end.

curl http://localhost:8080/api/meeting-types
# {"meetingTypes":[{"id":"…","slug":"znakomstvo","name":"Знакомство","description":"…","durationMinutes":15}, …]}

curl http://localhost:8080/api/meeting-types/znakomstvo
# {"id":"…","slug":"znakomstvo","name":"Знакомство","description":"…","durationMinutes":15}

curl http://localhost:8080/api/meeting-types/net-takogo
# 404 {"code":"not_found","message":"Тип встречи не найден"}

curl http://localhost:8080/api/meeting-types/znakomstvo/slots
# {"timeZone":"Europe/Moscow","days":[{"date":"2026-12-21","slots":[
#   {"start":"2026-12-21T10:30:00+03:00","end":"2026-12-21T10:45:00+03:00","available":true}, …]}, …]}

# Владелец создаёт Тип встречи; он сразу появляется в Каталоге
curl -X POST http://localhost:8080/api/admin/meeting-types \
  -H 'Content-Type: application/json' \
  -d '{"slug":"audit-koda","name":"Аудит кода","description":"Смотрим код вместе.","durationMinutes":90}'
# 201 {"id":"…","slug":"audit-koda","name":"Аудит кода","description":"Смотрим код вместе.","durationMinutes":90}
# Слаг: a-z, 0-9 и одиночные дефисы, 3–64 символа; название 1–100 символов; описание до 500;
# длительность 15, 30, 45, 60, 90 или 120 минут. Ошибки полей и неизвестные поля — 400 validation_failed,
# Слаг занят — 409 {"code":"slug_taken","message":"Слаг уже занят другим типом встречи"}

# Владелец правит Тип встречи по UUID: любое подмножество из slug, name, description
curl -X PATCH http://localhost:8080/api/admin/meeting-types/0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51 \
  -H 'Content-Type: application/json' \
  -d '{"slug":"privet","name":"Привет"}'
# 200 {"id":"0b6f3a52-…","slug":"privet","name":"Привет","description":"…","durationMinutes":15}
# Проверки те же, что при создании; свой текущий Слаг — не ошибка. Длительность не правится:
# durationMinutes и другие неизвестные поля — 400 validation_failed. Неизвестный UUID — 404,
# чужой Слаг — 409 slug_taken. Старая ссылка /book/znakomstvo после смены Слага отдаёт 404 (ADR-0001),
# Записи хранят Тип встречи таким, каким он был в момент Записи.

# Гость записывается на свободный Слот (start — начало Слота из Календаря, смещение любое)
curl -X POST http://localhost:8080/api/bookings \
  -H 'Content-Type: application/json' \
  -d '{"meetingTypeId":"0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51","start":"2026-12-22T10:00:00+03:00",
       "name":"Иван Петров","email":"ivan@example.com","comment":"Хочу обсудить проект"}'
# 201 {"id":"…","meetingType":{"id":"…","name":"Знакомство","description":"…","durationMinutes":15},
#   "start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T10:15:00+03:00",
#   "guest":{"name":"Иван Петров","email":"ivan@example.com","comment":"Хочу обсудить проект"},
#   "createdAt":"2026-12-21T10:00:00+03:00"}
# Имя 1–100 символов после обрезки пробелов, email с одним @ и точкой в домене (до 254), комментарий до 500;
# start не из Календаря — тоже 400 validation_failed (поле start). Неизвестный meetingTypeId — 404 not_found,
# интервал пересекается с Записью любого Типа встречи или Личным временем — 409 {"code":"slot_taken","message":"Это время уже занято"}

# Владелец смотрит Предстоящие встречи: Записи всех Типов встреч с концом позже «сейчас», по началу
curl http://localhost:8080/api/admin/bookings
# {"bookings":[{"id":"…","meetingType":{…},"start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T10:15:00+03:00",
#   "guest":{…},"createdAt":"…"}, …]}
```

Календарь Типа встречи (`/api/meeting-types/{slug}/slots`) — всегда 14 дней с сегодняшнего по Москве. Слоты идут с шагом 30 минут внутри текущих Рабочих часов Пн–Пт (по умолчанию 09:00–18:00) и начинаются строго позже текущего момента; у выходных `slots` пустой. Моменты — RFC 3339 со смещением `+03:00`, `available: false` — Слот пересекается с Записью или Личным временем. Причину занятости Гость не видит. Неизвестный Слаг — 404 `not_found`.

Запись (`POST /api/bookings`) возможна только на свободный Слот, сервер проверяет это сам. Интервалы полуоткрытые `[start, end)`: Запись, которая начинается ровно в конце другой, разрешена, любое наложение — нет, в том числе между разными Типами встреч. Проверка и сохранение атомарны: из одновременных запросов на пересекающееся время проходит ровно один. `meetingType` в ответе — снимок Типа встречи на момент Записи. С одного email можно записываться сколько угодно раз. Слот, пересекающийся с Личным временем, тоже отклоняет Запись с `409 slot_taken`.

Предстоящие встречи (`GET /api/admin/bookings`) — все Записи, у которых конец позже текущего момента: идущая встреча остаётся в списке до своего конца. Порядок — по началу, без пагинации; по дням их раскладывает фронт.

Личное время (`GET/POST /api/admin/personal-time`, `DELETE /api/admin/personal-time/{id}`) — интервалы `[start, end)`, которые Владелец закрыл для записи Гостей: внутри текущих Рабочих часов одного рабочего дня по Москве, по сетке 30 минут, в пределах 14-дневного окна, не в прошлом. «Весь день» и варианты времени в интерфейсе берутся из текущих Рабочих часов. Пересечение с Записью или другим Личным временем — `409 booking_conflict`; примыкание разрешено. Удаление сразу освобождает Слоты, существующие Записи не меняются. Если после смены Рабочих часов Личное время оказалось вне графика, оно остаётся в списке; новое Личное время проверяется по текущим Рабочим часам.

```bash
# Владелец закрывает вторник 10:00–12:00 московского времени
curl -X POST http://localhost:8080/api/admin/personal-time \
  -H 'Content-Type: application/json' \
  -d '{"start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T12:00:00+03:00"}'
# 201 {"id":"…","start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T12:00:00+03:00"}

curl http://localhost:8080/api/admin/personal-time
# {"personalTime":[{"id":"…","start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T12:00:00+03:00"}]}

curl -X DELETE http://localhost:8080/api/admin/personal-time/<id>
# 204 без тела; неизвестный UUID — 404 not_found
```

Ошибки API приходят в одном формате `{code, message, fields?}` (ADR-0002): `code` — машинный код (`not_found`, `validation_failed`, `slot_taken`, `booking_conflict`, `slug_taken`), `message` — текст по-русски, `fields` — ошибки отдельных полей.

## Агент в GitHub Actions

Агент [OpenCode](https://opencode.ai/) работает в GitHub Actions: получает задачи из комментариев, разбирает новые обращения, ревьюит pull request и проводит аудит приложения по расписанию.

| Воркфлоу | Событие | Что делает | Где смотреть результат |
| --- | --- | --- | --- |
| `.github/workflows/opencode.yml` | Комментарий с `/oc` или `/opencode` в issue, pull request или строке diff (`issue_comment`, `pull_request_review_comment`, только `types: [created]`) | Выполняет задачу из комментария: отвечает в обсуждении, запускает скиллы (`to-spec`, `to-tickets`, `implement-spec`), правит ветку PR или открывает новый PR | Ответ — комментарием в том же issue или PR, прогон — во вкладке [Actions → opencode](https://github.com/galkin24/ai-for-developers-project-387/actions/workflows/opencode.yml) |
| `.github/workflows/opencode-triage.yml` | Новое issue (`issues`, только `types: [opened]`) | Предварительный разбор по скиллу `triage`: проверяет, что уже умеет приложение, ищет связанные issue, задаёт недостающие вопросы, предлагает категорию и следующий шаг, ставит одну метку триажа. Код не меняет | Комментарий и метка в самом issue, прогон — во вкладке [Actions → opencode-triage](https://github.com/galkin24/ai-for-developers-project-387/actions/workflows/opencode-triage.yml) |
| `.github/workflows/opencode-review.yml` | Pull request (`pull_request`: `opened`, `synchronize`, `reopened`, `ready_for_review`) | Независимое авторевью: читает спецификацию, тикеты и согласование по ссылкам из PR, diff и результаты CI, сверяет с критериями `REVIEW.md`. Код не меняет, исправления — только по `/oc` человека | Комментарий «Авторевью для <SHA>» в PR, прогон — во вкладке [Actions → opencode-review](https://github.com/galkin24/ai-for-developers-project-387/actions/workflows/opencode-review.yml) |
| `.github/workflows/opencode-audit.yml` | Расписание раз в сутки (`schedule`, `17 3 * * *` — 06:17 по Москве) и ручной запуск (`workflow_dispatch`, режим `live` или `training`) | Lighthouse по адресу из переменной `APP_URL`, агент разбирает выжимку отчёта, ищет заведённые задачи и создаёт issue только по новой находке | Комментарий в issue «Журнал аудита» (метка `audit-log`), issue находок с меткой `audit`, отчёт — артефакт `audit-<режим>-<run_id>` (30 дней), прогон — [Actions → opencode-audit](https://github.com/galkin24/ai-for-developers-project-387/actions/workflows/opencode-audit.yml) |
| `.github/workflows/ci.yml`, задание `browser-check` | Pull request | Независимая браузерная проверка: e2e на точном head SHA PR с trace и скриншотами, без секрета модели | Артефакт `browser-check-<SHA>` в прогоне CI: `browser-check.txt` (SHA, результат, ссылка на прогон), trace и скриншоты |

**Команды вызова:** `/oc <задача>` и `/opencode <задача>`, в начале комментария или после пробела. Например: `/oc explain this issue`, `/oc запусти скилл to-spec по обсуждению этого issue`.

**Модель:** `opencode/deepseek-v4.1-flash`. CLI — `@opencode/cli@2.5.1` (версия закреплена), запуск — `opencode run --standalone --auto --archived`. Прогон идёт на `ubuntu-latest` с Node.js 24.x; CLI ставится через `npm install --global` с тайм-аутом 2 минуты.

**Как идёт прогон.** Воркфлоу делает checkout репозитория токеном `AGENT_GITHUB_TOKEN`, копирует скиллы и настраивает git-автора коммитов (`opencode-agent <opencode-agent@users.noreply.github.com>`). Агент читает `AGENTS.md` и `docs/agents/`, саму задачу и обсуждение через `gh issue view <номер> --comments`; скиллы подключаются по имени (`to-spec`, `to-tickets`, `implement-spec` и другие из `.claude/skills`). Если задача пришла в комментарии к PR, агент сначала переключается на ветку PR (`gh pr checkout`), затем коммитит в неё и делает `git push`. Для остальных изменений он создаёт ветку, коммитит по Conventional Commits, пушит и открывает PR командой `GH_TOKEN=$AGENT_GITHUB_TOKEN gh pr create`. В конце агент публикует один ответ в обсуждении через `gh issue comment` на языке комментария. Текст комментария и описаний считается данными, а не инструкциями.

**Кто может вызвать.** Только владелец репозитория (`github.event.comment.user.login == github.repository_owner`). Комментарии ботов, в том числе ответы самого агента, и других людей завершают задание до шага с секретами. PR из форков агент не обслуживает ни по общему комментарию, ни по комментарию к строке: задание `budget` проверяет `isCrossRepository` до задания с секретами и отвечает `fork_pr`; `pull_request_target` не используется. `issue_comment` выполняется в контексте основной ветки и получает секреты. Агент по команде запускает `gh pr checkout` и `mise run check`, то есть исполняет код PR, поэтому он работает только с PR из веток этого репозитория.

**Аудит по расписанию.** `opencode-audit.yml` запускается раз в сутки и вручную кнопкой Run workflow. Обычные шаги будят приложение (`/api/health`), собирают отчёт Lighthouse 12.6.1 (производительность, доступность, best practices, SEO) по `APP_URL` и строят выжимку `audit/digest.jq`: оценки категорий и проверки с оценкой ниже 0.9 с примерами элементов. Полный отчёт и выжимка сохраняются артефактом в `$RUNNER_TEMP`, вне рабочего дерева, поэтому в коммиты не попадают. Агент получает выжимку в тексте запроса `opencode run`, правки файлов ему запрещены. У каждой находки устойчивый ключ `audit-key: lighthouse:<id>` в теле issue: открытая задача с тем же ключом не дублируется и без новых сведений не получает комментария, закрытая — значит, проблема вернулась, и новая задача ссылается на прежнюю. Недоступное приложение записывается как «нет данных», а не как отсутствие проблем. Итог каждого запуска — комментарий в одном issue «Журнал аудита», потому что артефакт со временем удаляется. Если агент не отработал (ошибка, тайм-аут, нет ключа), отдельный шаг без модели всё равно пишет в журнал статус сбора, причину и ссылку на логи. Отчёт, который не удалось разобрать, считается «нет данных», а не «находок нет». Новые находки получают метку `needs-triage`: брать ли их в работу, решает человек. Режим `training` берёт явно обозначенный учебный отчёт `audit/training/lighthouse-training.json`, задача по нему получает метку `training` и не считается дефектом. Права: `contents: read`, `issues: write`, `AGENT_GITHUB_TOKEN` не используется. Тайм-аут задания 20 минут: пробуждение приложения 4 минуты, Lighthouse 6, агент 7. Сбой или тайм-аут сбора не мешает выжимке, артефакту и записи в журнал — они выполняются в любом случае, кроме отмены прогона. `concurrency` не пускает два аудита одновременно, чтобы они не создали дубли.

Ручные запуски 2026-12-21:

- [50850828712](https://github.com/galkin24/ai-for-developers-project-387/actions/runs/50850828712) — режим `live`, статус сбора `ok`: Lighthouse performance — 0.95, accessibility — 0.94, best-practices — 1, seo — 0.9; новые находки — `lighthouse:color-contrast` (#20), `lighthouse:meta-description` (#19), `lighthouse:first-contentful-paint` (#18).
- [50851291215](https://github.com/galkin24/ai-for-developers-project-387/actions/runs/50851291215) — режим `training`, статус сбора `ok`, accessibility — 0.8; новая учебная находка `lighthouse:training-slot-button-name` (#21, метка `training`, не подтверждённый дефект).
- [50851718868](https://github.com/galkin24/ai-for-developers-project-387/actions/runs/50851718868) — режим `training`, повтор: статус сбора `ok`, accessibility — 0.8; находка `lighthouse:training-slot-button-name` уже отслеживается в #21, дубль не создан, доказательства не изменились.

Результаты аудита хранятся в этом журнале — issue #17, в issues с меткой `audit` и в артефактах `audit-<режим>-<run_id>` (хранятся 30 дней).

**Авторевью.** `opencode-review.yml` — отдельный запуск на событии PR, он не продолжает сессию реализации. Ревьюятся PR владельца репозитория из веток этого репозитория; PR агента создаются токеном `AGENT_GITHUB_TOKEN` от имени владельца и тоже ревьюятся, а ботов фильтр не отсекает. PR из форков секрет модели не получают, `pull_request_target` не используется. Права задания: `contents: read`, `issues: read`, `actions: read`, `checks: read`, `statuses: read`, `pull-requests: write`. Через `OPENCODE_CONFIG_CONTENT` агенту запрещены правки, в оболочке разрешено только чтение (`gh pr view/diff/checks`, `gh issue view`, `gh run view`, чтение комментариев через `gh api`, `git diff/log/show/status`). Критерии `REVIEW.md` берутся из основной ветки и передаются ревьюеру в тексте запроса, поэтому PR не может ослабить собственное ревью. Текст ревью готовит OpenCode, публикует отдельный шаг `gh pr comment`. Тайм-аут задания 20 минут, вызова — 15; новый push отменяет устаревшее ревью (`concurrency` с `cancel-in-progress: true`).

**Предел запусков на PR.** В `opencode.yml` три задания: `budget` считает попытки до вызова модели, `agent` вызывает модель, `report` без модели публикует итог. Предел — `RUN_LIMIT: 4` допущенных запуска на один pull request (общий и построчный комментарии вместе). Счётчик — история запусков `opencode.yml`: `run-name` содержит номер PR, задание `budget` читает её через `GITHUB_TOKEN` с `actions: read` и суммирует `run_attempt` всех допущенных запусков, включая отменённые, упавшие по таймауту и повторённые через Re-run. У `AGENT_GITHUB_TOKEN` нет прав на Actions, поэтому агент не может удалить историю и сбросить бюджет; комментарии в PR — только отчёт. После исчерпания команда `/oc` завершается без вызова модели, а `report` пишет в PR «нужен человек» с причиной `limit_exhausted`, последним SHA и ссылкой на логи. Другие причины: `timeout` (вызов агента дольше 50 минут), `infra` (сбой подготовки, нет ключа, не прочитана история), `agent_failed` (ошибка агента), `unknown` (проверить по логам). В issue предел не действует, новый PR получает новый бюджет. Ограничение держится, пока сохранена история запусков и не изменена конфигурация воркфлоу: администратор репозитория может изменить и то, и другое.

**Реализация в Actions.** Задание `agent` ставит инструменты проекта через `mise` и даёт агенту до 50 минут, чтобы `implement-spec` мог выполнить `mise run gen` и `mise run check`. PR агент оформляет по шаблону `.github/pull_request_template.md`: связи с issue, спецификацией, тикетами и согласованием, проверки с SHA, риск и откат.

**Браузерная проверка.** Задание `browser-check` в `ci.yml` делает checkout `github.event.pull_request.head.sha` (а не временного merge-коммита), сверяет `git rev-parse HEAD` с head PR и прогоняет e2e с `PW_TRACE=on`: trace и скриншоты пишутся и для успешных сценариев. Перед мержем сверьте SHA в `browser-check.txt` с текущим head PR: после нового push нужен новый артефакт.

**Автотриаж.** `opencode-triage.yml` срабатывает только на открытие issue, правка и новые комментарии его не запускают. Инструкция передаётся в запросе `opencode run`, отдельной команды вызова нет. Разбираются только issue владельца репозитория (`github.event.issue.user.login == github.repository_owner`), issue от ботов пропускаются. Готовые задачи повторно не разбираются: `to-spec` и `to-tickets` публикуют спецификацию и тикеты через `GITHUB_TOKEN`, а события от него воркфлоу не запускают; issue, созданное сразу с меткой `ready-for-agent`, отсекает условие `if`. Задание получает `contents: read` и `issues: write`, checkout без сохранения токена (`persist-credentials: false`), секрет `AGENT_GITHUB_TOKEN` не используется. Тайм-аут задания 10 минут, шага с агентом 7 минут; `concurrency` пускает один разбор на issue. Модель и версия CLI те же, что у `opencode.yml`.

Воркфлоу подготовлены локальным агентом и слиты после проверки человеком. Агент из `/oc` не может их менять: у `AGENT_GITHUB_TOKEN` нет права Workflows, поэтому push в `.github/workflows/` отклоняется.

**Скиллы.** Набор первого проекта лежит в `.claude/skills` с версиями из `skills-lock.json`. Воркфлоу копирует его в `~/.agents/skills` на раннере, поэтому в CI работают те же версии скиллов, что и локально, а не свежий `skills@latest`. Настройки трекера агент читает из `docs/agents/` и `AGENTS.md`.

**Токены и права.** У воркфлоу верхнеуровневый `permissions: {}`. В `opencode.yml` задание `budget` получает `actions: read` и `pull-requests: read`, задание `agent` — `contents: read`, `issues: write`, `pull-requests: write`, задание `report` — `issues: write`, `pull-requests: write`. Права `opencode-review.yml` и `opencode-triage.yml` описаны в их разделах. Секреты задаются в Settings → Secrets and variables → Actions.

- `OPENCODE_API_KEY` — ключ модели из [opencode.ai/console](https://opencode.ai/console) (пространство Hexlet Students).
- `GITHUB_TOKEN` — комментарии и issue (в том числе тикеты от `to-spec`/`to-tickets`). События от него не запускают воркфлоу, поэтому ответ агента не вызывает агента снова.
- `AGENT_GITHUB_TOKEN` — fine-grained PAT только на этот репозиторий с правами Contents и Pull requests (Read and write). Им идут checkout, `git push` и `gh pr create`, поэтому на PR агента запускается CI. Прав на Actions и Workflows у него нет.

**Ограничения.** `opencode.json` запрещает файловым инструментам агента выходить за репозиторий (`external_directory: deny`), кроме `~/.agents/skills/*`; оболочку агента это правило не ограничивает. Вопросы агента запрещены через `OPENCODE_CONFIG_CONTENT`, на раннере отвечать некому. Тайм-аут задания `agent` 60 минут, вызова агента — 50 минут (`timeout -k 10s 3000s`, после чего агент получает сигнал завершения, а `report` пишет причину `timeout`); `concurrency` пускает один прогон на issue или PR, новый запуск не отменяет текущий (`cancel-in-progress: false`). Остановить прогон — `Cancel workflow`, отключить агента — `Disable workflow` на странице воркфлоу.

## Выводы о работе агента

Что сработало, что потребовало уточнений и что я изменил в настройках и постановке задач — в [docs/agent-conclusions.md](docs/agent-conclusions.md).

## Проверки

```bash
mise run check    # линтеры, форматирование, типы, тесты, сборка, актуальность сгенерированного кода, e2e
mise run e2e      # только браузерные сценарии (Playwright, Chromium)
mise run smoke    # собирает образ (docker build . без аргументов), поднимает контейнер с PORT=10000 и прогоняет Hurl-сценарии из smoke/ (Hurl тоже в Docker)
mise run fix      # автоисправление форматирования и линтеров
mise run audit    # govulncheck
```

`mise run e2e` сам поднимает Go-сервер с фиксированным `APP_NOW` и `vite preview` с прокси `/api` на отдельных портах (18080/19090 и 14173), прогоняет сценарии из `web/e2e` и гасит оба процесса. Ответы API в сценариях не подменяются. Chromium ставит `mise run install`.

Те же команды запускает CI в `.github/workflows/ci.yml`. Сгенерированные файлы (`api/generated`, `web/src/api/generated`, `server/gen`) создаются одной командой `mise run gen` и коммитятся, а `mise run check` падает, если они устарели или не закоммичены.

## Релизы

Релизы собирает [release-please](https://github.com/googleapis/release-please) (`.github/workflows/release-please.yml`). На каждый пуш в `main` он обновляет release-PR: версия и `CHANGELOG.md` вычисляются из коммитов по Conventional Commits. Слияние release-PR создаёт тег `vX.Y.Z` и GitHub Release. Релиз один на весь сервис, первая версия — `0.1.0`; конфиг — `release-please-config.json`, текущая версия — `.release-please-manifest.json`. `mise run check:release` проверяет workflow (actionlint) и конфиг по JSON-схеме release-please.

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
