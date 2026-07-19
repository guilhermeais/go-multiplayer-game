package main

import (
	"fmt"
	"go-multiplayer-game/internal/game"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type ClientManager struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func main() {
	serverGame := game.NewServerGameDefaultLogger()
	go serverGame.Start()

	manager := &ClientManager{
		clients: make(map[*websocket.Conn]bool),
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleConnection(serverGame, manager, w, r)
	})
	port := ":8080"
	serverGame.Logger.Info(fmt.Sprintf("listening on port %s", port))
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("error on initializing http server", err)
	}
}

func handleConnection(serverGame *game.ServerGame, manager *ClientManager, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		serverGame.Logger.Error("Error upgrading to websocket", "err", err.Error())
		return
	}
	defer conn.Close()

	manager.mu.Lock()
	manager.clients[conn] = true
	manager.mu.Unlock()
	serverGame.Logger.Info("New player connected", "player_network", conn.RemoteAddr().String())

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			serverGame.Logger.Info("Player disconnected", "player_network", conn.RemoteAddr().String())
			manager.mu.Lock()
			delete(manager.clients, conn)
			manager.mu.Unlock()
			break
		}

		serverGame.Logger.Info("player message received", "player_network", conn.RemoteAddr().String(), "message", string(message))
	}
}
