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

// New membangun gin.Engine lengkap dengan seluruh route Sistem Antrian Klinik.
func New(h Handlers, jwtSecret string) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.Logger(), middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Static("/docs", "./docs")

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		auth.POST("/register", h.Auth.Register)
		auth.POST("/login", h.Auth.Login)

		poliklinik := api.Group("/poliklinik")
		poliklinik.GET("", h.Poliklinik.List)
		poliklinik.GET("/:id", h.Poliklinik.Get)
		poliklinikAdmin := poliklinik.Group("", middleware.Auth(jwtSecret), middleware.RequireRole(model.RoleAdmin))
		poliklinikAdmin.POST("", h.Poliklinik.Create)
		poliklinikAdmin.PUT("/:id", h.Poliklinik.Update)
		poliklinikAdmin.DELETE("/:id", h.Poliklinik.Delete)

		dokter := api.Group("/dokter")
		dokter.GET("", h.Dokter.List)
		dokter.GET("/:id", h.Dokter.Get)
		dokterAdmin := dokter.Group("", middleware.Auth(jwtSecret), middleware.RequireRole(model.RoleAdmin))
		dokterAdmin.POST("", h.Dokter.Create)
		dokterAdmin.PUT("/:id", h.Dokter.Update)
		dokterAdmin.DELETE("/:id", h.Dokter.Delete)

		jadwal := api.Group("/jadwal")
		jadwal.GET("", h.Jadwal.List)
		jadwal.GET("/:id", h.Jadwal.Get)
		jadwalAdmin := jadwal.Group("", middleware.Auth(jwtSecret), middleware.RequireRole(model.RoleAdmin))
		jadwalAdmin.POST("", h.Jadwal.Create)
		jadwalAdmin.PUT("/:id", h.Jadwal.Update)
		jadwalAdmin.DELETE("/:id", h.Jadwal.Delete)

		antrian := api.Group("/antrian", middleware.Auth(jwtSecret))
		antrian.POST("/ambil", middleware.RequireRole(model.RolePasien), h.Antrian.AmbilNomor)
		antrian.GET("/saya", middleware.RequireRole(model.RolePasien), h.Antrian.ListMine)
		antrian.GET("", middleware.RequireRole(model.RoleAdmin), h.Antrian.ListAdmin)
		antrian.GET("/:id", h.Antrian.Get)
		antrian.PUT("/:id/panggil", middleware.RequireRole(model.RoleAdmin), h.Antrian.Panggil)
		antrian.PUT("/:id/batal", h.Antrian.Batal)
		antrian.POST("/:id/checkout", middleware.RequireRole(model.RoleAdmin), h.Antrian.Checkout)

		tagihan := api.Group("/tagihan", middleware.Auth(jwtSecret), middleware.RequireRole(model.RoleAdmin))
		tagihan.GET("/:id", h.Tagihan.Get)
		tagihan.POST("/:id/bayar", h.Tagihan.Bayar)
	}

	return r
}
