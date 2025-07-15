package thallasemia

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ThallasemiaService interface {
	Create(data *ThallasemiaCreate) (*Thallasemia, error)
	Update(id string, data *ThallasemiaUpdate) (*Thallasemia, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]Thallasemia, int64, error)
	GetByID(id string) (*Thallasemia, error)
	GetByNoRM(noRm string) (*Thallasemia, error)
	GetByNoRegistrasi(noRegistrasi string) (*Thallasemia, error)
}

type thallasemiaService struct {
	db *gorm.DB
}

func NewThallasemiaService(db *gorm.DB) ThallasemiaService {
	return &thallasemiaService{
		db: db,
	}
}

func (s *thallasemiaService) Create(input *ThallasemiaCreate) (*Thallasemia, error) {
	now := time.Now()
	thallasemia := &Thallasemia{
		ID: now.Format("20060102150405"),

		// Identitas Pasien
		NoRM:             input.NoRM,
		Nama:             input.Nama,
		TanggalLahir:     input.TanggalLahir,
		JenisKelamin:     input.JenisKelamin,
		TanggalKunjungan: input.TanggalKunjungan,
		JamDatang:        input.JamDatang,
		JamPengkajian:    input.JamPengkajian,

		// Sumber Data dan Rujukan
		SumberData:      input.SumberData,
		Rujukan:         input.Rujukan,
		DiagnosaRujukan: input.DiagnosaRujukan,

		// Identitas Ayah
		NamaAyah:          input.NamaAyah,
		PendidikanAyah:    input.PendidikanAyah,
		PekerjaanAyah:     input.PekerjaanAyah,
		AgamaAyah:         input.AgamaAyah,
		SukuAyah:          input.SukuAyah,
		GolonganDarahAyah: input.GolonganDarahAyah,
		PerkawinanKeAyah:  input.PerkawinanKeAyah,

		// Identitas Ibu
		NamaIbu:          input.NamaIbu,
		PendidikanIbu:    input.PendidikanIbu,
		PekerjaanIbu:     input.PekerjaanIbu,
		AgamaIbu:         input.AgamaIbu,
		SukuIbu:          input.SukuIbu,
		GolonganDarahIbu: input.GolonganDarahIbu,
		PerkawinanKeIbu:  input.PerkawinanKeIbu,
		PesertaKB:        input.PesertaKB,
		Alamat:           input.Alamat,

		// Keluhan Utama
		KeluhanUtama: input.KeluhanUtama,

		// Pemeriksaan Fisik
		BeratBadan:    input.BeratBadan,
		TinggiBadan:   input.TinggiBadan,
		LingkarKepala: input.LingkarKepala,
		TekananDarah:  input.TekananDarah,
		Nadi:          input.Nadi,
		Pernapasan:    input.Pernapasan,
		Suhu:          input.Suhu,

		// Riwayat Kesehatan
		TempatLahir:     input.TempatLahir,
		BeratBadanLahir: input.BeratBadanLahir,
		Partus:          input.Partus,
		DitolongOleh:    input.DitolongOleh,
		AnakKe:          input.AnakKe,
		AnakPungutSejak: input.AnakPungutSejak,
		Imunisasi:       input.Imunisasi,

		// Riwayat Penyakit
		RiwayatPenyakitLalu: input.RiwayatPenyakitLalu,
		PernahDirawat:       input.PernahDirawat,
		DiagnosaDirawat:     input.DiagnosaDirawat,
		KapanDirawat:        input.KapanDirawat,
		TempatDirawat:       input.TempatDirawat,
		PernahOperasi:       input.PernahOperasi,
		JenisOperasi:        input.JenisOperasi,
		KapanOperasi:        input.KapanOperasi,
		MasihPengobatan:     input.MasihPengobatan,
		ObatPengobatan:      input.ObatPengobatan,

		// Riwayat Penyakit Keluarga
		RiwayatPenyakitKeluarga: input.RiwayatPenyakitKeluarga,
		Ketergantungan:          input.Ketergantungan,
		RiwayatAlergi:           input.RiwayatAlergi,
		ReaksiAlergi:            input.ReaksiAlergi,

		// Tumbuh Kembang
		GerakanKasar:          input.GerakanKasar,
		GerakanHalus:          input.GerakanHalus,
		Komunikasi:            input.Komunikasi,
		SosialKemandirian:     input.SosialKemandirian,
		GangguanTumbuhKembang: input.GangguanTumbuhKembang,
		SudahLaporDPJP:        input.SudahLaporDPJP,
		TanggalLaporDPJP:      input.TanggalLaporDPJP,
		JamLaporDPJP:          input.JamLaporDPJP,

		// Status Psikologis
		AnakKandung:               input.AnakKandung,
		PenelantaranFisik:         input.PenelantaranFisik,
		PenurunanPrestasi:         input.PenurunanPrestasi,
		GangguanTumbuhKembangPsik: input.GangguanTumbuhKembangPsik,
		KekerasanFisik:            input.KekerasanFisik,
		JelaskanKekerasan:         input.JelaskanKekerasan,

		// Status Sosial
		Saudara:              input.Saudara,
		JumlahSaudara:        input.JumlahSaudara,
		TinggalBersama:       input.TinggalBersama,
		NamaTinggalBersama:   input.NamaTinggalBersama,
		NoTelpTinggalBersama: input.NoTelpTinggalBersama,
		PendidikanSaatIni:    input.PendidikanSaatIni,

		// Spiritual
		KegiatanKeagamaan: input.KegiatanKeagamaan,

		// Kebutuhan Komunikasi dan Edukasi
		EdukasiKepada:        input.EdukasiKepada,
		HubunganPasien:       input.HubunganPasien,
		Bicara:               input.Bicara,
		GejalaGangguanBicara: input.GejalaGangguanBicara,
		KapanGangguanBicara:  input.KapanGangguanBicara,
		BahasaSehariHari:     input.BahasaSehariHari,
		PerluPenterjemah:     input.PerluPenterjemah,
		BahasaPenterjemah:    input.BahasaPenterjemah,
		BahasaIsyarat:        input.BahasaIsyarat,

		// Hambatan Edukasi
		HambatanEdukasi:    input.HambatanEdukasi,
		CaraEdukasiDisukai: input.CaraEdukasiDisukai,
		KebutuhanEdukasi:   input.KebutuhanEdukasi,

		// Skrining Gizi
		TampakKurus:              input.TampakKurus,
		PenyakitRisikoMalnutrisi: input.PenyakitRisikoMalnutrisi,
		KondisiDiareMuntah:       input.KondisiDiareMuntah,
		PenurunanBeratBadan:      input.PenurunanBeratBadan,
		TotalSkorGizi:            input.TotalSkorGizi,
		HasilSkorGizi:            input.HasilSkorGizi,

		// Skala Nyeri FLACC
		WajahNyeri:     input.WajahNyeri,
		KakiNyeri:      input.KakiNyeri,
		AktivitasNyeri: input.AktivitasNyeri,
		MenangisNyeri:  input.MenangisNyeri,
		BersuaraNyeri:  input.BersuaraNyeri,
		TotalSkorNyeri: input.TotalSkorNyeri,

		// Nyeri Kronis dan Akut
		NyeriKronisLokasi:    input.NyeriKronisLokasi,
		NyeriKronisFrekuensi: input.NyeriKronisFrekuensi,
		NyeriKronisDurasi:    input.NyeriKronisDurasi,
		NyeriAkutLokasi:      input.NyeriAkutLokasi,
		NyeriAkutFrekuensi:   input.NyeriAkutFrekuensi,
		NyeriAkutDurasi:      input.NyeriAkutDurasi,
		SkorNyeri:            input.SkorNyeri,
		NyeriHilang:          input.NyeriHilang,

		// Numeric Scale (untuk usia > 7 tahun)
		NyeriTidakNyaman: input.NyeriTidakNyaman,
		SkorNyeriNumeric: input.SkorNyeriNumeric,

		// Masalah Keperawatan Prioritas
		MasalahKeperawatan:        input.MasalahKeperawatan,
		TujuanTerukur:             input.TujuanTerukur,
		DisusunRencanaKeperawatan: input.DisusunRencanaKeperawatan,

		// Pengkajian Awal Medis
		KeluhanUtamaMedis:            input.KeluhanUtamaMedis,
		RiwayatPenyakitSekarang:      input.RiwayatPenyakitSekarang,
		RiwayatPenyakitDahulu:        input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluargaMedis: input.RiwayatPenyakitKeluargaMedis,

		// Pemeriksaan Fisik Medis
		Kepala:                     input.Kepala,
		KepalaKeterangan:           input.KepalaKeterangan,
		Mata:                       input.Mata,
		MataKeterangan:             input.MataKeterangan,
		THT:                        input.THT,
		THTKeterangan:              input.THTKeterangan,
		Leher:                      input.Leher,
		LeherKeterangan:            input.LeherKeterangan,
		Dada:                       input.Dada,
		DadaKeterangan:             input.DadaKeterangan,
		Jantung:                    input.Jantung,
		JantungKeterangan:          input.JantungKeterangan,
		Abdomen:                    input.Abdomen,
		AbdomenKeterangan:          input.AbdomenKeterangan,
		Punggung:                   input.Punggung,
		PunggungKeterangan:         input.PunggungKeterangan,
		Genetalia:                  input.Genetalia,
		GenetaliaKeterangan:        input.GenetaliaKeterangan,
		Ekstremitas:                input.Ekstremitas,
		EkstremitasKeterangan:      input.EkstremitasKeterangan,
		RefleksFisiologi:           input.RefleksFisiologi,
		RefleksFisiologiKeterangan: input.RefleksFisiologiKeterangan,
		RefleksPatologi:            input.RefleksPatologi,
		RefleksPatologiKeterangan:  input.RefleksPatologiKeterangan,

		// Status Lokalis
		StatusLokalis: input.StatusLokalis,

		// Pemeriksaan Penunjang
		PemeriksaanPenunjang: input.PemeriksaanPenunjang,

		// Masalah Medis Prioritas
		MasalahMedis:       input.MasalahMedis,
		RencanaTataLaksana: input.RencanaTataLaksana,

		// Metadata
		NoRegistrasi: input.NoRegistrasi,
		KDDokter:     input.KDDokter,
		NamaDokter:   input.NamaDokter,
		KDPetugas:    input.KDPetugas,
		NamaPetugas:  input.NamaPetugas,
	}

	if err := s.db.Create(thallasemia).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data thallasemia: %v", err)
	}

	return thallasemia, nil
}

