package websocket

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

// Struct này để kết nối với server websocket
type Client struct {
	conn *websocket.Conn
	send chan []byte
}

// newClient khởi tạo một Client mới.
func newClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan []byte, 32),
	}
}

// Hàm writeLoop:
func (c *Client) writeLoop(ctx context.Context) {

	// Nếu writeloop kết thúc thì sẽ đóng connection để giải phóng goroutine đang chờ đọc connection
	defer c.conn.CloseNow()

	for {
		select {

		// Dừng khi hủy
		case <-ctx.Done():
			return

		// Lấy message từ channel để gửi đến frontend
		case msg := <-c.send:
			writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := c.conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		}
	}
}
