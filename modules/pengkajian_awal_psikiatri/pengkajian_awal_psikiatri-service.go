package pengkajianawalpsikiatri

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianAwalPsikiatriService interface {
	Create(data *PengkajianAwalPsikiatriCreate) (*PengkajianAwalPsikiatri, error)
	Update(id string, data *PengkajianAwalPsikiatriUpdate) (*PengkajianAwalPsikiatri, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalPsikiatri, int64, error)
	GetByID(id string) (*PengkajianAwalPsikiatri, error)
	GetByNoRM(noRm string) (*PengkajianAwalPsikiatri, error)
	GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalPsikiatri, error)
}

type pengkajianAwalPsikiatriService struct {
	db *gorm.DB
}

func NewPengkajianAwalPsikiatriService(db *gorm.DB) PengkajianAwalPsikiatriService {
	return &pengkajianAwalPsikiatriService{
		db: db,
	}
}

func (s *pengkajianAwalPsikiatriService) Create(input *PengkajianAwalPsikiatriCreate) (*PengkajianAwalPsikiatri, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}

	pengkajian := &PengkajianAwalPsikiatri{
		ID: now.Format("20060102150405"),

		// Identitas Pasien
		NamaPasien:                     input.NamaPasien,
		NoRegistrasi:                   input.NoRegistrasi,
		NoRM:                           input.NoRM,
		TanggalLahir:                   input.TanggalLahir,
		JenisKelamin:                   input.JenisKelamin,
		Tanggal:                        input.Tanggal,
		Jam:                            input.Jam,
		SumberData:                     input.SumberData,
		SumberDataLainnya:              input.SumberDataLainnya,
		Rujukan:                        input.Rujukan,
		RS:                             input.RS,
		DiagnosaRujukan:                input.DiagnosaRujukan,
		CaraDatang:                     input.CaraDatang,
		KeluhanUtama:                   input.KeluhanUtama,
		RiwayatPenyakitLalu:            input.RiwayatPenyakitLalu,
		RiwayatPenyakitLaluKet:         input.RiwayatPenyakitLaluKet,
		PernahDirawat:                  input.PernahDirawat,
		PernahDirawatDiagnosa:          input.PernahDirawatDiagnosa,
		PernahDirawatKapan:             input.PernahDirawatKapan,
		PernahDirawatDi:                input.PernahDirawatDi,
		PernahDioperasi:                input.PernahDioperasi,
		JenisOperasi:                   input.JenisOperasi,
		PernahDioperasiKapan:           input.PernahDioperasiKapan,
		DalamPengobatan:                input.DalamPengobatan,
		Obat:                           input.Obat,
		RiwayatPenyakitKeluarga:        input.RiwayatPenyakitKeluarga,
		RiwayatPenyakitKeluargaLain:    input.RiwayatPenyakitKeluargaLain,
		RiwayatAlergi:                  input.RiwayatAlergi,
		RiwayatAlergiLainnya:           input.RiwayatAlergiLainnya,
		Reaksi:                         input.Reaksi,
		MasalahPerkawinan:              input.MasalahPerkawinan,
		MasalahPekawinanLain:           input.MasalahPekawinanLain,
		KekerasaFisik:                  input.KekerasaFisik,
		Mencederai:                     input.Mencederai,
		Trauma:                         input.Trauma,
		TraumaKet:                      input.TraumaKet,
		GangguanTidur:                  input.GangguanTidur,
		GangguanTidurKet:               input.GangguanTidurKet,
		Konsultasi:                     input.Konsultasi,
		KonsultasiKet:                  input.KonsultasiKet,
		StatusPernikahan:               input.StatusPernikahan,
		Anak:                           input.Anak,
		JumlahAnak:                     input.JumlahAnak,
		UmurWaktuPertamaKawain:         input.UmurWaktuPertamaKawain,
		KawinSuamiSatu:                 input.KawinSuamiSatu,
		KawinSuamiDua:                  input.KawinSuamiDua,
		KawinSuamiTiga:                 input.KawinSuamiTiga,
		TinggalBersama:                 input.TinggalBersama,
		TinggalBersamaLain:             input.TinggalBersamaLain,
		TinggalBersamaKet:              input.TinggalBersamaKet,
		Kebiasaan:                      input.Kebiasaan,
		KebiasaanLain:                  input.KebiasaanLain,
		KebiasaanJumlahPerHari:         input.KebiasaanJumlahPerHari,
		HambatanPembelajaran:           input.HambatanPembelajaran,
		HambatanPembelajaranLain:       input.HambatanPembelajaranLain,
		DibutuhkanPenerjemah:           input.DibutuhkanPenerjemah,
		DibutuhkanPenerjemahKet:        input.DibutuhkanPenerjemahKet,
		BahasaIsyarat:                  input.BahasaIsyarat,
		HambatanEdukasi:                input.HambatanEdukasi,
		AdaHambatan:                    input.AdaHambatan,
		EdukasiDisukai:                 input.EdukasiDisukai,
		KebutuhanEdukasi:               input.KebutuhanEdukasi,
		KebutuhanEdukasiLain:           input.KebutuhanEdukasiLain,
		RisikoJatuh:                    input.RisikoJatuh,
		AktivitasMobilisasi:            input.AktivitasMobilisasi,
		PerluBantuan:                   input.PerluBantuan,
		AlatBantu:                      input.AlatBantu,
		Nyeri:                          input.Nyeri,
		NyeriKronisLokasi:              input.NyeriKronisLokasi,
		NyeriKronisFrekuensi:           input.NyeriKronisFrekuensi,
		NyeriKronisDurasi:              input.NyeriKronisDurasi,
		ScoreNyeri:                     input.ScoreNyeri,
		NyeriHilang:                    input.NyeriHilang,
		NyeriHilangKet:                 input.NyeriHilangKet,
		PenurunanBeratBadan:            input.PenurunanBeratBadan,
		SkorPenurunanBeratBadan:        input.SkorPenurunanBeratBadan,
		AsupanMakanBerkurang:           input.AsupanMakanBerkurang,
		SkorAsupanMakan:                input.SkorAsupanMakan,
		TotalSkor:                      input.TotalSkor,
		DiagnosaKhusus:                 input.DiagnosaKhusus,
		DiagnosaKhususKet:              input.DiagnosaKhususKet,
		DiagnosaKhususLain:             input.DiagnosaKhususLain,
		SudahDilaporkanKeTimGizi:       input.SudahDilaporkanKeTimGizi,
		TanggalJamDilaporkan:           input.TanggalJamDilaporkan,
		MasalahKeperawatan:             input.MasalahKeperawatan,
		TujuanTerukur:                  input.TujuanTerukur,
		DisusunRencanaKeperawatan:      input.DisusunRencanaKeperawatan,
		TanggalPengkajian:              input.TanggalPengkajian,
		JamPengkajian:                  input.JamPengkajian,
		PerawatPengkaji:                input.PerawatPengkaji,
		TanggalLengkapPengkajian:       input.TanggalLengkapPengkajian,
		JamLengkapPengkajian:           input.JamLengkapPengkajian,
		PerawatPelengkap:               input.PerawatPelengkap,
		KeluhanUtamaPerawat:            input.KeluhanUtamaPerawat,
		KeluhanUtamaDokter:             input.KeluhanUtamaDokter,
		RiwayatPenyakitKeluargaPerawat: input.RiwayatPenyakitKeluargaPerawat,
		RiwayatPenyakitKeluargaDokter:  input.RiwayatPenyakitKeluargaDokter,
		NoPerawat:                      input.NoPerawat,
		NoDokter:                       input.NoDokter,
		FaktorPencetusan:               input.FaktorPencetusan,
		FungsiKerja:                    input.FungsiKerja,
		RiwayatNapza:                   input.RiwayatNapza,
		LamaPemakaian:                  input.LamaPemakaian,
		JenisZat:                       input.JenisZat,
		CaraPemakaian:                  input.CaraPemakaian,
		LatarBelakangPemakaian:         input.LatarBelakangPemakaian,
		FaktorPremorbid:                input.FaktorPremorbid,
		KesanUmum:                      input.KesanUmum,
		Kesadaran:                      input.Kesadaran,
		Mood:                           input.Mood,
		ProsesPikir:                    input.ProsesPikir,
		Penyerapan:                     input.Penyerapan,
		Intelegensi:                    input.Intelegensi,
		DoronganInsting:                input.DoronganInsting,
		Psikomotor:                     input.Psikomotor,
		Disposisi:                      input.Disposisi,
		TanggalKeluar:                  input.TanggalKeluar,
		JamKeluar:                      input.JamKeluar,
		KontrolPoliklinik:              input.KontrolPoliklinik,
		KontrolPoliklinikTanggal:       input.KontrolPoliklinikTanggal,
		DirawatRuang:                   input.DirawatRuang,
		RuangLain:                      input.RuangLain,
		MasalahDiagnosaMedis:           input.MasalahDiagnosaMedis,
		Rencana:                        input.Rencana,
		TglPengkajianDokterPoliklinik:  input.TglPengkajianDokterPoliklinik,
		JamPengkajianDokterPoliklinik:  input.JamPengkajianDokterPoliklinik,
		KDDokterPoliklinik:             input.KDDokterPoliklinik,
		DokterPoliklinik:               input.DokterPoliklinik,
		TglPengkajianDokterRuangan:     input.TglPengkajianDokterRuangan,
		JamPengkajianDokterRuangan:     input.JamPengkajianDokterRuangan,
		KDDokterRuangan:                input.KDDokterRuangan,
		DokterRuangan:                  input.DokterRuangan,
		KDPerawatPengkaji:              input.KDPerawatPengkaji,
		RiwayatPekerjaan:               input.RiwayatPekerjaan,
		RiwayatPekerjaanKet:            input.RiwayatPekerjaanKet,
		MencederaiKet:                  input.MencederaiKet,
		JumlahMenikah:                  input.JumlahMenikah,
		HambatanPembelajaranJenis:      input.HambatanPembelajaranJenis,
		NyeriKronis:                    input.NyeriKronis,
		NyeriAkut:                      input.NyeriAkut,
		NyeriAkutLokasi:                input.NyeriAkutLokasi,
		NyeriAkutFrekuensi:             input.NyeriAkutFrekuensi,
		NyeriAkutDurasi:                input.NyeriAkutDurasi,
		KetergantunganTerhadap:         input.KetergantunganTerhadap,
		KetergantunganLainnya:          input.KetergantunganLainnya,
		KDPerawatPelengkap:             input.KDPerawatPelengkap,
		RiwayatPenyakitDahuluDokter:    input.RiwayatPenyakitDahuluDokter,
		PemeriksaanPenunjang:           input.PemeriksaanPenunjang,
		Dirawat:                        input.Dirawat,

		CreatedAt: now,
	}

	if err := s.db.Create(pengkajian).Error; err != nil {
		return nil, err
	}

	return pengkajian, nil
}

