package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/coder/websocket"
	gorilla "github.com/gorilla/websocket"
)

// Handler chịu trách nhiệm cho việc tiếp nhận WebSocket connection
type Handler struct{ 
	hub *Hub

	upgrade gorilla.Upgrader
}

func NewHandler(hub *Hub) *Handler{
	return &Handler{
		hub: hub,
		upgrade: gorilla.Upgrader{

			// Chỉ chấp nhận các kết nối từ cùng host với HTTP request
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")

				// Client không gửi Origin
				if origin == "" {
					return true
				}

				// Chỉ chấp nhận cùng host với HTTP request
				return origin == "http://" + r.Host ||
					origin == "https://" + r.Host
			},
		},
	}
}

// ServeHTTP giúp Handler implement http.Handler.
func(h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Configure OriginPatterns for trusted frontend origins
		// when deploying across origins.
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	client := newClient(conn)
	h.hub.Register(client)
	defer h.hub.Unregister(client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		client.writeLoop(ctx)
	}()

	for {
		if _, _, err := conn.Read(ctx); err != nil {
			break
		}
	}

	cancel()
	<- done
}

// handleWebSocket thực hiện nâng cấp HTTP connection thành WebSocket.
// func(h *Handler) handleWebSocket(w http.ResponseWriter, r *http.Request) {
// 	conn, err := h.upgrade.Upgrade(w, r, nil)
// 	if err != nil {
// 		return
// 	}

// 	// Tạo Client đại diện cho connection vừa kết nối đến
// 	client := NewClient(h.hub, conn)


// }

// Chuyển sự kiện từ Kafka sang WebSocket Hub
type UserEventHandler struct {
	hub *Hub
}

func NewUserEventHandler(hub *Hub) *UserEventHandler{
	return &UserEventHandler{hub: hub}
}

func(h *UserEventHandler) HandlerUserEvent(
	ctx context.Context,
	event domain.Event,
) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal websocket event: %w", err)
	}

	h.hub.Broadcast(ctx, data)
	return nil
}
