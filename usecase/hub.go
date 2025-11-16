package usecase

import (
	"log"
	"sync"

	"github.com/aidosgal/ws/entity"
)

type Hub struct {
	Clients    map[string]*Client
	ChatRooms  map[string]map[string]*Client
	Register   chan *Client
	Unregister chan *Client
	Notify     chan *entity.Signal
	Mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		ChatRooms:  make(map[string]map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Notify:     make(chan *entity.Signal),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mu.Lock()
			if client.ChatID != "" {
				if h.ChatRooms[client.ChatID] == nil {
					h.ChatRooms[client.ChatID] = make(map[string]*Client)
				}
				h.ChatRooms[client.ChatID][client.ID] = client
				log.Printf("User %s joined chat %s", client.ID, client.ChatID)
			} else {
				h.Clients[client.ID] = client
				log.Printf("User %s connected", client.ID)
			}
			h.Mu.Unlock()

		case client := <-h.Unregister:
			h.Mu.Lock()
			if client.ChatID != "" {
				if room, ok := h.ChatRooms[client.ChatID]; ok {
					if _, ok := room[client.ID]; ok {
						delete(room, client.ID)
						close(client.Send)
						log.Printf("User %s left chat %s", client.ID, client.ChatID)
					}
					if len(room) == 0 {
						delete(h.ChatRooms, client.ChatID)
					}
				}
			} else {
				if _, ok := h.Clients[client.ID]; ok {
					delete(h.Clients, client.ID)
					close(client.Send)
					log.Printf("User %s disconnected", client.ID)
				}
			}
			h.Mu.Unlock()

		case signal := <-h.Notify:
			h.Mu.RLock()
			if signal.Type == "notify_chat" {
				if room, ok := h.ChatRooms[signal.Target]; ok {
					refreshSignal := []byte("refresh")
					for _, client := range room {
						select {
						case client.Send <- refreshSignal:
						default:
							log.Printf("Failed to send to client %s", client.ID)
						}
					}
					log.Printf("Notified %d clients in chat %s", len(room), signal.Target)
				}
			} else if signal.Type == "notify_user" {
				if client, ok := h.Clients[signal.Target]; ok {
					refreshSignal := []byte("refresh")
					select {
					case client.Send <- refreshSignal:
						log.Printf("Notified user %s", signal.Target)
					default:
						log.Printf("Failed to send to user %s", signal.Target)
					}
				}
			}
			h.Mu.RUnlock()
		}
	}
}
