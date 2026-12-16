// Package common chứa kiểu lỗi dùng chung cho mọi module.
package common

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AppError là lỗi có thể trả cho client. Cause chỉ để log, không bao giờ lộ ra ngoài.
type AppError struct {
	Status  int
	Code    string
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Cause.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Cause }

// Is so theo Code, nên errors.Is(err, ErrNotFound) đúng cả khi err có Cause riêng.
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	return ok && t.Code == e.Code
}

var (
	ErrNotImplemented = &AppError{Status: http.StatusNotImplemented, Code: "not_implemented", Message: "bài này chưa làm"}
	ErrInvalid        = &AppError{Status: http.StatusBadRequest, Code: "invalid_request", Message: "dữ liệu không hợp lệ"}
	ErrUnauthorized   = &AppError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "cần đăng nhập"}
	ErrNotFound       = &AppError{Status: http.StatusNotFound, Code: "not_found", Message: "không tìm thấy"}
	ErrConflict       = &AppError{Status: http.StatusConflict, Code: "conflict", Message: "đã tồn tại"}
)

// WriteError trả lỗi về một dạng JSON chuẩn. Lỗi lạ thành 500 chung.
func WriteError(c *gin.Context, err error) {
	var app *AppError
	if !errors.As(err, &app) {
		app = &AppError{Status: http.StatusInternalServerError, Code: "internal_error", Message: "có lỗi xảy ra"}
	}
	if app.Status >= 500 && app.Status != http.StatusNotImplemented {
		slog.ErrorContext(c.Request.Context(), "request failed", "path", c.Request.URL.Path, "err", err)
	}
	c.AbortWithStatusJSON(app.Status, gin.H{"code": app.Code, "message": app.Message})
}
