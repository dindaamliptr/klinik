package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/middleware"
	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/service"
)

type AntrianHandler struct {
	svc *service.AntrianService
}

func NewAntrianHandler(svc *service.AntrianService) *AntrianHandler {
	return &AntrianHandler{svc: svc}
}

type ambilNomorRequest struct {
	JadwalID string `json:"jadwal_id" binding:"required"`
	Tanggal  string `json:"tanggal" binding:"required"` // format: YYYY-MM-DD
}

// AmbilNomor menangani transaksi kompleks #1: pasien mengambil nomor antrian baru.
func (h *AntrianHandler) AmbilNomor(c *gin.Context) {
	var req ambilNomorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	jadwalID, ok := parseID(req.JadwalID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "jadwal_id tidak valid"})
		return
	}
	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format tanggal harus YYYY-MM-DD"})
		return
	}

	a, err := h.svc.AmbilNomor(c.Request.Context(), middleware.UserID(c), jadwalID, tanggal)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "nomor antrian berhasil diambil", a)
}

func (h *AntrianHandler) ListMine(c *gin.Context) {
	items, err := h.svc.ListMine(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "daftar antrian saya berhasil diambil", items)
}

func (h *AntrianHandler) ListAdmin(c *gin.Context) {
	f := repository.ListAntrianFilter{}
	if raw := c.Query("poliklinik_id"); raw != "" {
		id, ok := parseID(raw)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
			return
		}
		f.PoliklinikID = &id
	}
	if raw := c.Query("tanggal"); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "format tanggal harus YYYY-MM-DD"})
			return
		}
		f.Tanggal = &t
	}
	if raw := c.Query("status"); raw != "" {
		st := model.AntrianStatus(raw)
		f.Status = &st
	}

	items, err := h.svc.ListAdmin(c.Request.Context(), f)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "daftar antrian berhasil diambil", items)
}

func (h *AntrianHandler) Get(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	if middleware.UserRole(c) != model.RoleAdmin && a.PasienID != middleware.UserID(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "tidak memiliki akses ke resource ini"})
		return
	}
	respondSuccess(c, http.StatusOK, "antrian berhasil diambil", a)
}

// Panggil dipakai petugas/admin untuk memanggil pasien berikutnya (status: menunggu -> dipanggil).
func (h *AntrianHandler) Panggil(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Panggil(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "pasien berhasil dipanggil", a)
}

// Batal membatalkan antrian; pasien hanya boleh membatalkan miliknya sendiri.
func (h *AntrianHandler) Batal(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Batal(c.Request.Context(), middleware.UserID(c), middleware.UserRole(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "antrian berhasil dibatalkan", a)
}

type checkoutItemRequest struct {
	NamaLayanan string  `json:"nama_layanan" binding:"required"`
	Jumlah      int     `json:"jumlah" binding:"required"`
	HargaSatuan float64 `json:"harga_satuan"`
}

type checkoutRequest struct {
	Catatan  string                `json:"catatan"`
	Diagnosa string                `json:"diagnosa"`
	Items    []checkoutItemRequest `json:"items" binding:"required,min=1"`
}

// Checkout menangani transaksi kompleks #2: menyelesaikan kunjungan, mencatat rincian
// layanan/tindakan, menghitung total, dan membuat tagihan sekaligus dalam satu transaksi DB.
func (h *AntrianHandler) Checkout(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	var req checkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}

	items := make([]service.CheckoutItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, service.CheckoutItemInput{
			NamaLayanan: it.NamaLayanan, Jumlah: it.Jumlah, HargaSatuan: it.HargaSatuan,
		})
	}

	kunjungan, tagihan, err := h.svc.Checkout(c.Request.Context(), id, service.CheckoutInput{
		Catatan: req.Catatan, Diagnosa: req.Diagnosa, Items: items,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "checkout berhasil, tagihan diterbitkan", gin.H{"kunjungan": kunjungan, "tagihan": tagihan})
}

func (h *AntrianHandler) Delete(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "antrian berhasil dihapus", nil)
}
