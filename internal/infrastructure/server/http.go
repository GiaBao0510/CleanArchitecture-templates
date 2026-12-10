package server

import (
	"net/http"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
)

// Hàm NewHTTP tạo một HTTP server mới với cấu hình được cung cấp và handler được chỉ định. Nó trả về một con trỏ đến http.Server.
func NewHTTPServer(
	cfg config.HttpConfig,
	handler http.Handler,
) *http.Server {
	return &http.Server{
		Addr:              cfg.Address,
		Handler:           handler,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
	}
}
