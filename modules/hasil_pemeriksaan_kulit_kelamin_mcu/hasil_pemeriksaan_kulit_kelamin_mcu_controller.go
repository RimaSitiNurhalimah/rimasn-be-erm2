package hasilpemeriksaankulitkelaminmcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type HasilPemeriksaanKulitKelaminMCUController struct {
	service HasilPemeriksaanKulitKelaminMCUService
}

func NewHasilPemeriksaanKulitKelaminMCUController(service HasilPemeriksaanKulitKelaminMCUService) *HasilPemeriksaanKulitKelaminMCUController {
	return &HasilPemeriksaanKulitKelaminMCUController{service: service}
}

// CREATE
func (c *HasilPemeriksaanKulitKelaminMCUController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanKulitKelaminMCU
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}
	
	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}
	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}

	data := HasilPemeriksaanKulitKelaminMCU{
		ID:                 input.ID,
		IdItem:             input.IdItem,
		NoRegistrasi:       input.NoRegistrasi,
		NoRm:               input.NoRm,
		Nama:               input.Nama,
		JenisKelamin:       input.JenisKelamin,
		KdJenisKelamin:     input.KdJenisKelamin,
		Umur:               input.Umur,
		Alamat:             input.Alamat,
		UntukKeperluan:     input.UntukKeperluan,
		GenitaliaExterna:   input.GenitaliaExterna,
		GenitaliaInterna:   input.GenitaliaInterna,
		EkstremitasAtas:    input.EkstremitasAtas,
		EkstremitasBawah:   input.EkstremitasBawah,
		Kesimpulan:         input.Kesimpulan,
		TanggalPemeriksaan: input.TanggalPemeriksaan,
		TtdDokterPemeriksa: input.TtdDokterPemeriksa,
		KdDokterPemeriksa:  input.KdDokterPemeriksa,
		KdPetugasMedis:     input.KdPetugasMedis,
		NamaPetugasMedis:   input.NamaPetugasMedis,
		TipePetugasMedis:   input.TipePetugasMedis,
		HasilUmumMCU:       input.HasilUmumMCU,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Hasil Pemeriksaan Kulit dan Kelamin MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *HasilPemeriksaanKulitKelaminMCUController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanKulitKelaminMCU
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}
	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}
	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}
	if input.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}

	data := HasilPemeriksaanKulitKelaminMCU{
		ID:                 input.ID,
		IdItem:             input.IdItem,
		NoRegistrasi:       input.NoRegistrasi,
		NoRm:               input.NoRm,
		Nama:               input.Nama,
		JenisKelamin:       input.JenisKelamin,
		KdJenisKelamin:     input.KdJenisKelamin,
		Umur:               input.Umur,
		Alamat:             input.Alamat,
		UntukKeperluan:     input.UntukKeperluan,
		GenitaliaExterna:   input.GenitaliaExterna,
		GenitaliaInterna:   input.GenitaliaInterna,
		EkstremitasAtas:    input.EkstremitasAtas,
		EkstremitasBawah:   input.EkstremitasBawah,
		Kesimpulan:         input.Kesimpulan,
		TanggalPemeriksaan: input.TanggalPemeriksaan,
		TtdDokterPemeriksa: input.TtdDokterPemeriksa,
		KdDokterPemeriksa:  input.KdDokterPemeriksa,
		KdPetugasMedis:     input.KdPetugasMedis,
		NamaPetugasMedis:   input.NamaPetugasMedis,
		TipePetugasMedis:   input.TipePetugasMedis,
		HasilUmumMCU:       input.HasilUmumMCU,
		UpdatedAt:          time.Now(),
	}

	updatedData, err := c.service.Update(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Hasil Pemeriksaan Kulit dan Kelamin MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *HasilPemeriksaanKulitKelaminMCUController) Delete(ctx *gin.Context) {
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
func (c *HasilPemeriksaanKulitKelaminMCUController) GetByID(ctx *gin.Context) {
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
	TotalRow int64                             `json:"total_row"`
	Data     []HasilPemeriksaanKulitKelaminMCU `json:"data"`
}

func (c *HasilPemeriksaanKulitKelaminMCUController) GetList(ctx *gin.Context) {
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
