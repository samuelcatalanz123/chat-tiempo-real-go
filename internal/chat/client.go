package chat

import (
	"net/http"

	"github.com/gorilla/websocket"
)

// upgrader convierte una conexión web normal en una conexión WebSocket.
var upgrader = websocket.Upgrader{
	// En un proyecto de aprendizaje permitimos cualquier origen.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Client es una persona conectada al chat.
type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	enviar chan []byte
}

// leer recibe los mensajes que escribe el navegador y los manda al hub.
func (c *Client) leer() {
	defer func() {
		c.hub.Quitar <- c
		c.conn.Close()
	}()
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			break // se desconectó
		}
		c.hub.Difundir <- msg
	}
}

// escribir manda al navegador los mensajes que llegan del hub.
func (c *Client) escribir() {
	defer c.conn.Close()
	for msg := range c.enviar {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}

// ServeWS conecta un navegador nuevo: hace el "upgrade" a WebSocket,
// registra al cliente y arranca sus dos goroutines (leer y escribir).
func ServeWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &Client{hub: hub, conn: conn, enviar: make(chan []byte, 16)}
	hub.Registrar <- c
	go c.escribir()
	go c.leer()
}
