// Package auth: mật khẩu, JWT và middleware xác thực.
package auth

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"social-todo-list/internal/common"
)

// HashPassword TODO(ngày 4): bcrypt. go get golang.org/x/crypto/bcrypt
func HashPassword(plain string) (string, error) {
	return "", common.ErrNotImplemented
}

// CheckPassword TODO(ngày 4): sai mật khẩu thì common.ErrUnauthorized.
func CheckPassword(hash, plain string) error {
	return common.ErrNotImplemented
}

// Tokens ký và đọc access token (HS256, sống ngắn).
type Tokens struct {
	secret []byte
	ttl    time.Duration
}

func NewTokens(secret string, ttl time.Duration) *Tokens {
	return &Tokens{secret: []byte(secret), ttl: ttl}
}

// Issue TODO(ngày 4): userID nằm ở claim sub, có exp.
// go get github.com/golang-jwt/jwt/v5
func (t *Tokens) Issue(userID int64) (string, error) {
	return "", common.ErrNotImplemented
}

// Parse TODO(ngày 4): cố định thuật toán bằng jwt.WithValidMethods. Token hỏng,
// hết hạn hay sai chữ ký đều trả common.ErrUnauthorized.
func (t *Tokens) Parse(token string) (userID int64, err error) {
	return 0, common.ErrNotImplemented
}

type ctxKey struct{}

func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(ctxKey{}).(int64)
	return id, ok
}

// Require TODO(ngày 4): đọc "Authorization: Bearer <token>", Parse, rồi gắn userID:
// c.Request = c.Request.WithContext(WithUserID(c.Request.Context(), id))
func Require(t *Tokens) gin.HandlerFunc {
	return func(c *gin.Context) { common.WriteError(c, common.ErrNotImplemented) }
}
