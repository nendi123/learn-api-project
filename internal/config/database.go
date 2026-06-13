package config

import (
	"database/sql"
	"fmt"
)

// InitDatabase bertindak sebagai placeholder koneksi database
// Dalam production, ganti dengan driver database asli seperti postgres atau mysql
func InitDatabase() (*sql.DB, error) {
	fmt.Println("Menginisialisasi koneksi database terpusat...")
	// Menggunakan db dummy/mock untuk keperluan boilerplate agar bisa langsung di-run
	return &sql.DB{}, nil
}
