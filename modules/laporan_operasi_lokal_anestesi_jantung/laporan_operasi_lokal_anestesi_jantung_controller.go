package LaporanOperasiLokalAnestesiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type LaporanOperasiController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type laporanOperasiController struct {
	service LaporanOperasiLokalAnestesiJantungService
}

func NewLaporanOperasiLokalAnestesiJantungController(service LaporanOperasiLokalAnestesiJantungService) LaporanOperasiController {
	return &laporanOperasiController{service: service}
}

type ListResponse struct {
	TotalRow int64                                `json:"total_row"`
	Data     []LaporanOperasiLokalAnestesiJantung `json:"data"`
}

func (c *laporanOperasiController) Create(ctx *gin.Context) {
	var input LaporanOperasiLokalAnestesiJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.NamaPasien == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama pasien tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}

	newData := &LaporanOperasiLokalAnestesiJantung{
		ID:                        time.Now().Format("20060102150405"),
		NamaPasien:                input.NamaPasien,
		NoRm:                      input.NoRm,
		NamaPetugasMedis:          input.NamaPetugasMedis,
		TipePetugasMedis:          input.TipePetugasMedis,
		NoRegistrasi:              input.NoRegistrasi,
		KdPetugasMedis:            input.KdPetugasMedis,
		TanggalMasuk:              input.TanggalMasuk,
		JenisKelamin:              input.JenisKelamin,
		KdJenisKelamin:            input.KdJenisKelamin,
		KdRuangan:                 input.KdRuangan,
		Ruang:                     input.Ruang,
		Umur:                      input.Umur,
		DiagnosisPraBedah:         input.DiagnosisPraBedah,
		DiagnosisPascaBedah:       input.DiagnosisPascaBedah,
		NamaOperasi:               input.NamaOperasi,
		JenisOperasi:              input.JenisOperasi,
		GolonganOperasi:           input.GolonganOperasi,
		JenisAnestesi:             input.JenisAnestesi,
		DikirimUntukPemeriksaanPa: input.DikirimUntukPemeriksaanPa,
		Perdarahan:                input.Perdarahan,
		Komplikasi:                input.Komplikasi,
		KonfirmasiDokterAnestesi:  input.KonfirmasiDokterAnestesi,
		TanggalOperasi:            input.TanggalOperasi,
		JamOperasiDimulai:         input.JamOperasiDimulai,
		JamOperasiSelesai:         input.JamOperasiSelesai,
		LamanyaOperasi:            input.LamanyaOperasi,
		R:                         input.R,
		N:                         input.N,
		TD:                        input.TD,
		LaporanOperasi:            input.LaporanOperasi,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

func (c *laporanOperasiController) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	result, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *laporanOperasiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "tanggal_masuk")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	namaPasien := ctx.DefaultQuery("nama_pasien", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggalMasuk := ctx.DefaultQuery("tanggal_masuk", "")

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, namaPasien, noRm, tanggalMasuk, noRegistrasi)
	ctx.JSON(http.StatusOK, ListResponse{TotalRow: totalRow, Data: result})
}

func (c *laporanOperasiController) Update(ctx *gin.Context) {
	var input LaporanOperasiLokalAnestesiJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	existing, err := c.service.GetByID(input.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// mapping update
	existing.NamaPasien = input.NamaPasien
	existing.NoRm = input.NoRm
	existing.NamaPetugasMedis = input.NamaPetugasMedis
	existing.TipePetugasMedis = input.TipePetugasMedis
	existing.NoRegistrasi = input.NoRegistrasi
	existing.KdPetugasMedis = input.KdPetugasMedis
	existing.TanggalMasuk = input.TanggalMasuk
	existing.JenisKelamin = input.JenisKelamin
	existing.KdJenisKelamin = input.KdJenisKelamin
	existing.KdRuangan = input.KdRuangan
	existing.Ruang = input.Ruang
	existing.Umur = input.Umur
	existing.DiagnosisPraBedah = input.DiagnosisPraBedah
	existing.DiagnosisPascaBedah = input.DiagnosisPascaBedah
	existing.NamaOperasi = input.NamaOperasi
	existing.JenisOperasi = input.JenisOperasi
	existing.GolonganOperasi = input.GolonganOperasi
	existing.JenisAnestesi = input.JenisAnestesi
	existing.DikirimUntukPemeriksaanPa = input.DikirimUntukPemeriksaanPa
	existing.Perdarahan = input.Perdarahan
	existing.Komplikasi = input.Komplikasi
	existing.KonfirmasiDokterAnestesi = input.KonfirmasiDokterAnestesi
	existing.TanggalOperasi = input.TanggalOperasi
	existing.JamOperasiDimulai = input.JamOperasiDimulai
	existing.JamOperasiSelesai = input.JamOperasiSelesai
	existing.LamanyaOperasi = input.LamanyaOperasi
	existing.R = input.R
	existing.N = input.N
	existing.TD = input.TD
	existing.LaporanOperasi = input.LaporanOperasi

	if err := c.service.Update(existing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": existing})
}

func (c *laporanOperasiController) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
