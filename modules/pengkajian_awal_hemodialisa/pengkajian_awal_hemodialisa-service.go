package pengkajianawalhemodialisa

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianAwalHemodialisaService interface {
	Create(data *PengkajianAwalHemodialisaCreate) (*PengkajianAwalHemodialisa, error)
	Update(id string, data *PengkajianAwalHemodialisaUpdate) (*PengkajianAwalHemodialisa, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalHemodialisa, int64, error)
	GetByID(id string) (*PengkajianAwalHemodialisa, error)
	GetByNoRM(noRm string) (*PengkajianAwalHemodialisa, error)
	GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalHemodialisa, error)
}

type pengkajianAwalHemodialisaService struct {
	db *gorm.DB
}

func NewPengkajianAwalHemodialisaService(db *gorm.DB) PengkajianAwalHemodialisaService {
	return &pengkajianAwalHemodialisaService{
		db: db,
	}
}

func (s *pengkajianAwalHemodialisaService) Create(input *PengkajianAwalHemodialisaCreate) (*PengkajianAwalHemodialisa, error) {
	now := time.Now()
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}

	pengkajian := &PengkajianAwalHemodialisa{
		ID: now.Format("20060102150405"),

		// Identitas Pasien
		Nama:                         input.Nama,
		NoRegistrasi:                 input.NoRegistrasi,
		NoRM:                         input.NoRM,
		TglLahir:                     input.TglLahir,
		JenisKelamin:                 input.JenisKelamin,
		Tanggal:                      input.Tanggal,
		Jam:                          input.Jam,
		JenisPasien:                  input.JenisPasien,
		JenisPasienLainnya:           input.JenisPasienLainnya,
		KeadaanUmum:                  input.KeadaanUmum,
		KondisiUmum:                  input.KondisiUmum,
		TandaVitalTD:                 input.TandaVitalTD,
		TandaVitalNadi:               input.TandaVitalNadi,
		TandaVitalNafas:              input.TandaVitalNafas,
		TandaVitalSuhu:               input.TandaVitalSuhu,
		RiwayatPenyakitDahulu:        input.RiwayatPenyakitDahulu,
		RiwayatPenyakitDahuluLainnya: input.RiwayatPenyakitDahuluLainnya,
		PernahDirawat:                input.PernahDirawat,
		PernahDirawatDiagnosis:       input.PernahDirawatDiagnosis,
		PernahDirawatKapan:           input.PernahDirawatKapan,
		PernahDirawatDi:              input.PernahDirawatDi,
		PernahDioperasi:              input.PernahDioperasi,
		PernahDioperasiJenis:         input.PernahDioperasiJenis,
		PernahDioperasiKapan:         input.PernahDioperasiKapan,
		DalamPengobatan:              input.DalamPengobatan,
		ObatApa:                      input.ObatApa,

		// Riwayat Penyakit Keluarga
		RiwayatPenyakitDalamKeluarga:        input.RiwayatPenyakitDalamKeluarga,
		RiwayatPenyakitDalamKeluargaLainnya: input.RiwayatPenyakitDalamKeluargaLainnya,

		// Ketergantungan
		Ketergantungan:                input.Ketergantungan,
		KetergantunganTerhadap:        input.KetergantunganTerhadap,
		KetergantunganTerhadapLain:    input.KetergantunganTerhadapLain,
		KetergantunganTerhadapLainnya: input.KetergantunganTerhadapLainnya,

		// Riwayat Pekerjaan
		RiwayatPekerjaan:        input.RiwayatPekerjaan,
		RiwayatPekerjaanLainnya: input.RiwayatPekerjaanLainnya,

		// Riwayat Alergi
		RiwayatAlergi:    input.RiwayatAlergi,
		AlergiObat:       input.AlergiObat,
		AlergiObatKet:    input.AlergiObatKet,
		AlergiMakanan:    input.AlergiMakanan,
		AlergiMakananKet: input.AlergiMakananKet,
		AlergiLainnya:    input.AlergiLainnya,
		AlergiLainnyaKet: input.AlergiLainnyaKet,

		// Status Sosial Ekonomi
		HubunganKeluarga:     input.HubunganKeluarga,
		NamaKerabat:          input.NamaKerabat,
		HubunganKerabat:      input.HubunganKerabat,
		TeleponKerabat:       input.TeleponKerabat,
		StatusEkonomi:        input.StatusEkonomi,
		StatusEkonomiLainnya: input.StatusEkonomiLainnya,

		// Kebutuhan Komunikasi dan Edukasi
		HambatanPembelajaran:    input.HambatanPembelajaran,
		HambatanDalam:           input.HambatanDalam,
		HambatanDalamLain:       input.HambatanDalamLain,
		HambatanDalamLainnya:    input.HambatanDalamLainnya,
		ButuhPenerjemah:         input.ButuhPenerjemah,
		ButuhPenerjemahLainnya:  input.ButuhPenerjemahLainnya,
		BahasaIsyarat:           input.BahasaIsyarat,
		KebutuhanEdukasi:        input.KebutuhanEdukasi,
		KebutuhanEdukasiLainnya: input.KebutuhanEdukasiLainnya,

		// Risiko Cedera/Jatuh
		RisikoJatuhA:          input.RisikoJatuhA,
		RisikoJatuhB:          input.RisikoJatuhB,
		RisikoJatuhHasil:      input.RisikoJatuhHasil,
		RisikoJatuhDiberitahu: input.RisikoJatuhDiberitahu,

		// Status Fungsional
		AktivitasMobilisasi:        input.AktivitasMobilisasi,
		AktivitasMobilisasiLainnya: input.AktivitasMobilisasiLainnya,
		AlatBantu:                  input.AlatBantu,

		// Skala Nyeri
		Nyeri:               input.Nyeri,
		SkriningNyeri:       input.SkriningNyeri,
		NilaiNyeriWajah:     input.NilaiNyeriWajah,
		NilaiNyeriKaki:      input.NilaiNyeriKaki,
		NilaiNyeriAktivitas: input.NilaiNyeriAktivitas,
		NilaiNyeriMenangis:  input.NilaiNyeriMenangis,
		NilaiNyeriBersuara:  input.NilaiNyeriBersuara,

		// Nyeri Kronis
		NyeriKronis: input.NyeriKronis,
		Lokasi:      input.Lokasi,
		Frekuensi:   input.Frekuensi,
		Durasi:      input.Durasi,

		// Nyeri Akut
		NyeriAkut:     input.NyeriAkut,
		LokasiAkut:    input.LokasiAkut,
		FrekuensiAkut: input.FrekuensiAkut,
		DurasiAkut:    input.DurasiAkut,

		ScoreNyeri: input.ScoreNyeri,

		// Nyeri Hilang
		NyeriHilang:        input.NyeriHilang,
		NyeriHilangLainnya: input.NyeriHilangLainnya,

		// Nutrisi
		PenurunanBB:         input.PenurunanBB,
		PenurunanKG:         input.PenurunanKG,
		BerkurangNafsuMakan: input.BerkurangNafsuMakan,

		// Diagnosa Khusus
		DiagnosaKhusus:        input.DiagnosaKhusus,
		DiagnosaDengan:        input.DiagnosaDengan,
		DiagnosaDenganLainnya: input.DiagnosaDenganLainnya,

		SudahLapor:        input.SudahLapor,
		SudahLaporTanggal: input.SudahLaporTanggal,
		SudahLaporJam:     input.SudahLaporJam,

		// Daftar Masalah Keperawatan
		MasalahKeperawatan: input.MasalahKeperawatan,
		TujuanTerukur:      input.TujuanTerukur,

		// Field dokter yang baru ditambahkan
		KeluhanUtama:                    input.KeluhanUtama,
		RiwayatPenyakit:                 input.RiwayatPenyakit,
		Kesadaran:                       input.Kesadaran,
		TekananDarah:                    input.TekananDarah,
		Suhu:                            input.Suhu,
		Pernapasan:                      input.Pernapasan,
		Nadi:                            input.Nadi,
		Imt:                             input.Imt,
		Tb:                              input.Tb,
		Bb:                              input.Bb,
		PemeriksaanFisik:                input.PemeriksaanFisik,
		PemeriksaanFisikLainnya:         input.PemeriksaanFisikLainnya,
		PemeriksaanFisikTht:             input.PemeriksaanFisikTht,
		PemeriksaanFisikTonsilLainnya:   input.PemeriksaanFisikTonsilLainnya,
		PemeriksaanFisikParingLainnya:   input.PemeriksaanFisikParingLainnya,
		PemeriksaanFisikLidahLainnya:    input.PemeriksaanFisikLidahLainnya,
		PemeriksaanFisikBibirLainnya:    input.PemeriksaanFisikBibirLainnya,
		PemeriksaanLeher:                input.PemeriksaanLeher,
		PemeriksaanFisikLeherLainnya:    input.PemeriksaanFisikLeherLainnya,
		PemeriksaanFisikKelenjarLainnya: input.PemeriksaanFisikKelenjarLainnya,
		PemeriksaanThoraks:              input.PemeriksaanThoraks,
		PemeriksaanFisikThoraksLainnya:  input.PemeriksaanFisikThoraksLainnya,
		PemeriksaanCordiovaskuler:       input.PemeriksaanCordiovaskuler,
		PemeriksaanSLainnya:             input.PemeriksaanSLainnya,
		PemeriksaanMurmurLainnya:        input.PemeriksaanMurmurLainnya,
		PemeriksaanPulmo:                input.PemeriksaanPulmo,
		PemeriksaanNafas:                input.PemeriksaanNafas,
		PemeriksaanRonchi:               input.PemeriksaanRonchi,
		PemeriksaanWheezing:             input.PemeriksaanWheezing,
		PemeriksaanPulmoLainnya:         input.PemeriksaanPulmoLainnya,
		PemeriksaanAbdomen:              input.PemeriksaanAbdomen,
		AbdomenPeristaltic:              input.AbdomenPeristaltic,
		AbdomenNyeri:                    input.AbdomenNyeri,
		PemeriksaanPenunjang:            input.PemeriksaanPenunjang,
		Terapi:                          input.Terapi,
		ResepHd:                         input.ResepHd,
		ResepHdBbKering:                 input.ResepHdBbKering,
		ResepHdFrekuensi:                input.ResepHdFrekuensi,
		ResepHdLama:                     input.ResepHdLama,
		ResepHdJam:                      input.ResepHdJam,
		ResepHdLuasMembran:              input.ResepHdLuasMembran,
		ResepHdDialisatFlow:             input.ResepHdDialisatFlow,
		ResepHdAksesVaskuler:            input.ResepHdAksesVaskuler,
		ResepHdUkuranJarum:              input.ResepHdUkuranJarum,
		ResepHdHeparinAwal:              input.ResepHdHeparinAwal,
		ResepHdHeparinPemeliharaan:      input.ResepHdHeparinPemeliharaan,
		MasalahDiagnosa:                 input.MasalahDiagnosa,
		RencanaTataLaksana:              input.RencanaTataLaksana,
		KdPerawat:                       input.KdPerawat,
		Perawat:                         input.Perawat,
		KdDokter:                        input.KdDokter,
		Dokter:                          input.Dokter,
	}

	if err := s.db.Create(pengkajian).Error; err != nil {
		return nil, err
	}

	return pengkajian, nil
}

