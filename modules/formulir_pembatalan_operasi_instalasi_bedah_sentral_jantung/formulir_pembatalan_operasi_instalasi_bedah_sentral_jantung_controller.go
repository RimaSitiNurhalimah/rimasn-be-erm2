package FormulirPembatalanOperasiInstalasiBedahSentralJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type FormulirPembatalanOperasiInstalasiBedahSentralJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                                    `json:"total_row"`
	Data     []FormulirPembatalanOperasiInstalasiBedahSentralJantung `json:"data"`
}

type 	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct struct {
	service FormulirPembatalanOperasiInstalasiBedahSentralJantungService
}

func NewFormulirPembatalanOperasiInstalasiBedahSentralJantungController(service FormulirPembatalanOperasiInstalasiBedahSentralJantungService) FormulirPembatalanOperasiInstalasiBedahSentralJantungController {
	return &	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct) Create(ctx *gin.Context) {
	var input FormulirPembatalanOperasiInstalasiBedahSentralJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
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

	newData := &FormulirPembatalanOperasiInstalasiBedahSentralJantung{
		ID:                      time.Now().Format("20060102150405"),
		Nama:                    input.Nama,
		NoRm:                    input.NoRm,
		NamaPetugasMedis:        input.NamaPetugasMedis,
		TipePetugasMedis:        input.TipePetugasMedis,
		NoRegistrasi:            input.NoRegistrasi,
		KdPetugasMedis:          input.KdPetugasMedis,
		TglLahir:                input.TglLahir,
		JenisKelamin:            input.JenisKelamin,
		KdJenisKelamin:          input.KdJenisKelamin,
		Hari:                    input.Hari,
		Ruangan:                 input.Ruangan,
		Operator:                input.Operator,
		DokterAnasteshi:         input.DokterAnasteshi,
		KdDokterAnasteshi:       input.KdDokterAnasteshi,
		Tanggal:                 input.Tanggal,
		AlasanMerujuk:           input.AlasanMerujuk,
		Diagnosis:               input.Diagnosis,
		Tindakan:                input.Tindakan,
		TanggalOperasi:          input.TanggalOperasi,
		AlasanPembatalan:        input.AlasanPembatalan,
		AlasanPembatalanLainnya: input.AlasanPembatalanLainnya,
		Anestesi:                input.Anestesi,
		Fasilitas:               input.Fasilitas,
		AcMati:                  input.AcMati,
		ListrikMati:             input.ListrikMati,
		O2Habis:                 input.O2Habis,
		LainLain:                input.LainLain,
		BandarLampung:           input.BandarLampung,
		KepalaRuanganIbs:        input.KepalaRuanganIbs,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    newData,
	})
}

// GetByID
func (c *	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	result, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

// GetList
func (c *	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggal := ctx.DefaultQuery("tanggal", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct) Update(ctx *gin.Context) {
	var input FormulirPembatalanOperasiInstalasiBedahSentralJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	existingData, err := c.service.GetByID(input.ID)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// mapping semua field update
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.Hari = input.Hari
	existingData.Ruangan = input.Ruangan
	existingData.Operator = input.Operator
	existingData.DokterAnasteshi = input.DokterAnasteshi
	existingData.KdDokterAnasteshi = input.KdDokterAnasteshi
	existingData.Tanggal = input.Tanggal
	existingData.AlasanMerujuk = input.AlasanMerujuk
	existingData.Diagnosis = input.Diagnosis
	existingData.Tindakan = input.Tindakan
	existingData.TanggalOperasi = input.TanggalOperasi
	existingData.AlasanPembatalan = input.AlasanPembatalan
	existingData.AlasanPembatalanLainnya = input.AlasanPembatalanLainnya
	existingData.Anestesi = input.Anestesi
	existingData.Fasilitas = input.Fasilitas
	existingData.AcMati = input.AcMati
	existingData.ListrikMati = input.ListrikMati
	existingData.O2Habis = input.O2Habis
	existingData.LainLain = input.LainLain
	existingData.BandarLampung = input.BandarLampung
	existingData.KepalaRuanganIbs = input.KepalaRuanganIbs

	if err := c.service.Update(existingData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    existingData,
	})
}

// Delete
func (c *	formulirPembatalanOperasiInstalasiBedahSentralJantungControllerStruct) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}