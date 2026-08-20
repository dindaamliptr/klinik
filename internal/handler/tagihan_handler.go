package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/service"
)

type TagihanHandler struct {
	svc *service.TagihanService
}

func NewTagihanHandler(svc *service.TagihanService) *TagihanHandler {
	return &TagihanHandler{svc: svc}
}

func (h *TagihanHandler) Get(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "tagihan berhasil diambil", t)
}

type bayarRequest struct {
	Metode      string  `json:"metode" binding:"required"`
	JumlahBayar float64 `json:"jumlah_bayar" binding:"required"`
}

// Bayar menangani transaksi kompleks tambahan: memproses pembayaran tagihan pasien.
func (h *TagihanHandler) Bayar(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	var req bayarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	tagihan, pembayaran, err := h.svc.Bayar(c.Request.Context(), id, req.Metode, req.JumlahBayar)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "pembayaran berhasil, tagihan lunas", gin.H{"tagihan": tagihan, "pembayaran": pembayaran})
}

func (h *TagihanHandler) Delete(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "tagihan berhasil dihapus", nil)
}
