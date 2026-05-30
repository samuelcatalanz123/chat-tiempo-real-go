// Package web sirve la página del chat y la conexión WebSocket.
package web

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/samuelcatalanz123/chat-tiempo-real-go/internal/chat"
)

//go:embed templates/*.html static/*
var files embed.FS

// Handler sirve el chat.
type Handler struct {
	tmpl *template.Template
	hub  *chat.Hub
}

// New crea el Handler y arranca el Hub en su propia goroutine.
func New() (*Handler, error) {
	tmpl, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	hub := chat.NewHub()
	go hub.Run() // el Hub corre en segundo plano repartiendo mensajes
	return &Handler{tmpl: tmpl, hub: hub}, nil
}

// Routes monta las rutas.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("GET /ws", h.ws) // la conexión en tiempo real
	return mux
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, "error del servidor", http.StatusInternalServerError)
	}
}

// ws conecta un navegador nuevo al chat por WebSocket.
func (h *Handler) ws(w http.ResponseWriter, r *http.Request) {
	chat.ServeWS(h.hub, w, r)
}
