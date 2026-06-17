package client

import (
	"chat_system/types"
	"errors"

	"github.com/gorilla/websocket"
)

var ErrWriteTimeout = errors.New("write timeout")

// Client wraps types.Client to provide methods
type Client struct {
	types.Client
}

// NewClient creates a new Client instance
func NewClient(hub interface{}, conn *websocket.Conn) *Client {
	return &Client{
		Client: types.Client{
			Hub:  hub,
			Conn: conn,
			Send: make(chan []byte, 256),
		},
	}
}

// SendMessage sends a message to the client
func (c *Client) SendMessage(message []byte) error {
	select {
	case c.Send <- message:
		return nil
	default:
		return ErrWriteTimeout
	}
}

// Close closes the client's connection
func (c *Client) Close() error {
	if hub, ok := c.Hub.(interface{ RemoveClient(*types.Client) }); ok {
		hub.RemoveClient(&c.Client)
	}
	if err := c.Conn.Close(); err != nil {
		return err
	}
	close(c.Send)
	return nil
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				if hub, ok := c.Hub.(interface{ RemoveClient(*types.Client) }); ok {
					hub.RemoveClient(&c.Client)
				}
			}
			return
		}
		if hub, ok := c.Hub.(interface{ Broadcast([]byte) }); ok {
			hub.Broadcast(message)
		}
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			if hub, ok := c.Hub.(interface{ RemoveClient(*types.Client) }); ok {
				hub.RemoveClient(&c.Client)
			}
			return
		}
		if err := c.Conn.WriteMessage(websocket.CloseMessage, []byte{}); err != nil {
			if hub, ok := c.Hub.(interface{ RemoveClient(*types.Client) }); ok {
				hub.RemoveClient(&c.Client)
			}
			return
		}
	}

	if err := c.Conn.Close(); err != nil {
		if hub, ok := c.Hub.(interface{ RemoveClient(*types.Client) }); ok {
			hub.RemoveClient(&c.Client)
		}
		return
	}
	close(c.Send)
}
