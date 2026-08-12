package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"klinik-antrian-api/internal/app"
	"klinik-antrian-api/internal/config"
	"klinik-antrian-api/internal/database"
	"klinik-antrian-api/internal/migrations"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := database.Migrate(cfg.DatabaseURL, migrations.FS); err != nil {
		log.Fatalf("gagal menjalankan migrasi: %v", err)
	}
	log.Println("migrasi database berhasil dijalankan")

	pool, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("gagal konek ke database: %v", err)
	}
	defer pool.Close()

	r := app.BuildRouter(pool, cfg.JWTSecret, cfg.JWTExpiry)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("server berjalan di :%s (env=%s)", cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("menerima sinyal shutdown, mematikan server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("error saat shutdown: %v", err)
	}
	log.Println("server berhenti dengan baik")
}
