package service

import "errors"

var (
	ErrValidation         = errors.New("input tidak valid")
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrForbidden          = errors.New("tidak memiliki akses ke resource ini")
)
