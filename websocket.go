package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID *int
}

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		log.Printf("🔍 WebSocket CheckOrigin - Origin: %s, Host: %s", r.Header.Get("Origin"), r.Host)
		return true
	},
}

var wsHub = &Hub{
	clients:    make(map[*Client]bool),
	broadcast:  make(chan []byte),
	register:   make(chan *Client),
	unregister: make(chan *Client),
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("🔌 Cliente WebSocket conectado (Total: %d)", len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("🔌 Cliente WebSocket desconectado (Total: %d)", len(h.clients))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			c.conn.WriteMessage(websocket.TextMessage, message)
		}
	}
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔌 Intento de conexión WebSocket privado desde: %s", r.RemoteAddr)
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading to WebSocket: %v", err)
		return
	}

	var userID *int
	// Check token in query parameter for WebSocket
	if token := r.URL.Query().Get("token"); token != "" {
		log.Printf("🔑 Token recibido en WebSocket: %s...", token[:20])
		if claims := validateTokenString(token); claims != nil {
			userID = &claims.UserID
			log.Printf("✅ Token válido para usuario ID: %d", claims.UserID)
		} else {
			log.Printf("❌ Token inválido")
		}
	} else {
		log.Printf("⚠️ No se recibió token en query parameter")
	}

	client := &Client{
		hub:    wsHub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID,
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func handlePublicWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔌 Intento de conexión WebSocket público desde: %s", r.RemoteAddr)
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading to WebSocket: %v", err)
		return
	}

	client := &Client{
		hub:    wsHub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: nil,
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func BroadcastHealthCheck(check HealthCheck) {
	message := WSMessage{
		Type: "health_check",
		Data: check,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling health check: %v", err)
		return
	}

	// Obtener el endpoint para verificar si es público
	endpoint := GetEndpointByID(check.EndpointID)
	if endpoint == nil {
		return
	}

	// Enviar a clientes según el tipo de endpoint
	for client := range wsHub.clients {
		// Si el cliente es público (userID = nil), solo enviar endpoints públicos
		if client.userID == nil && !endpoint.IsPublic {
			continue
		}
		
		// Si el cliente es privado, enviar solo sus endpoints
		if client.userID != nil && endpoint.UserID != nil && *client.userID != *endpoint.UserID {
			continue
		}

		select {
		case client.send <- data:
		default:
			close(client.send)
			delete(wsHub.clients, client)
		}
	}
}

func BroadcastEndpointUpdate(endpoint *Endpoint, action string) {
	message := WSMessage{
		Type: "endpoint_update",
		Data: map[string]interface{}{
			"action":   action,
			"endpoint": endpoint,
		},
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling endpoint update: %v", err)
		return
	}

	wsHub.broadcast <- data
}