func (s *pengkajianAwalPsikiatriService) Update(id string, input *PengkajianAwalPsikiatriUpdate) (*PengkajianAwalPsikiatri, error) {
	var pengkajian PengkajianAwalPsikiatri

	if err := s.db.First(&pengkajian, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Update semua field dari input
	pengkajian.NamaPasien = input.NamaPasien
	pengkajian.NoRM = input.NoRM
	pengkajian.TanggalLahir = input.TanggalLahir
	pengkajian.JenisKelamin = input.JenisKelamin
	pengkajian.Tanggal = input.Tanggal
	pengkajian.Jam = input.Jam
	pengkajian.SumberData = input.SumberData
	pengkajian.SumberDataLainnya = input.SumberDataLainnya
	pengkajian.Rujukan = input.Rujukan
	pengkajian.RS = input.RS
	pengkajian.DiagnosaRujukan = input.DiagnosaRujukan
	pengkajian.CaraDatang = input.CaraDatang
	pengkajian.KeluhanUtama = input.KeluhanUtama
	pengkajian.RiwayatPenyakitLalu = input.RiwayatPenyakitLalu
	pengkajian.RiwayatPenyakitLaluKet = input.RiwayatPenyakitLaluKet
	pengkajian.PernahDirawat = input.PernahDirawat
	pengkajian.PernahDirawatDiagnosa = input.PernahDirawatDiagnosa
	pengkajian.PernahDirawatKapan = input.PernahDirawatKapan
	pengkajian.PernahDirawatDi = input.PernahDirawatDi
	pengkajian.PernahDioperasi = input.PernahDioperasi
	pengkajian.JenisOperasi = input.JenisOperasi
	pengkajian.PernahDioperasiKapan = input.PernahDioperasiKapan
	pengkajian.DalamPengobatan = input.DalamPengobatan
	pengkajian.Obat = input.Obat
	pengkajian.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	pengkajian.RiwayatPenyakitKeluargaLain = input.RiwayatPenyakitKeluargaLain
	pengkajian.RiwayatAlergi = input.RiwayatAlergi
	pengkajian.RiwayatAlergiLainnya = input.RiwayatAlergiLainnya
	pengkajian.Reaksi = input.Reaksi
	pengkajian.MasalahPerkawinan = input.MasalahPerkawinan
	pengkajian.MasalahPekawinanLain = input.MasalahPekawinanLain
	pengkajian.KekerasaFisik = input.KekerasaFisik
	pengkajian.Mencederai = input.Mencederai
	pengkajian.Trauma = input.Trauma
	pengkajian.TraumaKet = input.TraumaKet
	pengkajian.GangguanTidur = input.GangguanTidur
	pengkajian.GangguanTidurKet = input.GangguanTidurKet
	pengkajian.Konsultasi = input.Konsultasi
	pengkajian.KonsultasiKet = input.KonsultasiKet
	pengkajian.StatusPernikahan = input.StatusPernikahan
	pengkajian.Anak = input.Anak
	pengkajian.JumlahAnak = input.JumlahAnak
	pengkajian.UmurWaktuPertamaKawain = input.UmurWaktuPertamaKawain
	pengkajian.KawinSuamiSatu = input.KawinSuamiSatu
	pengkajian.KawinSuamiDua = input.KawinSuamiDua
	pengkajian.KawinSuamiTiga = input.KawinSuamiTiga
	pengkajian.TinggalBersama = input.TinggalBersama
	pengkajian.TinggalBersamaLain = input.TinggalBersamaLain
	pengkajian.TinggalBersamaKet = input.TinggalBersamaKet
	pengkajian.Kebiasaan = input.Kebiasaan
	pengkajian.KebiasaanLain = input.KebiasaanLain
	pengkajian.KebiasaanJumlahPerHari = input.KebiasaanJumlahPerHari
	pengkajian.HambatanPembelajaran = input.HambatanPembelajaran
	pengkajian.HambatanPembelajaranLain = input.HambatanPembelajaranLain
	pengkajian.DibutuhkanPenerjemah = input.DibutuhkanPenerjemah
	pengkajian.DibutuhkanPenerjemahKet = input.DibutuhkanPenerjemahKet
	pengkajian.BahasaIsyarat = input.BahasaIsyarat
	pengkajian.HambatanEdukasi = input.HambatanEdukasi
	pengkajian.AdaHambatan = input.AdaHambatan
	pengkajian.EdukasiDisukai = input.EdukasiDisukai
	pengkajian.KebutuhanEdukasi = input.KebutuhanEdukasi
	pengkajian.KebutuhanEdukasiLain = input.KebutuhanEdukasiLain
	pengkajian.RisikoJatuh = input.RisikoJatuh
	pengkajian.AktivitasMobilisasi = input.AktivitasMobilisasi
	pengkajian.PerluBantuan = input.PerluBantuan
	pengkajian.AlatBantu = input.AlatBantu
	pengkajian.Nyeri = input.Nyeri
	pengkajian.NyeriKronisLokasi = input.NyeriKronisLokasi
	pengkajian.NyeriKronisFrekuensi = input.NyeriKronisFrekuensi
	pengkajian.NyeriKronisDurasi = input.NyeriKronisDurasi
	pengkajian.ScoreNyeri = input.ScoreNyeri
	pengkajian.NyeriHilang = input.NyeriHilang
	pengkajian.NyeriHilangKet = input.NyeriHilangKet
	pengkajian.PenurunanBeratBadan = input.PenurunanBeratBadan
	pengkajian.SkorPenurunanBeratBadan = input.SkorPenurunanBeratBadan
	pengkajian.AsupanMakanBerkurang = input.AsupanMakanBerkurang
	pengkajian.SkorAsupanMakan = input.SkorAsupanMakan
	pengkajian.TotalSkor = input.TotalSkor
	pengkajian.DiagnosaKhusus = input.DiagnosaKhusus
	pengkajian.DiagnosaKhususKet = input.DiagnosaKhususKet
	pengkajian.DiagnosaKhususLain = input.DiagnosaKhususLain
	pengkajian.SudahDilaporkanKeTimGizi = input.SudahDilaporkanKeTimGizi
	pengkajian.TanggalJamDilaporkan = input.TanggalJamDilaporkan
	pengkajian.KeluhanUtamaPerawat = input.KeluhanUtamaPerawat
	pengkajian.KeluhanUtamaDokter = input.KeluhanUtamaDokter
	pengkajian.RiwayatPenyakitKeluargaPerawat = input.RiwayatPenyakitKeluargaPerawat
	pengkajian.RiwayatPenyakitKeluargaDokter = input.RiwayatPenyakitKeluargaDokter
	pengkajian.NoPerawat = input.NoPerawat
	pengkajian.NoDokter = input.NoDokter
	pengkajian.FaktorPencetusan = input.FaktorPencetusan
	pengkajian.FungsiKerja = input.FungsiKerja
	pengkajian.RiwayatNapza = input.RiwayatNapza
	pengkajian.LamaPemakaian = input.LamaPemakaian
	pengkajian.JenisZat = input.JenisZat
	pengkajian.CaraPemakaian = input.CaraPemakaian
	pengkajian.LatarBelakangPemakaian = input.LatarBelakangPemakaian
	pengkajian.FaktorPremorbid = input.FaktorPremorbid
	pengkajian.KesanUmum = input.KesanUmum
	pengkajian.Kesadaran = input.Kesadaran
	pengkajian.Mood = input.Mood
	pengkajian.ProsesPikir = input.ProsesPikir
	pengkajian.Penyerapan = input.Penyerapan
	pengkajian.Intelegensi = input.Intelegensi
	pengkajian.DoronganInsting = input.DoronganInsting
	pengkajian.Psikomotor = input.Psikomotor
	pengkajian.Disposisi = input.Disposisi
	pengkajian.TanggalKeluar = input.TanggalKeluar
	pengkajian.JamKeluar = input.JamKeluar
	pengkajian.KontrolPoliklinik = input.KontrolPoliklinik
	pengkajian.KontrolPoliklinikTanggal = input.KontrolPoliklinikTanggal
	pengkajian.DirawatRuang = input.DirawatRuang
	pengkajian.RuangLain = input.RuangLain
	pengkajian.MasalahDiagnosaMedis = input.MasalahDiagnosaMedis
	pengkajian.Rencana = input.Rencana
	pengkajian.TglPengkajianDokterPoliklinik = input.TglPengkajianDokterPoliklinik
	pengkajian.JamPengkajianDokterPoliklinik = input.JamPengkajianDokterPoliklinik
	pengkajian.KDDokterPoliklinik = input.KDDokterPoliklinik
	pengkajian.DokterPoliklinik = input.DokterPoliklinik
	pengkajian.TglPengkajianDokterRuangan = input.TglPengkajianDokterRuangan
	pengkajian.JamPengkajianDokterRuangan = input.JamPengkajianDokterRuangan
	pengkajian.KDDokterRuangan = input.KDDokterRuangan
	pengkajian.DokterRuangan = input.DokterRuangan
	pengkajian.RiwayatPekerjaan = input.RiwayatPekerjaan
	pengkajian.RiwayatPekerjaanKet = input.RiwayatPekerjaanKet
	pengkajian.MencederaiKet = input.MencederaiKet
	pengkajian.JumlahMenikah = input.JumlahMenikah
	pengkajian.HambatanPembelajaranJenis = input.HambatanPembelajaranJenis
	pengkajian.NyeriKronis = input.NyeriKronis
	pengkajian.NyeriAkut = input.NyeriAkut
	pengkajian.NyeriAkutLokasi = input.NyeriAkutLokasi
	pengkajian.NyeriAkutFrekuensi = input.NyeriAkutFrekuensi
	pengkajian.NyeriAkutDurasi = input.NyeriAkutDurasi
	pengkajian.KetergantunganTerhadap = input.KetergantunganTerhadap
	pengkajian.KetergantunganLainnya = input.KetergantunganLainnya
	pengkajian.MasalahKeperawatan = input.MasalahKeperawatan
	pengkajian.TujuanTerukur = input.TujuanTerukur
	pengkajian.DisusunRencanaKeperawatan = input.DisusunRencanaKeperawatan
	pengkajian.TanggalPengkajian = input.TanggalPengkajian
	pengkajian.KDPerawatPelengkap = input.KDPerawatPelengkap
	pengkajian.PerawatPelengkap = input.PerawatPelengkap
	pengkajian.TanggalLengkapPengkajian = input.TanggalLengkapPengkajian
	pengkajian.JamLengkapPengkajian = input.JamLengkapPengkajian
	pengkajian.PerawatPengkaji = input.PerawatPengkaji
	pengkajian.JamPengkajian = input.JamPengkajian
	pengkajian.RiwayatPenyakitDahuluDokter = input.RiwayatPenyakitDahuluDokter
	pengkajian.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	pengkajian.Dirawat = input.Dirawat
	pengkajian.UpdatedAt = time.Now()

	if err := s.db.Save(&pengkajian).Error; err != nil {
		return nil, err
	}

	return &pengkajian, nil
}

func (s *pengkajianAwalPsikiatriService) Delete(id string) error {
	return s.db.Where("id = ?", id).Delete(&PengkajianAwalPsikiatri{}).Error
}

func (s *pengkajianAwalPsikiatriService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalPsikiatri, int64, error) {
	var pengkajian []PengkajianAwalPsikiatri
	var total int64

	// Validasi dan set default limit
	if limit <= 0 {
		limit = 10
	}

	// Hitung offset berdasarkan page
	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PengkajianAwalPsikiatri{})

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
		query = query.Where("LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(keluhan_utama) LIKE ? OR LOWER(diagnosa_rujukan) LIKE ? OR LOWER(riwayat_penyakit_lalu_ket) LIKE ? OR LOWER(riwayat_penyakit_lalu) LIKE ? OR LOWER(risiko_jatuh) LIKE ? OR LOWER(aktivitas_mobilisasi) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Hitung total terlebih dahulu
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Ambil data dengan pagination
	if err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&pengkajian).Error; err != nil {
		return nil, 0, err
	}

	return pengkajian, total, nil
}

func (s *pengkajianAwalPsikiatriService) GetByID(id string) (*PengkajianAwalPsikiatri, error) {
	var pengkajian PengkajianAwalPsikiatri
	if err := s.db.Where("id = ?", id).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalPsikiatriService) GetByNoRM(noRm string) (*PengkajianAwalPsikiatri, error) {
	var pengkajian PengkajianAwalPsikiatri
	if err := s.db.Where("no_rm = ?", noRm).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalPsikiatriService) GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalPsikiatri, error) {
	var pengkajian PengkajianAwalPsikiatri
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pengkajian).Error; err != nil {
		return nil, err
	}
	return &pengkajian, nil
}
