# WebSocket Chat System

A Go WebSocket broadcast server using [`github.com/gorilla/websocket`](https://github.com/gorilla/websocket) with an in-memory hub and a minimal browser client.

## Structure

- [`cmd/main.go`](cmd/main.go) — Initializes the hub and serves HTTP/WebSocket handlers on `:8080`
- [`hub/hub.go`](hub/hub.go) — Manages client registration, unregistration, and message broadcasting
- [`client/client.go`](client/client.go) — Wraps WebSocket connections with `ReadPump`, `WritePump`, and `SendMessage`
- [`websocket/websocket.go`](websocket/websocket.go) — Upgrades HTTP requests to WebSocket connections via `ServeWs`
- [`types/types.go`](types/types.go) — Core `Client` and `Hub` structs
- [`index.html`](index.html) — Minimal client page connecting to `ws://localhost:8080/ws`

## Endpoints

- `GET /` — Returns `Hello, World!`
- `GET /health` — Returns `OK`
- `GET /ws` — Upgrades the request to a WebSocket connection

## Running Locally

Requires Go `1.24.3` or higher (per [`go.mod`](go.mod)):

```bash
go mod download
go run ./cmd/main.go
```
