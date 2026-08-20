package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"klinik-antrian-api/internal/middleware"
	"klinik-antrian-api/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type registerRequest struct {
	Nama      string `json:"nama" binding:"required"`
	Email     string `json:"email" binding:"required"`
	Password  string `json:"password" binding:"required"`
	NoTelepon string `json:"no_telepon"`
}

// Register mendaftarkan akun pasien baru.
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "payload tidak valid: "+err.Error())
		return
	}
	u, err := h.svc.Register(c.Request.Context(), service.RegisterInput{
		Nama: req.Nama, Email: req.Email, Password: req.Password, NoTelepon: req.NoTelepon,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, "registrasi berhasil", u)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login memverifikasi kredensial dan mengembalikan JWT access token.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "payload tidak valid: "+err.Error())
		return
	}
	token, u, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "login berhasil", gin.H{"access_token": token, "token_type": "Bearer", "user": u})
}

// Logout memverifikasi email+password (payload sama seperti Login) DAN mensyaratkan Bearer
// token yang sedang dipakai (lewat middleware Auth) benar-benar milik akun yang sama --
// bukan cuma tahu passwordnya. Setelah lolos, SEMUA token JWT milik akun itu langsung tidak
// berlaku lagi. Berlaku sama untuk admin maupun pasien, tidak perlu endpoint terpisah.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "payload tidak valid: "+err.Error())
		return
	}
	if err := h.svc.Logout(c.Request.Context(), middleware.UserID(c), req.Email, req.Password); err != nil {
		respondError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, "logout berhasil, semua sesi akun ini sudah tidak berlaku", nil)
}
