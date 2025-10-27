package PermintaanPemeriksaanSitologiMcu

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PermintaanPemeriksaanSitologiMcuController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                              `json:"total_row"`
	Data     []PermintaanPemeriksaanSitologiMcu `json:"data"`
}

type permintaanPemeriksaanSitologiMcuControllerStruct struct {
	service PermintaanPemeriksaanSitologiMcuService
}

func NewPermintaanPemeriksaanSitologiMcuController(service PermintaanPemeriksaanSitologiMcuService) PermintaanPemeriksaanSitologiMcuController {
	return &permintaanPemeriksaanSitologiMcuControllerStruct{
		service: service,
	}
}

func (c *permintaanPemeriksaanSitologiMcuControllerStruct) Create(ctx *gin.Context) {
	var input PermintaanPemeriksaanSitologiMcuCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.NamaPasien == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama_pasien tidak boleh kosong"})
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

	newData := &PermintaanPemeriksaanSitologiMcu{
		ID:                               time.Now().Format("20060102150405"),
		NamaPasien:                       input.NamaPasien,
		NoRm:                             input.NoRm,
		NamaPetugasMedis:                 input.NamaPetugasMedis,
		TipePetugasMedis:                 input.TipePetugasMedis,
		NoRegistrasi:                     input.NoRegistrasi,
		KdPetugasMedis:                   input.KdPetugasMedis,
		TglLahir:                         input.TglLahir,
		JenisKelamin:                     input.JenisKelamin,
		KdJenisKelamin:                   input.KdJenisKelamin,
		IdItem:                           input.IdItem,
		Umur:                             input.Umur,
		Alamat:                           input.Alamat,
		NoTelepon:                        input.NoTelepon,
		Tanggal:                          input.Tanggal,
		NamaDokterPengirim:               input.NamaDokterPengirim,
		AlamatRumahSakit:                 input.AlamatRumahSakit,
		NoTeleponFax:                     input.NoTeleponFax,
		Sitologi:                         input.Sitologi,
		SitologiLainnya:                  input.SitologiLainnya,
		PapSmear:                         input.PapSmear,
		HaidTerakhir:                     input.HaidTerakhir,
		Lama:                             input.Lama,
		Paritas:                          input.Paritas,
		Status:                           input.Status,
		Kontrasepsi:                      input.Kontrasepsi,
		Keluhan:                          input.Keluhan,
		CairanVagina:                     input.CairanVagina,
		KeadaanCervix:                    input.KeadaanCervix,
		Tujuan:                           input.Tujuan,
		BiopsiAspirasiJarumHalus:         input.BiopsiAspirasiJarumHalus,
		DiagnosaKlinik:                   input.DiagnosaKlinik,
		KeteranganKlinik:                 input.KeteranganKlinik,
		HasilPemeriksaanPenunjangLainnya: input.HasilPemeriksaanPenunjangLainnya,
		HasilUmumMcu:                     input.HasilUmumMcu,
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

func (c *permintaanPemeriksaanSitologiMcuControllerStruct) GetByID(ctx *gin.Context) {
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

func (c *permintaanPemeriksaanSitologiMcuControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	namaPasien := ctx.DefaultQuery("nama_pasien", "")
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

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, namaPasien, noRm, tanggal, noRegistrasi, idItem)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

func (c *permintaanPemeriksaanSitologiMcuControllerStruct) Update(ctx *gin.Context) {
	var input PermintaanPemeriksaanSitologiMcuUpdate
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

	existingData.NamaPasien = input.NamaPasien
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
	existingData.NoTelepon = input.NoTelepon
	existingData.Tanggal = input.Tanggal
	existingData.NamaDokterPengirim = input.NamaDokterPengirim
	existingData.AlamatRumahSakit = input.AlamatRumahSakit
	existingData.NoTeleponFax = input.NoTeleponFax
	existingData.Sitologi = input.Sitologi
	existingData.SitologiLainnya = input.SitologiLainnya
	existingData.PapSmear = input.PapSmear
	existingData.HaidTerakhir = input.HaidTerakhir
	existingData.Lama = input.Lama
	existingData.Paritas = input.Paritas
	existingData.Status = input.Status
	existingData.Kontrasepsi = input.Kontrasepsi
	existingData.Keluhan = input.Keluhan
	existingData.CairanVagina = input.CairanVagina
	existingData.KeadaanCervix = input.KeadaanCervix
	existingData.Tujuan = input.Tujuan
	existingData.BiopsiAspirasiJarumHalus = input.BiopsiAspirasiJarumHalus
	existingData.DiagnosaKlinik = input.DiagnosaKlinik
	existingData.KeteranganKlinik = input.KeteranganKlinik
	existingData.HasilPemeriksaanPenunjangLainnya = input.HasilPemeriksaanPenunjangLainnya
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

func (c *permintaanPemeriksaanSitologiMcuControllerStruct) Delete(ctx *gin.Context) {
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
