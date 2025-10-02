package PengkajianPasienTiroid

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PengkajianPasienTiroidController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                    `json:"total_row"`
	Data     []PengkajianPasienTiroid `json:"data"`
}

// pengkajianPasienTiroidControllerStruct adalah implementasi dari PengkajianPasienTiroidController
type pengkajianPasienTiroidControllerStruct struct {
	service PengkajianPasienTiroidService
}

func NewPengkajianPasienTiroidController(service PengkajianPasienTiroidService) PengkajianPasienTiroidController {
	return &pengkajianPasienTiroidControllerStruct{
		service: service,
	}
}

// Create menangani permintaan POST untuk membuat data pengkajian pasien tiroid baru.
func (c *pengkajianPasienTiroidControllerStruct) Create(ctx *gin.Context) {
	var input PengkajianPasienTiroidCreate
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

	newPengkajian := &PengkajianPasienTiroid{
		ID:                          time.Now().Format("20060102150405"),
		Nama:                        input.Nama,
		NoRm:                        input.NoRm,
		NamaPetugasMedis:            input.NamaPetugasMedis,
		TipePetugasMedis:            input.TipePetugasMedis,
		NoRegistrasi:                input.NoRegistrasi,
		KdPetugasMedis:              input.KdPetugasMedis,
		TglLahir:                    input.TglLahir,
		Tgl:                         input.Tgl,
		SumberData:                  input.SumberData,
		Lainnya:                     input.Lainnya,
		Rujukan:                     input.Rujukan,
		RujukanRs:                   input.RujukanRs,
		DiagnosaRujukan:             input.DiagnosaRujukan,
		NamaLengkap:                 input.NamaLengkap,
		Usia:                        input.Usia,
		Kebangsaan:                  input.Kebangsaan,
		Alamat:                      input.Alamat,
		TelpKantor:                  input.TelpKantor,
		TelpRumah:                   input.TelpRumah,
		Agama:                       input.Agama,
		Anamnesa:                    input.Anamnesa,
		NafsuMakan:                  input.NafsuMakan,
		BeratBadan:                  input.BeratBadan,
		Gugup:                       input.Gugup,
		Emosi:                       input.Emosi,
		PembesaranTiroid:            input.PembesaranTiroid,
		Hiperdosis:                  input.Hiperdosis,
		TidakTahanPanas:             input.TidakTahanPanas,
		Menses:                      input.Menses,
		Defekasi:                    input.Defekasi,
		LekasLelah:                  input.LekasLelah,
		RambutRontok:                input.RambutRontok,
		Thremor:                     input.Thremor,
		Exopthalmus:                 input.Exopthalmus,
		Palpitasi:                   input.Palpitasi,
		NamaObat:                    input.NamaObat,
		Dosis:                       input.Dosis,
		DugaanDokter:                input.DugaanDokter,
		PengobatanYangTelahDiterima: input.PengobatanYangTelahDiterima,
		XFotoLab:                    input.XFotoLab,
		Tanggal:                     input.Tanggal,
		Hasil:                       input.Hasil,
		JenisPemeriksaan:            input.JenisPemeriksaan,
		KelenjarTiroid:              input.KelenjarTiroid,
		Tremor:                      input.Tremor,
		Wajah:                       input.Wajah,
		Nadi:                        input.Nadi,
		Suhu:                        input.Suhu,
		TB:                          input.TB,
		BB:                          input.BB,
		IntruksiPemeriksaan:         input.IntruksiPemeriksaan,
	}

	if err := c.service.Create(newPengkajian); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data pengkajian: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data pengkajian pasien tiroid berhasil ditambahkan",
		"data":    newPengkajian,
	})
}

// GetByID menangani permintaan GET untuk mengambil data berdasarkan ID.
func (c *pengkajianPasienTiroidControllerStruct) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	result, err := c.service.GetByID(id)
	if err != nil {
		// Menggunakan status Not Found jika data tidak ditemukan
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		// Status Bad Request untuk error lainnya
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

// GetList menangani permintaan GET untuk mengambil daftar data pengkajian.
func (c *pengkajianPasienTiroidControllerStruct) GetList(ctx *gin.Context) {
	// Mengambil parameter query
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tgl")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tgl := ctx.DefaultQuery("tgl", "")

	// Mengubah string ke int64
	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	// Memastikan limit dan page tidak negatif
	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	// Memanggil service dengan semua parameter
	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tgl, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update menangani permintaan PUT untuk memperbarui data pengkajian pasien tiroid.
func (c *pengkajianPasienTiroidControllerStruct) Update(ctx *gin.Context) {
	var input PengkajianPasienTiroidUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi di body"})
		return
	}

	// Cek apakah data ada sebelum diperbarui
	existingData, err := c.service.GetByID(input.ID)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapping manual dari DTO (input) ke model utama existingData
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.Tgl = input.Tgl
	existingData.SumberData = input.SumberData
	existingData.Lainnya = input.Lainnya
	existingData.Rujukan = input.Rujukan
	existingData.RujukanRs = input.RujukanRs
	existingData.DiagnosaRujukan = input.DiagnosaRujukan
	existingData.NamaLengkap = input.NamaLengkap
	existingData.Usia = input.Usia
	existingData.Kebangsaan = input.Kebangsaan
	existingData.Alamat = input.Alamat
	existingData.TelpKantor = input.TelpKantor
	existingData.TelpRumah = input.TelpRumah
	existingData.Agama = input.Agama
	existingData.Anamnesa = input.Anamnesa
	existingData.NafsuMakan = input.NafsuMakan
	existingData.BeratBadan = input.BeratBadan
	existingData.Gugup = input.Gugup
	existingData.Emosi = input.Emosi
	existingData.PembesaranTiroid = input.PembesaranTiroid
	existingData.Hiperdosis = input.Hiperdosis
	existingData.TidakTahanPanas = input.TidakTahanPanas
	existingData.Menses = input.Menses
	existingData.Defekasi = input.Defekasi
	existingData.LekasLelah = input.LekasLelah
	existingData.RambutRontok = input.RambutRontok
	existingData.Thremor = input.Thremor
	existingData.Exopthalmus = input.Exopthalmus
	existingData.Palpitasi = input.Palpitasi
	existingData.NamaObat = input.NamaObat
	existingData.Dosis = input.Dosis
	existingData.DugaanDokter = input.DugaanDokter
	existingData.PengobatanYangTelahDiterima = input.PengobatanYangTelahDiterima
	existingData.XFotoLab = input.XFotoLab
	existingData.Tanggal = input.Tanggal
	existingData.Hasil = input.Hasil
	existingData.JenisPemeriksaan = input.JenisPemeriksaan
	existingData.KelenjarTiroid = input.KelenjarTiroid
	existingData.Tremor = input.Tremor
	existingData.Wajah = input.Wajah
	existingData.Nadi = input.Nadi
	existingData.Suhu = input.Suhu
	existingData.TB = input.TB
	existingData.BB = input.BB
	existingData.IntruksiPemeriksaan = input.IntruksiPemeriksaan

	if err := c.service.Update(existingData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data pengkajian berhasil diperbarui",
		"data":    existingData,
	})
}

// Delete menangani permintaan DELETE untuk menghapus data pengkajian.
func (c *pengkajianPasienTiroidControllerStruct) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data pengkajian berhasil dihapus",
	})
}
