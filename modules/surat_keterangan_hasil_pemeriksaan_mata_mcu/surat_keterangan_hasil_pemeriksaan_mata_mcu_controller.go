package suratketeranganhasilpemeriksaanmatamcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type suratKeteranganHasilPemeriksaanMataMCUController struct {
	service SuratKeteranganHasilPemeriksaanMataMCUService
}

func NewSuratKeteranganHasilPemeriksaanMataMCUController(service SuratKeteranganHasilPemeriksaanMataMCUService) *suratKeteranganHasilPemeriksaanMataMCUController {
	return &suratKeteranganHasilPemeriksaanMataMCUController{service: service}
}

// CREATE
func (c *suratKeteranganHasilPemeriksaanMataMCUController) Create(ctx *gin.Context) {
	var input SuratKeteranganHasilPemeriksaanMataMCU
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
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
    return
  }

  if input.IdItem == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
    return
  }


	data := SuratKeteranganHasilPemeriksaanMataMCU{
		ID:                     time.Now().Format("20060102150405"),
		NoRegistrasi:           input.NoRegistrasi,
		IdItem:                 input.IdItem,
		NoRm:                   input.NoRm,
		Nama:                   input.Nama,
		JenisKelamin:           input.JenisKelamin,
		KdJenisKelamin:         input.KdJenisKelamin,
		Umur:                   input.Umur,
		Alamat:                 input.Alamat,
		UntukKeperluan:         input.UntukKeperluan,
		VisusOD:                input.VisusOD,
		VisusOS:                input.VisusOS,
		PenglihatanWarna:       input.PenglihatanWarna,
		Catatan:                input.Catatan,
		Kesimpulan:             input.Kesimpulan,
		TempatTandaTangan:      input.TempatTandaTangan,
		TanggalPemeriksaan:     input.TanggalPemeriksaan,
		TtdDokterSpesialisMata: input.TtdDokterSpesialisMata,
		KdDokterSpesialisMata:  input.KdDokterSpesialisMata,
		KdPetugasMedis:         input.KdPetugasMedis,
		NamaPetugasMedis:       input.NamaPetugasMedis,
		TipePetugasMedis:       input.TipePetugasMedis,
		HasilUmumMCU:           input.HasilUmumMCU,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Surat Keterangan Hasil Pemeriksaan Mata MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *suratKeteranganHasilPemeriksaanMataMCUController) Update(ctx *gin.Context) {
	var input SuratKeteranganHasilPemeriksaanMataMCUUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}
	data := SuratKeteranganHasilPemeriksaanMataMCU{
		ID:                     input.ID, // gunakan ID dari input agar update berdasarkan ID lama
		NoRegistrasi:           input.NoRegistrasi,
		IdItem:                 input.IdItem,
		NoRm:                   input.NoRm,
		Nama:                   input.Nama,
		JenisKelamin:           input.JenisKelamin,
		KdJenisKelamin:         input.KdJenisKelamin,
		Umur:                   input.Umur,
		Alamat:                 input.Alamat,
		UntukKeperluan:         input.UntukKeperluan,
		VisusOD:                input.VisusOD,
		VisusOS:                input.VisusOS,
		PenglihatanWarna:       input.PenglihatanWarna,
		Catatan:                input.Catatan,
		Kesimpulan:             input.Kesimpulan,
		TempatTandaTangan:      input.TempatTandaTangan,
		TanggalPemeriksaan:     input.TanggalPemeriksaan,
		TtdDokterSpesialisMata: input.TtdDokterSpesialisMata,
		KdDokterSpesialisMata:  input.KdDokterSpesialisMata,
		KdPetugasMedis:         input.KdPetugasMedis,
		NamaPetugasMedis:       input.NamaPetugasMedis,
		TipePetugasMedis:       input.TipePetugasMedis,
		HasilUmumMCU:           input.HasilUmumMCU,
		UpdatedAt:              time.Now(), // updated timestamp
	}

	updatedData, err := c.service.Update(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Surat Keterangan Hasil Pemeriksaan Mata MCU berhasil diperbarui",
		"data":    updatedData,
	})
}


// DELETE
func (c *suratKeteranganHasilPemeriksaanMataMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Surat Keterangan Hasil Pemeriksaan Mata MCU berhasil dihapus"})
}

// GET BY ID
func (c *suratKeteranganHasilPemeriksaanMataMCUController) GetByID(ctx *gin.Context) {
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
	TotalRow int64                                     `json:"total_row"`
	Data     []SuratKeteranganHasilPemeriksaanMataMCU `json:"data"`
}

// GET LIST
func (c *suratKeteranganHasilPemeriksaanMataMCUController) GetList(ctx *gin.Context) {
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
