package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func parseUUID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func requireUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, ok := parseUUID(c.Param(name))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": name + " tidak valid"})
		return uuid.Nil, false
	}
	return id, true
}
