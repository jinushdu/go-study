// JWT 工具（依赖注入版本）
package jwt

import (
	"campus-market-ddd/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Service JWT 服务（通过构造函数注入配置）
type Service struct {
	secret []byte
	expire time.Duration
}

func NewService(cfg *config.Config) *Service {
	secret := cfg.JWT.Secret
	if secret == "" {
		secret = "campus-market-default-secret"
	}
	expire := cfg.JWT.Expire
	if expire == 0 {
		expire = 24 * time.Hour
	}
	return &Service{
		secret: []byte(secret),
		expire: expire,
	}
}

type Claims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT 令牌
func (s *Service) GenerateToken(userID uint) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// ParseToken 解析 JWT 令牌
func (s *Service) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}
