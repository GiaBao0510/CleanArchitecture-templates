package middleware

import (
	"net/http"

	"github.com/go-chi/cors"
)

// cấu trúc cho middle cors
type CORSOptions struct {
	AllowedOrigins, AllowedMethods, AllowedHeaders, ExposedHeaders []string
	AllCredentials                                                 bool
	MaxAge                                                         int
}

func CORS(o CORSOptions) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins: o.AllowedOrigins, AllowedHeaders: o.AllowedHeaders, AllowedMethods: o.AllowedMethods,
		ExposedHeaders: o.ExposedHeaders, AllowCredentials: o.AllCredentials,
	})
}
