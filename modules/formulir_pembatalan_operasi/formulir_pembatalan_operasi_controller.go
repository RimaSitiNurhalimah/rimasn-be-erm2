package formulirpembatalanoperasi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type FormulirPembatalanOperasiController struct {
	service FormulirPembatalanOperasiService
}

// Constructor
func NewFormulirPembatalanOperasiController(service FormulirPembatalanOperasiService) *FormulirPembatalanOperasiController {
	return &FormulirPembatalanOperasiController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []FormulirPembatalanOperasi `json:"data"`
	TotalRows int64                       `json:"total_rows"`
}

// CREATE
func (c *FormulirPembatalanOperasiController) Create(ctx *gin.Context) {
	var input FormulirPembatalanOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := FormulirPembatalanOperasi{
	ID:                      	input.ID,
	NoRegistrasi:            	input.NoRegistrasi,
	NoRM:                    	input.NoRM,
	NamaPasien:              	input.NamaPasien,
	TglLahir:                	input.TglLahir,
	JenisKelamin:            	input.JenisKelamin,
	KdJenisKelamin:          	input.KdJenisKelamin,
	Hari:                    	input.Hari,
	Tanggal:                 	input.Tanggal,
	Ruang:                   	input.Ruang,
	KdRuang:                 	input.KdRuang,
	Diagnosis:               	input.Diagnosis,
	Operator:                	input.Operator,
	Tindakan:                	input.Tindakan,
	DokterAnestesi:          	input.DokterAnestesi,
	KdDokter:                	input.KdDokter,
	TanggalOperasi:          	input.TanggalOperasi,
	TandaTangan:             	input.TandaTangan,
	AlasanMenstruasi:        	input.AlasanMenstruasi,
	AlasanPanas:             	input.AlasanPanas,
	AlasanBatukPilek:        	input.AlasanBatukPilek,
	AlasanTensiTinggi:       	input.AlasanTensiTinggi,
	AlasanMenolak:           	input.AlasanMenolak,
	AlasanHbKurang:          	input.AlasanHbKurang,
	AlasanKelainanKardiologi: 	input.AlasanKelainanKardiologi,
	AlasanTidakDatang:       	input.AlasanTidakDatang,
	AlasanBelumMasukRawat:   	input.AlasanBelumMasukRawat,
	AlasanTidakTerdaftar:    	input.AlasanTidakTerdaftar,
	AlasanSalahRencana:      	input.AlasanSalahRencana,
	AlasanPasienLainnya:     	input.AlasanPasienLainnya,
	AlasanOperatorDinas:     	input.AlasanOperatorDinas,
	AlasanOperatorTerlambat: 	input.AlasanOperatorTerlambat,
	AlasanOperatorLainnya:   	input.AlasanOperatorLainnya,
	FasilitasCSSDLinenHabis:    input.FasilitasCSSDLinenHabis,
	FasilitasCSSDAlatRusak:     input.FasilitasCSSDAlatRusak,
	FasilitasCSSDGasperSterill: input.FasilitasCSSDGasperSterill,
	FasilitasCSSDLainnya:       input.FasilitasCSSDLainnya,
	OperatorSign:            	input.OperatorSign,
	DokterAnestesiSign:      	input.DokterAnestesiSign,
	KepalaRuanganSign:       	input.KepalaRuanganSign,
	CreatedAt:               	time.Now(),
	UpdatedAt:               	time.Now(),
}


	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Formulir Pembatalan Operasi berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *FormulirPembatalanOperasiController) Update(ctx *gin.Context) {
	var input FormulirPembatalanOperasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Formulir Pembatalan Operasi berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *FormulirPembatalanOperasiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Formulir Pembatalan Operasi berhasil dihapus"})
}

// GET BY ID
func (c *FormulirPembatalanOperasiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

// GET LIST
func (c *FormulirPembatalanOperasiController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")


	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Gagal mengambil daftar data.",
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRows: totalRows,
		Data:      list,
	})
}
