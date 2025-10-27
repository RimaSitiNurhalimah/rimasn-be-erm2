package PermintaanLaboratoriumMcu

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Interface Controller
type PermintaanLaboratoriumMcuController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                       `json:"total_row"`
	Data     []PermintaanLaboratoriumMcu `json:"data"`
}

type permintaanLaboratoriumMcuController struct {
	service PermintaanLaboratoriumMcuService
}

// Constructor
func NewPermintaanLaboratoriumMcuController(service PermintaanLaboratoriumMcuService) PermintaanLaboratoriumMcuController {
	return &permintaanLaboratoriumMcuController{
		service: service,
	}
}

// CREATE
func (c *permintaanLaboratoriumMcuController) Create(ctx *gin.Context) {
	var input PermintaanLaboratoriumMcuCreate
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}

	newData := &PermintaanLaboratoriumMcu{
		ID:                     time.Now().Format("20060102150405"),
		Nama:                   input.Nama,
		NoRm:                   input.NoRm,
		NamaPetugasMedis:       input.NamaPetugasMedis,
		TipePetugasMedis:       input.TipePetugasMedis,
		NoRegistrasi:           input.NoRegistrasi,
		KdPetugasMedis:         input.KdPetugasMedis,
		TglLahir:               input.TglLahir,
		JenisKelamin:           input.JenisKelamin,
		KdJenisKelamin:         input.KdJenisKelamin,
		IdItem:                 input.IdItem,
		NoLaboratorium:         input.NoLaboratorium,
		Tanggal:                input.Tanggal,
		PermintaanDr:           input.PermintaanDr,
		SampelDiterimaPukul:    input.SampelDiterimaPukul,
		AnakIstriSuamiDari:     input.AnakIstriSuamiDari,
		SampelDiambilPukul:     input.SampelDiambilPukul,
		DiagnosaKlinik:         input.DiagnosaKlinik,
		Hematologi:             input.Hematologi,
		Koagulasi:              input.Koagulasi,
		LainLain:               input.LainLain,
		AnalisLcs:              input.AnalisLcs,
		KimiaHati:              input.KimiaHati,
		Diabetes:               input.Diabetes,
		Lemak:                  input.Lemak,
		Jantung:                input.Jantung,
		GinjalHipertensi:       input.GinjalHipertensi,
		ElektrolitGasDarah:     input.ElektrolitGasDarah,
		KimiaLain:              input.KimiaLain,
		ImunoSerologiHepatitis: input.ImunoSerologiHepatitis,
		Phs:                    input.Phs,
		ImunologiLain:          input.ImunologiLain,
		PenandaTumor:           input.PenandaTumor,
		HasilUmumMcu:           input.HasilUmumMcu,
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

// GET BY ID
func (c *permintaanLaboratoriumMcuController) GetByID(ctx *gin.Context) {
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

// GET LIST
func (c *permintaanLaboratoriumMcuController) GetList(ctx *gin.Context) {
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
	idItem := ctx.DefaultQuery("id_item", "")


	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi, idItem)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// UPDATE
func (c *permintaanLaboratoriumMcuController) Update(ctx *gin.Context) {
	var input PermintaanLaboratoriumMcuUpdate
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

	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.IdItem = input.IdItem
	existingData.NoLaboratorium = input.NoLaboratorium
	existingData.Tanggal = input.Tanggal
	existingData.PermintaanDr = input.PermintaanDr
	existingData.SampelDiterimaPukul = input.SampelDiterimaPukul
	existingData.AnakIstriSuamiDari = input.AnakIstriSuamiDari
	existingData.SampelDiambilPukul = input.SampelDiambilPukul
	existingData.DiagnosaKlinik = input.DiagnosaKlinik
	existingData.Hematologi = input.Hematologi
	existingData.Koagulasi = input.Koagulasi
	existingData.LainLain = input.LainLain
	existingData.AnalisLcs = input.AnalisLcs
	existingData.KimiaHati = input.KimiaHati
	existingData.Diabetes = input.Diabetes
	existingData.Lemak = input.Lemak
	existingData.Jantung = input.Jantung
	existingData.GinjalHipertensi = input.GinjalHipertensi
	existingData.ElektrolitGasDarah = input.ElektrolitGasDarah
	existingData.KimiaLain = input.KimiaLain
	existingData.ImunoSerologiHepatitis = input.ImunoSerologiHepatitis
	existingData.Phs = input.Phs
	existingData.ImunologiLain = input.ImunologiLain
	existingData.PenandaTumor = input.PenandaTumor
	existingData.HasilUmumMcu = input.HasilUmumMcu

	if err := c.service.Update(existingData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    existingData,
	})
}

// DELETE
func (c *permintaanLaboratoriumMcuController) Delete(ctx *gin.Context) {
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
