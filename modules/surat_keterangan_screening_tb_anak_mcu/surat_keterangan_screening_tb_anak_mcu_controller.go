package suratketeranganscreeningtbanakmcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type suratKeteranganScreeningTBAnakMCUController struct {
	service SuratKeteranganScreeningTBAnakMCUService
}

func NewSuratKeteranganScreeningTBAnakMCUController(service SuratKeteranganScreeningTBAnakMCUService) *suratKeteranganScreeningTBAnakMCUController {
	return &suratKeteranganScreeningTBAnakMCUController{service: service}
}

// CREATE
func (c *suratKeteranganScreeningTBAnakMCUController) Create(ctx *gin.Context) {
	var input SuratKeteranganScreeningTBAnakMCU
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


	data := SuratKeteranganScreeningTBAnakMCU{
		ID:                       time.Now().Format("20060102150405"),
		IdItem:                   input.IdItem,
		NoRM:                     input.NoRM,
		NoRegistrasi:             input.NoRegistrasi,
		Nama:                     input.Nama,
		Umur:                     input.Umur,
		JenisKelamin:             input.JenisKelamin,
		KdJenisKelamin:           input.KdJenisKelamin,
		Alamat:                   input.Alamat,
		TinggiBadan:              input.TinggiBadan,
		BeratBadan:               input.BeratBadan,
		KontakTB0:                input.KontakTB0,
		KontakTB1:                input.KontakTB1,
		KontakTB2:                input.KontakTB2,
		KontakTB3:                input.KontakTB3,
		KontakTB4:                input.KontakTB4,
		UjiTuberkulin0:           input.UjiTuberkulin0,
		UjiTuberkulin1:           input.UjiTuberkulin1,
		UjiTuberkulin2:           input.UjiTuberkulin2,
		UjiTuberkulin3:           input.UjiTuberkulin3,
		UjiTuberkulin4:           input.UjiTuberkulin4,
		BeratBadanKesadaranGizi0: input.BeratBadanKesadaranGizi0,
		BeratBadanKesadaranGizi1: input.BeratBadanKesadaranGizi1,
		BeratBadanKesadaranGizi2: input.BeratBadanKesadaranGizi2,
		BeratBadanKesadaranGizi3: input.BeratBadanKesadaranGizi3,
		BeratBadanKesadaranGizi4: input.BeratBadanKesadaranGizi4,
		Demam0:                   input.Demam0,
		Demam1:                   input.Demam1,
		Demam2:                   input.Demam2,
		Demam3:                   input.Demam3,
		Demam4:                   input.Demam4,
		BatukKronis0:             input.BatukKronis0,
		BatukKronis1:             input.BatukKronis1,
		BatukKronis2:             input.BatukKronis2,
		BatukKronis3:             input.BatukKronis3,
		BatukKronis4:             input.BatukKronis4,
		PembesaranKelenjarLimfe0: input.PembesaranKelenjarLimfe0,
		PembesaranKelenjarLimfe1: input.PembesaranKelenjarLimfe1,
		PembesaranKelenjarLimfe2: input.PembesaranKelenjarLimfe2,
		PembesaranKelenjarLimfe3: input.PembesaranKelenjarLimfe3,
		PembesaranKelenjarLimfe4: input.PembesaranKelenjarLimfe4,
		PembengkakanTulangSendi0: input.PembengkakanTulangSendi0,
		PembengkakanTulangSendi1: input.PembengkakanTulangSendi1,
		PembengkakanTulangSendi2: input.PembengkakanTulangSendi2,
		PembengkakanTulangSendi3: input.PembengkakanTulangSendi3,
		PembengkakanTulangSendi4: input.PembengkakanTulangSendi4,
		FotoThorax0:              input.FotoThorax0,
		FotoThorax1:              input.FotoThorax1,
		FotoThorax2:              input.FotoThorax2,
		FotoThorax3:              input.FotoThorax3,
		FotoThorax4:              input.FotoThorax4,
		SkorTotal:                input.SkorTotal,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
		KdPetugasMedis:           input.KdPetugasMedis,
		Kesimpulan:               input.Kesimpulan,
		TanggalDibuat:            input.TanggalDibuat,
		DokterPemeriksa:          input.DokterPemeriksa,
		KdDokter:                 input.KdDokter,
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
		"message": "Data Surat Keterangan Screening TB Anak MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *suratKeteranganScreeningTBAnakMCUController) Update(ctx *gin.Context) {
	var input SuratKeteranganScreeningTBAnakMCUUpdate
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
		"message": "Data Surat Keterangan Screening TB Anak MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *suratKeteranganScreeningTBAnakMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Surat Keterangan Screening TB Anak MCU berhasil dihapus"})
}

// GET BY ID
func (c *suratKeteranganScreeningTBAnakMCUController) GetByID(ctx *gin.Context) {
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

// LIST RESPONSE
type ListResponse struct {
	TotalRow int64                          `json:"total_row"`
	Data     []SuratKeteranganScreeningTBAnakMCU `json:"data"`
}

// GET LIST
func (c *suratKeteranganScreeningTBAnakMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	idItem  := ctx.DefaultQuery("id_item", "")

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
