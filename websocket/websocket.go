package websocket

import (
	"chat_system/client"
	"chat_system/hub"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins (for development)
	},
}

// ServeWs handles WebSocket connections
func ServeWs(h *hub.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Could not upgrade connection", http.StatusInternalServerError)
		return
	}
	client := client.NewClient(h, conn)
	h.AddClient(&client.Client)
	go client.ReadPump()
	go client.WritePump()

	// Optionally, you can send a welcome message to the client
	conn.WriteMessage(websocket.TextMessage, []byte("Welcome to the chat!"))
}
