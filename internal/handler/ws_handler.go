package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/service"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in dev
	},
}

type WSHandler struct {
	metricsSvc *service.MetricsService
	hub        *WSHub
}

func NewWSHandler(metricsSvc *service.MetricsService, authCfg *config.AuthConfig) *WSHandler {
	middleware.JWTSecret = authCfg.JWTSecret

	h := &WSHandler{
		metricsSvc: metricsSvc,
		hub:        newWSHub(),
	}
	go h.hub.run()
	go h.pushLoop()
	return h
}

func (h *WSHandler) HandleMetrics(c *gin.Context) {
	// Validate JWT from query param
	token := c.Query("token")
	if token == "" {
		c.JSON(401, gin.H{"success": false, "error": "未提供认证令牌"})
		return
	}

	// Quick token validation
	claims, err := parseJWTToken(token)
	if err != nil {
		c.JSON(401, gin.H{"success": false, "error": "认证令牌无效"})
		return
	}

	_ = claims // Use claims for tenant scoping if needed

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err)
		return
	}

	client := &WSClient{
		conn: conn,
		send: make(chan []byte, 64),
		hub:  h.hub,
	}

	h.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (h *WSHandler) pushLoop() {
	ticker := time.NewTicker(h.metricsSvc.PushInterval())
	defer ticker.Stop()

	for range ticker.C {
		metrics := h.metricsSvc.GetRealTimeMetrics()
		data, err := json.Marshal(metrics)
		if err != nil {
			slog.Error("marshal metrics failed", "error", err)
			continue
		}
		h.hub.broadcast <- data
	}
}

// WSHub manages connected WebSocket clients.
type WSHub struct {
	clients    map[*WSClient]bool
	broadcast  chan []byte
	register   chan *WSClient
	unregister chan *WSClient
	mu         sync.RWMutex
}

func newWSHub() *WSHub {
	return &WSHub{
		clients:    make(map[*WSClient]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
	}
}

func (h *WSHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- msg:
				default:
					// Client too slow, drop message
				}
			}
			h.mu.RUnlock()
		}
	}
}

// WSClient represents a single WebSocket connection.
type WSClient struct {
	conn *websocket.Conn
	send chan []byte
	hub  *WSHub
}

func (c *WSClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *WSClient) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// parseJWTToken parses and validates a JWT token string, returning the claims.
func parseJWTToken(tokenStr string) (*middleware.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &middleware.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(middleware.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*middleware.Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}
	return claims, nil
}
