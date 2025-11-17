package hasilpemeriksaanspirometrimcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type HasilPemeriksaanSpirometriMCUController struct {
	service HasilPemeriksaanSpirometriMCUService
}

// Constructor
func NewHasilPemeriksaanSpirometriMCUController(service HasilPemeriksaanSpirometriMCUService) *HasilPemeriksaanSpirometriMCUController {
	return &HasilPemeriksaanSpirometriMCUController{service: service}
}

// CREATE
func (c *HasilPemeriksaanSpirometriMCUController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanSpirometriMCU
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRM == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
    return
  }
  if input.Nama == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
    return
  }
  if input.NoRegistrasi == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
    return
  }

  if input.IdItem == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
    return
  }


	data := HasilPemeriksaanSpirometriMCU{
		ID:                input.ID,
		NoRM:              input.NoRM,
		IdItem:            input.IdItem,
		NoRegistrasi:      input.NoRegistrasi,
		Nama:              input.Nama,
	    JenisKelamin:      input.JenisKelamin,        
	    KdJenisKelamin:    input.KdJenisKelamin,   	
		TanggalLahir:      input.TanggalLahir,
		TinggiBadan:       input.TinggiBadan,
		BeratBadan:        input.BeratBadan,
		Keluhan:           input.Keluhan,
		RiwayatMerokok:    input.RiwayatMerokok,
		ObstruksiNormal:   input.ObstruksiNormal,
		ObstruksiRingan:   input.ObstruksiRingan,
		ObstruksiSedang:   input.ObstruksiSedang,
		ObstruksiBerat:    input.ObstruksiBerat,
		RestriksiNormal:   input.RestriksiNormal,
		RestriksiRingan:   input.RestriksiRingan,
		RestriksiSedang:   input.RestriksiSedang,
		RestriksiBerat:    input.RestriksiBerat,
		Kesan:             input.Kesan,
		Saran:             input.Saran,
		TanggalDibuat:     input.TanggalDibuat,
		NamaPetugasMedis:  input.NamaPetugasMedis,    
	    TipePetugasMedis:  input.TipePetugasMedis,
	    KdPetugasMedis:    input.KdPetugasMedis,
		HasilUmumMCU:      input.HasilUmumMCU,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Hasil Pemeriksaan Spirometri MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *HasilPemeriksaanSpirometriMCUController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanSpirometriMCUUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRM == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
    return
  }
  if input.Nama == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
    return
  }
  if input.NoRegistrasi == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
    return
  }

  if input.IdItem == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
    return
  }


	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Hasil Pemeriksaan Spirometri MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *HasilPemeriksaanSpirometriMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Hasil Pemeriksaan Spirometri MCU berhasil dihapus"})
}

// GET BY ID
func (c *HasilPemeriksaanSpirometriMCUController) GetByID(ctx *gin.Context) {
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

type ListResponse struct {
  TotalRow int64                    `json:"total_row"`
  Data      []HasilPemeriksaanSpirometriMCU `json:"data"`
}

func (c *HasilPemeriksaanSpirometriMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	idItem := ctx.DefaultQuery("id_item", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order, idItem)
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