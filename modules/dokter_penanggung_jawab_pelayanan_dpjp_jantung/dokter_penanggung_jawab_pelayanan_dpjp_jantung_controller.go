package DokterPenanggungJawabPelayananDpjpJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type DokterPenanggungJawabPelayananDpjpJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type dokterPenanggungJawabPelayananDpjpJantungController struct {
	service DokterPenanggungJawabPelayananDpjpJantungService
}

func NewDokterPenanggungJawabPelayananDpjpJantungController(service DokterPenanggungJawabPelayananDpjpJantungService) DokterPenanggungJawabPelayananDpjpJantungController {
	return &dokterPenanggungJawabPelayananDpjpJantungController{service: service}
}

type ListResponse struct {
	TotalRow int64                                       `json:"total_row"`
	Data     []DokterPenanggungJawabPelayananDpjpJantung `json:"data"`
}

func (c *dokterPenanggungJawabPelayananDpjpJantungController) Create(ctx *gin.Context) {
	var input DokterPenanggungJawabPelayananDpjpJantung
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

	newData := &DokterPenanggungJawabPelayananDpjpJantung{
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
		Diagnosis:           input.Diagnosis,
		DpjpUtama:           input.DpjpUtama,
		TanggalMulai:        input.TanggalMulai,
		TanggalAkhir:        input.TanggalAkhir,
		DpjpPendamping:      input.DpjpPendamping,
		Keterangan:          input.Keterangan,
		NamaManagerPelayanan: input.NamaManagerPelayanan,
		Ruangan:             input.Ruangan,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

func (c *dokterPenanggungJawabPelayananDpjpJantungController) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	result, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *dokterPenanggungJawabPelayananDpjpJantungController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "tgl_lahir")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tglLahir := ctx.DefaultQuery("tgl_lahir", "")

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tglLahir, noRegistrasi)
	ctx.JSON(http.StatusOK, ListResponse{TotalRow: totalRow, Data: result})
}

func (c *dokterPenanggungJawabPelayananDpjpJantungController) Update(ctx *gin.Context) {
	var input DokterPenanggungJawabPelayananDpjpJantung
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
	existing.Diagnosis = input.Diagnosis
	existing.DpjpUtama = input.DpjpUtama
	existing.TanggalMulai = input.TanggalMulai
	existing.TanggalAkhir = input.TanggalAkhir
	existing.DpjpPendamping = input.DpjpPendamping
	existing.Keterangan = input.Keterangan
	existing.NamaManagerPelayanan = input.NamaManagerPelayanan
	existing.Ruangan = input.Ruangan

	if err := c.service.Update(existing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": existing})
}

func (c *dokterPenanggungJawabPelayananDpjpJantungController) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
