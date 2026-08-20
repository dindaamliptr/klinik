package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/service"
)

type successResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func respondSuccess(c *gin.Context, status int, message string, data any) {
	c.JSON(status, successResponse{Status: true, Message: message, Data: data})
}

type errorResponse struct {
	Status bool   `json:"status"`
	Error  string `json:"error"`
}

func respondErr(c *gin.Context, status int, message string) {
	c.JSON(status, errorResponse{Status: false, Error: message})
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		respondErr(c, http.StatusNotFound, err.Error())
	case errors.Is(err, repository.ErrDuplicate), errors.Is(err, service.ErrEmailTaken):
		respondErr(c, http.StatusConflict, err.Error())
	case errors.Is(err, repository.ErrKuotaPenuh), errors.Is(err, repository.ErrStatusInvalid):
		respondErr(c, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrValidation):
		respondErr(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials):
		respondErr(c, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrForbidden):
		respondErr(c, http.StatusForbidden, err.Error())
	default:
		respondErr(c, http.StatusInternalServerError, "terjadi kesalahan pada server")
	}
}
