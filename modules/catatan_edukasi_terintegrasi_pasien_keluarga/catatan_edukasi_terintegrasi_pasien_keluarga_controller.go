package catatanedukasiterintegrasipasienkeluarga

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Controller untuk "Catatan Edukasi Terintegrasi Pasien/Keluarga"
type CatatanEdukasiTerintegrasiPasienKeluargaController struct {
	service CatatanEdukasiTerintegrasiPasienKeluargaService
}

// Constructor
func NewCatatanEdukasiTerintegrasiPasienKeluargaController(service CatatanEdukasiTerintegrasiPasienKeluargaService) *CatatanEdukasiTerintegrasiPasienKeluargaController {
	return &CatatanEdukasiTerintegrasiPasienKeluargaController{service: service}
}


// CREATE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Create(ctx *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienKeluarga
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}
	data := CatatanEdukasiTerintegrasiPasienKeluarga{
	ID:                                   input.ID,
	NoRegistrasi:                         input.NoRegistrasi,
	NoRM:                                 input.NoRM,
	Nama:                                 input.Nama,
	TanggalLahir:                         input.TanggalLahir,
	Umur:                                 input.Umur,
	JenisKelamin:                         input.JenisKelamin,
	KdJenisKelamin:                       input.KdJenisKelamin,
	Ruangan:                              input.Ruangan,
	KdRuangan:                            input.KdRuangan,
	TanggalJam:                           input.TanggalJam,
	TopikEdukasi:                         input.TopikEdukasi,
	HambatanBelajar:                      input.HambatanBelajar,
	MetodePembelajaran:                   input.MetodePembelajaran,
	PenerimaEdukasi:                      input.PenerimaEdukasi,
	EvaluasiPembelajaran:                 input.EvaluasiPembelajaran,
	NamaEdukator:                         input.NamaEdukator,
	TtdEdukator:                          input.TtdEdukator,
	NamaPenerima:                         input.NamaPenerima,
	TtdPenerima:                          input.TtdPenerima,
	Keterangan:                           input.Keterangan,
	GayaBelajar:                          input.GayaBelajar,
	TanggalTtd:                           input.TanggalTtd,
	TanggalJamRencanaTindakan:            input.TanggalJamRencanaTindakan,
	TanggalJamPengobatan:                 input.TanggalJamPengobatan,
	TanggalJamHasilPelayanan:             input.TanggalJamHasilPelayanan,
	TanggalJamJenisPelayanan:             input.TanggalJamJenisPelayanan,
	TanggalJamAlurPelayanan:              input.TanggalJamAlurPelayanan,
	TanggalJamEdukasi:                    input.TanggalJamEdukasi,
	HambatanBelajarRencanaTindakan:       input.HambatanBelajarRencanaTindakan,
	HambatanBelajarPengobatan:            input.HambatanBelajarPengobatan,
	HambatanBelajarHasilPelayanan:        input.HambatanBelajarHasilPelayanan,
	HambatanBelajarJenisPelayanan:        input.HambatanBelajarJenisPelayanan,
	HambatanBelajarAlurPelayanan:         input.HambatanBelajarAlurPelayanan,
	HambatanBelajarEdukasi:               input.HambatanBelajarEdukasi,
	PenerimaEdukasiRencanaTindakan:       input.PenerimaEdukasiRencanaTindakan,
	PenerimaEdukasiPengobatan:            input.PenerimaEdukasiPengobatan,
	PenerimaEdukasiHasilPelayanan:        input.PenerimaEdukasiHasilPelayanan,
	PenerimaEdukasiJenisPelayanan:        input.PenerimaEdukasiJenisPelayanan,
	PenerimaEdukasiAlurPelayanan:         input.PenerimaEdukasiAlurPelayanan,
	PenerimaEdukasiEdukasi:               input.PenerimaEdukasiEdukasi,
	MetodePembelajaranRencanaTindakan:    input.MetodePembelajaranRencanaTindakan,
	MetodePembelajaranPengobatan:         input.MetodePembelajaranPengobatan,
	MetodePembelajaranHasilPelayanan:     input.MetodePembelajaranHasilPelayanan,
	MetodePembelajaranJenisPelayanan:     input.MetodePembelajaranJenisPelayanan,
	MetodePembelajaranAlurPelayanan:      input.MetodePembelajaranAlurPelayanan,
	MetodePembelajaranEdukasi:            input.MetodePembelajaranEdukasi,
	HasilPembelajaranRencanaTindakan:     input.HasilPembelajaranRencanaTindakan,
	HasilPembelajaranPengobatan:          input.HasilPembelajaranPengobatan,
	HasilPembelajaranHasilPelayanan:      input.HasilPembelajaranHasilPelayanan,
	HasilPembelajaranJenisPelayanan:      input.HasilPembelajaranJenisPelayanan,
	HasilPembelajaranAlurPelayanan:       input.HasilPembelajaranAlurPelayanan,
	HasilPembelajaranEdukasi:             input.HasilPembelajaranEdukasi,
	NamaEdukatorRencanaTindakan:          input.NamaEdukatorRencanaTindakan,
	NamaEdukatorPengobatan:               input.NamaEdukatorPengobatan,
	NamaEdukatorHasilPelayanan:           input.NamaEdukatorHasilPelayanan,
	NamaEdukatorJenisPelayanan:           input.NamaEdukatorJenisPelayanan,
	NamaEdukatorAlurPelayanan:            input.NamaEdukatorAlurPelayanan,
	NamaEdukatorEdukasi:                  input.NamaEdukatorEdukasi,
	NamaPenerimaRencanaTindakan:          input.NamaPenerimaRencanaTindakan,
	NamaPenerimaPengobatan:               input.NamaPenerimaPengobatan,
	NamaPenerimaHasilPelayanan:           input.NamaPenerimaHasilPelayanan,
	NamaPenerimaJenisPelayanan:           input.NamaPenerimaJenisPelayanan,
	NamaPenerimaAlurPelayanan:            input.NamaPenerimaAlurPelayanan,
	NamaPenerimaEdukasi:                  input.NamaPenerimaEdukasi,
	KeteranganRencanaTindakan:            input.KeteranganRencanaTindakan,
	KeteranganPengobatan:                 input.KeteranganPengobatan,
	KeteranganHasilPelayanan:             input.KeteranganHasilPelayanan,
	KeteranganJenisPelayanan:             input.KeteranganJenisPelayanan,
	KeteranganAlurPelayanan:              input.KeteranganAlurPelayanan,
	KeteranganEdukasi:                    input.KeteranganEdukasi,
	CreatedAt:                            time.Now(),
	UpdatedAt:                            time.Now(),
}


	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Catatan Edukasi Terintegrasi berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Update(ctx *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienKeluargaUpdate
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
		"message": "Catatan Edukasi Terintegrasi berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Catatan Edukasi Terintegrasi berhasil dihapus"})
}

// GET BY ID
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) GetByID(ctx *gin.Context) {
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
type ListResponse struct {
  TotalRow int64                    `json:"total_row"`
  Data      []CatatanEdukasiTerintegrasiPasienKeluarga `json:"data"`
}

func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}