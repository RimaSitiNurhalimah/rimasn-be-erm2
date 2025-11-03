package formulir_rj_fisik_rehab

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// LayananKedokteranFisikDanRehabilitasiMcuController menangani HTTP request.
type LayananKedokteranFisikDanRehabilitasiMcuController struct {
	service LayananKedokteranFisikDanRehabilitasiMcuService
}

// NewLayananKedokteranFisikDanRehabilitasiMcuController membuat instance baru controller.
func NewLayananKedokteranFisikDanRehabilitasiMcuController(service LayananKedokteranFisikDanRehabilitasiMcuService) *LayananKedokteranFisikDanRehabilitasiMcuController {
	return &LayananKedokteranFisikDanRehabilitasiMcuController{service: service}
}

// CREATE
func (c *LayananKedokteranFisikDanRehabilitasiMcuController) Create(ctx *gin.Context) {
	var input LayananKedokteranFisikDanRehabilitasiMcu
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
  if input.NamaPasien == "" {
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

	data := LayananKedokteranFisikDanRehabilitasiMcu{
		ID:                       input.ID,
		IdItem:                   input.IdItem,
		NoRegistrasi:             input.NoRegistrasi,
		TanggalKunjungan:         input.TanggalKunjungan,
		NoRM:                     input.NoRM,
		NamaPasien:               input.NamaPasien,
		TanggalLahir:             input.TanggalLahir,
		Alamat:                   input.Alamat,
		NoTelpHP:                 input.NoTelpHP,
		HubunganTertanggung:      input.HubunganTertanggung,
		TanggalPelayanan:         input.TanggalPelayanan,
		Anamnesa:                 input.Anamnesa,
		PemeriksaanFisikUjiFungsi: input.PemeriksaanFisikUjiFungsi,
		DiagnosisMedisICD10:      input.DiagnosisMedisICD10,
		DiagnosisFungsiICD10:     input.DiagnosisFungsiICD10,
		PemeriksaanPenunjang:     input.PemeriksaanPenunjang,
		TatalaksanaKFRICD9CM:     input.TatalaksanaKFRICD9CM,
		Anjuran:                  input.Anjuran,
		Evaluasi:                 input.Evaluasi,
		SuspekPenyakitAkibatKerja: input.SuspekPenyakitAkibatKerja,
		KdPetugasMedis:           input.KdPetugasMedis,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
		NamaPasienTtd:            input.NamaPasienTtd,
		NamaDokterSpKFR:          input.NamaDokterSpKFR,
		KdDokterSpKFR:            input.KdDokterSpKFR,
		NIPDokterSpKFR:           input.NIPDokterSpKFR,
		TempatTtd:                input.TempatTtd,
		TanggalTtd:               input.TanggalTtd,
		HasilUmumMCU:             input.HasilUmumMCU,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan Kedokteran Fisik dan Rehabilitasi MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *LayananKedokteranFisikDanRehabilitasiMcuController) Update(ctx *gin.Context) {
	var input LayananKedokteranFisikDanRehabilitasiMcu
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
  if input.NamaPasien == "" {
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
		"message": "Layanan Kedokteran Fisik dan Rehabilitasi MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *LayananKedokteranFisikDanRehabilitasiMcuController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

// GET BY ID
func (c *LayananKedokteranFisikDanRehabilitasiMcuController) GetByID(ctx *gin.Context) {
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
	TotalRow int64                                   `json:"total_row"`
	Data      []LayananKedokteranFisikDanRehabilitasiMcu `json:"data"`
}

func (c *LayananKedokteranFisikDanRehabilitasiMcuController) GetList(ctx *gin.Context) {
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}
