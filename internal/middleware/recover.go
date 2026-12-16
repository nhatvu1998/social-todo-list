package middleware

import "github.com/gin-gonic/gin"

// Recover biến panic trong handler thành JSON 500 chuẩn.
//
// TODO(ngày 3): defer recover(), log panic kèm stack bằng slog, rồi trả lỗi
// qua common.WriteError. Không để nội dung panic lộ ra response.
func Recover() gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
