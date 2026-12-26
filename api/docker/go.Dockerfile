# syntax=docker/dockerfile:1
# ==============================================================================
# Многоэтапный образ Go 1.27
# ==============================================================================
# Context: корень проекта (.)
# Stages:
#   development  — dev-среда: компилятор, Air и отладчик, код монтируется с хоста
#   build        — компиляция программ приложения, worker и миграций
#   production   — prod-образ: только готовые программы на Alpine
#
# Почему dev на Debian, а не на Alpine: проверка гонок (go test -race) требует
# компилятор C, а в образе Debian он уже есть.
# ==============================================================================

FROM golang:1.27.5-trixie AS development

# Air пересобирает программу после правки кода, Delve — отладчик
RUN go install github.com/air-verse/air@v1.68.0 \
    && go install github.com/go-delve/delve/cmd/dlv@v1.28.0 \
    && rm -rf /root/.cache/go-build /go/pkg/mod

# Пользователь с тем же номером, что у первого пользователя Linux: файлы,
# созданные в контейнере, на хосте принадлежат вам, а не root
RUN useradd --create-home --uid 1000 app \
    && mkdir -p /app /go/pkg/mod /home/app/.cache/go-build \
    && chown -R app:app /app /go /home/app

WORKDIR /app
USER app

COPY --chown=app:app go.mod go.sum ./
RUN go mod download

# 3000 — приложение, 2345 — отладчик
EXPOSE 3000 2345

CMD ["air", "-c", ".air.toml"]

# ==============================================================================
# Сборка: код -> три программы без внешних зависимостей
# ==============================================================================
FROM golang:1.27.5-trixie AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
# CGO_ENABLED=0 — программа не зависит от системных библиотек и работает на Alpine
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

# ==============================================================================
# Production образ: один на приложение, worker и миграции
# ==============================================================================
FROM alpine:3.25.1 AS production

# ca-certificates — запросы к внешним API по HTTPS, tzdata — часовые пояса
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 1000 app

WORKDIR /app

COPY --from=build /out/ /usr/local/bin/
COPY migrations ./migrations

USER app

EXPOSE 3000

CMD ["api"]
