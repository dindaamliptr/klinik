// Package migrations menyediakan berkas migrasi SQL yang di-embed ke dalam binary
// sehingga aplikasi dapat menjalankan migrasi database tanpa bergantung pada CLI eksternal.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
