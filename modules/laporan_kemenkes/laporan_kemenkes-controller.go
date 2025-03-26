package laporankemenkes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type controller struct {
	service Service
}

type Controller interface {
	GetLaporanKemenkes(c *gin.Context)
}

func NewController(service Service) Controller {
	return &controller{service: service}
}

func (ctrl *controller) GetLaporanKemenkes(c *gin.Context) {
	var filter FilterLaporan

	bulanStr := c.Query("bulan")
	bulan, err := strconv.Atoi(bulanStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bulan tidak boleh kosong"})
		return
	}
	filter.Bulan = bulan

	filter.KdInstalasi = c.Query("kd_instalasi")
	if filter.KdInstalasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kd_instalasi tidak boleh kosong"})
		return
	}

	var requestBody struct {
		KdICD10 []string `json:"kd_icd_10"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	filter.KdICD10 = requestBody.KdICD10

	result, err := ctrl.service.GetLaporanKemenkes(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
