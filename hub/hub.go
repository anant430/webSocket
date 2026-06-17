package hub

import (
	"chat_system/types"
	"fmt"
)

// Hub wraps types.Hub to provide methods
type Hub struct {
	types.Hub
}

// NewHub creates a new Hub instance.
func NewHub() *Hub {
	return &Hub{
		Hub: types.Hub{
			Clients:    make(map[*types.Client]bool),
			Broadcast:  make(chan []byte),
			Register:   make(chan *types.Client),
			Unregister: make(chan *types.Client),
		},
	}
}

// Run starts the hub's main loop to handle client connections.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
			fmt.Println("New client registered:", client)
			h.Broadcast <- []byte("A new client has joined the chat")
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				fmt.Println("Client unregistered:", client)
				close(client.Send)
			}
		case message, ok := <-h.Broadcast:
			if !ok {
				return
			}
			for client := range h.Clients {
				go func() {
					client.Send <- message
				}()
			}
		}
	}
}

// AddClient adds a new client to the hub.
func (h *Hub) AddClient(client *types.Client) {
	h.Register <- client
}

// RemoveClient removes a client from the hub.
func (h *Hub) RemoveClient(client *types.Client) {
	h.Unregister <- client
}

// BroadcastMessage sends a message to all registered clients.
func (h *Hub) BroadcastMessage(message []byte) {
	h.Broadcast <- message
}

// Close closes the hub and cleans up resources.
func (h *Hub) Close() {
	for client := range h.Clients {
		close(client.Send)
	}
	h.Clients = make(map[*types.Client]bool)
	h.Broadcast = make(chan []byte)
	h.Register = make(chan *types.Client)
	h.Unregister = make(chan *types.Client)
	fmt.Println("Hub closed and resources cleaned up")
}
