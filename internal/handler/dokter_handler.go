package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/service"
)

type DokterHandler struct {
	svc *service.DokterService
}

func NewDokterHandler(svc *service.DokterService) *DokterHandler {
	return &DokterHandler{svc: svc}
}

// dokterRequest tidak punya no_str: nomor STR dibuat otomatis oleh server saat dokter baru
// dibuat (lihat DokterService.Create) dan tidak pernah berubah lewat Update, jadi tidak
// diminta lewat request sama sekali.
type dokterRequest struct {
	Nama         string `json:"nama" binding:"required"`
	PoliklinikID string `json:"poliklinik_id" binding:"required"`
}

func (h *DokterHandler) Create(c *gin.Context) {
	var req dokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	poliID, ok := parseID(req.PoliklinikID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
		return
	}
	d, err := h.svc.Create(c.Request.Context(), service.DokterInput{Nama: req.Nama, PoliklinikID: poliID})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "dokter berhasil dibuat", d)
}

func (h *DokterHandler) List(c *gin.Context) {
	var poliklinikID *int64
	if raw := c.Query("poliklinik_id"); raw != "" {
		id, ok := parseID(raw)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
			return
		}
		poliklinikID = &id
	}
	items, err := h.svc.List(c.Request.Context(), poliklinikID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "daftar dokter berhasil diambil", items)
}

func (h *DokterHandler) Get(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "dokter berhasil diambil", d)
}

func (h *DokterHandler) Update(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	var req dokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	poliID, ok := parseID(req.PoliklinikID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
		return
	}
	d, err := h.svc.Update(c.Request.Context(), id, service.DokterInput{Nama: req.Nama, PoliklinikID: poliID})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "dokter berhasil diperbarui", d)
}

func (h *DokterHandler) Delete(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "dokter berhasil dihapus", nil)
}
