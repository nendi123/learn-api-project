package pekerjaan

import (
	"my-api-project/pkg/response"
	"net/http"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

// GetJobListHandler bertugas mengatur HTTP route
func (c *Controller) GetJobListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.SendError(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	data, err := c.service.AmbilDaftarPekerjaan()
	if err != nil {
		response.SendError(w, http.StatusInternalServerError, "Gagal memproses data")
		return
	}

	// Memanfaatkan global helper agar DRY
	response.SendSuccess(w, http.StatusOK, "Berhasil mengambil daftar pekerjaan", data)
}
