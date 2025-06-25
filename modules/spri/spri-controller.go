package spri

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type SpriController struct {
	service SpriService
}

func NewSpriController(service SpriService) *SpriController {
	return &SpriController{
		service: service,
	}
}

func (c *SpriController) Create(ctx *gin.Context) {
	var input SpriCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	// if input.KategoriPasien != "umum" && input.KategoriPasien != "bpjs" {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Jenis pelayanan harus 'umum' atau 'bpjs'"})
	// 	return
	// }

	newspri := &Spri{
		NoRegistrasi:      input.NoRegistrasi,
		NoKartu:           input.NoKartu,
		NoRm:              input.NoRm,
		KdDokter:          input.KdDokter,
		KategoriPasien:    input.KategoriPasien,
		NamaDokter:        input.NamaDokter,
		KodeDiagnosa:      input.KodeDiagnosa,
		NamaDiagnosa:      input.NamaDiagnosa,
		KdUnitLayanan:     input.KdUnitLayanan,
		NamaUnitLayanan:   input.NamaUnitLayanan,
		TglSpri:           input.TglSpri,
		TglRencanaKontrol: input.TglRencanaKontrol,
		NoSep:             input.NoSep,
		KdInstalasi:       input.KdInstalasi,
		Keterangan:        input.Keterangan,
	}

	if input.KategoriPasien != "bpjs" && input.KategoriPasien != "Bpjs" && input.KategoriPasien != "BPJS" {
		dokterStr := fmt.Sprintf("%03d", input.KdDokter)
		unitStr := fmt.Sprintf("%03s", input.KdUnitLayanan)
		currentDate := time.Now().Format("060102")

		lastSpri, err := c.service.GetLastSpri(dokterStr + unitStr + currentDate)
		if err != nil {
			newspri.NoSpri = dokterStr + unitStr + currentDate + "001"
		} else {
			lastUrut := lastSpri.NoSpri[len(lastSpri.NoSpri)-3:]
			lastUrutInt, _ := strconv.Atoi(lastUrut)
			newUrut := fmt.Sprintf("%03d", lastUrutInt+1)

			newspri.NoSpri = dokterStr + unitStr + currentDate + newUrut
		}
	} else if input.KategoriPasien == "bpjs" || input.KategoriPasien == "Bpjs" || input.KategoriPasien == "BPJS" {
		if input.NoSpri == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor SPRI harus diisi untuk kategori pasien BPJS"})
			return
		}
		newspri.NoSpri = input.NoSpri
	}

	if err := c.service.Create(newspri); err != nil {
		if strings.Contains(err.Error(), "sudah terdaftar") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Terjadi kesalahan: %v", err.Error())})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"no_spri":             newspri.NoSpri,
			"tgl_spri":            input.TglSpri,
			"tgl_rencana_kontrol": input.TglRencanaKontrol,
			"no_sep":              input.NoSep,
			"kateogri_pasien":     input.KategoriPasien,
			"no_registrasi":       input.NoRegistrasi,
			"no_kartu":            input.NoKartu,
			"no_rm":               input.NoRm,
			"kd_dokter":           input.KdDokter,
			"nama_dokter":         input.NamaDokter,
			"kode_diagnosa":       input.KodeDiagnosa,
			"nama_diagnosa":       input.NamaDiagnosa,
			"kd_unit_layanan":     input.KdUnitLayanan,
			"nama_unit_layanan":   input.NamaUnitLayanan,
			"kd_instalasi":        input.KdInstalasi,
			"keterangan":          input.Keterangan,
		},
	})
}

func (c *SpriController) GetByNoSpri(ctx *gin.Context) {
	noSpri := ctx.Param("no_spri")
	if noSpri == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor SPRI harus diisi"})
		return
	}

	result, err := c.service.GetByNoSpri(noSpri)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data SPRI tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *SpriController) GetByNoRm(ctx *gin.Context) {
	noSpri := ctx.Param("no_rm")
	if noSpri == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No RM harus diisi"})
		return
	}

	result, err := c.service.GetByNoRm(noSpri)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *SpriController) GetList(ctx *gin.Context) {
	// limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter limit tidak valid"})
	// 	return
	// }

	// offset, err := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter offset tidak valid"})
	// 	return
	// }

	TglRencanaKontrol := ctx.DefaultQuery("tanggal_rencana_kontrol", "")

	// page, err := strconv.Atoi(ctx.DefaultQuery("page", "0"))
	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter page tidak valid"})
	// 	return
	// }

	// if limit < 0 {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter limit tidak boleh negatif"})
	// 	return
	// }

	// if offset < 0 {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter offset tidak boleh negatif"})
	// 	return
	// }

	// if page < 0 {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter page tidak boleh negatif"})
	// 	return
	// }

	result, totalRow, err := c.service.GetList(TglRencanaKontrol)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Terjadi kesalahan saat mengambil data SPRI"})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []Spri{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *SpriController) Update(ctx *gin.Context) {
	var input SpriUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi di body"})
		return
	}

	spri, err := c.service.GetByNoRegistrasi(input.NoRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data SPRI tidak ditemukan"})
		return
	}

	spri.NoRegistrasi = input.NoRegistrasi
	spri.NoKartu = input.NoKartu
	spri.NoSpri = input.NoSpri
	spri.NoRm = input.NoRm
	spri.KdDokter = input.KdDokter
	spri.NamaDokter = input.NamaDokter
	spri.KodeDiagnosa = input.KodeDiagnosa
	spri.NamaDiagnosa = input.NamaDiagnosa
	spri.KdUnitLayanan = input.KdUnitLayanan
	spri.NamaUnitLayanan = input.NamaUnitLayanan
	spri.KategoriPasien = input.KategoriPasien
	spri.KdInstalasi = input.KdInstalasi
	spri.Keterangan = input.Keterangan
	spri.TglSpri = input.TglSpri
	spri.TglRencanaKontrol = input.TglRencanaKontrol
	spri.NoSep = input.NoSep

	if err := c.service.Update(spri); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui SPRI"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"no_spri":             spri.NoSpri,
			"tgl_spri":            input.TglSpri,
			"tgl_rencana_kontrol": input.TglRencanaKontrol,
			"no_rm":               spri.NoRm,
			"no_sep":              input.NoSep,
			"kategori_pasien":     spri.KategoriPasien,
			"no_registrasi":       spri.NoRegistrasi,
			"no_kartu":            spri.NoKartu,
			"kd_dokter":           spri.KdDokter,
			"nama_dokter":         spri.NamaDokter,
			"kode_diagnosa":       input.KodeDiagnosa,
			"nama_diagnosa":       input.NamaDiagnosa,
			"kd_unit_layanan":     spri.KdUnitLayanan,
			"nama_unit_layanan":   spri.NamaUnitLayanan,
			"kd_instalasi":        spri.KdInstalasi,
			"keterangan":          spri.Keterangan,
		},
	})
}

func (c *SpriController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi"})
		return
	}

	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data SPRI tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *SpriController) Delete(ctx *gin.Context) {
	noSpri := ctx.Param("no_spri")
	if noSpri == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor SPRI harus diisi"})
		return
	}

	// Cek apakah data SPRI ada sebelum dihapus
	_, err := c.service.GetByNoSpri(noSpri)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data SPRI tidak ditemukan"})
		return
	}

	// Hapus data SPRI
	if err := c.service.Delete(noSpri); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data SPRI"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data SPRI berhasil dihapus",
	})
}
