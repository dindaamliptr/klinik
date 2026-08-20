// Package app merakit seluruh lapisan (repository, service, handler) menjadi satu gin.Engine.
// Dipakai bersama oleh cmd/api (server sungguhan) dan test end-to-end agar wiring tidak duplikat.
package app

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/handler"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/router"
	"klinik-antrian-api/internal/service"
)

func BuildRouter(db *sql.DB, jwtSecret string, jwtExpiry time.Duration) *gin.Engine {
	userRepo := repository.NewUserRepository(db)
	poliklinikRepo := repository.NewPoliklinikRepository(db)
	dokterRepo := repository.NewDokterRepository(db)
	jadwalRepo := repository.NewJadwalRepository(db)
	antrianRepo := repository.NewAntrianRepository(db)
	tagihanRepo := repository.NewTagihanRepository(db)

	authSvc := service.NewAuthService(userRepo, userRepo, jwtSecret, jwtExpiry)
	poliklinikSvc := service.NewPoliklinikService(poliklinikRepo)
	dokterSvc := service.NewDokterService(dokterRepo, poliklinikRepo)
	jadwalSvc := service.NewJadwalService(jadwalRepo, dokterRepo, antrianRepo)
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

	return router.New(handlers, jwtSecret, userRepo)
}
