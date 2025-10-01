package ringkasanmasukkeluarpasienrawatinap

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type RingkasanMasukKeluarPasienRawatInapController struct {
	service RingkasanMasukKeluarPasienRawatInapService
}

func NewRingkasanMasukKeluarPasienRawatInapController(service RingkasanMasukKeluarPasienRawatInapService) *RingkasanMasukKeluarPasienRawatInapController {
	return &RingkasanMasukKeluarPasienRawatInapController{service: service}
}

type ListResponse struct {
	Data      []RingkasanMasukKeluarPasienRawatInap `json:"data"`
	TotalRows int64                                 `json:"total_rows"`
}

// CREATE
func (c *RingkasanMasukKeluarPasienRawatInapController) Create(ctx *gin.Context) {
	var input RingkasanMasukKeluarPasienRawatInapCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := RingkasanMasukKeluarPasienRawatInap{
		ID:                     time.Now().Format("20060102150405"),
		Nama:                   input.Nama,
		NoRegistrasi:           input.NoRegistrasi,
		NoRM:                   input.NoRM,
		TanggalLahir:           input.TanggalLahir,
		JenisKelamin:           input.JenisKelamin,
		KdJenisKelamin:         input.KdJenisKelamin,
		Alamat:                 input.Alamat,
		TeleponRumah:           input.TeleponRumah,
		TeleponSeluler:         input.TeleponSeluler,
		NoIdentitas:            input.NoIdentitas,
		Agama:                  input.Agama,
		SukuBangsa:             input.SukuBangsa,
		Kewarganegaraan:        input.Kewarganegaraan,
		StatusPerkawinan:       input.StatusPerkawinan,
		StatusPasien:           input.StatusPasien,
		Pekerjaan:              input.Pekerjaan,
		Pendidikan:             input.Pendidikan,
		TanggalMasuk:           input.TanggalMasuk,
		JamMasuk:               input.JamMasuk,
		Ruangan:                input.Ruangan,
		KelasPerawatan:         input.KelasPerawatan,
		NamaKeluargaTerdekat:   input.NamaKeluargaTerdekat,
		HubunganKeluarga:       input.HubunganKeluarga,
		AlamatKeluarga:         input.AlamatKeluarga,
		TeleponRumahKeluarga:   input.TeleponRumahKeluarga,
		TeleponSelulerKeluarga: input.TeleponSelulerKeluarga,
		PerhatianKhusus:        input.PerhatianKhusus,
		AlergiObat:             input.AlergiObat,
		DiagnosaMasuk:          input.DiagnosaMasuk,
		KodeDiagnosaMasuk:      input.KodeDiagnosaMasuk,
		DiagnosaKeluar:         input.DiagnosaKeluar,
		KodeDiagnosaKeluar:     input.KodeDiagnosaKeluar,
		DokterYangMerawat:      input.DokterYangMerawat,
		KdDokter:               input.KdDokter,
		LamaDirawat:            input.LamaDirawat,
		NamaOperasi:            input.NamaOperasi,
		GolonganOperasi:        input.GolonganOperasi,
		JenisAnestesi:          input.JenisAnestesi,
		InfeksiNosokomial:      input.InfeksiNosokomial,
		PenyebabInfeksi:        input.PenyebabInfeksi,
		PengobatanRadioterapi:  input.PengobatanRadioterapi,
		KeadaanKeluar:          input.KeadaanKeluar,
		CaraKeluar:             input.CaraKeluar,
		TanggalPulang:          input.TanggalPulang,
		JamPulang:              input.JamPulang,
		NamaPerusahaan:         input.NamaPerusahaan,
		AlamatPenanggung:       input.AlamatPenanggung,
		TeleponPenanggung:      input.TeleponPenanggung,
		NomorAsuransi:          input.NomorAsuransi,
		SuratJaminan:           input.SuratJaminan,
		YangDihubungi:          input.YangDihubungi,
		Keterangan:             input.Keterangan,
		NamaPetugasMedis:       input.NamaPetugasMedis,
		TipePetugasMedis:       input.TipePetugasMedis,
		KdPetugasMedis:         input.KdPetugasMedis,
		TanggalFormDibuat:      input.TanggalFormDibuat,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Ringkasan Masuk Keluar Pasien Rawat Inap berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *RingkasanMasukKeluarPasienRawatInapController) Update(ctx *gin.Context) {
	var input RingkasanMasukKeluarPasienRawatInapUpdate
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
		"message": "Ringkasan Masuk Keluar Pasien Rawat Inap berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *RingkasanMasukKeluarPasienRawatInapController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Ringkasan Masuk Keluar Pasien Rawat Inap berhasil dihapus"})
}

// GET BY ID
func (c *RingkasanMasukKeluarPasienRawatInapController) GetByID(ctx *gin.Context) {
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
func (c *RingkasanMasukKeluarPasienRawatInapController) GetList(ctx *gin.Context) {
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
