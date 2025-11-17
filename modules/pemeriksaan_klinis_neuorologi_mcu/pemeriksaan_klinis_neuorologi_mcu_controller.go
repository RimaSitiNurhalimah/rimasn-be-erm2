package pemeriksaanklinisneuorologimcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PemeriksaanKlinisNeuorologiMCUController struct {
	service PemeriksaanKlinisNeuorologiMCUService
}

func NewPemeriksaanKlinisNeuorologiMCUController(service PemeriksaanKlinisNeuorologiMCUService) *PemeriksaanKlinisNeuorologiMCUController {
	return &PemeriksaanKlinisNeuorologiMCUController{service: service}
}

// CREATE
func (c *PemeriksaanKlinisNeuorologiMCUController) Create(ctx *gin.Context) {
	var input PemeriksaanKlinisNeuorologiMCU
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRM == "" {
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


	data := PemeriksaanKlinisNeuorologiMCU{
		ID:                      input.ID,
		IdItem:                  input.IdItem,
		NoRM:                    input.NoRM,
		NoRegistrasi:            input.NoRegistrasi,
		Nama:                    input.Nama,
		Usia:                    input.Usia,
		JenisKelamin:            input.JenisKelamin,
		KdJenisKelamin:          input.KdJenisKelamin,
		PendidikanTerakhir:      input.PendidikanTerakhir,
		PekerjaanTerakhir:       input.PekerjaanTerakhir,
		StatusPerkawinan:        input.StatusPerkawinan,
		KehidupanSekarang:       input.KehidupanSekarang,
		KecekatanTangan:         input.KecekatanTangan,
		Keluhan:                 input.Keluhan,
		Onset:                   input.Onset,
		GangguanPenghidu:        input.GangguanPenghidu,
		GangguanPenglihatan:     input.GangguanPenglihatan,
		GangguanPengecapan:      input.GangguanPengecapan,
		GangguanPendengaran:     input.GangguanPendengaran,
		GangguanKulit:           input.GangguanKulit,
		Berdenyut:               input.Berdenyut,
		RasaTerikat:             input.RasaTerikat,
		DitusukTusuk:            input.DitusukTusuk,
		NyeriLeher:              input.NyeriLeher,
		NyeriPunggung:           input.NyeriPunggung,
		PusingBerputar:          input.PusingBerputar,
		Dizziness:               input.Dizziness,
		KeseimbanganBerjalan:    input.KeseimbanganBerjalan,
		KeseimbanganPosisi:      input.KeseimbanganPosisi,
		KeseimbanganBerputar:    input.KeseimbanganBerputar,
		SeringJatuh:             input.SeringJatuh,
		Tremor:                  input.Tremor,
		Dystonia:                input.Dystonia,
		Athetosis:               input.Athetosis,
		Khorea:                  input.Khorea,
		Ballismus:               input.Ballismus,
		Spasme:                  input.Spasme,
		KelemahanAnggotaGerak:   input.KelemahanAnggotaGerak,
		Kesemutan:               input.Kesemutan,
		BowelAtauBladder:        input.BowelAtauBladder,
		GangguanTidur:           input.GangguanTidur,
		RiwayatMedikUmum:        input.RiwayatMedikUmum,
		RiwayatNeurologiUmum:    input.RiwayatNeurologiUmum,
		RiwayatNeurobehavior:    input.RiwayatNeurobehavior,
		RiwayatPsikiatrik:       input.RiwayatPsikiatrik,
		RiwayatKeracunan:        input.RiwayatKeracunan,
		RiwayatKeluarga:         input.RiwayatKeluarga,
		Kesadaran:               input.Kesadaran,
		NerviKranial:            input.NerviKranial,
		Motorik:                 input.Motorik,
		Kekuatan:                input.Kekuatan,
		Tonus:                   input.Tonus,
		Trofi:                   input.Trofi,
		Sensorik:                input.Sensorik,
		Exteroseptik:            input.Exteroseptik,
		Enteroseptik:            input.Enteroseptik,
		SistemOtonom:            input.SistemOtonom,
		ReflekPrimitive:         input.ReflekPrimitive,
		FingerTappingTest:       input.FingerTappingTest,
		ReflekTendon:            input.ReflekTendon,
		Fisiologis:              input.Fisiologis,
		Patologis:               input.Patologis,
		Koordinasi:              input.Koordinasi,
		CaraBerjalan:            input.CaraBerjalan,
		Saran:                   input.Saran,
		TtdDokterSpesialisSaraf: input.TtdDokterSpesialisSaraf,
		KdDokterSpesialisSaraf:  input.KdDokterSpesialisSaraf,
		NamaPetugasMedis:        input.NamaPetugasMedis,
		TipePetugasMedis:        input.TipePetugasMedis,
		KdPetugasMedis:          input.KdPetugasMedis,
		Kesimpulan:              input.Kesimpulan,
		TanggalDibuat:           input.TanggalDibuat,
		HasilUmumMCU:            input.HasilUmumMCU,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Pemeriksaan Klinis Neuorologi MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *PemeriksaanKlinisNeuorologiMCUController) Update(ctx *gin.Context) {
	var input PemeriksaanKlinisNeuorologiMCUUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRM == "" {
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


	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Pemeriksaan Klinis Neuorologi MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *PemeriksaanKlinisNeuorologiMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Pemeriksaan Klinis Neuorologi MCU berhasil dihapus"})
}

// GET BY ID
func (c *PemeriksaanKlinisNeuorologiMCUController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

// GET LIST
type ListResponse struct {
	TotalRow int64                          `json:"total_row"`
	Data     []PemeriksaanKlinisNeuorologiMCU `json:"data"`
}

func (c *PemeriksaanKlinisNeuorologiMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	idItem := ctx.DefaultQuery("id_item", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order, idItem)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}
