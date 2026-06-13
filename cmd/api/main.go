package main

import (
	"fmt"
	"log"
	"my-api-project/internal/config"
	"my-api-project/internal/domain/pekerjaan"
	"net/http"
)

func main() {
	// 1. Inisialisasi Database Terpusat
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("Gagal inisialisasi database: %v", err)
	}

	// 2. Dependency Injection per Domain (Pekerjaan)
	pekerjaanRepo := pekerjaan.NewRepository(db)
	pekerjaanService := pekerjaan.NewService(pekerjaanRepo)
	pekerjaanController := pekerjaan.NewController(pekerjaanService)

	// 3. Registrasi Routing / Endpoint
	http.HandleFunc("/api/jobs", pekerjaanController.GetJobListHandler)

	// 4. Menjalankan Server HTTP
	port := ":8080"
	fmt.Printf("Server API berjalan mulus di http://localhost%s\\n", port)
	fmt.Println("Endpoint tersedia: GET http://localhost:8080/api/jobs")
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
