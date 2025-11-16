// Package usecase layer
package usecase

import (
	"encoding/json"
	"log"

	"github.com/aidosgal/ws/entity"
	"github.com/gorilla/websocket"
)

type Client struct {
	Conn   *websocket.Conn
	Send   chan []byte
	ID     string
	ChatID string
}

func (c *Client) ReadPump(hub *Hub) {
	defer func() {
		hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, msgData, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var signal entity.Signal
		if err := json.Unmarshal(msgData, &signal); err != nil {
			log.Printf("Error unmarshaling signal: %v", err)
			continue
		}

		log.Printf("Received signal: %s for target: %s", signal.Type, signal.Target)
		hub.Notify <- &signal
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}
