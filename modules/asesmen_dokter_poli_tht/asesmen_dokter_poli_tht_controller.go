package AsesmenDokterPoliTht

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AsesmenDokterPoliThtController mendefinisikan kontrak untuk handler HTTP
type AsesmenDokterPoliThtController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

// ListRespon adalah struktur data untuk respons list
type ListRespon struct {
	TotalRow int64                      `json:"total_row"`
	Data     []AsesmenDokterPoliTht `json:"data"`
}

type asesmenDokterPoliThtControllerStruct struct {
	service AsesmenDokterPoliThtService
}

// NewAsesmenDokterPoliThtController membuat instance baru dari controller
func NewAsesmenDokterPoliThtController(service AsesmenDokterPoliThtService) AsesmenDokterPoliThtController {
	return &asesmenDokterPoliThtControllerStruct{
		service: service,
	}
}

// Create
func (c *asesmenDokterPoliThtControllerStruct) Create(ctx *gin.Context) {
	var input AsesmenDokterPoliThtCreate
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

	newAsesmen := &AsesmenDokterPoliTht{
		ID:                  time.Now().Format("20060102150405"),
		Nama:                input.Nama,
		NoRm:                input.NoRm,
		NamaPetugasMedis:    input.NamaPetugasMedis,
		TipePetugasMedis:    input.TipePetugasMedis,
		NoRegistrasi:        input.NoRegistrasi,
		KdPetugasMedis:      input.KdPetugasMedis,
		TglLahir:            input.TglLahir,
		JenisKelamin:        input.JenisKelamin,
		KdJenisKelamin:      input.KdJenisKelamin,
		KeluhanUtama:        input.KeluhanUtama,
		GCS:                 input.GCS,
		E:                   input.E,
		V:                   input.V,
		M:                   input.M,
		EKG:                 input.EKG,
		Radiologi:           input.Radiologi,
		Laboratorium:        input.Laboratorium,
		ForamenSupraorbitalis: input.ForamenSupraorbitalis,
		ForamenIntraorbitalis: input.ForamenIntraorbitalis,
		ForamenOccipitalis:  input.ForamenOccipitalis,
		LymphoglandulaeCervic: input.LymphoglandulaeCervic,
		HelixAuric:          input.HelixAuric,
		PorusAccExt:         input.PorusAccExt,
		MembraneTymp:        input.MembraneTymp,
		FungsiMT:            input.FungsiMT,
		Schwabach:           input.Schwabach,
		Rinne:               input.Rinne,
		Weber:               input.Weber,
		TromolGaduhBarany:   input.TromolGaduhBarany,
		PercobaanDGella:     input.PercobaanDGella,
		TubaAuditivaeEusAchii: input.TubaAuditivaeEusAchii,
		ValsavaPolitzer:     input.ValsavaPolitzer,
		KatheterisasiTuba:   input.KatheterisasiTuba,
		TekananDarah:        input.TekananDarah,
		Temperatur:          input.Temperatur,
		DenyutNadi:          input.DenyutNadi,
		Pernafasan:          input.Pernafasan,
		SaturasiOksigen:     input.SaturasiOksigen,
	}

	if err := c.service.Create(newAsesmen); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    newAsesmen,
	})
}

// GetByID
func (c *asesmenDokterPoliThtControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *asesmenDokterPoliThtControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "created_at")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggalLahir := ctx.DefaultQuery("tanggal_lahir", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, noRm, noRegistrasi, tanggalLahir, nama)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *asesmenDokterPoliThtControllerStruct) Update(ctx *gin.Context) {
	var input AsesmenDokterPoliThtUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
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

	// mapping semua field
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.KeluhanUtama = input.KeluhanUtama
	existingData.GCS = input.GCS
	existingData.E = input.E
	existingData.V = input.V
	existingData.M = input.M
	existingData.EKG = input.EKG
	existingData.Radiologi = input.Radiologi
	existingData.Laboratorium = input.Laboratorium
	existingData.ForamenSupraorbitalis = input.ForamenSupraorbitalis
	existingData.ForamenIntraorbitalis = input.ForamenIntraorbitalis
	existingData.ForamenOccipitalis = input.ForamenOccipitalis
	existingData.LymphoglandulaeCervic = input.LymphoglandulaeCervic
	existingData.HelixAuric = input.HelixAuric
	existingData.PorusAccExt = input.PorusAccExt
	existingData.MembraneTymp = input.MembraneTymp
	existingData.FungsiMT = input.FungsiMT
	existingData.Schwabach = input.Schwabach
	existingData.Rinne = input.Rinne
	existingData.Weber = input.Weber
	existingData.TromolGaduhBarany = input.TromolGaduhBarany
	existingData.PercobaanDGella = input.PercobaanDGella
	existingData.TubaAuditivaeEusAchii = input.TubaAuditivaeEusAchii
	existingData.ValsavaPolitzer = input.ValsavaPolitzer
	existingData.KatheterisasiTuba = input.KatheterisasiTuba
	existingData.TekananDarah = input.TekananDarah
	existingData.Temperatur = input.Temperatur
	existingData.DenyutNadi = input.DenyutNadi
	existingData.Pernafasan = input.Pernafasan
	existingData.SaturasiOksigen = input.SaturasiOksigen
	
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
func (c *asesmenDokterPoliThtControllerStruct) Delete(ctx *gin.Context) {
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