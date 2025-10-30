package laporanpengujiankesehatanmcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type LaporanPengujianKesehatanMCUController struct {
	service LaporanPengujianKesehatanMCUService
}

func NewLaporanPengujianKesehatanMCUController(service LaporanPengujianKesehatanMCUService) *LaporanPengujianKesehatanMCUController {
	return &LaporanPengujianKesehatanMCUController{service: service}
}

// CREATE
func (c *LaporanPengujianKesehatanMCUController) Create(ctx *gin.Context) {
	var input LaporanPengujianKesehatanMCU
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


	data := LaporanPengujianKesehatanMCU{
	ID:                          input.ID,
	IdItem:                      input.IdItem,
	NoRM:                        input.NoRM,
	NoRegistrasi:                input.NoRegistrasi,
	NoKwitansi:                  input.NoKwitansi,
	NIP:                         input.NIP,
	NomorHp:                     input.NomorHp,
	JabatanNegaraDokterMenguji:  input.JabatanNegaraDokterMenguji,
	KdDokterPenguji:             input.KdDokterPenguji,
	DokterMusyawarah:            input.DokterMusyawarah,
	Permintaan:                  input.Permintaan,
	MaksudPengujian:             input.MaksudPengujian,
	Nama:                        input.Nama,
	NamaKecil:                   input.NamaKecil,
	NomorDaftar:                 input.NomorDaftar,
	TempatTanggalLahir:          input.TempatTanggalLahir,
	JabatanSekarang:             input.JabatanSekarang,
	Alamat:                      input.Alamat,
	Agama:                       input.Agama,
	Bangsa:                      input.Bangsa,
	SukuBangsa:                  input.SukuBangsa,
	StatusKawin:                 input.StatusKawin,
	PendidikanTerakhir:          input.PendidikanTerakhir,
	TempatPemeriksaan:           input.TempatPemeriksaan,
	TanggalPemeriksaan:          input.TanggalPemeriksaan,
	SaudaraMerasaSehat:          input.SaudaraMerasaSehat,
	SaudaraMengerjakanPekerjaan: input.SaudaraMengerjakanPekerjaan,
	SaudaraMenderitaBatuk:       input.SaudaraMenderitaBatuk,
	SaudaraMenderitaPanas:       input.SaudaraMenderitaPanas,
	PunyaPenyakitTurunTemurun:   input.PunyaPenyakitTurunTemurun,
	PenyakitDisuntikUntuk:       input.PenyakitDisuntikUntuk,
	KecelakaanDialami:           input.KecelakaanDialami,
	BagianDibedah:               input.BagianDibedah,
	PernahPengobatan5Tahun:      input.PernahPengobatan5Tahun,
	PernahPeriksaTentara:        input.PernahPeriksaTentara,
	PernahPeriksaAsuransi:       input.PernahPeriksaAsuransi,
	TandaTanganPasien:           input.TandaTanganPasien,
	Tinggi:                      input.Tinggi,
	Berat:                       input.Berat,
	LingkarDadaTarikNafas:       input.LingkarDadaTarikNafas,
	LingkarDadaHembusNafas:      input.LingkarDadaHembusNafas,
	Perut:                       input.Perut,
	Leher:                       input.Leher,
	Kecerdasan:                  input.Kecerdasan,
	SehatAtauKurangSehat:        input.SehatAtauKurangSehat,
	MudaAtauTua:                 input.MudaAtauTua,
	GemukAtauKurus:              input.GemukAtauKurus,
	BentukBadan:                 input.BentukBadan,
	KeadaanKulit:                input.KeadaanKulit,
	Parut:                       input.Parut,
	SelaputLendir:               input.SelaputLendir,
	SuleBicip:                   input.SuleBicip,
	Ketiak:                      input.Ketiak,
	LipatPaha:                   input.LipatPaha,
	KetajamanMataKanan:          input.KetajamanMataKanan,
	KetajamanMataKiri:           input.KetajamanMataKiri,
	LuasPenglihatan:             input.LuasPenglihatan,
	ReflekMataKanan:             input.ReflekMataKanan,
	ReflekMataKiri:              input.ReflekMataKiri,
	GendangTelingaKanan:         input.GendangTelingaKanan,
	GendangTelingaKiri:          input.GendangTelingaKiri,
	DenganKacaMataKanan:         input.DenganKacaMataKanan,
	DenganKacaMataKiri:          input.DenganKacaMataKiri,
	PendengaranKanan:            input.PendengaranKanan,
	PendengaranKiri:             input.PendengaranKiri,
	Hidung:                      input.Hidung,
	Gigi:                        input.Gigi,
	JumlahGigiHilang:            input.JumlahGigiHilang,
	LeherGondok:                 input.LeherGondok,
	Hiliran:                     input.Hiliran,
	Tenggorokan:                 input.Tenggorokan,
	DadaSetangkup:               input.DadaSetangkup,
	TidakSetangkup:              input.TidakSetangkup,
	Bernafas:                    input.Bernafas,
	ParuKetok:                   input.ParuKetok,
	ParuDengar:                  input.ParuDengar,
	UjungJantung:                input.UjungJantung,
	DarahDiastolik:              input.DarahDiastolik,
	DarahSistolik:               input.DarahSistolik,
	BatasJantung:                input.BatasJantung,
	BunyiJantung:                input.BunyiJantung,
	DetikJantung:                input.DetikJantung,
	DenyutNadiIstirahat:         input.DenyutNadiIstirahat,
	DenyutNadiSesudahGerak:      input.DenyutNadiSesudahGerak,
	DenyutNadiSetelah1Menit:     input.DenyutNadiSetelah1Menit,
	KwalitetNadi:                input.KwalitetNadi,
	PerutRaba:                   input.PerutRaba,
	Hati:                        input.Hati,
	Limpa:                       input.Limpa,
	Ginjal:                      input.Ginjal,
	Burut:                       input.Burut,
	Anus:                        input.Anus,
	Hydrosele:                   input.Hydrosele,
	Varicocel:                   input.Varicocel,
	Ulcera:                      input.Ulcera,
	Gonorrhoea:                  input.Gonorrhoea,
	Haid:                        input.Haid,
	Genitalia:                   input.Genitalia,
	ReflekLutut:                 input.ReflekLutut,
	ReflekTumit:                 input.ReflekTumit,
	ReflekTelapakKaki:           input.ReflekTelapakKaki,
	Romberg:                     input.Romberg,
	Varices:                     input.Varices,
	JariKakiPalu:                input.JariKakiPalu,
	CatatanLain:                 input.CatatanLain,
	PunggungTulangBelakang:      input.PunggungTulangBelakang,
	UrineLengkap:                input.UrineLengkap,
	ReaksiWaserman:              input.ReaksiWaserman,
	PemeriksaanDarah:            input.PemeriksaanDarah,
	GambarRontgen:               input.GambarRontgen,
	PemeriksaanTinja:            input.PemeriksaanTinja,
	CatatanIstimewa:             input.CatatanIstimewa,
	KelainanDapatDiperbaiki:     input.KelainanDapatDiperbaiki,
	KesanUmum:                   input.KesanUmum,
	DiterimaBaik:                input.DiterimaBaik,
	TidakDiterima:               input.TidakDiterima,
	BaikSemuaJabatan:            input.BaikSemuaJabatan,
	BaikTataUsaha:               input.BaikTataUsaha,
	BaikJabatanTertentu:         input.BaikJabatanTertentu,
	TidakBaikSemuaJabatan:       input.TidakBaikSemuaJabatan,
	Kelonggaran1:                input.Kelonggaran1,
	Kelonggaran2:                input.Kelonggaran2,
	Catatan:                     input.Catatan,
	Ketua:                       input.Ketua,
	TandaTanganKetua:            input.TandaTanganKetua,
	KetuaTanggal:                input.KetuaTanggal,
	Anggota1:                    input.Anggota1,
	TandaTanganAnggota1:         input.TandaTanganAnggota1,
	Anggota1Tanggal:             input.Anggota1Tanggal,
	Anggota2:                    input.Anggota2,
	TandaTanganAnggota2:         input.TandaTanganAnggota2,
	Anggota2Tanggal:             input.Anggota2Tanggal,
	Anggota3:                    input.Anggota3,
	TandaTanganAnggota3:         input.TandaTanganAnggota3,
	Anggota3Tanggal:             input.Anggota3Tanggal,
	Anggota4:                    input.Anggota4,
	TandaTanganAnggota4:         input.TandaTanganAnggota4,
	Anggota4Tanggal:             input.Anggota4Tanggal,
	TanggalHasilPemeriksaan:     input.TanggalHasilPemeriksaan,
	KetuaMajelisPenguji:         input.KetuaMajelisPenguji,
	SalinanLaporanDikirimKepada: input.SalinanLaporanDikirimKepada,
	NamaPetugasMedis:            input.NamaPetugasMedis,
	TipePetugasMedis:            input.TipePetugasMedis,
	KdPetugasMedis:              input.KdPetugasMedis,
	Kesimpulan:                  input.Kesimpulan,
	TanggalDibuat:               input.TanggalDibuat,
	DokterSpesialisJantung:      input.DokterSpesialisJantung,
	KdDokter:                    input.KdDokter,
	HasilUmumMCU:                input.HasilUmumMCU,
	CreatedAt:                   time.Now(),
	UpdatedAt:                   time.Now(),
}


	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Laporan Pengujian Kesehatan MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *LaporanPengujianKesehatanMCUController) Update(ctx *gin.Context) {
	var input LaporanPengujianKesehatanMCUUpdate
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
		"message": "Laporan Pengujian Kesehatan MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *LaporanPengujianKesehatanMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Laporan Pengujian Kesehatan MCU berhasil dihapus"})
}

// GET BY ID
func (c *LaporanPengujianKesehatanMCUController) GetByID(ctx *gin.Context) {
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
	Data     []LaporanPengujianKesehatanMCU `json:"data"`
}

func (c *LaporanPengujianKesehatanMCUController) GetList(ctx *gin.Context) {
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
