# Chat en tiempo real (Go + WebSockets)

[![CI](https://github.com/samuelcatalanz123/chat-tiempo-real-go/actions/workflows/ci.yml/badge.svg)](https://github.com/samuelcatalanz123/chat-tiempo-real-go/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

Un chat web donde varias personas escriben y los mensajes aparecen **al instante**
en todas las pantallas, sin recargar. Hecho en **Go** con **WebSockets**
(`gorilla/websocket`). Por dentro usa **goroutines y channels**.

## Uso

```bash
go run .
```

Abre **http://localhost:8080** en **dos pestañas** (o compártelo en tu red),
pon un nombre y escribe: los mensajes llegan al instante a todos.

## Cómo funciona

- Cada navegador abre una conexión **WebSocket** (`GET /ws`), que se queda
  abierta en ambos sentidos.
- Un **Hub** central conoce a todos los conectados y, cuando alguien envía un
  mensaje, lo **difunde** a todos. El Hub corre en su propia goroutine y se
  coordina con **channels** (`Registrar`, `Quitar`, `Difundir`).
- Cada cliente tiene 2 goroutines: una **lee** lo que llega del navegador y otra
  **escribe** hacia el navegador.

## Estructura

```
main.go                 arranque del servidor
internal/chat/          Hub (reparte mensajes) + Client (cada conectado) + prueba
internal/web/           la página, el JS del WebSocket y la ruta /ws
```

## Pruebas

```bash
go test ./...
```

La prueba del `Hub` comprueba que un mensaje difundido llega a **todos** los
clientes, sin necesitar navegadores ni red.

## Stack

Go (net/http, html/template, go:embed, goroutines, channels) ·
WebSockets (github.com/gorilla/websocket) · JavaScript (`WebSocket`).
