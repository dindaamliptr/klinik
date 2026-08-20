package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/service"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "user_role"
	ContextEmail  = "user_email"
)

// errorResponse menyamakan bentuk error dari middleware dengan yang dipakai package handler
// (respondErr): {status: false, error: "..."}.
type errorResponse struct {
	Status bool   `json:"status"`
	Error  string `json:"error"`
}

func abortErr(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, errorResponse{Status: false, Error: message})
}

// SessionChecker adalah kontrak minimum yang dibutuhkan Auth untuk menolak token yang
// diterbitkan sebelum logout terakhir akun itu (lihat AuthHandler.Logout / AuthService.Logout).
type SessionChecker interface {
	IsSessionValid(ctx context.Context, userID int64, issuedAt time.Time) (bool, error)
}

// Auth memverifikasi JWT bearer token, menolak token dari sesi yang sudah di-logout, lalu
// menyimpan identitas pengguna ke gin.Context.
func Auth(jwtSecret string, sessions SessionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			abortErr(c, http.StatusUnauthorized, "token tidak ditemukan")
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := service.ParseToken(tokenStr, jwtSecret)
		if err != nil {
			abortErr(c, http.StatusUnauthorized, "token tidak valid atau kedaluwarsa")
			return
		}
		valid, err := sessions.IsSessionValid(c.Request.Context(), claims.UserID, claims.IssuedAt)
		if err != nil {
			abortErr(c, http.StatusInternalServerError, "terjadi kesalahan pada server")
			return
		}
		if !valid {
			abortErr(c, http.StatusUnauthorized, "sesi sudah logout, silakan login ulang")
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Set(ContextEmail, claims.Email)
		c.Next()
	}
}

// RequireRole membatasi akses endpoint hanya untuk role tertentu. Harus dipasang setelah Auth().
func RequireRole(roles ...model.Role) gin.HandlerFunc {
	allowed := make(map[model.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		if !allowed[UserRole(c)] {
			abortErr(c, http.StatusForbidden, "tidak memiliki akses")
			return
		}
		c.Next()
	}
}

func UserID(c *gin.Context) int64 {
	v, _ := c.Get(ContextUserID)
	id, _ := v.(int64)
	return id
}

func UserRole(c *gin.Context) model.Role {
	v, _ := c.Get(ContextRole)
	r, _ := v.(model.Role)
	return r
}
