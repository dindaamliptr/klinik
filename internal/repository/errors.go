package repository

import "errors"

var (
	ErrNotFound      = errors.New("data tidak ditemukan")
	ErrDuplicate     = errors.New("data sudah ada")
	ErrKuotaPenuh    = errors.New("kuota antrian sudah penuh")
	ErrStatusInvalid = errors.New("status saat ini tidak mengizinkan operasi ini")
)
