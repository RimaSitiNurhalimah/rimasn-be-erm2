package PengkajianAwalKeperawatanRawatInapJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// PengkajianAwalKeperawatanRawatInapJantungController mendefinisikan interface untuk handler HTTP.
type PengkajianAwalKeperawatanRawatInapJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

// ListRespon adalah struktur untuk respons daftar data.
type ListRespon struct {
	TotalRow int64                                       `json:"total_row"`
	Data     []PengkajianAwalKeperawatanRawatInapJantung `json:"data"`
}

type pengkajianAwalKeperawatanRawatInapJantungControllerStruct struct {
	service PengkajianAwalKeperawatanRawatInapJantungService
}

// NewPengkajianAwalKeperawatanRawatInapJantungController adalah constructor untuk controller.
func NewPengkajianAwalKeperawatanRawatInapJantungController(service PengkajianAwalKeperawatanRawatInapJantungService) PengkajianAwalKeperawatanRawatInapJantungController {
	return &pengkajianAwalKeperawatanRawatInapJantungControllerStruct{
		service: service,
	}
}

// Create menangani permintaan untuk membuat data pengkajian baru.
func (c *pengkajianAwalKeperawatanRawatInapJantungControllerStruct) Create(ctx *gin.Context) {
	var input PengkajianAwalKeperawatanRawatInapJantungCreate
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

	newData := &PengkajianAwalKeperawatanRawatInapJantung{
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
		Tanggal:                        input.Tanggal,
		Agama:                          input.Agama,
		JamDatang:                      input.JamDatang,
		JamPengkajian:                  input.JamPengkajian,
		GolDarah:                       input.GolDarah,
		Pendidikan:                     input.Pendidikan,
		SumberData:                     input.SumberData,
		SumberDataLainnya:              input.SumberDataLainnya,
		Rujukan:                        input.Rujukan,
		RS:                             input.RS,
		DiagnosisRujukan:               input.DiagnosisRujukan,
		KeluhanUtama:                   input.KeluhanUtama,
		RiwayatPenyakitSekarang:        input.RiwayatPenyakitSekarang,
		RiwayatPenyakitLalu:            input.RiwayatPenyakitLalu,
		Penyakit:                       input.Penyakit,
		PernahDirawat:                  input.PernahDirawat,
		Diagnosis:                      input.Diagnosis,
		Kapan:                          input.Kapan,
		PernahDiOperasi:                input.PernahDiOperasi,
		JenisOperasi:                   input.JenisOperasi,
		MasihDalamPengobatan:           input.MasihDalamPengobatan,
		Obat:                           input.Obat,
		RiwayatPenyakitKeluarga:        input.RiwayatPenyakitKeluarga,
		RiwayatPenyakitKeluargaLainnya: input.RiwayatPenyakitKeluargaLainnya,
		KetergantunganTerhadap:         input.KetergantunganTerhadap,
		KetergantunganTerhadapLainnya:  input.KetergantunganTerhadapLainnya,
		RiwayatPekerjaan:               input.RiwayatPekerjaan,
		RiwayatPekerjaanSebutkan:       input.RiwayatPekerjaanSebutkan,
		RiwayatAlergi:                  input.RiwayatAlergi,
		Makanan:                        input.Makanan,
		RiwayatAlergiLainnya:           input.RiwayatAlergiLainnya,
		Reaksi:                         input.Reaksi,
		TD:                             input.TD,
		Nadi:                           input.Nadi,
		P:                              input.P,
		Suhu:                           input.Suhu,
		Keluhan:                        input.Keluhan,
		KeluhanSebutkan:                input.KeluhanSebutkan,
		PembatasanMakanan:              input.PembatasanMakanan,
		PembatasanMakananSebutkan:      input.PembatasanMakananSebutkan,
		GigiPalsu:                      input.GigiPalsu,
		Mual:                           input.Mual,
		BB:                             input.BB,
		TB:                             input.TB,
		Pendengaran:                    input.Pendengaran,
		PendengaranSebutkan:            input.PendengaranSebutkan,
		Penglihatan:                    input.Penglihatan,
		PenglihatanSebutkan:            input.PenglihatanSebutkan,
		Defekasi:                       input.Defekasi,
		DefekasiSebutkan:               input.DefekasiSebutkan,
		Miksi:                          input.Miksi,
		MiksiSebutkan:                  input.MiksiSebutkan,
		KeadaanKulit:                   input.KeadaanKulit,
		KeadaanKulitSebutkan:           input.KeadaanKulitSebutkan,
		SkorNorton:                     input.SkorNorton,
		RisikoDekubitus:                input.RisikoDekubitus,
		LokasiLuka:                     input.LokasiLuka,
		PemeriksaanFisik:               input.PemeriksaanFisik,
		TerlampirFormPemeriksaan:       input.TerlampirFormPemeriksaan,
		StatusPsikologi:                input.StatusPsikologi,
		StatusPsikologiLainnya:         input.StatusPsikologiLainnya,
		HubunganPasien:                 input.HubunganPasien,
		TempatTinggal:                  input.TempatTinggal,
		TempatTinggalLainnya:           input.TempatTinggalLainnya,
		KerabatDekat:                   input.KerabatDekat,
		Hubungan:                       input.Hubungan,
		Telepon:                        input.Telepon,
		KegiatanKeagamaan:              input.KegiatanKeagamaan,
		KegiatanSpiritual:              input.KegiatanSpiritual,
		TerdapatHambatan:               input.TerdapatHambatan,
		TerdapatHambatanLainnya:        input.TerdapatHambatanLainnya,
		DibutuhkanPenerjemah:           input.DibutuhkanPenerjemah,
		DibutuhkanPenerjemahSebutkan:   input.DibutuhkanPenerjemahSebutkan,
		KebutuhanEdukasi:               input.KebutuhanEdukasi,
		TindakanKeperawatan:            input.TindakanKeperawatan,
		LainLain:                       input.LainLain,
		BersediaDikunjungi:             input.BersediaDikunjungi,
		RisikoCedera:                   input.RisikoCedera,
		AktivitasMobilisasi:            input.AktivitasMobilisasi,
		AktivitasMobilisasiSebutkan:    input.AktivitasMobilisasiSebutkan,
		AlatBantuJalan:                 input.AlatBantuJalan,
		Nyeri:                          input.Nyeri,
		Lokasi:                         input.Lokasi,
		Frekuensi:                      input.Frekuensi,
		Durasi:                         input.Durasi,
		NyeriHilang:                    input.NyeriHilang,
		NyeriHilangSebutkan:            input.NyeriHilangSebutkan,
		Parameter:                      input.Parameter,
		Skor:                           input.Skor,
		SudahDiLaporkanKeNutrisionis:   input.SudahDiLaporkanKeNutrisionis,
		Jam:                            input.Jam,
		MasalahKeperawatan:             input.MasalahKeperawatan,
		TujuanTerukur:                  input.TujuanTerukur,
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

// GetByID menangani permintaan untuk mendapatkan data berdasarkan ID.
func (c *pengkajianAwalKeperawatanRawatInapJantungControllerStruct) GetByID(ctx *gin.Context) {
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

// GetList menangani permintaan untuk mendapatkan daftar data dengan paginasi dan filter.
func (c *pengkajianAwalKeperawatanRawatInapJantungControllerStruct) GetList(ctx *gin.Context) {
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

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update menangani permintaan untuk memperbarui data yang sudah ada.
func (c *pengkajianAwalKeperawatanRawatInapJantungControllerStruct) Update(ctx *gin.Context) {
	var input PengkajianAwalKeperawatanRawatInapJantungUpdate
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

	// Memperbarui semua field yang relevan
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.Tanggal = input.Tanggal
	existingData.Agama = input.Agama
	existingData.JamDatang = input.JamDatang
	existingData.JamPengkajian = input.JamPengkajian
	existingData.GolDarah = input.GolDarah
	existingData.Pendidikan = input.Pendidikan
	existingData.SumberData = input.SumberData
	existingData.SumberDataLainnya = input.SumberDataLainnya
	existingData.Rujukan = input.Rujukan
	existingData.RS = input.RS
	existingData.DiagnosisRujukan = input.DiagnosisRujukan
	existingData.KeluhanUtama = input.KeluhanUtama
	existingData.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	existingData.RiwayatPenyakitLalu = input.RiwayatPenyakitLalu
	existingData.Penyakit = input.Penyakit
	existingData.PernahDirawat = input.PernahDirawat
	existingData.Diagnosis = input.Diagnosis
	existingData.Kapan = input.Kapan
	existingData.PernahDiOperasi = input.PernahDiOperasi
	existingData.JenisOperasi = input.JenisOperasi
	existingData.MasihDalamPengobatan = input.MasihDalamPengobatan
	existingData.Obat = input.Obat
	existingData.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	existingData.RiwayatPenyakitKeluargaLainnya = input.RiwayatPenyakitKeluargaLainnya
	existingData.KetergantunganTerhadap = input.KetergantunganTerhadap
	existingData.KetergantunganTerhadapLainnya = input.KetergantunganTerhadapLainnya
	existingData.RiwayatPekerjaan = input.RiwayatPekerjaan
	existingData.RiwayatPekerjaanSebutkan = input.RiwayatPekerjaanSebutkan
	existingData.RiwayatAlergi = input.RiwayatAlergi
	existingData.Makanan = input.Makanan
	existingData.RiwayatAlergiLainnya = input.RiwayatAlergiLainnya
	existingData.Reaksi = input.Reaksi
	existingData.TD = input.TD
	existingData.Nadi = input.Nadi
	existingData.P = input.P
	existingData.Suhu = input.Suhu
	existingData.Keluhan = input.Keluhan
	existingData.KeluhanSebutkan = input.KeluhanSebutkan
	existingData.PembatasanMakanan = input.PembatasanMakanan
	existingData.PembatasanMakananSebutkan = input.PembatasanMakananSebutkan
	existingData.GigiPalsu = input.GigiPalsu
	existingData.Mual = input.Mual
	existingData.BB = input.BB
	existingData.TB = input.TB
	existingData.Pendengaran = input.Pendengaran
	existingData.PendengaranSebutkan = input.PendengaranSebutkan
	existingData.Penglihatan = input.Penglihatan
	existingData.PenglihatanSebutkan = input.PenglihatanSebutkan
	existingData.Defekasi = input.Defekasi
	existingData.DefekasiSebutkan = input.DefekasiSebutkan
	existingData.Miksi = input.Miksi
	existingData.MiksiSebutkan = input.MiksiSebutkan
	existingData.KeadaanKulit = input.KeadaanKulit
	existingData.KeadaanKulitSebutkan = input.KeadaanKulitSebutkan
	existingData.SkorNorton = input.SkorNorton
	existingData.RisikoDekubitus = input.RisikoDekubitus
	existingData.LokasiLuka = input.LokasiLuka
	existingData.PemeriksaanFisik = input.PemeriksaanFisik
	existingData.TerlampirFormPemeriksaan = input.TerlampirFormPemeriksaan
	existingData.StatusPsikologi = input.StatusPsikologi
	existingData.StatusPsikologiLainnya = input.StatusPsikologiLainnya
	existingData.HubunganPasien = input.HubunganPasien
	existingData.TempatTinggal = input.TempatTinggal
	existingData.TempatTinggalLainnya = input.TempatTinggalLainnya
	existingData.KerabatDekat = input.KerabatDekat
	existingData.Hubungan = input.Hubungan
	existingData.Telepon = input.Telepon
	existingData.KegiatanKeagamaan = input.KegiatanKeagamaan
	existingData.KegiatanSpiritual = input.KegiatanSpiritual
	existingData.TerdapatHambatan = input.TerdapatHambatan
	existingData.TerdapatHambatanLainnya = input.TerdapatHambatanLainnya
	existingData.DibutuhkanPenerjemah = input.DibutuhkanPenerjemah
	existingData.DibutuhkanPenerjemahSebutkan = input.DibutuhkanPenerjemahSebutkan
	existingData.KebutuhanEdukasi = input.KebutuhanEdukasi
	existingData.TindakanKeperawatan = input.TindakanKeperawatan
	existingData.LainLain = input.LainLain
	existingData.BersediaDikunjungi = input.BersediaDikunjungi
	existingData.RisikoCedera = input.RisikoCedera
	existingData.AktivitasMobilisasi = input.AktivitasMobilisasi
	existingData.AktivitasMobilisasiSebutkan = input.AktivitasMobilisasiSebutkan
	existingData.AlatBantuJalan = input.AlatBantuJalan
	existingData.Nyeri = input.Nyeri
	existingData.Lokasi = input.Lokasi
	existingData.Frekuensi = input.Frekuensi
	existingData.Durasi = input.Durasi
	existingData.NyeriHilang = input.NyeriHilang
	existingData.NyeriHilangSebutkan = input.NyeriHilangSebutkan
	existingData.Parameter = input.Parameter
	existingData.Skor = input.Skor
	existingData.SudahDiLaporkanKeNutrisionis = input.SudahDiLaporkanKeNutrisionis
	existingData.Jam = input.Jam
	existingData.MasalahKeperawatan = input.MasalahKeperawatan
	existingData.TujuanTerukur = input.TujuanTerukur

	if err := c.service.Update(existingData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    existingData,
	})
}

// Delete menangani permintaan untuk menghapus data berdasarkan ID.
func (c *pengkajianAwalKeperawatanRawatInapJantungControllerStruct) Delete(ctx *gin.Context) {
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
