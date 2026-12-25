package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/golang-jwt/jwt/v5"
)

// Cấu trúc claims
type Claims struct {
	Roles []string `json:"roles"` //tập hợp các vai trò
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte // khóa bí mật
	issuer string
	ttl    time.Duration
}

// hàm khởi tạo
func NewJWTManager(cfg config.AuthConfig) (*JWTManager, error) {

	//  HS256 cần khóa dài, khóa ngắn bị brute-force
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("auth.jwt_secret must be at least 32 bytes")
	}
	return &JWTManager{secret: []byte(cfg.JWTSecret), issuer: cfg.Issuer, ttl: cfg.AccessTokenExpiry}, nil
}

func (m *JWTManager) IssueAccessToken(subject string, roles []string) (string, error) {
	/* ký HS256, set sub/iss/iat/exp */

	return "", nil
}

// Hàm xác thực token
func (m *JWTManager) Verify(token string) (Claims, error) {
	var claims Claims

	// Phân giải token
	parsed, err := jwt.ParseWithClaims(token, &claims,
		func(t *jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // chặn tấn công đổi thuật toán, kể cả "none"
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(), // Kiểm tra còn hạng không
	)
	if err != nil || !parsed.Valid || claims.Subject == "" {
		return Claims{}, fmt.Errorf("verify token: %w", err)
	}
	return claims, nil
}
