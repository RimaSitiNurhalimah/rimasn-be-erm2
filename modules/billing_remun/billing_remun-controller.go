package billingremun

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BillingRemunController struct {
	service *BillingRemunService
}

func NewBillingRemunController(service *BillingRemunService) *BillingRemunController {
	return &BillingRemunController{service: service}
}

// SendDataRemunResponse struct untuk response
type SendDataRemunResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SendDataRemun handler untuk mengirim data remunerasi via path parameter
func (c *BillingRemunController) SendDataRemun(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	// Validasi nomor registrasi
	if noRegistrasi == "" {
		response := SendDataRemunResponse{
			Success: false,
			Message: "Nomor registrasi tidak boleh kosong",
			Error:   "no_registrasi parameter is required",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	// Panggil service untuk mengirim data remunerasi
	data, err := c.service.SendDataRemun(noRegistrasi)
	if err != nil {
		response := SendDataRemunResponse{
			Success: false,
			Message: "Gagal mengirim data remunerasi",
			Error:   err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	// Response sukses
	response := SendDataRemunResponse{
		Success: true,
		Message: "Data remunerasi berhasil dikirim",
		Data:    data,
	}
	ctx.JSON(http.StatusOK, response)
}
