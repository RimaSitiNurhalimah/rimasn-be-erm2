package PemeriksaanLabMkMcu

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PemeriksaanLabMkMcuController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                 `json:"total_row"`
	Data     []PemeriksaanLabMkMcu `json:"data"`
}

type pemeriksaanLabMkMcuControllerStruct struct {
	service PemeriksaanLabMkMcuService
}

func NewPemeriksaanLabMkMcuController(service PemeriksaanLabMkMcuService) PemeriksaanLabMkMcuController {
	return &pemeriksaanLabMkMcuControllerStruct{
		service: service,
	}
}

// Create
func (c *pemeriksaanLabMkMcuControllerStruct) Create(ctx *gin.Context) {
	var input PemeriksaanLabMkMcuCreate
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

	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}
	
	newData := &PemeriksaanLabMkMcu{
		ID:                             time.Now().Format("20060102150405"),
		Nama:                           input.Nama,
		NoRm:                           input.NoRm,
		NamaPetugasMedis:               input.NamaPetugasMedis,
		TipePetugasMedis:               input.TipePetugasMedis,
		NoRegistrasi:                   input.NoRegistrasi,
		KdPetugasMedis:                 input.KdPetugasMedis,
		TglLahir:                       input.TglLahir,
		JenisKelamin:                   input.JenisKelamin,
		KdJenisKelamin:                 input.KdJenisKelamin,
		IdItem:                         input.IdItem,
		Umur:                           input.Umur,
		Alamat:                         input.Alamat,
		Agama:                          input.Agama,
		Pekerjaan:                      input.Pekerjaan,
		Telepon:                        input.Telepon,
		Tanggal:                        input.Tanggal,
		Diagnosa:                       input.Diagnosa,
		Darah:                          input.Darah,
		Sputum:                         input.Sputum,
		PusEksudat:                     input.PusEksudat,
		Urine:                          input.Urine,
		CairanOtak:                     input.CairanOtak,
		UsapNasofaring:                 input.UsapNasofaring,
		SekretVagina:                   input.SekretVagina,
		LfLamTb:                        input.LfLamTb,
		TcmGeneXpert:                   input.TcmGeneXpert,
		Bta:                            input.Bta,
		LainLain:                       input.LainLain,
		KulturResistensiBakteriAerob:   input.KulturResistensiBakteriAerob,
		KulturResistensiBakteriAnaerob: input.KulturResistensiBakteriAnaerob,
		KulturResistensiJamur:          input.KulturResistensiJamur,
		PewarnaanGram:                  input.PewarnaanGram,
		PewarnaanMetodeKoh:             input.PewarnaanMetodeKoh,
		PewarnaanTintaIndia:            input.PewarnaanTintaIndia,
		PewarnaanNeisser:               input.PewarnaanNeisser,
		WaktuPengambilanSampel:         input.WaktuPengambilanSampel,
		WaktuPenerimaanSampel:          input.WaktuPenerimaanSampel,
		HasilUmumMcu:                   input.HasilUmumMcu,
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

// GetByID
func (c *pemeriksaanLabMkMcuControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *pemeriksaanLabMkMcuControllerStruct) GetList(ctx *gin.Context) {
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

// Update
func (c *pemeriksaanLabMkMcuControllerStruct) Update(ctx *gin.Context) {
	var input PemeriksaanLabMkMcuUpdate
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

	// Update fields based on PemeriksaanLabMkMcuUpdate input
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
	existingData.Umur = input.Umur
	existingData.Alamat = input.Alamat
	existingData.Agama = input.Agama
	existingData.Pekerjaan = input.Pekerjaan
	existingData.Telepon = input.Telepon
	existingData.Tanggal = input.Tanggal
	existingData.Diagnosa = input.Diagnosa
	existingData.Darah = input.Darah
	existingData.Sputum = input.Sputum
	existingData.PusEksudat = input.PusEksudat
	existingData.Urine = input.Urine
	existingData.CairanOtak = input.CairanOtak
	existingData.UsapNasofaring = input.UsapNasofaring
	existingData.SekretVagina = input.SekretVagina
	existingData.LfLamTb = input.LfLamTb
	existingData.TcmGeneXpert = input.TcmGeneXpert
	existingData.Bta = input.Bta
	existingData.LainLain = input.LainLain
	existingData.KulturResistensiBakteriAerob = input.KulturResistensiBakteriAerob
	existingData.KulturResistensiBakteriAnaerob = input.KulturResistensiBakteriAnaerob
	existingData.KulturResistensiJamur = input.KulturResistensiJamur
	existingData.PewarnaanGram = input.PewarnaanGram
	existingData.PewarnaanMetodeKoh = input.PewarnaanMetodeKoh
	existingData.PewarnaanTintaIndia = input.PewarnaanTintaIndia
	existingData.PewarnaanNeisser = input.PewarnaanNeisser
	existingData.WaktuPengambilanSampel = input.WaktuPengambilanSampel
	existingData.WaktuPenerimaanSampel = input.WaktuPenerimaanSampel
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

// Delete
func (c *pemeriksaanLabMkMcuControllerStruct) Delete(ctx *gin.Context) {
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
