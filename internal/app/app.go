// Package app merakit seluruh lapisan (repository, service, handler) menjadi satu gin.Engine.
// Dipakai bersama oleh cmd/api (server sungguhan) dan test end-to-end agar wiring tidak duplikat.
package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"klinik-antrian-api/internal/handler"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/router"
	"klinik-antrian-api/internal/service"
)

func BuildRouter(pool *pgxpool.Pool, jwtSecret string, jwtExpiry time.Duration) *gin.Engine {
	userRepo := repository.NewUserRepository(pool)
	poliklinikRepo := repository.NewPoliklinikRepository(pool)
	dokterRepo := repository.NewDokterRepository(pool)
	jadwalRepo := repository.NewJadwalRepository(pool)
	antrianRepo := repository.NewAntrianRepository(pool)
	tagihanRepo := repository.NewTagihanRepository(pool)

	authSvc := service.NewAuthService(userRepo, jwtSecret, jwtExpiry)
	poliklinikSvc := service.NewPoliklinikService(poliklinikRepo)
	dokterSvc := service.NewDokterService(dokterRepo)
	jadwalSvc := service.NewJadwalService(jadwalRepo, dokterRepo)
	antrianSvc := service.NewAntrianService(antrianRepo)
	tagihanSvc := service.NewTagihanService(tagihanRepo)

	handlers := router.Handlers{
		Auth:       handler.NewAuthHandler(authSvc),
		Poliklinik: handler.NewPoliklinikHandler(poliklinikSvc),
		Dokter:     handler.NewDokterHandler(dokterSvc),
		Jadwal:     handler.NewJadwalHandler(jadwalSvc),
		Antrian:    handler.NewAntrianHandler(antrianSvc),
		Tagihan:    handler.NewTagihanHandler(tagihanSvc),
	}

	return router.New(handlers, jwtSecret)
}
