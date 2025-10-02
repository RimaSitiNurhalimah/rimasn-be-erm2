package AsesmenAwalKeperawatanRawatInapJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AsesmenAwalKeperawatanRawatInapJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type asesmenAwalKeperawatanRawatInapJantungController struct {
	service AsesmenAwalKeperawatanRawatInapJantungService
}

func NewAsesmenAwalKeperawatanRawatInapJantungController(service AsesmenAwalKeperawatanRawatInapJantungService) AsesmenAwalKeperawatanRawatInapJantungController {
	return &asesmenAwalKeperawatanRawatInapJantungController{service: service}
}

type ListResponse struct {
	TotalRow int64 `json:"total_row"`
	Data  []AsesmenAwalKeperawatanRawatInapJantung `json:"data"`
}

func (c *asesmenAwalKeperawatanRawatInapJantungController) Create(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatInapJantungCreate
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

	newData := &AsesmenAwalKeperawatanRawatInapJantung{
		ID:                          time.Now().Format("20060102150405"),
		Nama:                        input.Nama,
		NoRm:                        input.NoRm,
		NamaPetugasMedis:            input.NamaPetugasMedis,
		TipePetugasMedis:            input.TipePetugasMedis,
		NoRegistrasi:                input.NoRegistrasi,
		KdPetugasMedis:              input.KdPetugasMedis,
		TglLahir:                    input.TglLahir,
		JenisKelamin:                input.JenisKelamin,
		KdJenisKelamin:              input.KdJenisKelamin,
		Tanggal:                     input.Tanggal,
		JamMasuk:                    input.JamMasuk,
		JamDilakukanAnamnesa:        input.JamDilakukanAnamnesa,
		CaraAnamnesa:                input.CaraAnamnesa,
		Keluhan:                     input.Keluhan,
		Psikologis:                  input.Psikologis,
		Pekerjaan:                   input.Pekerjaan,
		Ethnis:                      input.Etnis,
		Agama:                       input.Agama,
		RiwayatPenyakitDahulu:       input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluarga:     input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaanObat:       input.RiwayatPenggunaanObat,
		SkriningNyeri:               input.SkriningNyeri,
		SkalaNyeri:                  input.SkalaNyeri,
		SkriningResikoJatuh:         input.SkriningResikoJatuh,
		SkriningKebutuhanFungsional: input.SkriningKebutuhanFungsional,
		Tools:                       input.Tools,
		SkriningNutrisional:         input.SkriningNutrisional,
		StrongKids:                  input.StrongKids,
		SimpleNutrition:             input.SimpleNutrition,
		BB:                          input.BB,
		PemeriksaanFisik:            input.PemeriksaanFisik,
		MasalahKeperawatan:          input.MasalahKeperawatan,
		PerancanganPulang:           input.PerancanganPulang,
		Sebutkan:                    input.Sebutkan,
		PemberianKomunikasi:         input.PemberianKomunikasi,
		OlehPetugasMengenai:         input.OlehPetugasMengenai,
		Jam:                         input.Jam,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

func (c *asesmenAwalKeperawatanRawatInapJantungController) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	result, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *asesmenAwalKeperawatanRawatInapJantungController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "created_at")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggal := ctx.DefaultQuery("tanggal", "")

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi)
	ctx.JSON(http.StatusOK, ListResponse{TotalRow: totalRow, Data: result})
}

func (c *asesmenAwalKeperawatanRawatInapJantungController) Update(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatInapJantungUpdate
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
	existing.Nama = input.Nama
	existing.NoRm = input.NoRm
	existing.NamaPetugasMedis = input.NamaPetugasMedis
	existing.TipePetugasMedis = input.TipePetugasMedis
	existing.NoRegistrasi = input.NoRegistrasi
	existing.KdPetugasMedis = input.KdPetugasMedis
	existing.TglLahir = input.TglLahir
	existing.JenisKelamin = input.JenisKelamin
	existing.KdJenisKelamin = input.KdJenisKelamin
	existing.Tanggal = input.Tanggal
	existing.JamMasuk = input.JamMasuk
	existing.JamDilakukanAnamnesa = input.JamDilakukanAnamnesa
	existing.CaraAnamnesa = input.CaraAnamnesa
	existing.Keluhan = input.Keluhan
	existing.Psikologis = input.Psikologis
	existing.Pekerjaan = input.Pekerjaan
	existing.Ethnis = input.Etnis
	existing.Agama = input.Agama
	existing.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	existing.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	existing.RiwayatPenggunaanObat = input.RiwayatPenggunaanObat
	existing.SkriningNyeri = input.SkriningNyeri
	existing.SkalaNyeri = input.SkalaNyeri
	existing.SkriningResikoJatuh = input.SkriningResikoJatuh
	existing.SkriningKebutuhanFungsional = input.SkriningKebutuhanFungsional
	existing.Tools = input.Tools
	existing.SkriningNutrisional = input.SkriningNutrisional
	existing.StrongKids = input.StrongKids
	existing.SimpleNutrition = input.SimpleNutrition
	existing.BB = input.BB
	existing.PemeriksaanFisik = input.PemeriksaanFisik
	existing.MasalahKeperawatan = input.MasalahKeperawatan
	existing.PerancanganPulang = input.PerancanganPulang
	existing.Sebutkan = input.Sebutkan
	existing.PemberianKomunikasi = input.PemberianKomunikasi
	existing.OlehPetugasMengenai = input.OlehPetugasMengenai
	existing.Jam = input.Jam

	if err := c.service.Update(existing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": existing})
}

func (c *asesmenAwalKeperawatanRawatInapJantungController) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}