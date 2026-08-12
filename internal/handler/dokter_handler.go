package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"klinik-antrian-api/internal/service"
)

type DokterHandler struct {
	svc *service.DokterService
}

func NewDokterHandler(svc *service.DokterService) *DokterHandler {
	return &DokterHandler{svc: svc}
}

type dokterRequest struct {
	Nama         string `json:"nama" binding:"required"`
	NoSTR        string `json:"no_str" binding:"required"`
	PoliklinikID string `json:"poliklinik_id" binding:"required"`
}

func (h *DokterHandler) Create(c *gin.Context) {
	var req dokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	poliID, ok := parseUUID(req.PoliklinikID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
		return
	}
	d, err := h.svc.Create(c.Request.Context(), service.DokterInput{Nama: req.Nama, NoSTR: req.NoSTR, PoliklinikID: poliID})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": d})
}

func (h *DokterHandler) List(c *gin.Context) {
	var poliklinikID *uuid.UUID
	if raw := c.Query("poliklinik_id"); raw != "" {
		id, ok := parseUUID(raw)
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
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *DokterHandler) Get(c *gin.Context) {
	id, ok := requireUUIDParam(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *DokterHandler) Update(c *gin.Context) {
	id, ok := requireUUIDParam(c, "id")
	if !ok {
		return
	}
	var req dokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload tidak valid: " + err.Error()})
		return
	}
	poliID, ok := parseUUID(req.PoliklinikID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poliklinik_id tidak valid"})
		return
	}
	d, err := h.svc.Update(c.Request.Context(), id, service.DokterInput{Nama: req.Nama, NoSTR: req.NoSTR, PoliklinikID: poliID})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *DokterHandler) Delete(c *gin.Context) {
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
