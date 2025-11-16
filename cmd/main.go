package main

import (
	"log"
	"net/http"

	"github.com/aidosgal/ws/handler"
	"github.com/aidosgal/ws/usecase"
	"github.com/gorilla/mux"
)

func main() {
	hub := usecase.NewHub()
	go hub.Run()

	r := mux.NewRouter()

	wsHandler := handler.NewHandler()

	r.HandleFunc("/chat/{id}", func(w http.ResponseWriter, req *http.Request) {
		wsHandler.HandleChatWebSocket(hub, w, req)
	})

	r.HandleFunc("/user/{id}", func(w http.ResponseWriter, req *http.Request) {
		wsHandler.HandleUserWebSocket(hub, w, req)
	})

	log.Println("WebSocket server starting on :1080")
	log.Fatal(http.ListenAndServe(":1080", r))
}
