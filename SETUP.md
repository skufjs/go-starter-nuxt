# Инструкция по работе с Go + Nuxt Boilerplate

Boilerplate для быстрого старта проекта на **Nuxt 4 + Go 1.27 + PostgreSQL 18.7 + Redis 8.12**.

---

## Содержание

1. [Для каких приложений подходит](#для-каких-приложений-подходит)
2. [Структура проекта](#структура-проекта)
3. [Быстрый старт (Development)](#быстрый-старт-development)
4. [Работа с окружениями](#работа-с-окружениями)
5. [Сайт на Nuxt](#сайт-на-nuxt)
6. [Режимы сайта: SSR, Hybrid, SSG, SPA](#режимы-сайта-ssr-hybrid-ssg-spa)
7. [Первый маршрут](#первый-маршрут)
8. [Миграции](#миграции)
9. [Очередь и расписание](#очередь-и-расписание)
10. [Команды Makefile](#команды-makefile)
11. [Тестирование](#тестирование)
12. [Production-деплой](#production-деплой)
13. [Архитектура Docker](#архитектура-docker)
14. [Конфигурация сервисов](#конфигурация-сервисов)
15. [Отличия от варианта без Nuxt](#отличия-от-варианта-без-nuxt)
16. [Без worker](#без-worker)
17. [Troubleshooting](#troubleshooting)

---

## Для каких приложений подходит

- **Сайты, которые должны находить поисковики:** магазин, блог, объявления, лендинг с заявками.
- **Сайт вместе с личным кабинетом** или админкой.
- **Проекты с фоновой работой:** письма, отчёты, обработка файлов, задачи по расписанию.

Если весь проект за логином, проще `go-starter-vue`: там в production вместо Node работает Nginx. Если сайт не нужен, берите `go-starter`.

Сайт только показывает страницы, вся логика и база — в Go.

---

## Структура проекта

```text
├── api/                              # Go, копия go-starter без Docker Compose
│   ├── docker/go.Dockerfile          # Образы для разработки и production
│   ├── cmd/api/                      # Приложение: HTTP
│   ├── cmd/worker/                   # Worker: задачи и расписание
│   ├── cmd/migrate/                  # Программа миграций
│   ├── internal/                     # Маршруты, база, очередь, настройки
│   ├── migrations/                   # Миграции: SQL-файлы
│   └── go.mod, go.sum                # Зависимости
├── web/                              # Nuxt, свой package.json
│   ├── docker/node.Dockerfile        # Образы для разработки и production
│   ├── app/pages/index.vue           # Страница: показывает ответ API
│   ├── server/api/[...path].ts       # Передаёт /api/** в Go
│   ├── server/routes/health.get.ts   # Проверка состояния сайта
│   ├── server/plugins/env.ts         # Проверка адреса API при запуске
│   └── nuxt.config.ts                # Настройки сайта
├── docker-compose.yml                # Разработка
├── docker-compose.prod.yml           # Production (сервер, Dokploy)
├── docker-compose.prod.local.yml     # Добавка к prod: открытый порт на своей машине
├── .env.example                      # Готовый .env для разработки
├── .env.docker                       # Docker-переменные, если .env в проекте уже есть
├── .env.production.example           # Пример production-переменных
├── Makefile                          # Все команды
└── README.md / SETUP.md              # Документация
```

`api/` и `web/` независимы: у каждой папки свои зависимости и свой образ.

---

## Быстрый старт (Development)

### Предварительные требования

- **Docker** и **Docker Compose** >= 2.24
- **Node.js 24** и **npm** — только чтобы создать сайт (шаг 1)
- **Make** и **Git**

Go на компьютере не обязателен: он работает в контейнере.

### Шаг 1. Создание проекта и сайта на Nuxt

```bash
mkdir my-project && cd my-project
npm create nuxt@latest web -- --template minimal --packageManager npm --no-gitInit --no-modules
git init
```

- `--template minimal` и `--no-modules` — чистый Nuxt без дополнений.
- `--no-gitInit` — чтобы репозиторий был один, в корне проекта.

Для Go создавать ничего не нужно: его каркас лежит в заготовке готовым.

### Шаг 2. Копирование файлов boilerplate

Выполните в папке проекта:

```bash
rsync -a --exclude .git --exclude .idea --exclude .DS_Store --exclude /README.md --exclude /SETUP.md \
  ~/WorkSpace/boilerplates/go/go-starter-nuxt/ ./
```

Команда добавит папку `api/`, файлы в корне и заменит два файла, созданных Nuxt: `nuxt.config.ts` и `app/app.vue`. Копируйте сразу после шага 1, пока своего кода в проекте нет.

Модуль в `api/go.mod` называется `app`, поэтому свои пакеты подключаются как `app/internal/config`. Менять имя не нужно.

### Шаг 3. Настройка .env

```bash
cp .env.example .env
```

Значения для разработки уже готовы. Если порт занят другим проектом, поменяйте его в разделе «Порты Docker».

### Шаг 4. Запуск

```bash
make setup
```

Эта команда:
1. соберёт образы и установит в них зависимости;
2. запустит контейнеры и дождётся их готовности;
3. выполнит миграции.

**Готово!** Проект доступен:
- **Сайт:** http://localhost:3000
- **API через сайт:** http://localhost:3000/api/health/ready
- **Go напрямую:** http://localhost:3001/health/ready
- **pgAdmin:** http://localhost:8080

В pgAdmin при добавлении сервера укажите host `go-postgres-nuxt`, порт `5432`, а логин и пароль — из `.env`.

### Что для чего

| Файл | Зачем | Меняете ли вы его |
|---|---|---|
| `api/internal/server/server.go` | маршруты и middleware | да: добавляете маршруты |
| `api/cmd/worker/main.go` | обработчики очереди и расписание | да |
| `api/internal/config/config.go` | список переменных `.env` с проверкой при запуске | да: когда добавляете переменную |
| `api/migrations/` | миграции | да |
| `api/cmd/api/main.go` | запуск и остановка приложения | редко |
| `api/internal/server/health.go` | `/health/live` — процесс жив, `/health/ready` — база и Redis отвечают. Аналог `/up` в Laravel | редко |
| `api/cmd/migrate/main.go` | выполняет миграции, одна программа для разработки и production | нет |
| `api/internal/database`, `api/internal/queue` | подключения к базе и очереди | нет |
| `web/nuxt.config.ts` | настройки Nuxt | да |
| `web/app/app.vue` | обёртка всех страниц | да |
| `web/app/pages/index.vue` | пример страницы: показывает ответ `/health/ready` | да: замените своей |
| `web/server/api/[...path].ts` | передаёт запросы `/api/**` в Go | редко |
| `web/server/routes/health.get.ts` | `/health` — сайт запущен | нет |
| `web/server/plugins/env.ts` | без `NUXT_API_URL` сайт не запустится | нет |

| Пакет | Зачем |
|---|---|
| `chi` | маршруты. Обработчики остаются обычными, из стандартной библиотеки `net/http` |
| `pgx` | работа с PostgreSQL, запросы на обычном SQL |
| `goose` | миграции |
| `asynq` | очередь задач в Redis |
| Air, Delve | перезапуск после правок и отладчик, только в разработке |

**Почему chi, а не Gin.** Gin популярнее, но у него свои обработчики. С chi код такой же, как в стандартной библиотеке: выучив одно, вы знаете и другое.

---

## Работа с окружениями

### Development

```bash
make up          # Запустить
make down        # Остановить
make logs        # Логи всех сервисов
```

- Код монтируется с хоста. После сохранения файла в `api/` Air пересобирает и перезапускает приложение и worker. Ошибка компиляции видна в `make logs-app`; пока она не исправлена, приложение не отвечает.
- Правка в `web/` появляется в браузере без перезагрузки страницы (HMR).
- Скачанные пакеты и кэш сборки живут в томах Docker. Новый пакет ставьте через `make go-require PACKAGE=...`, после `git pull` с новыми зависимостями выполните `make go-install`.
- `make go-tidy` запускайте после того, как подключили пакет в коде: до этого он уберёт его из `api/go.mod` как лишний.
- `node_modules` сайта тоже живут в томе Docker. Новый пакет ставьте через `make npm-web-require PACKAGE=...`, после `git pull` выполните `make npm-web-install`. Чтобы редактор видел типы, выполните на хосте `npm install` в `web/`.
- Порты PostgreSQL, Redis, pgAdmin и отладчика открыты только для вашей машины.
- После правки `.env` выполните `make up`: контейнеры пересоздадутся с новыми значениями.

**Отладчик.** Приложение запущено с отладчиком Delve на порту 2345. В GoLand: Run → Edit Configurations → Go Remote, порт 2345.

### Production на своей машине

```bash
cp .env.production.example .env.production
make up-prod
```

- В образе Go только готовые программы `api`, `worker` и `migrate`: ни кода, ни компилятора. Процесс работает не от root.
- Миграции выполняет отдельный контейнер `go-migrate-nuxt` и завершается. Приложение ждёт его.
- Наружу открыт только порт сайта. Go доступен лишь через него.
- Данные лежат в отдельных томах, с базой разработки они не смешиваются.
- Порт общий с разработкой, поэтому сначала выполните `make down`.

---

## Сайт на Nuxt

Браузер знает один адрес — сайта. Запрос на `/api/users` приходит в Nuxt, а он передаёт его в Go по внутренней сети Docker, уже без `/api`:

```text
браузер → http://localhost:3000/api/users → Nuxt → http://go-app-nuxt:3000/users → Go
```

- **CORS не нужен,** cookie работают: для браузера всё это один сайт.
- **В маршрутах Go `/api` не пишите:** `r.Get("/users", ...)`, а на странице — `/api/users`.
- **Адрес API** задаёт переменная `NUXT_API_URL`. Она читается при запуске, поэтому поменять адрес можно без пересборки образа.

Данные на странице берите через `useFetch`:

```ts
const { data } = await useFetch('/api/users');
```

При первом открытии запрос делает сервер Nuxt, и данные сразу есть в HTML: их видят поисковики. Дальше запросы делает браузер.

| Laravel | Здесь |
|---|---|
| Blade, Inertia | страницы в `web/app/pages/`, адрес берётся из имени файла |
| `routes/web.php` | папка `web/app/pages/` |
| `routes/api.php` | `Routes()` в `api/internal/server/server.go` |
| `npm run dev` (Vite) | ничего запускать не нужно: сайт в контейнере `go-web-nuxt` |

---

## Режимы сайта: SSR, Hybrid, SSG, SPA

Режим решает, кто и когда создаёт страницу. Он задаётся в `web/nuxt.config.ts`. Go, база и команды от него не зависят.

| | SSR | Hybrid | SSG | SPA |
|---|---|---|---|---|
| Кто создаёт страницу | сервер, на каждый запрос | зависит от адреса | сборка | браузер |
| Для чего | магазин, новости, объявления | сайт из разных частей | лендинг, документация | админка, кабинет |
| Поисковики | отлично | отлично, кроме `ssr: false` | отлично | плохо |
| Свои данные у каждого | да | да, без кеша | только в браузере | да |
| Как обновить содержимое | само | само, по сроку кеша | пересобрать сайт | само |
| Что менять | ничего | `routeRules` | `prerender` | `ssr: false` |

Не уверены — оставьте SSR и добавляйте `routeRules` по мере надобности: это и есть Hybrid.

**Node в production нужен в любом режиме:** через него запросы `/api/**` идут в Go. Поэтому Docker и команды одинаковы.

После правки `web/nuxt.config.ts` в разработке Nuxt перезапустится сам, а в production выполните `make up-prod`.

### SSR — включён сразу

Настраивать ничего не нужно. Правила для страниц:

```ts
const { data: product, error } = await useFetch(`/api/products/${id}`);
if (error.value) {
  throw createError({ statusCode: error.value.statusCode ?? 500, fatal: true });
}
```

- **Загружайте данные через `useFetch`, а не `$fetch`.** С `$fetch` запрос уйдёт дважды: с сервера и из браузера. `$fetch` нужен для действий: кнопка, отправка формы.
- **`createError` передаёт код ответа.** Без него страница несуществующего товара ответит 200, и поисковик её запомнит.
- **Cookie посетителя доходят до Go** и при загрузке на сервере: `useFetch('/api/...')` передаёт их сам. Вошедший пользователь сразу видит свою страницу.
- **`window` и `localStorage`** на сервере нет: обращайтесь к ним в `onMounted` или внутри `<ClientOnly>`.
- **Общее состояние — только через `useState`.** Переменная `ref` на уровне файла станет общей для всех посетителей, и один увидит данные другого.

### Hybrid — свой способ для каждого адреса

Добавьте в `web/nuxt.config.ts`:

```ts
export default defineNuxtConfig({
  routeRules: {
    '/about': { prerender: true },
    '/blog/**': { swr: 3600 },
    '/admin/**': { ssr: false },
    // остальные адреса — SSR
  },
});
```

| Страница | Правило | Как работает |
|---|---|---|
| «О нас», условия, лендинг без данных из API | `prerender: true` | Создаётся один раз, при сборке |
| Блог, каталог, карточка товара | `swr: 3600` | Создаёт сервер и хранит час. Потом отдаёт старую и в фоне готовит новую |
| Корзина, профиль, поиск | ничего | SSR: создаётся на каждый запрос |
| Админка, личный кабинет | `ssr: false` | Рисует браузер, поисковики не видят |

Правила для `swr`:
- **Только для страниц, одинаковых у всех.** Сервер создаёт такую страницу без cookie, и вошедший пользователь выглядит гостем. Имя и корзину загружайте в браузере: `useFetch('/api/me', { server: false })` внутри `<ClientOnly>`.
- **Не ставьте `swr` на `/api/**`:** ответы Go тоже начнут храниться.
- **Параметры в адресе важны:** `/blog?page=1` и `/blog?page=2` хранятся отдельно.
- **Кеш лежит в памяти** и пропадает при перезапуске. Если копий сайта несколько, у каждой он свой.
- **`isr` из примеров в интернете не подходит:** он кеширует только на Vercel и Netlify, а здесь молча ничего не делает.

Правила складываются, а при споре побеждает более точное. `/blog/**` — это и сам `/blog`, и всё внутри него.

### SSG — страницы создаются при сборке

```ts
export default defineNuxtConfig({
  prerender: {
    crawlLinks: true,
    routes: ['/blog/hidden'], // адреса, которые Nuxt не найдёт сам
    ignore: ['/profile', '/admin'], // эти страницы останутся SSR
  },
});
```

С `crawlLinks` Nuxt создаёт все страницы без параметров (`about.vue`) и те страницы с параметром (`blog/[slug].vue`), на которые есть ссылки `<NuxtLink>`. Личные страницы обязательно перечислите в `ignore`: иначе для всех сохранится одна и та же, без данных.

**Во время сборки Go недоступен,** поэтому страница с `useFetch('/api/...')` создастся без данных. Решайте для каждой страницы:

- **данных из API нет** — `prerender` подходит;
- **данные есть, но меняются редко** — вместо `prerender` поставьте `swr: 86400`. Первый посетитель получит страницу от сервера, остальные — готовую, и сайт обновится сам раз в сутки. Чтобы обновить сразу, перезапустите контейнер сайта;
- **данные у каждого свои** — загружайте в браузере: `useFetch('/api/...', { server: false })`.

Пример `web/app/pages/index.vue` как раз берёт данные из API: замените его своей страницей или добавьте правило `routeRules: { '/': { prerender: false } }`. В `ignore` её не пишите: он сравнивает начало адреса, и `'/'` исключит весь сайт.

Проверка `error` с `createError`, как в разделе про SSR, здесь особенно важна: с ней сборка остановится, а без неё на сайт молча попадёт пустая страница.

Формы и заявки работают: запросы `/api/**` Nuxt по-прежнему передаёт в Go.

### SPA — всё рисует браузер

```ts
export default defineNuxtConfig({
  ssr: false,
});
```

- Запросы делает браузер. `await` перед `useFetch` не нужен: пока `status` равен `pending`, покажите загрузку.
- Адреса те же, `/api/...`: CORS настраивать не надо, cookie работают.
- До запуска Nuxt страница пуста. Своё содержимое для этого момента положите в `web/app/spa-loading-template.html`.
- Вход проверяйте в `web/app/middleware/auth.global.ts`, а права — обязательно в Go: middleware в браузере можно обойти.

Если весь проект — SPA, проще `go-starter-vue`: там в production вместо Node работает Nginx.

### Как проверить режим

Выполните `make up-prod` и посмотрите исходный HTML:

```bash
curl -s http://localhost:3000/blog
```

- Текст страницы есть — её создал сервер или сборка. Текста нет — `ssr: false`.
- Для `swr` в ответе (`curl -I`) есть заголовок `cache-control: s-maxage=3600`.

`prerender` работает только в собранном сайте, в `make up` его не видно.

---

## Первый маршрут

Пример: сохранить пользователя и поставить задачу в очередь. Таблица `users` — из раздела [Миграции](#миграции).

1. Создайте `api/internal/server/users.go`:

```go
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/hibiken/asynq"
)

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Email == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": "Нужен email"})
		return
	}

	var id int64
	err := s.db.QueryRow(r.Context(),
		"INSERT INTO users (email) VALUES ($1) RETURNING id", input.Email).Scan(&id)
	if err != nil {
		slog.Error("пользователь не сохранён", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Не удалось сохранить"})
		return
	}

	payload, _ := json.Marshal(map[string]int64{"user_id": id})
	task := asynq.NewTask("email:welcome", payload)
	if _, err := s.queue.EnqueueContext(r.Context(), task, asynq.MaxRetry(3)); err != nil {
		slog.Error("задача не поставлена", "error", err)
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}
```

2. Добавьте маршрут в `Routes()` в `api/internal/server/server.go`:

```go
r.Post("/users", s.createUser)
```

Значения передавайте только через `$1`, `$2`: так защищаются от SQL-инъекций.

| Laravel | Здесь |
|---|---|
| `routes/api.php` | `Routes()` в `api/internal/server/server.go` |
| Контроллер | метод `Server` |
| Middleware | `r.Use(...)` |
| Eloquent | SQL через `s.db` |
| `composer.json` | `api/go.mod` |

На сайте этот маршрут доступен как `/api/users`.

---

## Миграции

Таблицы меняют только миграции. Это SQL-файлы с двумя частями: `Up` — сделать, `Down` — отменить.

1. Создайте файл:
   ```bash
   make migration-create NAME=add_users
   ```
2. Опишите изменения в новом файле в `api/migrations/`. То, что в нём было, замените:
   ```sql
   -- +goose Up
   CREATE TABLE users (
       id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
       email text NOT NULL UNIQUE
   );

   -- +goose Down
   DROP TABLE users;
   ```
3. Выполните: `make migrate`.

| Laravel | Здесь |
|---|---|
| `php artisan make:migration` | `make migration-create NAME=...` |
| `php artisan migrate` | `make migrate` |
| `php artisan migrate:status` | `make migrate-status` |
| `php artisan migrate:rollback` | `make rollback` — откатывает одну последнюю миграцию |
| `php artisan migrate:fresh` | `make fresh` |

- **Миграцию, которая уже на сервере, не меняйте:** создайте новую.
- **Функция или триггер** содержат `;` внутри. Оберните их в `-- +goose StatementBegin` и `-- +goose StatementEnd`, иначе goose разрежет код на куски.

---

## Очередь и расписание

**Приложение и worker — один образ, две программы.** Приложение отвечает на запросы и кладёт задачи в очередь. Worker выполняет их и следит за расписанием.

**Почему не просто `go func()`.** Горутина живёт в памяти: перезапустили приложение — задача пропала. Задача в очереди лежит в Redis, переживает перезапуск и повторяется при ошибке. Горутины хороши внутри одного запроса.

**Положить задачу в очередь:**

```go
task := asynq.NewTask("email:welcome", payload)
s.queue.EnqueueContext(r.Context(), task, asynq.MaxRetry(3))
```

**Выполнить её** — в `handlers` в `api/cmd/worker/main.go`:

```go
mux.HandleFunc("email:welcome", sendWelcomeEmail(db))
```

```go
func sendWelcomeEmail(db *pgxpool.Pool) asynq.HandlerFunc {
	return func(ctx context.Context, task *asynq.Task) error {
		var payload struct {
			UserID int64 `json:"user_id"`
		}
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return err
		}
		// работа; вернёте ошибку — задача повторится
		return nil
	}
}
```

**Расписание** — в `schedule` там же:

```go
_, err := scheduler.Register("0 3 * * *", asynq.NewTask("cleanup", nil))
return err
```

Правила:
- **Держите одну копию worker.** Расписание срабатывает в каждой копии, и задача выполнилась бы дважды. Одной копии обычно хватает: она выполняет сразу столько задач, сколько ядер у процессора. Больше — поле `Concurrency` в `asynq.Config`.
- **Задача может выполниться дважды,** например после сбоя. Пишите обработчик так, чтобы повтор не вредил.
- **При ошибке** Asynq по умолчанию повторяет задачу 25 раз. Обычно хватает `asynq.MaxRetry(3)`.
- **Время расписания — UTC.** Свой пояс — поле `Location` в `asynq.SchedulerOpts`.

---

## Команды Makefile

`make` или `make help` покажет весь список.

### Управление контейнерами

| Команда | Описание |
|---|---|
| `make setup` | Полная инициализация проекта с нуля |
| `make up` | Запустить контейнеры (Dev) |
| `make up-prod` | Собрать и запустить контейнеры (Prod) |
| `make down` | Остановить контейнеры |
| `make down-prod` | Остановить контейнеры (Prod) |
| `make restart` | Перезапустить контейнеры |
| `make build` | Собрать образы (Dev) |
| `make build-prod` | Собрать образы (Prod) |
| `make rebuild` | Пересобрать образы без кэша (Dev) |
| `make rebuild-prod` | Пересобрать prod образы без кэша |
| `make status` | Статус контейнеров |
| `make status-prod` | Статус контейнеров (Prod) |
| `make clean` | Удалить контейнеры и тома |
| `make clean-all` | Полная очистка (контейнеры, образы, тома) |
| `make dev-reset` | Сброс среды разработки |
| `make clean-prod` | Удалить prod контейнеры и тома |
| `make clean-all-prod` | Полная очистка prod (контейнеры, образы, тома) |
| `make prod-reset` | Сброс prod среды |

### Логи

| Команда | Описание |
|---|---|
| `make logs` | Показать логи всех сервисов |
| `make logs-prod` | Показать логи всех сервисов (Prod) |
| `make logs-web` | Просмотр логов сайта (Nuxt) |
| `make logs-web-prod` | Просмотр логов сайта (Prod) |
| `make logs-app` | Просмотр логов приложения |
| `make logs-app-prod` | Просмотр логов приложения (Prod) |
| `make logs-worker` | Просмотр логов Worker |
| `make logs-worker-prod` | Просмотр логов Worker (Prod) |
| `make logs-migrate-prod` | Просмотр логов миграций (Prod) |
| `make logs-postgres` | Просмотр логов PostgreSQL |
| `make logs-postgres-prod` | Просмотр логов PostgreSQL (Prod) |
| `make logs-redis` | Просмотр логов Redis |
| `make logs-redis-prod` | Просмотр логов Redis (Prod) |
| `make logs-pgadmin` | Просмотр логов pgAdmin |

### Shell-доступ

| Команда | Описание |
|---|---|
| `make shell-web` | Войти в контейнер сайта (Nuxt) |
| `make shell-web-prod` | Войти в контейнер сайта (Prod) |
| `make shell` | Войти в контейнер приложения |
| `make shell-prod` | Войти в контейнер приложения (Prod) |
| `make shell-worker` | Войти в контейнер Worker |
| `make shell-worker-prod` | Войти в контейнер Worker (Prod) |
| `make shell-postgres` | Подключиться к PostgreSQL CLI |
| `make shell-postgres-prod` | Подключиться к PostgreSQL CLI (Prod) |
| `make shell-redis` | Подключиться к Redis CLI |
| `make shell-redis-prod` | Подключиться к Redis CLI (Prod) |

### Пакеты, миграции и проверки

| Команда | Описание |
|---|---|
| `make go-install` | Скачать зависимости из go.mod |
| `make go-require` | Установить пакет в api (make go-require PACKAGE=github.com/google/uuid) |
| `make go-tidy` | Привести go.mod в порядок: убрать лишние пакеты, добавить нужные |
| `make go` | Запустить команду go в api (make go CMD="version") |
| `make npm-web-install` | Установить NPM зависимости сайта |
| `make npm-web-require` | Установить пакет в web (make npm-web-require PACKAGE=@pinia/nuxt) |
| `make npm-web` | Запустить команду npm в web (make npm-web CMD="outdated") |
| `make migrate` | Запустить миграции |
| `make migrate-status` | Показать, какие миграции выполнены |
| `make migration-create` | Создать миграцию (make migration-create NAME=add_users) |
| `make rollback` | Откатить последнюю миграцию |
| `make fresh` | Удалить все таблицы и выполнить миграции заново |
| `make test` | Запустить тесты |
| `make test-race` | Запустить тесты с поиском гонок между горутинами |
| `make test-coverage` | Запустить тесты с покрытием кода |
| `make lint` | Исправить оформление кода (gofmt) и найти ошибки (go vet) |
| `make info` | Показать информацию о проекте |
| `make validate` | Проверить доступность сервисов по HTTP |

---

## Тестирование

```bash
make test          # файлы *_test.go рядом с кодом
make test-race     # то же с поиском гонок между горутинами
make test-coverage
```

Маршруты проверяются без порта, базы и Redis — пример в `api/internal/server/server_test.go`. Если тест пишет в настоящую базу, заведите для тестов отдельную.

Все команды проверяют `api/`. Для `web/` тестов в заготовке нет.

---

## Production-деплой

Перед деплоем проверьте:
- `DB_PASSWORD` и `REDIS_PASSWORD` длинные и случайные. Пустые compose не примет;
- `stop_grace_period` у worker больше самой долгой задачи. Сейчас это 60 секунд;
- настроены резервные копии тома `postgres-data-prod`.

### Dokploy

1. Создайте сервис типа **Compose** и укажите файл `docker-compose.prod.yml`.
2. Перенесите значения из `.env.production` в **Environment**. `WEB_PORT` не нужен: порты наружу не открываются.
3. В **Domains** выберите сервис `go-web-nuxt` и порт `3000`. Go отдельный домен не нужен: запросы к нему идут через сайт, на `/api/...`. HTTPS и домен берёт на себя Traefik.
4. Если на сервере несколько проектов из этого boilerplate, включите **Isolated Deployments**: имена сервисов у них одинаковые.

Миграции запускаются при каждом деплое сами.

**Если миграция упала,** новая версия не запустится, а старая к этому моменту уже остановлена: сайт не работает до исправления. Каждая миграция идёт в транзакции, поэтому упавшая не оставляет половину изменений. Посмотрите `make logs-migrate-prod` или логи в Dokploy, исправьте миграцию или верните прошлую версию кода и повторите деплой. Рискованную миграцию сначала проверяйте через `make up-prod`.

---

## Архитектура Docker

```text
                 ┌─────────────┐
                 │   Client    │
                 └──────┬──────┘
                        │ :3000
                 ┌──────▼──────┐
                 │  web, Nuxt  │
                 └──────┬──────┘
                        │ /api/** → :3000, внутренняя сеть
                 ┌──────▼──────┐  кладёт задачи   ┌────────────┐
                 │     app     │─────────────────►│ Redis 8.12 │
                 │   Go HTTP   │                  └─────┬──────┘
                 └──────┬──────┘                        │ забирает
                        │                               │ задачи
                 ┌──────▼──────────┐              ┌─────▼──────┐
                 │ PostgreSQL 18.7 │◄─────────────│   worker   │
                 └──────▲──────────┘              │  + cron    │
                        │                         └────────────┘
                 ┌──────┴──────┐
                 │   migrate   │  один раз перед запуском (prod)
                 └─────────────┘
```

Отдельного веб-сервера нет: Nuxt и Go сами отвечают по HTTP. В разработке Go открыт ещё и напрямую, на порту 3001.

---

## Конфигурация сервисов

- **Сайт** (`go-web-nuxt`). Готовность проверяется по `/health`. API эта проверка не касается: если он недоступен, сайт работает и показывает ошибку.
- **Приложение** (`go-app-nuxt`). Готовность проверяется по `/health/ready`.
- **Worker** (`go-worker-nuxt`). HTTP у него нет, поэтому нет и проверки: если процесс упадёт, Docker перезапустит контейнер.
- **Миграции** (`go-migrate-nuxt`). Только production. Статус `Exited (0)` для него нормальный.
- **PostgreSQL.** Данные в томе `postgres-data`, в production — `postgres-data-prod`.
- **Redis.** Сохраняет данные на диск. Режим `noeviction`: если память кончится, Redis откажет в записи, но не выбросит задачи.
- **pgAdmin.** Только разработка.

Остановка: по сигналу Docker приложение доделывает начатые запросы и закрывает соединения. Worker не берёт новые задачи и заканчивает начатую.

---

## Отличия от варианта без Nuxt

Папка `api/` совпадает с `go-starter` файл в файл. Отличия только в корне:

| Что | `go-starter` | Здесь |
|---|---|---|
| Код Go | в корне | в `api/` |
| Сайт | нет | `web/`, сервис `go-web-nuxt` |
| Порты в разработке | приложение 3000 | сайт 3000, Go 3001 |
| Порт в production | приложение | только сайт |
| Переменные | `APP_PORT` | `WEB_PORT`, `APP_PORT`, `NUXT_API_URL` |
| Команды | — | `logs-web`, `shell-web`, `npm-web`, `npm-web-install`, `npm-web-require` |

Проверить, что `api/` не разошлась с исходной заготовкой:

```bash
diff -r ~/WorkSpace/boilerplates/go/go-starter ~/WorkSpace/boilerplates/go/go-starter-nuxt/api
```

В ответе должны быть только строки `Only in ...` про файлы корня: compose-файлы, `Makefile`, `.env*` и документацию. Если правили исходную заготовку, скопируйте изменённые файлы в `api/`.

---

## Без worker

Если фоновых задач и расписания в проекте нет:

1. Удалите папку `api/cmd/worker` и файл `api/.air.worker.toml`.
2. Удалите сервис `go-worker-nuxt` из `docker-compose.yml` и `docker-compose.prod.yml`.
3. В `Makefile` уберите `$(WORKER_SERVICE)` из команды `go-install`.

Redis оставьте: он пригодится для кэша и сессий, и его проверяет `/health/ready`.

---

## Troubleshooting

### Сайт не открывается
- `make status`, затем `make logs-web`.
- `port is already allocated` — порт занят. Поменяйте его в `.env`.

### Страница пишет «API не отвечает», или `/api/...` отдаёт 502
- Go не запустился: `make logs-app`. Ошибка компиляции будет там.
- `не заданы переменные окружения` — в `.env` нет переменной, она названа в сообщении.

### `password authentication failed`
PostgreSQL запоминает пароль при первом запуске. Если поменяли `DB_PASSWORD` позже, верните прежний или удалите данные: `make clean`, затем `make setup`.

### `no required module provides package`
Пакет подключён в коде, но не установлен: `make go-require PACKAGE=...`.

### Первый запуск долгий
Go компилирует все библиотеки. Дальше они берутся из кэша, и пересборка занимает секунды.

### Задачи не выполняются
- `make logs-worker`.
- `handler not found` — имя в `asynq.NewTask` и в `mux.HandleFunc` должно совпадать.

### `relation "..." does not exist`
Миграции не выполнены: `make migrate`.

### `Cannot find module` в логах сайта
Пакет поставлен на хосте, а в контейнере его нет: `make npm-web-install`.
