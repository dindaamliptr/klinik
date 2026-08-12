package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/service"
)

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
	dokterID, ok := parseUUID(req.DokterID)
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
	c.JSON(http.StatusCreated, gin.H{"data": j})
}

func (h *JadwalHandler) List(c *gin.Context) {
	var dokterID *uuid.UUID
	if raw := c.Query("dokter_id"); raw != "" {
		id, ok := parseUUID(raw)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "dokter_id tidak valid"})
			return
		}
		dokterID = &id
	}
	items, err := h.svc.List(c.Request.Context(), dokterID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *JadwalHandler) Get(c *gin.Context) {
	id, ok := requireUUIDParam(c, "id")
	if !ok {
		return
	}
	j, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": j})
}

func (h *JadwalHandler) Update(c *gin.Context) {
	id, ok := requireUUIDParam(c, "id")
	if !ok {
		return
	}
	var req jadwalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	dokterID, ok := parseUUID(req.DokterID)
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
	c.JSON(http.StatusOK, gin.H{"data": j})
}

func (h *JadwalHandler) Delete(c *gin.Context) {
	id, ok := requireUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
