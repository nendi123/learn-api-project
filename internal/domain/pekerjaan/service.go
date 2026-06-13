package pekerjaan

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// AmbilDaftarPekerjaan berisi aturan bisnis/validasi sebelum memanggil repo
func (s *Service) AmbilDaftarPekerjaan() ([]Pekerjaan, error) {
	// Logika bisnis tambahkan di sini jika ada (filter, masking, dll)
	return s.repo.FetchAll()
}
