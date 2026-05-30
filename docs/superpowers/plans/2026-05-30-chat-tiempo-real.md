# Chat en tiempo real — Plan

**Goal:** Chat web en Go con WebSockets (mensajes al instante para todos).
**Tech:** Go + gorilla/websocket + html/template + go:embed; goroutines y channels.
Módulo: `github.com/samuelcatalanz123/chat-tiempo-real-go`. Commits autoría Samuel.

## Tareas
1. **chat (con prueba):** `internal/chat/hub.go` (Hub + channels + Run), `client.go` (Client, leer/escribir, ServeWS), `hub_test.go` (difusión llega a 2 clientes).
2. **web:** `internal/web/handler.go` (crea+arranca Hub; GET / y GET /ws) + `templates/index.html` (chat + JS WebSocket) + `static/style.css`.
3. **main.go:** servidor (:8080 o PORT).
4. **README + .gitignore.**
5. Verificar build/vet/test; prueba manual (2 pestañas); commits.

Self-review: cobertura del spec ✔ · sin placeholders ✔ · tipos consistentes
(Hub, Client, NewHub, Run, ServeWS, channels Difundir/Registrar/Quitar, canal enviar) ✔.
