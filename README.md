# Go + Nuxt Boilerplate (Go + Nuxt + PostgreSQL + Redis)

Универсальный boilerplate для проектов на **Go** и **Nuxt** с базой PostgreSQL, очередью задач и расписанием в Docker-окружении.

## 🚀 Основные возможности

*   **Современный стек:**
    *   **Nuxt 4** — сайт с серверным рендерингом. Браузер видит один адрес, запросы `/api/**` Nuxt передаёт в Go.
    *   **Go 1.27** и **chi** — вся логика и база. Приложение само отвечает по HTTP.
    *   **pgx** — запросы к базе на обычном SQL.
    *   **PostgreSQL 18.7** — основная база данных, структура меняется только миграциями.
    *   **Redis 8.12** — очередь задач Asynq.
*   **Worker:** отдельный процесс для очереди и расписания, чтобы тяжёлые задачи не тормозили запросы.
*   **Разделение окружений:** **Development** (правки кода применяются сразу, pgAdmin, отладчик) и **Production** (в образе только готовые программы, запуск не от root).
*   **Миграции отдельным шагом:** в production выполняются один раз перед запуском новой версии.
*   **Корректная остановка:** начатая задача доделывается, соединения закрываются.
*   **Инструменты разработки:** pgAdmin 4, отладчик, Makefile для всех операций.

## 🎯 Для каких проектов

| Что делаете | Что брать |
|---|---|
| Приложение за логином: админка, CRM, дашборд, личный кабинет | `go-starter-vue` |
| Сайт, который должны видеть поисковики: магазин, блог, лендинг | **`go-starter-nuxt` (этот)** |
| Сайт и личный кабинет в одном проекте | `go-starter-nuxt`, для кабинета `ssr: false` |
| Только API: мобильное приложение, бот, чужой фронтенд | `go-starter` |

Сайт работает в четырёх режимах: SSR, Hybrid, SSG и SPA. Меняется только `web/nuxt.config.ts`, подробно — в [SETUP.md](SETUP.md).

## 📂 Структура проекта

*   `api/` — Go: код, Dockerfile, миграции. Совпадает с `go-starter`.
*   `web/` — Nuxt: страницы, Dockerfile.
*   `docker-compose.yml` — разработка.
*   `docker-compose.prod.yml` — production на сервере.
*   `docker-compose.prod.local.yml` — добавка для запуска production на своей машине.
*   `Makefile` — главный пульт управления проектом.

Это не готовое приложение: файлы копируются в новый проект.

## 🛠 Быстрый старт (Development)

1.  Создайте папку проекта и сайт на Nuxt — шаг 1 в [SETUP.md](SETUP.md).
2.  Скопируйте в папку проекта файлы boilerplate — шаг 2 в [SETUP.md](SETUP.md).
3.  Настройте окружение и запустите:
    ```bash
    cp .env.example .env
    make setup
    ```

## 💻 Основные команды (Makefile)

*   `make up` / `make down` — запустить и остановить проект.
*   `make up-prod` — запустить production локально.
*   `make go-require PACKAGE=github.com/google/uuid` — установить пакет.
*   `make migration-create NAME=add_users` — создать миграцию.
*   `make npm-web-require PACKAGE=@pinia/nuxt` — установить пакет для сайта.
*   `make migrate` — выполнить миграции.
*   `make test`, `make lint` — тесты и проверка кода.
*   `make logs-web`, `make logs-app`, `make logs-worker` — логи.
*   `make shell` — войти в контейнер приложения.
*   `make validate` — проверить, что всё отвечает.
*   `make help` — все команды.

## 🔗 Доступы (Default)

*   **Сайт:** [http://localhost:3000](http://localhost:3000)
*   **Go напрямую:** [http://localhost:3001/health/ready](http://localhost:3001/health/ready)
*   **pgAdmin:** [http://localhost:8080](http://localhost:8080) — `admin@example.com` / `admin`
*   **PostgreSQL:** `localhost:5432` — `postgres` / `password`
*   **Redis:** `localhost:6379` — пароль `password`
*   **Отладчик:** `localhost:2345`

---
*Подробная инструкция по установке и настройке находится в [SETUP.md](SETUP.md).*
