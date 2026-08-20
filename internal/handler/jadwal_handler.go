package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/service"
)

// parseTanggalQuery membaca query param ?tanggal=YYYY-MM-DD (opsional). Dipakai List/Get
// jadwal untuk menampilkan sisa_kuota di tanggal itu kalau diminta.
func parseTanggalQuery(c *gin.Context) (*time.Time, bool) {
	raw := c.Query("tanggal")
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format tanggal harus YYYY-MM-DD"})
		return nil, false
	}
	return &t, true
}

type JadwalHandler struct {
	svc *service.JadwalService
}

func NewJadwalHandler(svc *service.JadwalService) *JadwalHandler {
	return &JadwalHandler{svc: svc}
}

type jadwalRequest struct {
	DokterID   string `json:"dokter_id" binding:"required"`
	Hari       string `json:"hari" binding:"required"`
	JamMulai   string `json:"jam_mulai" binding:"required"`
	JamSelesai string `json:"jam_selesai" binding:"required"`
	Kuota      int    `json:"kuota" binding:"required"`
}

func (h *JadwalHandler) Create(c *gin.Context) {
	var req jadwalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	dokterID, ok := parseID(req.DokterID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dokter_id tidak valid"})
		return
	}
	j, err := h.svc.Create(c.Request.Context(), service.JadwalInput{
		DokterID: dokterID, Hari: model.Hari(req.Hari), JamMulai: req.JamMulai, JamSelesai: req.JamSelesai, Kuota: req.Kuota,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "jadwal berhasil dibuat", j)
}

func (h *JadwalHandler) List(c *gin.Context) {
	var dokterID *int64
	if raw := c.Query("dokter_id"); raw != "" {
		id, ok := parseID(raw)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "dokter_id tidak valid"})
			return
		}
		dokterID = &id
	}
	tanggal, ok := parseTanggalQuery(c)
	if !ok {
		return
	}
	items, err := h.svc.List(c.Request.Context(), dokterID, tanggal)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "daftar jadwal berhasil diambil", items)
}

func (h *JadwalHandler) Get(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	tanggal, ok := parseTanggalQuery(c)
	if !ok {
		return
	}
	j, err := h.svc.GetByID(c.Request.Context(), id, tanggal)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "jadwal berhasil diambil", j)
}

func (h *JadwalHandler) Update(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	var req jadwalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	dokterID, ok := parseID(req.DokterID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dokter_id tidak valid"})
		return
	}
	j, err := h.svc.Update(c.Request.Context(), id, service.JadwalInput{
		DokterID: dokterID, Hari: model.Hari(req.Hari), JamMulai: req.JamMulai, JamSelesai: req.JamSelesai, Kuota: req.Kuota,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "jadwal berhasil diperbarui", j)
}

func (h *JadwalHandler) Delete(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "jadwal berhasil dihapus", nil)
}
