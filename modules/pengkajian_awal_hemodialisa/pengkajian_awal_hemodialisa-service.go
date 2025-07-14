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
	pengkajian := &PengkajianAwalHemodialisa{
		ID: now.Format("20060102150405"),

		// Identitas Pasien
		Nama:                     input.Nama,
		NoRM:                     input.NoRM,
		TglLahir:                 input.TglLahir,
		JenisKelamin:             input.JenisKelamin,
		Tgl:                      input.Tgl,
		Jam:                      input.Jam,
		JenisPasien:              input.JenisPasien,
		RujukanDari:              input.RujukanDari,
		KeadaanUmum:              input.KeadaanUmum,
		TekananDarah:             input.TekananDarah,
		Nadi:                     input.Nadi,
		Pernafasan:               input.Pernafasan,
		Suhu:                     input.Suhu,
		RiwayatPenyakitLalu:      input.RiwayatPenyakitLalu,
		RiwayatPenyakitLaluKet:   input.RiwayatPenyakitLaluKet,
		PernahDirawat:            input.PernahDirawat,
		PernahDirawatDiagnosa:    input.PernahDirawatDiagnosa,
		PernahDirawatKapan:       input.PernahDirawatKapan,
		PernahDirawatDi:          input.PernahDirawatDi,
		PernahDioperasi:          input.PernahDioperasi,
		PernahDioperasiJenis:     input.PernahDioperasiJenis,
		PernahDioperasiKapan:     input.PernahDioperasiKapan,
		MasihDalamPengobatan:     input.MasihDalamPengobatan,
		MasihDalamPengobatanObat: input.MasihDalamPengobatanObat,

		// Riwayat Penyakit Keluarga
		RiwayatPenyakitKeluarga: input.RiwayatPenyakitKeluarga,
		RiwayatHipertensi:       input.RiwayatHipertensi,
		RiwayatJantung:          input.RiwayatJantung,
		RiwayatParu:             input.RiwayatParu,
		RiwayatDM:               input.RiwayatDM,
		RiwayatGinjal:           input.RiwayatGinjal,
		RiwayatLainnya:          input.RiwayatLainnya,

		// Ketergantungan
		KetergantunganTerhadap: input.KetergantunganTerhadap,
		KetergantunganObat:     input.KetergantunganObat,
		KetergantunganRokok:    input.KetergantunganRokok,
		KetergantunganAlkohol:  input.KetergantunganAlkohol,
		KetergantunganLainnya:  input.KetergantunganLainnya,

		// Riwayat Pekerjaan
		RiwayatPekerjaan:    input.RiwayatPekerjaan,
		RiwayatPekerjaanKet: input.RiwayatPekerjaanKet,

		// Riwayat Alergi
		RiwayatAlergi: input.RiwayatAlergi,
		AlergiObat:    input.AlergiObat,
		AlergiMakanan: input.AlergiMakanan,
		AlergiLainnya: input.AlergiLainnya,
		ReaksiAlergi:  input.ReaksiAlergi,

		// Status Sosial Ekonomi
		HubunganKeluarga: input.HubunganKeluarga,
		KerabatNama:      input.KerabatNama,
		KerabatHubungan:  input.KerabatHubungan,
		KerabatTelepon:   input.KerabatTelepon,
		StatusEkonomi:    input.StatusEkonomi,
		StatusEkonomiKet: input.StatusEkonomiKet,

		// Kebutuhan Komunikasi dan Edukasi
		HambatanPembelajaran: input.HambatanPembelajaran,
		HambatanPendengaran:  input.HambatanPendengaran,
		HambatanPenglihatan:  input.HambatanPenglihatan,
		HambatanKognitif:     input.HambatanKognitif,
		HambatanFisik:        input.HambatanFisik,
		HambatanBudaya:       input.HambatanBudaya,
		HambatanEmosi:        input.HambatanEmosi,
		HambatanBahasa:       input.HambatanBahasa,
		HambatanLainnya:      input.HambatanLainnya,

		DibutuhkanPenerjemah: input.DibutuhkanPenerjemah,
		PenerjemahBahasa:     input.PenerjemahBahasa,
		BahasaIsyarat:        input.BahasaIsyarat,

		// Kebutuhan Edukasi
		EdukasiDiagnosa:       input.EdukasiDiagnosa,
		EdukasiObat:           input.EdukasiObat,
		EdukasiDiet:           input.EdukasiDiet,
		EdukasiTindakan:       input.EdukasiTindakan,
		EdukasiRehabilitasi:   input.EdukasiRehabilitasi,
		EdukasiManajemenNyeri: input.EdukasiManajemenNyeri,
		EdukasiLainnya:        input.EdukasiLainnya,

		// Risiko Cedera/Jatuh
		JalanTidakSeimbang:     input.JalanTidakSeimbang,
		MemegangPenopang:       input.MemegangPenopang,
		HasilRisikoJatuh:       input.HasilRisikoJatuh,
		DiberitahukanDokter:    input.DiberitahukanDokter,
		JamDiberitahukanDokter: input.JamDiberitahukanDokter,

		// Status Fungsional
		AktivitasMobilisasi: input.AktivitasMobilisasi,
		BantuanAktivitas:    input.BantuanAktivitas,
		AlatBantuJalan:      input.AlatBantuJalan,

		// Skala Nyeri
		Nyeri: input.Nyeri,

		// Skala Nyeri FLACC
		SkalaNyeriWajah:     input.SkalaNyeriWajah,
		SkalaNyeriKaki:      input.SkalaNyeriKaki,
		SkalaNyeriAktivitas: input.SkalaNyeriAktivitas,
		SkalaNyeriMenangis:  input.SkalaNyeriMenangis,
		SkalaNyeriBersuara:  input.SkalaNyeriBersuara,
		TotalSkorNyeri:      input.TotalSkorNyeri,

		// Nyeri Kronis
		NyeriKronisLokasi:    input.NyeriKronisLokasi,
		NyeriKronisFrekuensi: input.NyeriKronisFrekuensi,
		NyeriKronisDurasi:    input.NyeriKronisDurasi,

		// Nyeri Akut
		NyeriAkutLokasi:    input.NyeriAkutLokasi,
		NyeriAkutFrekuensi: input.NyeriAkutFrekuensi,
		NyeriAkutDurasi:    input.NyeriAkutDurasi,

		ScoreNyeri: input.ScoreNyeri,

		// Nyeri Hilang
		NyeriHilangMinumObat:      input.NyeriHilangMinumObat,
		NyeriHilangIstirahat:      input.NyeriHilangIstirahat,
		NyeriHilangMendengarMusik: input.NyeriHilangMendengarMusik,
		NyeriHilangBerubahPosisi:  input.NyeriHilangBerubahPosisi,
		NyeriHilangLainnya:        input.NyeriHilangLainnya,

		// Nutrisi
		PenurunanBeratBadan:  input.PenurunanBeratBadan,
		AsupanMakanBerkurang: input.AsupanMakanBerkurang,
		TotalSkorMST:         input.TotalSkorMST,

		// Diagnosa Khusus
		DiagnosaKhusus:   input.DiagnosaKhusus,
		DiagnosaDM:       input.DiagnosaDM,
		DiagnosaGinjal:   input.DiagnosaGinjal,
		DiagnosaHati:     input.DiagnosaHati,
		DiagnosaJantung:  input.DiagnosaJantung,
		DiagnosaParu:     input.DiagnosaParu,
		DiagnosaStroke:   input.DiagnosaStroke,
		DiagnosaKanker:   input.DiagnosaKanker,
		DiagnosaImunitas: input.DiagnosaImunitas,
		DiagnosaGeriatri: input.DiagnosaGeriatri,
		DiagnosaLainnya:  input.DiagnosaLainnya,

		LaporkanTimGizi:  input.LaporkanTimGizi,
		TanggalLaporGizi: input.TanggalLaporGizi,

		// Daftar Masalah Keperawatan
		MasalahKeperawatan1: input.MasalahKeperawatan1,
		TujuanTerukur1:      input.TujuanTerukur1,
		MasalahKeperawatan2: input.MasalahKeperawatan2,
		TujuanTerukur2:      input.TujuanTerukur2,
		MasalahKeperawatan3: input.MasalahKeperawatan3,
		TujuanTerukur3:      input.TujuanTerukur3,
		MasalahKeperawatan4: input.MasalahKeperawatan4,
		TujuanTerukur4:      input.TujuanTerukur4,
		MasalahKeperawatan5: input.MasalahKeperawatan5,
		TujuanTerukur5:      input.TujuanTerukur5,

		DisusunRencanaKeperawatan: input.DisusunRencanaKeperawatan,

		// Data Medis
		KeluhanUtama:          input.KeluhanUtama,
		RiwayatPenyakitDahulu: input.RiwayatPenyakitDahulu,

		// Pemeriksaan Umum
		Kesadaran:         input.Kesadaran,
		TekananDarahMedis: input.TekananDarahMedis,
		SuhuTubuh:         input.SuhuTubuh,
		PernafasanMedis:   input.PernafasanMedis,
		NadiMedis:         input.NadiMedis,
		TinggiBadan:       input.TinggiBadan,
		BeratBadan:        input.BeratBadan,
		IMT:               input.IMT,

		// Pemeriksaan Fisik
		MataAnemia:      input.MataAnemia,
		MataIkterus:     input.MataIkterus,
		MataReflexPupil: input.MataReflexPupil,
		MataOedema:      input.MataOedema,

		THTTonsil:  input.THTTonsil,
		THTPharing: input.THTPharing,
		THTLidah:   input.THTLidah,
		THTBibir:   input.THTBibir,

		LeherJVP:       input.LeherJVP,
		LeherKelenjar:  input.LeherKelenjar,
		LeherKakuKuduk: input.LeherKakuKuduk,

		ThoraksSimetris: input.ThoraksSimetris,
		ThoraksLainnya:  input.ThoraksLainnya,

		KardiovaskulerS1S2:    input.KardiovaskulerS1S2,
		KardiovaskulerMurmur:  input.KardiovaskulerMurmur,
		KardiovaskulerLainnya: input.KardiovaskulerLainnya,

		PulmoSuaraNafas: input.PulmoSuaraNafas,
		PulmoRonchi:     input.PulmoRonchi,
		PulmoWheezing:   input.PulmoWheezing,
		PulmoLainnya:    input.PulmoLainnya,

		AbdomenDistensi:    input.AbdomenDistensi,
		AbdomenMeteorismus: input.AbdomenMeteorismus,
		AbdomenPeristaltic: input.AbdomenPeristaltic,
		AbdomenAscites:     input.AbdomenAscites,
		AbdomenNyeriTekan:  input.AbdomenNyeriTekan,
		AbdomenNyeriLokasi: input.AbdomenNyeriLokasi,

		Hepar: input.Hepar,
		Lien:  input.Lien,

		EkstremitasHangatDingin: input.EkstremitasHangatDingin,
		EkstremitasEdema:        input.EkstremitasEdema,
		EkstremitasEdemaLokasi:  input.EkstremitasEdemaLokasi,

		// Pemeriksaan Penunjang
		PemeriksaanPenunjang: input.PemeriksaanPenunjang,

		// Terapi Tindakan
		TerapiTindakan: input.TerapiTindakan,

		// Resep HD
		JenisHD:                       input.JenisHD,
		BBKering:                      input.BBKering,
		FrekuensiHD:                   input.FrekuensiHD,
		LamaHD:                        input.LamaHD,
		JamHD:                         input.JamHD,
		LuasMembraneDialyzer:          input.LuasMembraneDialyzer,
		DialisatFlow:                  input.DialisatFlow,
		JenisAksesVaskuler:            input.JenisAksesVaskuler,
		UkuranJarum:                   input.UkuranJarum,
		HeparinisasiDosisAwal:         input.HeparinisasiDosisAwal,
		HeparinisasiDosisPemeliharaan: input.HeparinisasiDosisPemeliharaan,

		// Daftar Masalah Medis
		MasalahMedis1: input.MasalahMedis1,
		RencanaMedis1: input.RencanaMedis1,
		MasalahMedis2: input.MasalahMedis2,
		RencanaMedis2: input.RencanaMedis2,
		MasalahMedis3: input.MasalahMedis3,
		RencanaMedis3: input.RencanaMedis3,
		MasalahMedis4: input.MasalahMedis4,
		RencanaMedis4: input.RencanaMedis4,
		MasalahMedis5: input.MasalahMedis5,
		RencanaMedis5: input.RencanaMedis5,

		// Metadata
		NoRegistrasi: input.NoRegistrasi,
		KDDokter:     input.KDDokter,
		NamaDokter:   input.NamaDokter,
		KDPetugas:    input.KDPetugas,
		NamaPetugas:  input.NamaPetugas,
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
	pengkajian.Tgl = input.Tgl
	pengkajian.Jam = input.Jam
	pengkajian.JenisPasien = input.JenisPasien
	pengkajian.RujukanDari = input.RujukanDari
	pengkajian.KeadaanUmum = input.KeadaanUmum
	pengkajian.TekananDarah = input.TekananDarah
	pengkajian.Nadi = input.Nadi
	pengkajian.Pernafasan = input.Pernafasan
	pengkajian.Suhu = input.Suhu

	// Riwayat Kesehatan
	pengkajian.RiwayatPenyakitLalu = input.RiwayatPenyakitLalu
	pengkajian.RiwayatPenyakitLaluKet = input.RiwayatPenyakitLaluKet
	pengkajian.PernahDirawat = input.PernahDirawat
	pengkajian.PernahDirawatDiagnosa = input.PernahDirawatDiagnosa
	pengkajian.PernahDirawatKapan = input.PernahDirawatKapan
	pengkajian.PernahDirawatDi = input.PernahDirawatDi
	pengkajian.PernahDioperasi = input.PernahDioperasi
	pengkajian.PernahDioperasiJenis = input.PernahDioperasiJenis
	pengkajian.PernahDioperasiKapan = input.PernahDioperasiKapan
	pengkajian.MasihDalamPengobatan = input.MasihDalamPengobatan
	pengkajian.MasihDalamPengobatanObat = input.MasihDalamPengobatanObat

	// Riwayat Penyakit Keluarga
	pengkajian.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	pengkajian.RiwayatHipertensi = input.RiwayatHipertensi
	pengkajian.RiwayatJantung = input.RiwayatJantung
	pengkajian.RiwayatParu = input.RiwayatParu
	pengkajian.RiwayatDM = input.RiwayatDM
	pengkajian.RiwayatGinjal = input.RiwayatGinjal
	pengkajian.RiwayatLainnya = input.RiwayatLainnya

	// Ketergantungan
	pengkajian.KetergantunganTerhadap = input.KetergantunganTerhadap
	pengkajian.KetergantunganObat = input.KetergantunganObat
	pengkajian.KetergantunganRokok = input.KetergantunganRokok
	pengkajian.KetergantunganAlkohol = input.KetergantunganAlkohol
	pengkajian.KetergantunganLainnya = input.KetergantunganLainnya

	// Riwayat Pekerjaan
	pengkajian.RiwayatPekerjaan = input.RiwayatPekerjaan
	pengkajian.RiwayatPekerjaanKet = input.RiwayatPekerjaanKet

	// Riwayat Alergi
	pengkajian.RiwayatAlergi = input.RiwayatAlergi
	pengkajian.AlergiObat = input.AlergiObat
	pengkajian.AlergiMakanan = input.AlergiMakanan
	pengkajian.AlergiLainnya = input.AlergiLainnya
	pengkajian.ReaksiAlergi = input.ReaksiAlergi

	// Status Sosial Ekonomi
	pengkajian.HubunganKeluarga = input.HubunganKeluarga
	pengkajian.KerabatNama = input.KerabatNama
	pengkajian.KerabatHubungan = input.KerabatHubungan
	pengkajian.KerabatTelepon = input.KerabatTelepon
	pengkajian.StatusEkonomi = input.StatusEkonomi
	pengkajian.StatusEkonomiKet = input.StatusEkonomiKet

	// Kebutuhan Komunikasi dan Edukasi
	pengkajian.HambatanPembelajaran = input.HambatanPembelajaran
	pengkajian.HambatanPendengaran = input.HambatanPendengaran
	pengkajian.HambatanPenglihatan = input.HambatanPenglihatan
	pengkajian.HambatanKognitif = input.HambatanKognitif
	pengkajian.HambatanFisik = input.HambatanFisik
	pengkajian.HambatanBudaya = input.HambatanBudaya
	pengkajian.HambatanEmosi = input.HambatanEmosi
	pengkajian.HambatanBahasa = input.HambatanBahasa
	pengkajian.HambatanLainnya = input.HambatanLainnya

	pengkajian.DibutuhkanPenerjemah = input.DibutuhkanPenerjemah
	pengkajian.PenerjemahBahasa = input.PenerjemahBahasa
	pengkajian.BahasaIsyarat = input.BahasaIsyarat

	// Kebutuhan Edukasi
	pengkajian.EdukasiDiagnosa = input.EdukasiDiagnosa
	pengkajian.EdukasiObat = input.EdukasiObat
	pengkajian.EdukasiDiet = input.EdukasiDiet
	pengkajian.EdukasiTindakan = input.EdukasiTindakan
	pengkajian.EdukasiRehabilitasi = input.EdukasiRehabilitasi
	pengkajian.EdukasiManajemenNyeri = input.EdukasiManajemenNyeri
	pengkajian.EdukasiLainnya = input.EdukasiLainnya

	// Risiko Cedera/Jatuh
	pengkajian.JalanTidakSeimbang = input.JalanTidakSeimbang
	pengkajian.MemegangPenopang = input.MemegangPenopang
	pengkajian.HasilRisikoJatuh = input.HasilRisikoJatuh
	pengkajian.DiberitahukanDokter = input.DiberitahukanDokter
	pengkajian.JamDiberitahukanDokter = input.JamDiberitahukanDokter

	// Status Fungsional
	pengkajian.AktivitasMobilisasi = input.AktivitasMobilisasi
	pengkajian.BantuanAktivitas = input.BantuanAktivitas
	pengkajian.AlatBantuJalan = input.AlatBantuJalan

	// Skala Nyeri
	pengkajian.Nyeri = input.Nyeri

	// Skala Nyeri FLACC
	pengkajian.SkalaNyeriWajah = input.SkalaNyeriWajah
	pengkajian.SkalaNyeriKaki = input.SkalaNyeriKaki
	pengkajian.SkalaNyeriAktivitas = input.SkalaNyeriAktivitas
	pengkajian.SkalaNyeriMenangis = input.SkalaNyeriMenangis
	pengkajian.SkalaNyeriBersuara = input.SkalaNyeriBersuara
	pengkajian.TotalSkorNyeri = input.TotalSkorNyeri

	// Nyeri Kronis
	pengkajian.NyeriKronisLokasi = input.NyeriKronisLokasi
	pengkajian.NyeriKronisFrekuensi = input.NyeriKronisFrekuensi
	pengkajian.NyeriKronisDurasi = input.NyeriKronisDurasi

	// Nyeri Akut
	pengkajian.NyeriAkutLokasi = input.NyeriAkutLokasi
	pengkajian.NyeriAkutFrekuensi = input.NyeriAkutFrekuensi
	pengkajian.NyeriAkutDurasi = input.NyeriAkutDurasi

	pengkajian.ScoreNyeri = input.ScoreNyeri

	// Nyeri Hilang
	pengkajian.NyeriHilangMinumObat = input.NyeriHilangMinumObat
	pengkajian.NyeriHilangIstirahat = input.NyeriHilangIstirahat
	pengkajian.NyeriHilangMendengarMusik = input.NyeriHilangMendengarMusik
	pengkajian.NyeriHilangBerubahPosisi = input.NyeriHilangBerubahPosisi
	pengkajian.NyeriHilangLainnya = input.NyeriHilangLainnya

	// Nutrisi
	pengkajian.PenurunanBeratBadan = input.PenurunanBeratBadan
	pengkajian.AsupanMakanBerkurang = input.AsupanMakanBerkurang
	pengkajian.TotalSkorMST = input.TotalSkorMST

	// Diagnosa Khusus
	pengkajian.DiagnosaKhusus = input.DiagnosaKhusus
	pengkajian.DiagnosaDM = input.DiagnosaDM
	pengkajian.DiagnosaGinjal = input.DiagnosaGinjal
	pengkajian.DiagnosaHati = input.DiagnosaHati
	pengkajian.DiagnosaJantung = input.DiagnosaJantung
	pengkajian.DiagnosaParu = input.DiagnosaParu
	pengkajian.DiagnosaStroke = input.DiagnosaStroke
	pengkajian.DiagnosaKanker = input.DiagnosaKanker
	pengkajian.DiagnosaImunitas = input.DiagnosaImunitas
	pengkajian.DiagnosaGeriatri = input.DiagnosaGeriatri
	pengkajian.DiagnosaLainnya = input.DiagnosaLainnya

	pengkajian.LaporkanTimGizi = input.LaporkanTimGizi
	pengkajian.TanggalLaporGizi = input.TanggalLaporGizi

	// Daftar Masalah Keperawatan
	pengkajian.MasalahKeperawatan1 = input.MasalahKeperawatan1
	pengkajian.TujuanTerukur1 = input.TujuanTerukur1
	pengkajian.MasalahKeperawatan2 = input.MasalahKeperawatan2
	pengkajian.TujuanTerukur2 = input.TujuanTerukur2
	pengkajian.MasalahKeperawatan3 = input.MasalahKeperawatan3
	pengkajian.TujuanTerukur3 = input.TujuanTerukur3
	pengkajian.MasalahKeperawatan4 = input.MasalahKeperawatan4
	pengkajian.TujuanTerukur4 = input.TujuanTerukur4
	pengkajian.MasalahKeperawatan5 = input.MasalahKeperawatan5
	pengkajian.TujuanTerukur5 = input.TujuanTerukur5

	pengkajian.DisusunRencanaKeperawatan = input.DisusunRencanaKeperawatan

	// Data Medis
	pengkajian.KeluhanUtama = input.KeluhanUtama
	pengkajian.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu

	// Pemeriksaan Umum
	pengkajian.Kesadaran = input.Kesadaran
	pengkajian.TekananDarahMedis = input.TekananDarahMedis
	pengkajian.SuhuTubuh = input.SuhuTubuh
	pengkajian.PernafasanMedis = input.PernafasanMedis
	pengkajian.NadiMedis = input.NadiMedis
	pengkajian.TinggiBadan = input.TinggiBadan
	pengkajian.BeratBadan = input.BeratBadan
	pengkajian.IMT = input.IMT

	// Pemeriksaan Fisik
	pengkajian.MataAnemia = input.MataAnemia
	pengkajian.MataIkterus = input.MataIkterus
	pengkajian.MataReflexPupil = input.MataReflexPupil
	pengkajian.MataOedema = input.MataOedema

	pengkajian.THTTonsil = input.THTTonsil
	pengkajian.THTPharing = input.THTPharing
	pengkajian.THTLidah = input.THTLidah
	pengkajian.THTBibir = input.THTBibir

	pengkajian.LeherJVP = input.LeherJVP
	pengkajian.LeherKelenjar = input.LeherKelenjar
	pengkajian.LeherKakuKuduk = input.LeherKakuKuduk

	pengkajian.ThoraksSimetris = input.ThoraksSimetris
	pengkajian.ThoraksLainnya = input.ThoraksLainnya

	pengkajian.KardiovaskulerS1S2 = input.KardiovaskulerS1S2
	pengkajian.KardiovaskulerMurmur = input.KardiovaskulerMurmur
	pengkajian.KardiovaskulerLainnya = input.KardiovaskulerLainnya

	pengkajian.PulmoSuaraNafas = input.PulmoSuaraNafas
	pengkajian.PulmoRonchi = input.PulmoRonchi
	pengkajian.PulmoWheezing = input.PulmoWheezing
	pengkajian.PulmoLainnya = input.PulmoLainnya

	pengkajian.AbdomenDistensi = input.AbdomenDistensi
	pengkajian.AbdomenMeteorismus = input.AbdomenMeteorismus
	pengkajian.AbdomenPeristaltic = input.AbdomenPeristaltic
	pengkajian.AbdomenAscites = input.AbdomenAscites
	pengkajian.AbdomenNyeriTekan = input.AbdomenNyeriTekan
	pengkajian.AbdomenNyeriLokasi = input.AbdomenNyeriLokasi

	pengkajian.Hepar = input.Hepar
	pengkajian.Lien = input.Lien

	pengkajian.EkstremitasHangatDingin = input.EkstremitasHangatDingin
	pengkajian.EkstremitasEdema = input.EkstremitasEdema
	pengkajian.EkstremitasEdemaLokasi = input.EkstremitasEdemaLokasi

	// Pemeriksaan Penunjang
	pengkajian.PemeriksaanPenunjang = input.PemeriksaanPenunjang

	// Terapi Tindakan
	pengkajian.TerapiTindakan = input.TerapiTindakan

	// Resep HD
	pengkajian.JenisHD = input.JenisHD
	pengkajian.BBKering = input.BBKering
	pengkajian.FrekuensiHD = input.FrekuensiHD
	pengkajian.LamaHD = input.LamaHD
	pengkajian.JamHD = input.JamHD
	pengkajian.LuasMembraneDialyzer = input.LuasMembraneDialyzer
	pengkajian.DialisatFlow = input.DialisatFlow
	pengkajian.JenisAksesVaskuler = input.JenisAksesVaskuler
	pengkajian.UkuranJarum = input.UkuranJarum
	pengkajian.HeparinisasiDosisAwal = input.HeparinisasiDosisAwal
	pengkajian.HeparinisasiDosisPemeliharaan = input.HeparinisasiDosisPemeliharaan

	// Daftar Masalah Medis
	pengkajian.MasalahMedis1 = input.MasalahMedis1
	pengkajian.RencanaMedis1 = input.RencanaMedis1
	pengkajian.MasalahMedis2 = input.MasalahMedis2
	pengkajian.RencanaMedis2 = input.RencanaMedis2
	pengkajian.MasalahMedis3 = input.MasalahMedis3
	pengkajian.RencanaMedis3 = input.RencanaMedis3
	pengkajian.MasalahMedis4 = input.MasalahMedis4
	pengkajian.RencanaMedis4 = input.RencanaMedis4
	pengkajian.MasalahMedis5 = input.MasalahMedis5
	pengkajian.RencanaMedis5 = input.RencanaMedis5

	// Metadata
	pengkajian.NoRegistrasi = input.NoRegistrasi
	pengkajian.KDDokter = input.KDDokter
	pengkajian.NamaDokter = input.NamaDokter
	pengkajian.KDPetugas = input.KDPetugas
	pengkajian.NamaPetugas = input.NamaPetugas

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

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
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
