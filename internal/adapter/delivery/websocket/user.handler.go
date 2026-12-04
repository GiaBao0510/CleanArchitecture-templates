package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/coder/websocket"
)

// Handler chịu trách nhiệm cho việc tiếp nhận WebSocket connection
type Handler struct {
	hub *Hub
}

func NewHandler(hub *Hub) *Handler {
	return &Handler{
		hub: hub,
	}
}

// ServeHTTP giúp Handler implement http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// Bước 1: Chuyển HTTP connection thành WebSocket connection.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Configure OriginPatterns for trusted frontend origins
		// when deploying across origins.
	})
	if err != nil {
		return
	}

	// Đảm bảo connection được đóng khi Handler kết thúc.
	defer conn.CloseNow()

	// Bước 2: Khởi tạo Client từ WebSocket connection.
	client := newClient(conn)

	// Bước 3: đăng ký client vào hub. Từ đây Hub có thể gửi message đến Client này.
	h.hub.Register(client)

	// Tạo Context quản lý vòng đời của Client.
	ctx, cancel := context.WithCancel(context.Background())

	// Channel dùng để chờ writeLoop kết thúc.
	done := make(chan struct{})

	// Chạy một goroutine chuyên ghi message.
	go func() {
		defer close(done)
		client.writeLoop(ctx)
	}()

	// Đảm bảo thực hiện Cleanup khi handler kết thúc
	defer func() {
		cancel()                 // Báo cho writeLoop dừng.
		h.hub.Unregister(client) // Xóa Client khỏi Hub.
		<-done                   // Chờ writeLoop kết thúc để tránh goroutine bị bỏ lại.
	}()

	// Bước 5: đọc data từ font-end
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			break
		}
	}
}

// Chuyển sự kiện từ Kafka sang WebSocket Hub
type UserEventHandler struct {
	hub *Hub
}

func NewUserEventHandler(hub *Hub) *UserEventHandler {
	return &UserEventHandler{hub: hub}
}

// HandlerUserEvent nhận User event từ Kafka Consumer.
func (h *UserEventHandler) HandlerUserEvent(
	ctx context.Context,
	event domain.Event,
) error {
	// Chuyển Event thành JSON.
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal websocket event: %w", err)
	}

	// Gửi message đến các Client thông qua Hub.
	h.hub.Broadcast(ctx, data)
	return nil
}
