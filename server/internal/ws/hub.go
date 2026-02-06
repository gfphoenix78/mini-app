package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	MemberID uint
	Conn     *websocket.Conn
	Send     chan []byte
}

type Hub struct {
	clients    map[uint]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan *BroadcastMessage
	mu         sync.RWMutex
	msgService *service.MessageService
}

type BroadcastMessage struct {
	ToMemberID uint
	Message    []byte
}

var hub *Hub

func NewHub() *Hub {
	hub = &Hub{
		clients:    make(map[uint]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *BroadcastMessage, 256),
		msgService: service.NewMessageService(),
	}
	return hub
}

func GetHub() *Hub {
	return hub
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.MemberID] = client
			h.mu.Unlock()
			log.Printf("Client %d connected", client.MemberID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.MemberID]; ok {
				delete(h.clients, client.MemberID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("Client %d disconnected", client.MemberID)

		case msg := <-h.broadcast:
			h.mu.RLock()
			if client, ok := h.clients[msg.ToMemberID]; ok {
				select {
				case client.Send <- msg.Message:
				default:
					close(client.Send)
					delete(h.clients, msg.ToMemberID)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) SendToMember(memberID uint, message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}

	h.broadcast <- &BroadcastMessage{
		ToMemberID: memberID,
		Message:    data,
	}
}

func (h *Hub) IsOnline(memberID uint) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[memberID]
	return ok
}

func HandleWebSocket(c *gin.Context) {
	// Authenticate via query parameter token
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	claims, err := utils.ParseToken(token)
	if err != nil || claims.Role != "member" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		MemberID: claims.UserID,
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}

	hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		hub.unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var wsMsg model.WSMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			continue
		}

		switch wsMsg.Type {
		case "message":
			c.handleChatMessage(wsMsg.Payload)
		case "ping":
			response := model.WSMessage{Type: "pong", Payload: nil}
			data, _ := json.Marshal(response)
			c.Send <- data
		}
	}
}

func (c *Client) writePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}

func (c *Client) handleChatMessage(payload interface{}) {
	data, _ := json.Marshal(payload)
	var chatMsg model.WSChatMessage
	if err := json.Unmarshal(data, &chatMsg); err != nil {
		return
	}

	// Save message to database
	msg, err := hub.msgService.SendMessage(c.MemberID, chatMsg.ToMemberID, chatMsg.Content, chatMsg.MsgType)
	if err != nil {
		return
	}

	// Send to recipient if online
	response := model.WSMessage{
		Type:    "message",
		Payload: msg,
	}
	hub.SendToMember(chatMsg.ToMemberID, response)

	// Send confirmation to sender
	hub.SendToMember(c.MemberID, response)
}
