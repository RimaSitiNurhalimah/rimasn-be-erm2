package BlankoRujukanRsLainJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type BlankoRujukanRsLainJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                        `json:"total_row"`
	Data     []BlankoRujukanRsLainJantung `json:"data"`
}

type blankoRujukanRsLainJantungControllerStruct struct {
	service BlankoRujukanRsLainJantungService
}

func NewBlankoRujukanRsLainJantungController(service BlankoRujukanRsLainJantungService) BlankoRujukanRsLainJantungController {
	return &blankoRujukanRsLainJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *blankoRujukanRsLainJantungControllerStruct) Create(ctx *gin.Context) {
	var input BlankoRujukanRsLainJantungCreate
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

	newBlanko := &BlankoRujukanRsLainJantung{
		ID:                                    time.Now().Format("20060102150405"),
		Nama:                                  input.Nama,
		NoRm:                                  input.NoRm,
		NamaPetugasMedis:                      input.NamaPetugasMedis,
		TipePetugasMedis:                      input.TipePetugasMedis,
		NoRegistrasi:                          input.NoRegistrasi,
		KdPetugasMedis:                        input.KdPetugasMedis,
		TglLahir:                              input.TglLahir,
		JenisKelamin:                          input.JenisKelamin,
		KdJenisKelamin:                        input.KdJenisKelamin,
		DariRuangan:                           input.DariRuangan,
		Tanggal:                               input.Tanggal,
		NoTelepon:                             input.NoTelepon,
		AmbulanceBerangkatPukul:               input.AmbulanceBerangkatPukul,
		TibaDiTempatTujuanPukul:               input.TibaDiTempatTujuanPukul,
		AlasanMerujuk:                         input.AlasanMerujuk,
		Klinikal:                              input.Klinikal,
		NonKlinikal:                           input.NonKlinikal,
		NonKlinikalLainnya:                    input.NonKlinikalLainnya,
		DiagnosisMedis:                        input.DiagnosisMedis,
		CatatanKlinis:                         input.CatatanKlinis,
		Alergi:                                input.Alergi,
		Pengobatan:                            input.Pengobatan,
		RiwayatPenyakit:                       input.RiwayatPenyakit,
		RiwayatPenyakitLainnya:                input.RiwayatPenyakitLainnya,
		IntakeOralTerakhir:                    input.IntakeOralTerakhir,
		TindakanYangTelahDilakukan:            input.TindakanYangTelahDilakukan,
		KondisiPasienSaatIni:                  input.KondisiPasienSaatIni,
		Kesadaran:                             input.Kesadaran,
		GCS:                                   input.GCS,
		E:                                     input.E,
		V:                                     input.V,
		M:                                     input.M,
		Pupil:                                 input.Pupil,
		ReflexCahaya:                          input.ReflexCahaya,
		TD:                                    input.TD,
		Nadi:                                  input.Nadi,
		Suhu:                                  input.Suhu,
		Pernafasan:                            input.Pernafasan,
		PasienMemakaiPeralatanMedis:           input.PasienMemakaiPeralatanMedis,
		PerawatanPasienLanjutan:               input.PerawatanPasienLanjutan,
		KejadianKlinisSelamaDilakukanTransfer: input.KejadianKlinisSelamaDilakukanTransfer,
		TanggalDanWaktuSerahTerimaPasien:      input.TanggalDanWaktuSerahTerimaPasien,
		StaffYangMelakukanRujukan:             input.StaffYangMelakukanRujukan,
		StaffYangMenerimaPasien:               input.StaffYangMenerimaPasien,
	}

	if err := c.service.Create(newBlanko); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    newBlanko,
	})
}

// GetByID
func (c *blankoRujukanRsLainJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *blankoRujukanRsLainJantungControllerStruct) GetList(ctx *gin.Context) {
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
func (c *blankoRujukanRsLainJantungControllerStruct) Update(ctx *gin.Context) {
	var input BlankoRujukanRsLainJantungUpdate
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

	// Mapping all fields
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.DariRuangan = input.DariRuangan
	existingData.Tanggal = input.Tanggal
	existingData.NoTelepon = input.NoTelepon
	existingData.AmbulanceBerangkatPukul = input.AmbulanceBerangkatPukul
	existingData.TibaDiTempatTujuanPukul = input.TibaDiTempatTujuanPukul
	existingData.AlasanMerujuk = input.AlasanMerujuk
	existingData.Klinikal = input.Klinikal
	existingData.NonKlinikal = input.NonKlinikal
	existingData.NonKlinikalLainnya = input.NonKlinikalLainnya
	existingData.DiagnosisMedis = input.DiagnosisMedis
	existingData.CatatanKlinis = input.CatatanKlinis
	existingData.Alergi = input.Alergi
	existingData.Pengobatan = input.Pengobatan
	existingData.RiwayatPenyakit = input.RiwayatPenyakit
	existingData.RiwayatPenyakitLainnya = input.RiwayatPenyakitLainnya
	existingData.IntakeOralTerakhir = input.IntakeOralTerakhir
	existingData.TindakanYangTelahDilakukan = input.TindakanYangTelahDilakukan
	existingData.KondisiPasienSaatIni = input.KondisiPasienSaatIni
	existingData.Kesadaran = input.Kesadaran
	existingData.GCS = input.GCS
	existingData.E = input.E
	existingData.V = input.V
	existingData.M = input.M
	existingData.Pupil = input.Pupil
	existingData.ReflexCahaya = input.ReflexCahaya
	existingData.TD = input.TD
	existingData.Nadi = input.Nadi
	existingData.Suhu = input.Suhu
	existingData.Pernafasan = input.Pernafasan
	existingData.PasienMemakaiPeralatanMedis = input.PasienMemakaiPeralatanMedis
	existingData.PerawatanPasienLanjutan = input.PerawatanPasienLanjutan
	existingData.KejadianKlinisSelamaDilakukanTransfer = input.KejadianKlinisSelamaDilakukanTransfer
	existingData.TanggalDanWaktuSerahTerimaPasien = input.TanggalDanWaktuSerahTerimaPasien
	existingData.StaffYangMelakukanRujukan = input.StaffYangMelakukanRujukan
	existingData.StaffYangMenerimaPasien = input.StaffYangMenerimaPasien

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
func (c *blankoRujukanRsLainJantungControllerStruct) Delete(ctx *gin.Context) {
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
