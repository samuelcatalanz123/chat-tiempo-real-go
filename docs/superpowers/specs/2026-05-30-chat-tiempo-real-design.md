# Diseño: Chat en tiempo real (Go + WebSockets)

**Fecha:** 2026-05-30 · **Estado:** Aprobado · **Autor:** Samuel (8º proyecto)

## Objetivo

Un chat web donde varias personas escriben y los mensajes aparecen **al instante**
en todas las pantallas, sin recargar. Usa **WebSockets**. Objetivo de aprendizaje:
comunicación en tiempo real + **goroutines y channels** en Go.

## Cómo funciona

- Cada navegador abre una conexión **WebSocket** (queda abierta en ambos sentidos).
- Un **Hub** central conoce a todos los conectados. Cuando alguien envía un mensaje,
  el Hub lo **difunde** a todos. El Hub usa **channels** (Registrar/Quitar/Difundir)
  y corre en su propia **goroutine**.
- Cada cliente tiene 2 goroutines: una **lee** del navegador y otra **escribe** al
  navegador.

## Arquitectura

```
chat-tiempo-real-go/
  main.go                 arranca el servidor (:8080 o PORT)
  internal/chat/
    hub.go                Hub: clientes + channels Registrar/Quitar/Difundir; Run()
    client.go             Client (conn + canal enviar); leer/escribir; ServeWS (upgrade)
    hub_test.go           prueba: un mensaje difundido llega a todos los clientes
  internal/web/
    handler.go            sirve la página + crea el Hub + ruta /ws
    templates/index.html  el chat (nombre, mensajes, formulario) + JS WebSocket
    static/style.css
  README.md
```

- **hub.go:** `Hub{ clientes map[*Client]bool; Difundir, Registrar, Quitar chan ... }`,
  `NewHub()`, `Run()` (bucle `select` sobre los 3 channels). En Difundir, si un
  cliente no recibe, se elimina.
- **client.go:** `Client{ hub, conn, enviar chan []byte }`, `leer()` (lee del WS →
  `hub.Difundir`), `escribir()` (lee de `enviar` → escribe al WS), `ServeWS(hub,w,r)`
  (hace el *upgrade* a WebSocket, registra el cliente, lanza las 2 goroutines).
  Usa `github.com/gorilla/websocket`.
- **web/handler.go:** crea el Hub, lo arranca con `go hub.Run()`, sirve `GET /`
  (página) y `GET /ws` (`chat.ServeWS`).

## Mensajes

Texto simple. El navegador envía `"nombre: mensaje"`; el servidor lo difunde tal cual.

## Pruebas

- **hub_test.go:** se registran 2 clientes (con canal `enviar`), se difunde un
  mensaje y se comprueba que **ambos** lo reciben. No necesita navegadores ni red.
- `go build/vet/test` limpios. La parte WebSocket/navegador se prueba a mano
  (abriendo 2 pestañas).

## Fuera de alcance (YAGNI)

Login/cuentas, mensajes privados, guardar historial, lista de conectados.

## Criterios de éxito

1. `go run .` sirve el chat en http://localhost:8080.
2. Abriendo **2 pestañas**, un mensaje en una aparece **al instante** en la otra.
3. La prueba del Hub pasa (difusión a todos).
