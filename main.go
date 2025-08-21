package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/trungnouden1108/chat-app/model"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var (
	clients   = make(map[*websocket.Conn]bool)
	broadcast = make(chan model.Message)
	mutex     = sync.Mutex{}
)

func handlerConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	mutex.Lock()
	clients[conn] = true
	mutex.Unlock()

	log.Println("Client connected: ", conn.RemoteAddr().String())
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Error reading message:", err)
			break
		}

		var msg model.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Println("Error unmarshall message", err)
			continue
		}

		switch msg.Type {
		case "login":
			conn.WriteJSON(map[string]interface{}{
				"ok":   true,
				"data": msg.UserName,
			})

			log.Printf("User %s logged in", msg.UserName)
		case "message":
			log.Printf("Received message from %s: %s", msg.UserName, msg.Data)
			broadcast <- msg
		}

	}
	mutex.Lock()
	delete(clients, conn)
	mutex.Unlock()

	log.Printf("User disconnected: %s", conn.RemoteAddr().String())
}

func handleMessage() {
	for {
		msg := <-broadcast

		mutex.Lock()
		for client := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("Error sending message to client: %v", err)
				client.Close()
			}
		}
		mutex.Unlock()
	}
}

func main() {
	http.HandleFunc("/ws", handlerConnection)

	go handleMessage()

	log.Println("Server started on: 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Listen and Serve", err)
	}
}
