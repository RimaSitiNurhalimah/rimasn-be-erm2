package EvaluasiPraAnestesiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type EvaluasiPraAnestesiJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type evaluasiPraAnestesiJantungController struct {
	service EvaluasiPraAnestesiJantungService
}

func NewEvaluasiPraAnestesiJantungController(service EvaluasiPraAnestesiJantungService) EvaluasiPraAnestesiJantungController {
	return &evaluasiPraAnestesiJantungController{service: service}
}

type ListResponse struct {
	TotalRow int64                        `json:"total_row"`
	Data     []EvaluasiPraAnestesiJantung `json:"data"`
}

func (c *evaluasiPraAnestesiJantungController) Create(ctx *gin.Context) {
	var input EvaluasiPraAnestesiJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	newData := &EvaluasiPraAnestesiJantung{
		ID:                       time.Now().Format("20060102150405"),
		Nama:                     input.Nama,
		NoRm:                     input.NoRm,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
		NoRegistrasi:             input.NoRegistrasi,
		KdPetugasMedis:           input.KdPetugasMedis,
		TglLahir:                 input.TglLahir,
		JenisKelamin:             input.JenisKelamin,
		KdJenisKelamin:           input.KdJenisKelamin,
		Ruang:                    input.Ruang,
		Jam:                      input.Jam,
		Kesadaran:                input.Kesadaran,
		BB:                       input.BB,
		TekananDarah:             input.TekananDarah,
		FrekuensiNadi:            input.FrekuensiNadi,
		FrekuensiNafas:           input.FrekuensiNafas,
		Suhu:                     input.Suhu,
		CVPSpO2:                  input.CVPSpO2,
		Gigi:                     input.Gigi,
		JalanNafas:               input.JalanNafas,
		SkorMallampati:           input.SkorMallampati,
		Respirasi:                input.Respirasi,
		Merokok:                  input.Merokok,
		TiapHariSelama:           input.TiapHariSelama,
		RiwayatMerokok:           input.RiwayatMerokok,
		Berhenti:                 input.Berhenti,
		Kardiovaskular:           input.Kardiovaskular,
		SistemPencernaan:         input.SistemPencernaan,
		Neuro:                    input.Neuro,
		Ginjal:                   input.Ginjal,
		LainLain:                 input.LainLain,
		Diagnosis:                input.Diagnosis,
		RencanaTindakan:          input.RencanaTindakan,
		ObatYangSedangDikonsumsi: input.ObatYangSedangDikonsumsi,
		AlergiObatMakanan:        input.AlergiObatMakanan,
		HB:                       input.HB,
		Ht:                       input.Ht,
		Leukosit:                 input.Leukosit,
		Trombosit:                input.Trombosit,
		Gds:                      input.Gds,
		HbsAg:                    input.HbsAg,
		AntiHiv:                  input.AntiHiv,
		PemeriksaanLabLainnya:    input.PemeriksaanLabLainnya,
		Rontgen:                  input.Rontgen,
		Ekg:                      input.Ekg,
		RadiologiLainnya:         input.RadiologiLainnya,
		MakanTerakhirPukul:       input.MakanTerakhirPukul,
		RencanaAnestesi:          input.RencanaAnestesi,
		Premedikasi:              input.Premedikasi,
		BandarLampung:            input.BandarLampung,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

func (c *evaluasiPraAnestesiJantungController) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	result, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *evaluasiPraAnestesiJantungController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "created_at")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tglLahir := ctx.DefaultQuery("tgl_lahir", "")

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tglLahir, noRegistrasi)
	ctx.JSON(http.StatusOK, ListResponse{TotalRow: totalRow, Data: result})
}

func (c *evaluasiPraAnestesiJantungController) Update(ctx *gin.Context) {
	var input EvaluasiPraAnestesiJantungUpdate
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
	existing.Ruang = input.Ruang
	existing.Jam = input.Jam
	existing.Kesadaran = input.Kesadaran
	existing.BB = input.BB
	existing.TekananDarah = input.TekananDarah
	existing.FrekuensiNadi = input.FrekuensiNadi
	existing.FrekuensiNafas = input.FrekuensiNafas
	existing.Suhu = input.Suhu
	existing.CVPSpO2 = input.CVPSpO2
	existing.Gigi = input.Gigi
	existing.JalanNafas = input.JalanNafas
	existing.SkorMallampati = input.SkorMallampati
	existing.Respirasi = input.Respirasi
	existing.Merokok = input.Merokok
	existing.TiapHariSelama = input.TiapHariSelama
	existing.RiwayatMerokok = input.RiwayatMerokok
	existing.Berhenti = input.Berhenti
	existing.Kardiovaskular = input.Kardiovaskular
	existing.SistemPencernaan = input.SistemPencernaan
	existing.Neuro = input.Neuro
	existing.Ginjal = input.Ginjal
	existing.LainLain = input.LainLain
	existing.Diagnosis = input.Diagnosis
	existing.RencanaTindakan = input.RencanaTindakan
	existing.ObatYangSedangDikonsumsi = input.ObatYangSedangDikonsumsi
	existing.AlergiObatMakanan = input.AlergiObatMakanan
	existing.HB = input.HB
	existing.Ht = input.Ht
	existing.Leukosit = input.Leukosit
	existing.Trombosit = input.Trombosit
	existing.Gds = input.Gds
	existing.HbsAg = input.HbsAg
	existing.AntiHiv = input.AntiHiv
	existing.PemeriksaanLabLainnya = input.PemeriksaanLabLainnya
	existing.Rontgen = input.Rontgen
	existing.Ekg = input.Ekg
	existing.RadiologiLainnya = input.RadiologiLainnya
	existing.MakanTerakhirPukul = input.MakanTerakhirPukul
	existing.RencanaAnestesi = input.RencanaAnestesi
	existing.Premedikasi = input.Premedikasi
	existing.BandarLampung = input.BandarLampung

	if err := c.service.Update(existing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": existing})
}

func (c *evaluasiPraAnestesiJantungController) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}