package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/handler"
	"klinik-antrian-api/internal/middleware"
	"klinik-antrian-api/internal/model"
)

// Handlers mengumpulkan seluruh HTTP handler yang dibutuhkan router.
type Handlers struct {
	Auth       *handler.AuthHandler
	Poliklinik *handler.PoliklinikHandler
	Dokter     *handler.DokterHandler
	Jadwal     *handler.JadwalHandler
	Antrian    *handler.AntrianHandler
	Tagihan    *handler.TagihanHandler
}

// New membangun gin.Engine lengkap dengan seluruh route Sistem Antrian Klinik. sessions
// dipakai middleware Auth untuk menolak token dari sesi yang sudah di-logout (lihat
// AuthHandler.Logout).
func New(h Handlers, jwtSecret string, sessions middleware.SessionChecker) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.Logger(), middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Static("/docs", "./docs")

	authMiddleware := middleware.Auth(jwtSecret, sessions)

	api := r.Group("")
	{
		auth := api.Group("/auth")
		auth.POST("/register", h.Auth.Register)
		auth.POST("/login", h.Auth.Login)
		// Logout butuh dua hal sekaligus: Bearer token yang masih valid (authMiddleware) DAN
		// email+password yang cocok dengan pemilik token itu -- supaya tidak cukup cuma tahu
		// password orang lain untuk logout-kan akun mereka.
		auth.POST("/logout", authMiddleware, h.Auth.Logout)

		poliklinik := api.Group("/poliklinik")
		poliklinik.GET("", h.Poliklinik.List)
		poliklinik.GET("/:id", h.Poliklinik.Get)
		poliklinikAdmin := poliklinik.Group("", authMiddleware, middleware.RequireRole(model.RoleAdmin))
		poliklinikAdmin.POST("", h.Poliklinik.Create)
		poliklinikAdmin.PUT("/:id", h.Poliklinik.Update)
		poliklinikAdmin.DELETE("/:id", h.Poliklinik.Delete)

		dokter := api.Group("/dokter")
		dokter.GET("", h.Dokter.List)
		dokter.GET("/:id", h.Dokter.Get)
		dokterAdmin := dokter.Group("", authMiddleware, middleware.RequireRole(model.RoleAdmin))
		dokterAdmin.POST("", h.Dokter.Create)
		dokterAdmin.PUT("/:id", h.Dokter.Update)
		dokterAdmin.DELETE("/:id", h.Dokter.Delete)

		jadwal := api.Group("/jadwal")
		jadwal.GET("", h.Jadwal.List)
		jadwal.GET("/:id", h.Jadwal.Get)
		jadwalAdmin := jadwal.Group("", authMiddleware, middleware.RequireRole(model.RoleAdmin))
		jadwalAdmin.POST("", h.Jadwal.Create)
		jadwalAdmin.PUT("/:id", h.Jadwal.Update)
		jadwalAdmin.DELETE("/:id", h.Jadwal.Delete)

		antrian := api.Group("/antrian", authMiddleware)
		antrian.POST("/ambil", middleware.RequireRole(model.RolePasien), h.Antrian.AmbilNomor)
		antrian.GET("/saya", middleware.RequireRole(model.RolePasien), h.Antrian.ListMine)
		antrian.GET("", middleware.RequireRole(model.RoleAdmin), h.Antrian.ListAdmin)
		antrian.GET("/:id", h.Antrian.Get)
		antrian.PUT("/:id/panggil", middleware.RequireRole(model.RoleAdmin), h.Antrian.Panggil)
		antrian.PUT("/:id/batal", h.Antrian.Batal)
		antrian.POST("/:id/checkout", middleware.RequireRole(model.RoleAdmin), h.Antrian.Checkout)
		antrian.DELETE("/:id", middleware.RequireRole(model.RoleAdmin), h.Antrian.Delete)

		tagihan := api.Group("/tagihan", authMiddleware, middleware.RequireRole(model.RoleAdmin))
		tagihan.GET("/:id", h.Tagihan.Get)
		tagihan.POST("/:id/bayar", h.Tagihan.Bayar)
		tagihan.DELETE("/:id", h.Tagihan.Delete)
	}

	return r
}
