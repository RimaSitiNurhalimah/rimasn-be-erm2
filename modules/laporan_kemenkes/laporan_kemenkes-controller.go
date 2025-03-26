package laporankemenkes

import (
	"net/http"
	"strconv"

	"log"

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

	log.Printf("Parameter Request - bulan: %s, kode instalasi: %s",
		c.Query("bulan"), c.Query("kd_instalasi"))

	filter.Bulan = c.Query("bulan")
	if filter.Bulan == "" {
		log.Print("Error: parameter bulan tidak boleh kosong")
		c.JSON(http.StatusBadRequest, gin.H{"error": "bulan tidak boleh kosong"})
		return
	}

	kdInstalasiStr := c.Query("kd_instalasi")
	if kdInstalasiStr == "" {
		log.Print("Error: parameter kode instalasi tidak boleh kosong")
		c.JSON(http.StatusBadRequest, gin.H{"error": "kd_instalasi tidak boleh kosong"})
		return
	}
	kdInstalasi, err := strconv.Atoi(kdInstalasiStr)
	if err != nil {
		log.Printf("Error: gagal mengkonversi kode instalasi: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "kd_instalasi harus berupa angka"})
		return
	}
	filter.KdInstalasi = kdInstalasi

	var requestBody struct {
		KdICD10 []string `json:"kd_icd_10"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		log.Printf("Error: gagal membaca body JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi KdICD10 tidak boleh kosong
	if len(requestBody.KdICD10) == 0 {
		log.Print("Error: array Kode ICD10 tidak boleh kosong")
		c.JSON(http.StatusBadRequest, gin.H{"error": "kd_icd_10 tidak boleh kosong"})
		return
	}

	filter.KdICD10 = requestBody.KdICD10

	log.Printf("Filter yang telah diproses - Kode ICD10: %v, Bulan: %s, Kode Instalasi: %d",
		filter.KdICD10, filter.Bulan, filter.KdInstalasi)

	result, err := ctrl.service.GetLaporanKemenkes(filter)
	if err != nil {
		log.Printf("Error dari service: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Berhasil: mengembalikan %d hasil", len(result))
	c.JSON(http.StatusOK, result)
}
