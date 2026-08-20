package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/service"
)

type PoliklinikHandler struct {
	svc *service.PoliklinikService
}

func NewPoliklinikHandler(svc *service.PoliklinikService) *PoliklinikHandler {
	return &PoliklinikHandler{svc: svc}
}

type poliklinikRequest struct {
	Nama      string `json:"nama" binding:"required"`
	Deskripsi string `json:"deskripsi"`
}

func (h *PoliklinikHandler) Create(c *gin.Context) {
	var req poliklinikRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	p, err := h.svc.Create(c.Request.Context(), service.PoliklinikInput{Nama: req.Nama, Deskripsi: req.Deskripsi})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "poliklinik berhasil dibuat", p)
}

func (h *PoliklinikHandler) List(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "daftar poliklinik berhasil diambil", items)
}

func (h *PoliklinikHandler) Get(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	p, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "poliklinik berhasil diambil", p)
}

func (h *PoliklinikHandler) Update(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	var req poliklinikRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	p, err := h.svc.Update(c.Request.Context(), id, service.PoliklinikInput{Nama: req.Nama, Deskripsi: req.Deskripsi})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "poliklinik berhasil diperbarui", p)
}

func (h *PoliklinikHandler) Delete(c *gin.Context) {
	id, ok := requireIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "poliklinik berhasil dihapus", nil)
}
