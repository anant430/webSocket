package types

import "github.com/gorilla/websocket"

// Client represents a connected WebSocket client
type Client struct {
	Hub  interface{} // This will be set to *hub.Hub
	Conn *websocket.Conn
	Send chan []byte
}

// Hub represents a central hub for managing WebSocket connections
type Hub struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
}
