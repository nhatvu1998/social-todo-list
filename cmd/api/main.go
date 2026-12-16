// Command api là service của tuần 1.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"social-todo-list/internal/config"
	"social-todo-list/internal/item"
	"social-todo-list/internal/middleware"
)

func main() {
	cfg := config.Load()
	run := serve
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		run = healthcheck
	}
	if err := run(cfg); err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

func serve(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Không ping lúc khởi động: server vẫn lên khi PostgreSQL chưa sẵn sàng, /readyz báo trạng thái.
	db, err := gorm.Open(
		postgres.Open(cfg.DBDSN),
		// TranslateError: trùng khoá thành gorm.ErrDuplicatedKey, dùng được cho like trùng (ngày 5).
		&gorm.Config{DisableAutomaticPing: true, TranslateError: true},
	)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("db handle: %w", err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router(db, sqlDB.PingContext),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.HTTPAddr)

	select {
	case err := <-errc:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	slog.Info("stopped")
	return nil
}

func router(db *gorm.DB, ping func(context.Context) error) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), middleware.Recover())

	r.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			slog.Warn("not ready", "err", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "database unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	v1 := r.Group("/v1")
	item.NewHandler(item.NewService(item.NewPostgresStore(db))).Register(v1)
	// TODO(ngày 4): POST /v1/register, POST /v1/login; đặt auth.Require trước nhóm cần đăng nhập.
	// TODO(ngày 5): POST và DELETE /v1/items/:id/like, GET /v1/items/:id/likes.
	// TODO(ngày 6): Subscribe liked_count vào like.TopicLiked và like.TopicUnliked.
	return r
}

func healthcheck(cfg config.Config) error {
	_, port, err := net.SplitHostPort(cfg.HTTPAddr)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/readyz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readyz: %s", resp.Status)
	}
	return nil
}
