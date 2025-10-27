package StatusAnestesiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type StatusAnestesiController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type statusAnestesiController struct {
	service StatusAnestesiJantungService
}

func NewStatusAnestesiJantungController(service StatusAnestesiJantungService) StatusAnestesiController {
	return &statusAnestesiController{service: service}
}

type ListResponse struct {
	TotalRow int64                   `json:"total_row"`
	Data     []StatusAnestesiJantung `json:"data"`
}

func (c *statusAnestesiController) Create(ctx *gin.Context) {
	var input StatusAnestesiJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}
	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no rm tidak boleh kosong"})
		return
	}
	if input.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}

	newData := &StatusAnestesiJantung{
		ID:                            time.Now().Format("20060102150405"),
		Nama:                          input.Nama,
		NoRm:                          input.NoRm,
		NamaPetugasMedis:              input.NamaPetugasMedis,
		TipePetugasMedis:              input.TipePetugasMedis,
		NoRegistrasi:                  input.NoRegistrasi,
		KdPetugasMedis:                input.KdPetugasMedis,
		TglLahir:                      input.TglLahir,
		JenisKelamin:                  input.JenisKelamin,
		KdJenisKelamin:                input.KdJenisKelamin,
		DiagnosisPreOP:                input.DiagnosisPreOP,
		RencanaTindakan:               input.RencanaTindakan,
		TB:                            input.TB,
		BB:                            input.BB,
		BMI:                           input.BMI,
		Suhu:                          input.Suhu,
		GolDarah:                      input.GolDarah,
		TandaVitalTD:                  input.TandaVitalTD,
		Nadi:                          input.Nadi,
		RR:                            input.RR,
		SkorNyeri:                     input.SkorNyeri,
		TanggalOperasi:                input.TanggalOperasi,
		SpesialBedah:                  input.SpesialBedah,
		PPDS:                          input.PPDS,
		SpesialisAnestesiologis:       input.SpesialisAnestesiologis,
		PPPDS:                         input.PPPDS,
		Poliklinis:                    input.Poliklinis,
		TTDokter:                      input.TTDokter,
		TTPerawat:                     input.TTPerawat,
		Tanggal:                       input.Tanggal,
		ReevaluasibPreOP:              input.ReevaluasibPreOP,
		ResikoYangDijelaskan:          input.ResikoYangDijelaskan,
		ObatYangSedangDikonsumsi:      input.ObatYangSedangDikonsumsi,
		AnamneseDari:                  input.AnamneseDari,
		JalanNafas:                    input.JalanNafas,
		Anamnese:                      input.Anamnese,
		Pernafasan:                    input.Pernafasan,
		Kardiovaskuler:                input.Kardiovaskuler,
		Neuro:                         input.Neuro,
		Renal:                         input.Renal,
		Hepato:                        input.Hepato,
		LainLain:                      input.LainLain,
		DBN:                           input.DBN,
		Merokok:                       input.Merokok,
		Echocardiogram:                input.Echocardiogram,
		EKG:                           input.EKG,
		XRAY:                          input.XRAY,
		EvaluasiFaalParu:              input.EvaluasiFaalParu,
		HB:                            input.HB,
		FungsiGinjal:                  input.FungsiGinjal,
		FungsiHati:                    input.FungsiHati,
		Elektrolit:                    input.Elektrolit,
		PemeriksaanLabLainnya:         input.PemeriksaanLabLainnya,
		PSSA:                          input.PSSA,
		CardiacRisk:                   input.CardiacRisk,
		JenisOperasi:                  input.JenisOperasi,
		JenisAnestesi:                 input.JenisAnestesi,
		MakananPadat:                  input.MakananPadat,
		MakananCair:                   input.MakananCair,
		ObatYangDiberikanTerusMenerus: input.ObatYangDiberikanTerusMenerus,
		ObatYangDihentikan:            input.ObatYangDihentikan,
		Premedikasi:                   input.Premedikasi,
		Rute:                          input.Rute,
		Obat:                          input.Obat,
		Jam:                           input.Jam,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

func (c *statusAnestesiController) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	result, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *statusAnestesiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggal := ctx.DefaultQuery("tanggal", "")

	result, total := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi)

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRow: total,
		Data:     result,
	})
}

func (c *statusAnestesiController) Update(ctx *gin.Context) {
	var input StatusAnestesiJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	updateData := &StatusAnestesiJantung{ID: input.ID}
	if err := c.service.Update(updateData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui"})
}

func (c *statusAnestesiController) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
