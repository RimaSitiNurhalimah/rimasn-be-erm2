package pengkajianrisikojatuhdewasa

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// PengkajianRisikoJatuhDewasaController handles HTTP requests for fall risk assessments.
type PengkajianRisikoJatuhDewasaController struct {
	service PengkajianRisikoJatuhDewasaService
}

// NewPengkajianRisikoJatuhDewasaController creates a new controller instance.
func NewPengkajianRisikoJatuhDewasaController(service PengkajianRisikoJatuhDewasaService) *PengkajianRisikoJatuhDewasaController {
	return &PengkajianRisikoJatuhDewasaController{service: service}
}

// ListResponse is a generic struct for list responses.
type ListResponse struct {
	Data      []PengkajianRisikoJatuhDewasa `json:"data"`
	TotalRows int64                         `json:"total_rows"`
}

// CREATE handles the creation of a new fall risk assessment.
func (c *PengkajianRisikoJatuhDewasaController) Create(ctx *gin.Context) {
	var input PengkajianRisikoJatuhDewasa
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := PengkajianRisikoJatuhDewasa{
		ID:                                           time.Now().Format("20060102150405"),
		NoRegistrasi:                                 input.NoRegistrasi,
		NamaPasien:                                   input.NamaPasien,
		NoRm:                                         input.NoRm,
		TglLahir:                                     input.TglLahir,
		JenisKelamin:                                 input.JenisKelamin,
		KdJenisKelamin:                               input.KdJenisKelamin,
		TanggalPengkajian:                            input.TanggalPengkajian,
		JamPengkajian:                                input.JamPengkajian,
		Diagnosa:                                     input.Diagnosa,
		UsiaKurang60:                                 input.UsiaKurang60,
		Usia60Sampai69:                               input.Usia60Sampai69,
		UsiaLebih70:                                  input.UsiaLebih70,
		SkorUsia:                                     input.SkorUsia,
		TidakPernahJatuh:                             input.TidakPernahJatuh,
		PernahJatuhKurang1Tahun:                      input.PernahJatuhKurang1Tahun,
		PernahJatuhLebih1Tahun:                       input.PernahJatuhLebih1Tahun,
		JatuhSaatDirawat:                             input.JatuhSaatDirawat,
		SkorRiwayatJatuh:                             input.SkorRiwayatJatuh,
		Mandiri:                                      input.Mandiri,
		ADLDenganAlatBantu:                           input.ADLDenganAlatBantu,
		ADLDibantuPenuh:                              input.ADLDibantuPenuh,
		SkorAktivitas:                                input.SkorAktivitas,
		MandiriMotorik:                               input.MandiriMotorik,
		MenggunakanAlat:                              input.MenggunakanAlat,
		KoordinasiBuruk:                              input.KoordinasiBuruk,
		SkorMobilitas:                                input.OrientasiBaik,
		SulitMengertiPerintah:                        input.SulitMengertiPerintah,
		GangguanMemori:                               input.GangguanMemori,
		BingungDisorientasi:                          input.BingungDisorientasi,
		SkorKognitif:                                 input.SkorKognitif,
		Teratur:                                      input.Teratur,
		Inkontinensia:                                input.Inkontinensia,
		Nokturia:                                     input.Nokturia,
		UrgensiFrekuensi:                             input.UrgensiFrekuensi,
		SkorPolaBabBak:                               input.SkorPolaBabBak,
		KacamataBukanBiofokal:                        input.KacamataBukanBiofokal,
		KacamataBiofokal:                             input.KacamataBiofokal,
		GangguanPendengaran:                          input.KacamataMultifokal,
		KatarakGlaucoma:                              input.KatarakGlaucoma,
		HampirTidakMelihatButa:                       input.HampirTidakMelihatButa,
		SkorDefisitSensoris:                          input.SkorDefisitSensoris,
		KurangDari4JenisObat:                         input.KurangDari4JenisObat,
		Antihipertensi:                               input.Antihipertensi,
		SedatifNarkotika:                             input.SedatifNarkotika,
		InfusEpidural:                                input.InfusEpidural,
		SkorPengobatan:                               input.SkorPengobatan,
		DiabetesIsk:                                  input.DiabetesIsk,
		GangguanSSPParkinson:                         input.GangguanSSPParkinson,
		PascaBedah024Jam:                             input.PascaBedah024Jam,
		SkorKomorbiditas:                             input.SkorKomorbiditas,
		TotalSkor:                                    input.TotalSkor,
		PastikanBelMudahTerjangkau:       	          input.PastikanBelMudahTerjangkau,
		RodaTempatTidurPosisiTerkunci:                input.RodaTempatTidurPosisiTerkunci,
		PosisikanTempatTidurPadaPosisiTerendah:       input.PosisikanTempatTidurPadaPosisiTerendah,
		PagarPengamanTempatTidurDinaikkan:            input.PagarPengamanTempatTidurDinaikkan,
		LakukanSemuaPedomanRisikoSedang:              input.LakukanSemuaPedomanRisikoSedang,
		PasangkanGelangKhusus:                        input.PasangkanGelangKhusus,
		BeriTandaRisiko:                              input.BeriTandaRisiko,
		LakukanSemuaPedomanRisikoSedangDanRendah:     input.LakukanSemuaPedomanRisikoSedangDanRendah,
		KunjunginDanMonitorPasienSetiap1Jam:          input.KunjunginDanMonitorPasienSetiap1Jam,
		TempatkanPasienPalingDekatDenganNurseStation: input.TempatkanPasienPalingDekatDenganNurseStation,
		KategoriRisiko:                               input.KategoriRisiko,
		Tindakan:                                     input.Tindakan,
		NamaPerawat:                       	    	  input.NamaPerawat,
		NamaPetugasMedis:                  			  input.NamaPetugasMedis,
		TipePetugasMedis:                   		  input.TipePetugasMedis,
		KdPetugasMedis:                        		  input.KdPetugasMedis,
		KdPerawat:                                    input.KdPerawat,
		CreatedAt:                                    time.Now(),
		UpdatedAt:                                    time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Pengkajian Risiko Jatuh Dewasa berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE handles the update of an existing fall risk assessment.
func (c *PengkajianRisikoJatuhDewasaController) Update(ctx *gin.Context) {
	var input PengkajianRisikoJatuhDewasaUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Pengkajian Risiko Jatuh Dewasa berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE handles the deletion of a fall risk assessment by ID.
func (c *PengkajianRisikoJatuhDewasaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Pengkajian Risiko Jatuh Dewasa berhasil dihapus"})
}

// GET BY ID retrieves a fall risk assessment by its ID.
func (c *PengkajianRisikoJatuhDewasaController) GetByID(ctx *gin.Context) {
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

// GET LIST retrieves a paginated list of fall risk assessments.
func (c *PengkajianRisikoJatuhDewasaController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")


	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Gagal mengambil daftar data.",
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRows: totalRows,
		Data:      list,
	})
}