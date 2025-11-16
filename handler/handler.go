// Package handler layer
package handler

import (
	"log"
	"net/http"

	"github.com/aidosgal/ws/usecase"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Handler interface {
	HandleUserWebSocket(hub *usecase.Hub, w http.ResponseWriter, r *http.Request)
	HandleChatWebSocket(hub *usecase.Hub, w http.ResponseWriter, r *http.Request)
}

type handler struct {
}

func NewHandler() Handler {
	return &handler{}
}

func (h *handler) HandleChatWebSocket(hub *usecase.Hub, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["id"]
	userID := r.URL.Query().Get("user")

	if userID == "" {
		http.Error(w, "user query parameter required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Upgrade error: %v", err)
		return
	}

	client := &usecase.Client{
		Conn:   conn,
		Send:   make(chan []byte, 256),
		ID:     userID,
		ChatID: chatID,
	}

	hub.Register <- client

	go client.WritePump()
	go client.ReadPump(hub)
}

func (h *handler) HandleUserWebSocket(hub *usecase.Hub, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Upgrade error: %v", err)
		return
	}

	client := &usecase.Client{
		Conn: conn,
		Send: make(chan []byte, 256),
		ID:   userID,
	}

	hub.Register <- client

	go client.WritePump()
	go client.ReadPump(hub)
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