func (s *thallasemiaService) Update(id string, input *ThallasemiaUpdate) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("id = ?", id).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}

	// Update fields
	thallasemia.NoRM = input.NoRM
	thallasemia.Nama = input.Nama
	thallasemia.TanggalLahir = input.TanggalLahir
	thallasemia.JenisKelamin = input.JenisKelamin
	thallasemia.TanggalKunjungan = input.TanggalKunjungan
	thallasemia.JamDatang = input.JamDatang
	thallasemia.JamPengkajian = input.JamPengkajian

	// Sumber Data dan Rujukan
	thallasemia.SumberData = input.SumberData
	thallasemia.Rujukan = input.Rujukan
	thallasemia.DiagnosaRujukan = input.DiagnosaRujukan

	// Identitas Ayah
	thallasemia.NamaAyah = input.NamaAyah
	thallasemia.PendidikanAyah = input.PendidikanAyah
	thallasemia.PekerjaanAyah = input.PekerjaanAyah
	thallasemia.AgamaAyah = input.AgamaAyah
	thallasemia.SukuAyah = input.SukuAyah
	thallasemia.GolonganDarahAyah = input.GolonganDarahAyah
	thallasemia.PerkawinanKeAyah = input.PerkawinanKeAyah

	// Identitas Ibu
	thallasemia.NamaIbu = input.NamaIbu
	thallasemia.PendidikanIbu = input.PendidikanIbu
	thallasemia.PekerjaanIbu = input.PekerjaanIbu
	thallasemia.AgamaIbu = input.AgamaIbu
	thallasemia.SukuIbu = input.SukuIbu
	thallasemia.GolonganDarahIbu = input.GolonganDarahIbu
	thallasemia.PerkawinanKeIbu = input.PerkawinanKeIbu
	thallasemia.PesertaKB = input.PesertaKB
	thallasemia.Alamat = input.Alamat

	// Keluhan Utama
	thallasemia.KeluhanUtama = input.KeluhanUtama

	// Pemeriksaan Fisik
	thallasemia.BeratBadan = input.BeratBadan
	thallasemia.TinggiBadan = input.TinggiBadan
	thallasemia.LingkarKepala = input.LingkarKepala
	thallasemia.TekananDarah = input.TekananDarah
	thallasemia.Nadi = input.Nadi
	thallasemia.Pernapasan = input.Pernapasan
	thallasemia.Suhu = input.Suhu

	// Riwayat Kesehatan
	thallasemia.TempatLahir = input.TempatLahir
	thallasemia.BeratBadanLahir = input.BeratBadanLahir
	thallasemia.Partus = input.Partus
	thallasemia.DitolongOleh = input.DitolongOleh
	thallasemia.AnakKe = input.AnakKe
	thallasemia.AnakPungutSejak = input.AnakPungutSejak
	thallasemia.Imunisasi = input.Imunisasi

	// Riwayat Penyakit
	thallasemia.RiwayatPenyakitLalu = input.RiwayatPenyakitLalu
	thallasemia.PernahDirawat = input.PernahDirawat
	thallasemia.DiagnosaDirawat = input.DiagnosaDirawat
	thallasemia.KapanDirawat = input.KapanDirawat
	thallasemia.TempatDirawat = input.TempatDirawat
	thallasemia.PernahOperasi = input.PernahOperasi
	thallasemia.JenisOperasi = input.JenisOperasi
	thallasemia.KapanOperasi = input.KapanOperasi
	thallasemia.MasihPengobatan = input.MasihPengobatan
	thallasemia.ObatPengobatan = input.ObatPengobatan

	// Riwayat Penyakit Keluarga
	thallasemia.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	thallasemia.Ketergantungan = input.Ketergantungan
	thallasemia.RiwayatAlergi = input.RiwayatAlergi
	thallasemia.ReaksiAlergi = input.ReaksiAlergi

	// Tumbuh Kembang
	thallasemia.GerakanKasar = input.GerakanKasar
	thallasemia.GerakanHalus = input.GerakanHalus
	thallasemia.Komunikasi = input.Komunikasi
	thallasemia.SosialKemandirian = input.SosialKemandirian
	thallasemia.GangguanTumbuhKembang = input.GangguanTumbuhKembang
	thallasemia.SudahLaporDPJP = input.SudahLaporDPJP
	thallasemia.TanggalLaporDPJP = input.TanggalLaporDPJP
	thallasemia.JamLaporDPJP = input.JamLaporDPJP

	// Status Psikologis
	thallasemia.AnakKandung = input.AnakKandung
	thallasemia.PenelantaranFisik = input.PenelantaranFisik
	thallasemia.PenurunanPrestasi = input.PenurunanPrestasi
	thallasemia.GangguanTumbuhKembangPsik = input.GangguanTumbuhKembangPsik
	thallasemia.KekerasanFisik = input.KekerasanFisik
	thallasemia.JelaskanKekerasan = input.JelaskanKekerasan

	// Status Sosial
	thallasemia.Saudara = input.Saudara
	thallasemia.JumlahSaudara = input.JumlahSaudara
	thallasemia.TinggalBersama = input.TinggalBersama
	thallasemia.NamaTinggalBersama = input.NamaTinggalBersama
	thallasemia.NoTelpTinggalBersama = input.NoTelpTinggalBersama
	thallasemia.PendidikanSaatIni = input.PendidikanSaatIni

	// Spiritual
	thallasemia.KegiatanKeagamaan = input.KegiatanKeagamaan

	// Kebutuhan Komunikasi dan Edukasi
	thallasemia.EdukasiKepada = input.EdukasiKepada
	thallasemia.HubunganPasien = input.HubunganPasien
	thallasemia.Bicara = input.Bicara
	thallasemia.GejalaGangguanBicara = input.GejalaGangguanBicara
	thallasemia.KapanGangguanBicara = input.KapanGangguanBicara
	thallasemia.BahasaSehariHari = input.BahasaSehariHari
	thallasemia.PerluPenterjemah = input.PerluPenterjemah
	thallasemia.BahasaPenterjemah = input.BahasaPenterjemah
	thallasemia.BahasaIsyarat = input.BahasaIsyarat

	// Hambatan Edukasi
	thallasemia.HambatanEdukasi = input.HambatanEdukasi
	thallasemia.CaraEdukasiDisukai = input.CaraEdukasiDisukai
	thallasemia.KebutuhanEdukasi = input.KebutuhanEdukasi

	// Skrining Gizi
	thallasemia.TampakKurus = input.TampakKurus
	thallasemia.PenyakitRisikoMalnutrisi = input.PenyakitRisikoMalnutrisi
	thallasemia.KondisiDiareMuntah = input.KondisiDiareMuntah
	thallasemia.PenurunanBeratBadan = input.PenurunanBeratBadan
	thallasemia.TotalSkorGizi = input.TotalSkorGizi
	thallasemia.HasilSkorGizi = input.HasilSkorGizi

	// Skala Nyeri FLACC
	thallasemia.WajahNyeri = input.WajahNyeri
	thallasemia.KakiNyeri = input.KakiNyeri
	thallasemia.AktivitasNyeri = input.AktivitasNyeri
	thallasemia.MenangisNyeri = input.MenangisNyeri
	thallasemia.BersuaraNyeri = input.BersuaraNyeri
	thallasemia.TotalSkorNyeri = input.TotalSkorNyeri

	// Nyeri Kronis dan Akut
	thallasemia.NyeriKronisLokasi = input.NyeriKronisLokasi
	thallasemia.NyeriKronisFrekuensi = input.NyeriKronisFrekuensi
	thallasemia.NyeriKronisDurasi = input.NyeriKronisDurasi
	thallasemia.NyeriAkutLokasi = input.NyeriAkutLokasi
	thallasemia.NyeriAkutFrekuensi = input.NyeriAkutFrekuensi
	thallasemia.NyeriAkutDurasi = input.NyeriAkutDurasi
	thallasemia.SkorNyeri = input.SkorNyeri
	thallasemia.NyeriHilang = input.NyeriHilang

	// Numeric Scale (untuk usia > 7 tahun)
	thallasemia.NyeriTidakNyaman = input.NyeriTidakNyaman
	thallasemia.SkorNyeriNumeric = input.SkorNyeriNumeric

	// Masalah Keperawatan Prioritas
	thallasemia.MasalahKeperawatan = input.MasalahKeperawatan
	thallasemia.TujuanTerukur = input.TujuanTerukur
	thallasemia.DisusunRencanaKeperawatan = input.DisusunRencanaKeperawatan

	// Pengkajian Awal Medis
	thallasemia.KeluhanUtamaMedis = input.KeluhanUtamaMedis
	thallasemia.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	thallasemia.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	thallasemia.RiwayatPenyakitKeluargaMedis = input.RiwayatPenyakitKeluargaMedis

	// Pemeriksaan Fisik Medis
	thallasemia.Kepala = input.Kepala
	thallasemia.KepalaKeterangan = input.KepalaKeterangan
	thallasemia.Mata = input.Mata
	thallasemia.MataKeterangan = input.MataKeterangan
	thallasemia.THT = input.THT
	thallasemia.THTKeterangan = input.THTKeterangan
	thallasemia.Leher = input.Leher
	thallasemia.LeherKeterangan = input.LeherKeterangan
	thallasemia.Dada = input.Dada
	thallasemia.DadaKeterangan = input.DadaKeterangan
	thallasemia.Jantung = input.Jantung
	thallasemia.JantungKeterangan = input.JantungKeterangan
	thallasemia.Abdomen = input.Abdomen
	thallasemia.AbdomenKeterangan = input.AbdomenKeterangan
	thallasemia.Punggung = input.Punggung
	thallasemia.PunggungKeterangan = input.PunggungKeterangan
	thallasemia.Genetalia = input.Genetalia
	thallasemia.GenetaliaKeterangan = input.GenetaliaKeterangan
	thallasemia.Ekstremitas = input.Ekstremitas
	thallasemia.EkstremitasKeterangan = input.EkstremitasKeterangan
	thallasemia.RefleksFisiologi = input.RefleksFisiologi
	thallasemia.RefleksFisiologiKeterangan = input.RefleksFisiologiKeterangan
	thallasemia.RefleksPatologi = input.RefleksPatologi
	thallasemia.RefleksPatologiKeterangan = input.RefleksPatologiKeterangan

	// Status Lokalis
	thallasemia.StatusLokalis = input.StatusLokalis

	// Pemeriksaan Penunjang
	thallasemia.PemeriksaanPenunjang = input.PemeriksaanPenunjang

	// Masalah Medis Prioritas
	thallasemia.MasalahMedis = input.MasalahMedis
	thallasemia.RencanaTataLaksana = input.RencanaTataLaksana

	// Metadata
	thallasemia.NoRegistrasi = input.NoRegistrasi
	thallasemia.KDDokter = input.KDDokter
	thallasemia.NamaDokter = input.NamaDokter
	thallasemia.KDPetugas = input.KDPetugas
	thallasemia.NamaPetugas = input.NamaPetugas

	if err := s.db.Save(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data thallasemia: %v", err)
	}

	return &thallasemia, nil
}

func (s *thallasemiaService) Delete(id string) error {
	if err := s.db.Where("id = ?", id).Delete(&Thallasemia{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data thallasemia: %v", err)
	}
	return nil
}

func (s *thallasemiaService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]Thallasemia, int64, error) {
	var thallasemia []Thallasemia
	var total int64

	query := s.db.Model(&Thallasemia{})

	// Apply filters
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ?", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	// Get paginated data
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&thallasemia).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data thallasemia: %v", err)
	}

	return thallasemia, total, nil
}

func (s *thallasemiaService) GetByID(id string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("id = ?", id).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}

func (s *thallasemiaService) GetByNoRM(noRm string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("no_rm = ?", noRm).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}

func (s *thallasemiaService) GetByNoRegistrasi(noRegistrasi string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}
