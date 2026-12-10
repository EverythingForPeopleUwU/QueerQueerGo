# QueerQueerGo

QueerQueerGo помогает находить квир-автор_ок по интересам, языку контента и площадке. SvelteKit-каталог получает данные из Go API, а Go читает их из PostgreSQL.

## Запуск

Понадобятся Go 1.26+, Node.js 22.17+ и PostgreSQL 17+. Локальную PostgreSQL можно запустить из корня проекта через Docker Compose.

```sh
docker compose up -d --wait postgres
```

В терминале для API задай строку подключения. Ниже пример для базы из `compose.yml`.

```powershell
$env:QQG_DATABASE_URL = 'postgresql://qqg:qqg-local@127.0.0.1:55432/queerqueergo?sslmode=disable'
```

```sh
export QQG_DATABASE_URL='postgresql://qqg:qqg-local@127.0.0.1:55432/queerqueergo?sslmode=disable'
```

Из того же терминала примени миграции, добавь вымышленные профили для локального запуска и запусти API.

```sh
cd backend
go run ./cmd/setup -demo
go run ./cmd/api
```

`go run ./cmd/setup` без `-demo` применяет только миграции. Повторный запуск с `-demo` сохраняет уже установленные данные. Compose хранит базу в именованном томе, который сохраняется при обычной остановке контейнера.

Второй терминал — для фронтенда.

```sh
cd web
npm ci
npm run dev
```

Открой http://localhost:5173. Бэкенд по умолчанию слушает 127.0.0.1:8080. Если нужно поменять адрес, задай `QQG_ADDR` для Go и `QQG_API_URL` для фронтенда. Образец переменных находится в `web/.env.example`.

## Что уже работает

- Go отдаёт каталог с поиском, фильтрами, редакционной подборкой и профилями. Описание HTTP-контракта находится в [api/openapi.yaml](api/openapi.yaml).
- SvelteKit рендерит редакционный каталог на сервере. Есть режимы «Карточки» и «Список», короткое знакомство и переход в профиль. Возврат сохраняет параметры поиска или открывает исходную подборку.
- Чтобы проверить весь путь, открой подборку «Квир-истории на разных языках», профиль Лолы и фрагмент «Письмо на двух языках». Команда `setup -demo` берёт исходные данные из [creators.json](backend/internal/demodata/creators.json) и [collection.json](backend/internal/demodata/collection.json).

Следующий этап — жизненный цикл карточки от черновика и решения редакции до публикации и скрытия.

## Проверки

Для интеграционных тестов задай `QQG_TEST_DATABASE_URL` с подключением к локальной или тестовой базе. Тесты создают и удаляют собственные схемы. GitHub Actions запускает отдельную PostgreSQL.

```sh
(cd backend && go vet ./... && go test -race ./...)
(cd web && npm ci && npm run check && npm run build)
```

Открывай новую ветку и PR для каждого изменения. Для функций используй `feat/codex/...`, для исправлений — `bug/codex/...`.

## Лицензия и медиа

Код QueerQueerGo распространяется под GNU Affero General Public License версии 3 или любой последующей версии. SPDX — `AGPL-3.0-or-later`. Полный текст находится в [LICENSE](LICENSE).

Обложки в демо сгенерированы для прототипа. Профили и работа вымышлены. Для шрифтов действуют отдельные лицензии SIL Open Font License. [Nunito](web/static/fonts/OFL.txt) · [Lora](web/static/fonts/Lora-OFL.txt)
