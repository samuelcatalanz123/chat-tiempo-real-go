// Package chat reparte mensajes en tiempo real entre los conectados.
package chat

// Hub es la "central": conoce a todos los conectados y reparte los mensajes.
type Hub struct {
	clientes  map[*Client]bool
	Difundir  chan []byte  // mensajes para repartir a todos
	Registrar chan *Client // alguien se conecta
	Quitar    chan *Client // alguien se desconecta
}

// NewHub crea un Hub vacío.
func NewHub() *Hub {
	return &Hub{
		clientes:  make(map[*Client]bool),
		Difundir:  make(chan []byte),
		Registrar: make(chan *Client),
		Quitar:    make(chan *Client),
	}
}

// Run es el bucle del Hub: atiende conexiones, desconexiones y mensajes.
// Se ejecuta en su propia goroutine (go hub.Run()).
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.Registrar:
			h.clientes[c] = true

		case c := <-h.Quitar:
			if _, ok := h.clientes[c]; ok {
				delete(h.clientes, c)
				close(c.enviar)
			}

		case msg := <-h.Difundir:
			// Mandamos el mensaje a TODOS los conectados.
			for c := range h.clientes {
				select {
				case c.enviar <- msg:
				default:
					// Si un cliente no puede recibir, lo quitamos.
					close(c.enviar)
					delete(h.clientes, c)
				}
			}
		}
	}
}
