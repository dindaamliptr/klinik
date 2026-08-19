package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func parseID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func requireIDParam(c *gin.Context, name string) (int64, bool) {
	id, ok := parseID(c.Param(name))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": name + " tidak valid"})
		return 0, false
	}
	return id, true
}