func (s *pengkajianAwalHemodialisaService) Update(id string, input *PengkajianAwalHemodialisaUpdate) (*PengkajianAwalHemodialisa, error) {
	var pengkajian PengkajianAwalHemodialisa

	if err := s.db.First(&pengkajian, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Update semua field dari input
	pengkajian.Nama = input.Nama
	pengkajian.NoRM = input.NoRM
	pengkajian.TglLahir = input.TglLahir
	pengkajian.JenisKelamin = input.JenisKelamin
	pengkajian.Tanggal = input.Tanggal
	pengkajian.Jam = input.Jam
	pengkajian.JenisPasien = input.JenisPasien
	pengkajian.JenisPasienLainnya = input.JenisPasienLainnya
	pengkajian.KeadaanUmum = input.KeadaanUmum
	pengkajian.KondisiUmum = input.KondisiUmum
	pengkajian.TandaVitalTD = input.TandaVitalTD
	pengkajian.TandaVitalNadi = input.TandaVitalNadi
	pengkajian.TandaVitalNafas = input.TandaVitalNafas
	pengkajian.TandaVitalSuhu = input.TandaVitalSuhu

	// Riwayat Kesehatan
	pengkajian.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	pengkajian.RiwayatPenyakitDahuluLainnya = input.RiwayatPenyakitDahuluLainnya
	pengkajian.PernahDirawat = input.PernahDirawat
	pengkajian.PernahDirawatDiagnosis = input.PernahDirawatDiagnosis
	pengkajian.PernahDirawatKapan = input.PernahDirawatKapan
	pengkajian.PernahDirawatDi = input.PernahDirawatDi
	pengkajian.PernahDioperasi = input.PernahDioperasi
	pengkajian.PernahDioperasiJenis = input.PernahDioperasiJenis
	pengkajian.PernahDioperasiKapan = input.PernahDioperasiKapan
	pengkajian.DalamPengobatan = input.DalamPengobatan
	pengkajian.ObatApa = input.ObatApa

	// Riwayat Penyakit Keluarga
	pengkajian.RiwayatPenyakitDalamKeluarga = input.RiwayatPenyakitDalamKeluarga
	pengkajian.RiwayatPenyakitDalamKeluargaLainnya = input.RiwayatPenyakitDalamKeluargaLainnya

	// Ketergantungan
	pengkajian.Ketergantungan = input.Ketergantungan
	pengkajian.KetergantunganTerhadap = input.KetergantunganTerhadap
	pengkajian.KetergantunganTerhadapLain = input.KetergantunganTerhadapLain
	pengkajian.KetergantunganTerhadapLainnya = input.KetergantunganTerhadapLainnya

	// Riwayat Pekerjaan
	pengkajian.RiwayatPekerjaan = input.RiwayatPekerjaan
	pengkajian.RiwayatPekerjaanLainnya = input.RiwayatPekerjaanLainnya

	// Riwayat Alergi
	pengkajian.RiwayatAlergi = input.RiwayatAlergi
	pengkajian.AlergiObat = input.AlergiObat
	pengkajian.AlergiObatKet = input.AlergiObatKet
	pengkajian.AlergiMakanan = input.AlergiMakanan
	pengkajian.AlergiMakananKet = input.AlergiMakananKet
	pengkajian.AlergiLainnya = input.AlergiLainnya
	pengkajian.AlergiLainnyaKet = input.AlergiLainnyaKet

	// Status Sosial Ekonomi
	pengkajian.HubunganKeluarga = input.HubunganKeluarga
	pengkajian.NamaKerabat = input.NamaKerabat
	pengkajian.HubunganKerabat = input.HubunganKerabat
	pengkajian.TeleponKerabat = input.TeleponKerabat
	pengkajian.StatusEkonomi = input.StatusEkonomi
	pengkajian.StatusEkonomiLainnya = input.StatusEkonomiLainnya

	// Kebutuhan Komunikasi dan Edukasi
	pengkajian.HambatanPembelajaran = input.HambatanPembelajaran
	pengkajian.HambatanDalam = input.HambatanDalam
	pengkajian.HambatanDalamLain = input.HambatanDalamLain
	pengkajian.HambatanDalamLainnya = input.HambatanDalamLainnya
	pengkajian.ButuhPenerjemah = input.ButuhPenerjemah
	pengkajian.ButuhPenerjemahLainnya = input.ButuhPenerjemahLainnya
	pengkajian.BahasaIsyarat = input.BahasaIsyarat
	pengkajian.KebutuhanEdukasi = input.KebutuhanEdukasi
	pengkajian.KebutuhanEdukasiLainnya = input.KebutuhanEdukasiLainnya

	// Risiko Cedera/Jatuh
	pengkajian.RisikoJatuhA = input.RisikoJatuhA
	pengkajian.RisikoJatuhB = input.RisikoJatuhB
	pengkajian.RisikoJatuhHasil = input.RisikoJatuhHasil
	pengkajian.RisikoJatuhDiberitahu = input.RisikoJatuhDiberitahu

	// Status Fungsional
	pengkajian.AktivitasMobilisasi = input.AktivitasMobilisasi
	pengkajian.AktivitasMobilisasiLainnya = input.AktivitasMobilisasiLainnya
	pengkajian.AlatBantu = input.AlatBantu

	// Skala Nyeri
	pengkajian.Nyeri = input.Nyeri
	pengkajian.SkriningNyeri = input.SkriningNyeri
	pengkajian.NilaiNyeriWajah = input.NilaiNyeriWajah
	pengkajian.NilaiNyeriKaki = input.NilaiNyeriKaki
	pengkajian.NilaiNyeriAktivitas = input.NilaiNyeriAktivitas
	pengkajian.NilaiNyeriMenangis = input.NilaiNyeriMenangis
	pengkajian.NilaiNyeriBersuara = input.NilaiNyeriBersuara

	// Nyeri Kronis
	pengkajian.NyeriKronis = input.NyeriKronis
	pengkajian.Lokasi = input.Lokasi
	pengkajian.Frekuensi = input.Frekuensi
	pengkajian.Durasi = input.Durasi

	// Nyeri Akut
	pengkajian.NyeriAkut = input.NyeriAkut
	pengkajian.LokasiAkut = input.LokasiAkut
	pengkajian.FrekuensiAkut = input.FrekuensiAkut
	pengkajian.DurasiAkut = input.DurasiAkut

	pengkajian.ScoreNyeri = input.ScoreNyeri

	// Nyeri Hilang
	pengkajian.NyeriHilang = input.NyeriHilang
	pengkajian.NyeriHilangLainnya = input.NyeriHilangLainnya

	// Nutrisi
	pengkajian.PenurunanBB = input.PenurunanBB
	pengkajian.PenurunanKG = input.PenurunanKG
	pengkajian.BerkurangNafsuMakan = input.BerkurangNafsuMakan

	// Diagnosa Khusus
	pengkajian.DiagnosaKhusus = input.DiagnosaKhusus
	pengkajian.DiagnosaDengan = input.DiagnosaDengan
	pengkajian.DiagnosaDenganLainnya = input.DiagnosaDenganLainnya

	pengkajian.SudahLapor = input.SudahLapor
	pengkajian.SudahLaporTanggal = input.SudahLaporTanggal
	pengkajian.SudahLaporJam = input.SudahLaporJam

	// Daftar Masalah Keperawatan
	pengkajian.MasalahKeperawatan = input.MasalahKeperawatan
	pengkajian.TujuanTerukur = input.TujuanTerukur

	// Field dokter yang baru ditambahkan
	pengkajian.KeluhanUtama = input.KeluhanUtama
	pengkajian.RiwayatPenyakit = input.RiwayatPenyakit
	pengkajian.Kesadaran = input.Kesadaran
	pengkajian.TekananDarah = input.TekananDarah
	pengkajian.Suhu = input.Suhu
	pengkajian.Pernapasan = input.Pernapasan
	pengkajian.Nadi = input.Nadi
	pengkajian.Imt = input.Imt
	pengkajian.Tb = input.Tb
	pengkajian.Bb = input.Bb
	pengkajian.PemeriksaanFisik = input.PemeriksaanFisik
	pengkajian.PemeriksaanFisikLainnya = input.PemeriksaanFisikLainnya
	pengkajian.PemeriksaanFisikTht = input.PemeriksaanFisikTht
	pengkajian.PemeriksaanFisikTonsilLainnya = input.PemeriksaanFisikTonsilLainnya
	pengkajian.PemeriksaanFisikParingLainnya = input.PemeriksaanFisikParingLainnya
	pengkajian.PemeriksaanFisikLidahLainnya = input.PemeriksaanFisikLidahLainnya
	pengkajian.PemeriksaanFisikBibirLainnya = input.PemeriksaanFisikBibirLainnya
	pengkajian.PemeriksaanLeher = input.PemeriksaanLeher
	pengkajian.PemeriksaanFisikLeherLainnya = input.PemeriksaanFisikLeherLainnya
	pengkajian.PemeriksaanFisikKelenjarLainnya = input.PemeriksaanFisikKelenjarLainnya
	pengkajian.PemeriksaanThoraks = input.PemeriksaanThoraks
	pengkajian.PemeriksaanFisikThoraksLainnya = input.PemeriksaanFisikThoraksLainnya
	pengkajian.PemeriksaanCordiovaskuler = input.PemeriksaanCordiovaskuler
	pengkajian.PemeriksaanSLainnya = input.PemeriksaanSLainnya
	pengkajian.PemeriksaanMurmurLainnya = input.PemeriksaanMurmurLainnya
	pengkajian.PemeriksaanPulmo = input.PemeriksaanPulmo
	pengkajian.PemeriksaanNafas = input.PemeriksaanNafas
	pengkajian.PemeriksaanRonchi = input.PemeriksaanRonchi
	pengkajian.PemeriksaanWheezing = input.PemeriksaanWheezing
	pengkajian.PemeriksaanPulmoLainnya = input.PemeriksaanPulmoLainnya
	pengkajian.PemeriksaanAbdomen = input.PemeriksaanAbdomen
	pengkajian.AbdomenPeristaltic = input.AbdomenPeristaltic
	pengkajian.AbdomenNyeri = input.AbdomenNyeri
	pengkajian.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	pengkajian.Terapi = input.Terapi
	pengkajian.ResepHd = input.ResepHd
	pengkajian.ResepHdBbKering = input.ResepHdBbKering
	pengkajian.ResepHdFrekuensi = input.ResepHdFrekuensi
	pengkajian.ResepHdLama = input.ResepHdLama
	pengkajian.ResepHdJam = input.ResepHdJam
	pengkajian.ResepHdLuasMembran = input.ResepHdLuasMembran
	pengkajian.ResepHdDialisatFlow = input.ResepHdDialisatFlow
	pengkajian.ResepHdAksesVaskuler = input.ResepHdAksesVaskuler
	pengkajian.ResepHdUkuranJarum = input.ResepHdUkuranJarum
	pengkajian.ResepHdHeparinAwal = input.ResepHdHeparinAwal
	pengkajian.ResepHdHeparinPemeliharaan = input.ResepHdHeparinPemeliharaan
	pengkajian.MasalahDiagnosa = input.MasalahDiagnosa
	pengkajian.RencanaTataLaksana = input.RencanaTataLaksana
	pengkajian.KdPerawat = input.KdPerawat
	pengkajian.Perawat = input.Perawat
	pengkajian.KdDokter = input.KdDokter
	pengkajian.Dokter = input.Dokter

	if err := s.db.Save(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &pengkajian, nil
}

func (s *pengkajianAwalHemodialisaService) Delete(id string) error {
	return s.db.Where("id = ?", id).Delete(&PengkajianAwalHemodialisa{}).Error
}

func (s *pengkajianAwalHemodialisaService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalHemodialisa, int64, error) {
	var pengkajian []PengkajianAwalHemodialisa
	var total int64

	query := s.db.Model(&PengkajianAwalHemodialisa{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&pengkajian).Error; err != nil {
		return nil, 0, err
	}

	return pengkajian, total, nil
}

func (s *pengkajianAwalHemodialisaService) GetByID(id string) (*PengkajianAwalHemodialisa, error) {
	var pengkajian PengkajianAwalHemodialisa
	if err := s.db.Where("id = ?", id).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalHemodialisaService) GetByNoRM(noRm string) (*PengkajianAwalHemodialisa, error) {
	var pengkajian PengkajianAwalHemodialisa
	if err := s.db.Where("no_rm = ?", noRm).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalHemodialisaService) GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalHemodialisa, error) {
	var pengkajian PengkajianAwalHemodialisa
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}
