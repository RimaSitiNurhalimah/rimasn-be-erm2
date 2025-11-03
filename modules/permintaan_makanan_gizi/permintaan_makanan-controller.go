package permintaan_makanan

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermintaanMakananController struct {
	service PermintaanMakananService
}

func NewPermintaanMakananController(service PermintaanMakananService) *PermintaanMakananController {
	return &PermintaanMakananController{
		service: service,
	}
}

func (c *PermintaanMakananController) Create(ctx *gin.Context) {
	var input PermintaanMakananCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	permintaan, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permintaan)
}

func (c *PermintaanMakananController) Update(ctx *gin.Context) {
	var input PermintaanMakananUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	permintaan, err := c.service.Update(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permintaan)
}

func (c *PermintaanMakananController) Delete(ctx *gin.Context) {
	id := ctx.Param("nomor_order")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PermintaanMakananController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	ruangRawat := ctx.Query("ruang_rawat")
	search := ctx.Query("search")
	noRegistrasi := ctx.Query("no_registrasi")
	kdPetugasMedis, _ := strconv.ParseInt(ctx.Query("kd_petugas_medis"), 10, 64)
	statusOrder := ctx.Query("status_order")

	// Jika ada filter no_registrasi, return data order dengan data pasien
	if noRegistrasi != "" {
		ordersWithPasien, totalRow, err := c.service.GetListWithPasien(limit, offset, page, ruangRawat, search, kdPetugasMedis, noRegistrasi)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"data":      ordersWithPasien,
			"total_row": totalRow,
		})
		return
	}

	// Jika tidak ada filter no_registrasi, return data order makanan seperti biasa
	permintaan, totalRow, err := c.service.GetList(limit, offset, page, ruangRawat, search, kdPetugasMedis, statusOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      permintaan,
		"total_row": totalRow,
	})
}

func (c *PermintaanMakananController) GetByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	kdPetugasMedis, _ := strconv.ParseInt(ctx.Query("kd_petugas_medis"), 10, 64)

	permintaan, err := c.service.GetByNomorOrder(nomorOrder, kdPetugasMedis)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permintaan)
}

func (c *PermintaanMakananController) GetByRuangRawat(ctx *gin.Context) {
	ruangRawat := ctx.Param("ruang_rawat")

	permintaan, err := c.service.GetByRuangRawat(ruangRawat)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permintaan)
}

// Pasien Permintaan Gizi Controller Methods
func (c *PermintaanMakananController) CreatePasien(ctx *gin.Context) {
	var input PasienPermintaanGiziCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pasien, err := c.service.CreatePasien(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) UpdatePasien(ctx *gin.Context) {
	var input PasienPermintaanGiziUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pasien, err := c.service.UpdatePasien(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) DeletePasien(ctx *gin.Context) {
	nomorOrder := ctx.Param("id")
	if err := c.service.DeletePasien(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PermintaanMakananController) GetListPasien(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRM := ctx.Query("no_rm")
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")

	pasien, totalRow, err := c.service.GetListPasien(limit, offset, page, noRM, noRegistrasi, search)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      pasien,
		"total_row": totalRow,
	})
}

func (c *PermintaanMakananController) GetPasienByID(ctx *gin.Context) {
	id := ctx.Param("id")

	pasien, err := c.service.GetPasienByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) GetPasienByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	pasien, err := c.service.GetPasienByNomorOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) GetPasienByNoRM(ctx *gin.Context) {
	noRM := ctx.Param("no_rm")

	pasien, err := c.service.GetPasienByNoRM(noRM)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) GetPasienByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	pasien, err := c.service.GetPasienByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pasien)
}

func (c *PermintaanMakananController) PublishPermintaanMakanan(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	// Publish permintaan makanan
	if err := c.service.PublishPermintaanMakanan(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Permintaan makanan berhasil dikirim ke gizi",
	})
}

func (c *PermintaanMakananController) UpdateDiterimaAdm(ctx *gin.Context) {
	var input UpdateDiterimaAdm

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	err := c.service.UpdateDiterimaAdm(input.NomorOrder, input.DiterimaAdm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status diterima adm berhasil diperbarui",
	})
}

func (c *PermintaanMakananController) UpdateSelesaiAdm(ctx *gin.Context) {
	var input UpdateSelesaiAdm

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	err := c.service.UpdateSelesaiAdm(input.NomorOrder, input.SelesaiAdm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status selesai adm berhasil diperbarui",
	})
}

func (c *PermintaanMakananController) UpdateCeklisAdm(ctx *gin.Context) {
	var input UpdateCeklisAdm

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	err := c.service.UpdateCeklisAdm(input.Id, input.CeklisAdm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status ceklis adm berhasil diperbarui",
	})
}

func (c *PermintaanMakananController) UpdateCeklisAlatMakanGizi(ctx *gin.Context) {
	var input UpdateCeklisAlatMakanGizi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	err := c.service.UpdateCeklisAlatMakanGizi(input.Id, input.CeklisAlatMakan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status ceklis alat makan berhasil diperbarui",
	})
}

func (c *PermintaanMakananController) UpdateStatusPengembalian(ctx *gin.Context) {
	var input UpdateStatusPengembalian

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	err := c.service.UpdateStatusPengembalian(input.NomorOrder, input.StatusPengembalianAlat, input.PengembalianAlat)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status pengembalian berhasil diperbarui",
	})
}
