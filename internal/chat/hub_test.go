package chat

import (
	"testing"
	"time"
)

// TestHubDifunde comprueba que un mensaje difundido llega a TODOS los clientes.
// Creamos clientes "de mentira" (solo con su canal enviar), sin navegadores.
func TestHubDifunde(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	c1 := &Client{enviar: make(chan []byte, 1)}
	c2 := &Client{enviar: make(chan []byte, 1)}
	hub.Registrar <- c1
	hub.Registrar <- c2

	hub.Difundir <- []byte("hola a todos")

	for i, c := range []*Client{c1, c2} {
		select {
		case msg := <-c.enviar:
			if string(msg) != "hola a todos" {
				t.Errorf("cliente %d recibió %q, esperaba 'hola a todos'", i+1, msg)
			}
		case <-time.After(time.Second):
			t.Fatalf("cliente %d no recibió el mensaje", i+1)
		}
	}
}
