package repository

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
)

const (
	mysqlDupEntry        = 1062
	mysqlNoReferencedRow = 1452
)

// mapErr menerjemahkan error database/sql & driver MySQL menjadi sentinel error paket ini,
// sehingga service layer tidak perlu bergantung pada detail driver database.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var myErr *mysql.MySQLError
	if errors.As(err, &myErr) {
		switch myErr.Number {
		case mysqlDupEntry:
			return ErrDuplicate
		case mysqlNoReferencedRow:
			// Referensi (mis. poliklinik_id/dokter_id) tidak ada di tabel induk.
			return ErrNotFound
		}
	}
	return err
}
