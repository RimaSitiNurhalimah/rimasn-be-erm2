package asesmen_awal_medis_kebidanan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalMedisKebidananService interface {
	Create(data *AsesmenAwalMedisKebidananCreate) (*AsesmenAwalMedisKebidanan, error)
	Update(id string, data *AsesmenAwalMedisKebidananUpdate) (*AsesmenAwalMedisKebidanan, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisKebidanan, int64, error)
	GetListKebidanan(noRegistrasi string) ([]AsesmenAwalMedisKebidanan, error)
}

type asesmenAwalMedisKebidananService struct {
	db *gorm.DB
}

func NewAsesmenAwalMedisKebidananService(db *gorm.DB) AsesmenAwalMedisKebidananService {
	return &asesmenAwalMedisKebidananService{
		db: db,
	}
}

func (s *asesmenAwalMedisKebidananService) Create(input *AsesmenAwalMedisKebidananCreate) (*AsesmenAwalMedisKebidanan, error) {
	asesmen := &AsesmenAwalMedisKebidanan{
		ID:                                  time.Now().Format("20060102150405"),
		NamaPasien:                          input.NamaPasien,
		NoRegistrasi:                        input.NoRegistrasi,
		NoRm:                                input.NoRm,
		TanggalLahir:                        input.TanggalLahir,
		JenisKelamin:                        input.JenisKelamin,
		Tanggal:                             input.Tanggal,
		JamMasukRinap:                       input.JamMasukRinap,
		JamPengkajian:                       input.JamPengkajian,
		SumberData:                          input.SumberData,
		Rujukan:                             input.Rujukan,
		RujukanDi:                           input.RujukanDi,
		RujukanDiLainnya:                    input.RujukanDiLainnya,
		DiagnosisRujukan:                    input.DiagnosisRujukan,
		PendidikanIdentitas:                 input.PendidikanIdentitas,
		PekerjaanIdentitas:                  input.PekerjaanIdentitas,
		AgamaIdentitas:                      input.AgamaIdentitas,
		SukuIdentitas:                       input.SukuIdentitas,
		GolDarahIdentitas:                   input.GolDarahIdentitas,
		NamaKeluarga:                        input.NamaKeluarga,
		PendidikanKeluarga:                  input.PendidikanKeluarga,
		PekerjaanKeluarga:                   input.PekerjaanKeluarga,
		AgamaKeluarga:                       input.AgamaKeluarga,
		SukuKeluaga:                         input.SukuKeluaga,
		GolDarahKeluarga:                    input.GolDarahKeluarga,
		Alamat:                              input.Alamat,
		KeluhanUtama:                        input.KeluhanUtama,
		RiwayatPenyakitSekarang:             input.RiwayatPenyakitSekarang,
		RiwayatPenyakitDahulu:               input.RiwayatPenyakitDahulu,
		RiwayatPenyakitDahuluLainnya:        input.RiwayatPenyakitDahuluLainnya,
		PernahDirawat:                       input.PernahDirawat,
		PernahDirawatDiagnosis:              input.PernahDirawatDiagnosis,
		PernahDirawatKapan:                  input.PernahDirawatKapan,
		PernahDirawatDi:                     input.PernahDirawatDi,
		PernahDioperasi:                     input.PernahDioperasi,
		PernahDioperasiJenis:                input.PernahDioperasiJenis,
		PernahDioperasiKapan:                input.PernahDioperasiKapan,
		DalamPengobatan:                     input.DalamPengobatan,
		ObatApa:                             input.ObatApa,
		RiwayatPenyakitDalamKeluarga:        input.RiwayatPenyakitDalamKeluarga,
		RiwayatPenyakitDalamKeluargaLainnya: input.RiwayatPenyakitDalamKeluargaLainnya,
		Ketergantungan:                      input.Ketergantungan,
		KetergantunganTerhadap:              input.KetergantunganTerhadap,
		KetergantunganTerhadapLain:          input.KetergantunganTerhadapLain,
		KetergantunganTerhadapLainnya:       input.KetergantunganTerhadapLainnya,
		RiwayatPekerjaan:                    input.RiwayatPekerjaan,
		RiwayatPekerjaanLainnya:             input.RiwayatPekerjaanLainnya,
		RiwayatAlergi:                       input.RiwayatAlergi,
		AlergiObat:                          input.AlergiObat,
		AlergiObatKet:                       input.AlergiObatKet,
		AlergiMakanan:                       input.AlergiMakanan,
		AlergiMakananKet:                    input.AlergiMakananKet,
		AlergiLainnya:                       input.AlergiLainnya,
		AlergiLainnyaKet:                    input.AlergiLainnyaKet,
		Reaksi:                              input.Reaksi,
		RiwayatPemakaianAlat:                input.RiwayatPemakaianAlat,
		JenisPemakaian:                      input.JenisPemakaian,
		LamaPemakaian:                       input.LamaPemakaian,
		Keluhan:                             input.Keluhan,
		RiwayatPernikahan:                   input.RiwayatPernikahan,
		RiwayatPernikahanLainnya:            input.RiwayatPernikahanLainnya,
		PertamaKawin:                        input.PertamaKawin,
		DenganSuami1:                        input.DenganSuami1,
		Ke2_3:                               input.Ke2_3,
		Umur:                                input.Umur,
		Siklus:                              input.Siklus,
		Siklusnya:                           input.Siklusnya,
		SiklusLainnya:                       input.SiklusLainnya,
		KeluhanHaid:                         input.KeluhanHaid,
		KeluhanHaidLainnya:                  input.KeluhanHaidLainnya,
		Hpht:                                input.Hpht,
		TaksiranPartus:                      input.TaksiranPartus,
		RiwayatPenyakitGinekologi:           input.RiwayatPenyakitGinekologi,
		PenyakitGinekologi:                  input.PenyakitGinekologi,
		PenyakitGinekologiLain:              input.PenyakitGinekologiLain,
		TglPartus:                           input.TglPartus,
		TempatPartus:                        input.TempatPartus,
		UmurKehamilan:                       input.UmurKehamilan,
		JenisPersalinan:                     input.JenisPersalinan,
		Penolong:                            input.Penolong,
		AnakJk:                              input.AnakJk,
		AnakBb:                              input.AnakBb,
		AnakPb:                              input.AnakPb,
		Nifas:                               input.Nifas,
		StatusPsikologis:                    input.StatusPsikologis,
		StatusPsikologisLainnya:             input.StatusPsikologisLainnya,
		HubunganKeluarga:                    input.HubunganKeluarga,
		NamaKerabat:                         input.NamaKerabat,
		HubunganKerabat:                     input.HubunganKerabat,
		TeleponKerabat:                      input.TeleponKerabat,
		StatusEkonomi:                       input.StatusEkonomi,
		StatusEkonomiLainnya:                input.StatusEkonomiLainnya,
		KegiatanKeagamaan:                   input.KegiatanKeagamaan,
		KegiatanSpiritual:                   input.KegiatanSpiritual,
		HambatanPembelajaran:                input.HambatanPembelajaran,
		HambatanDalam:                       input.HambatanDalam,
		HambatanDalamLainnya:                input.HambatanDalamLainnya,
		ButuhPenerjemah:                     input.ButuhPenerjemah,
		ButuhPenerjemahLainnya:              input.ButuhPenerjemahLainnya,
		BahasaIsyarat:                       input.BahasaIsyarat,
		KebutuhanEdukasi:                    input.KebutuhanEdukasi,
		KebutuhanEdukasiLainnya:             input.KebutuhanEdukasiLainnya,
		BersediaDikunjungi:                  input.BersediaDikunjungi,
		Dikunjungi:                          input.Dikunjungi,
		RisikoCedera:                        input.RisikoCedera,
		AktivitasMobilisasi:                 input.AktivitasMobilisasi,
		AktivitasMobilisasiLainnya:          input.AktivitasMobilisasiLainnya,
		AlatBantu:                           input.AlatBantu,
		Nyeri:                               input.Nyeri,
		Skrining_nyeri:                      input.Skrining_nyeri,
		Nyeri_kronis:                        input.Nyeri_kronis,
		Lokasi:                              input.Lokasi,
		Frekuensi:                           input.Frekuensi,
		Durasi:                              input.Durasi,
		NyeriAkut:                           input.NyeriAkut,
		FrekuensiAkut:                       input.FrekuensiAkut,
		LokasiAkut:                          input.LokasiAkut,
		DurasiAkut:                          input.DurasiAkut,
		ScoreNyeri:                          input.ScoreNyeri,
		NyeriHilang:                         input.NyeriHilang,
		NyeriHilangLainnya:                  input.NyeriHilangLainnya,
		AsupanBerkurang:                     input.AsupanBerkurang,
		GangguanMetabolism:                  input.GangguanMetabolism,
		GangguanMetabolismLainnya:           input.GangguanMetabolismLainnya,
		PerubahanBb:                         input.PerubahanBb,
		NilaiHb:                             input.NilaiHb,
		TanggalLapor:                        input.TanggalLapor,
		JamLapor:                            input.JamLapor,
		PenurunanBb:                         input.PenurunanBb,
		PenurunanKg:                         input.PenurunanKg,
		BerkurangNafsuMakan:                 input.BerkurangNafsuMakan,
		DiagnosaKhusus:                      input.DiagnosaKhusus,
		DiagnosaDengan:                      input.DiagnosaDengan,
		DiagnosaDenganLainnya:               input.DiagnosaDenganLainnya,
		SudahLapor:                          input.SudahLapor,
		SudahLaporJam:                       input.SudahLaporJam,
		SudahLaporTanggal:                   input.SudahLaporTanggal,
		MasalahKebidanan:                    input.MasalahKebidanan,
		TujuanTarget:                        input.TujuanTarget,
		KdPetugasMedis:                      input.KdPetugasMedis,
		NamaPetugasMedis:                    input.NamaPetugasMedis,
		TipePetugasMedis:                    input.TipePetugasMedis,
		SumberDataLainnya:                   input.SumberDataLainnya,
		CreatedAt:                           time.Now(),
		UpdatedAt:                           time.Now(),
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalMedisKebidananService) Update(id string, input *AsesmenAwalMedisKebidananUpdate) (*AsesmenAwalMedisKebidanan, error) {
	var asesmen AsesmenAwalMedisKebidanan

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.NamaPasien = input.NamaPasien
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.NoRm = input.NoRm
	asesmen.TanggalLahir = input.TanggalLahir
	asesmen.JenisKelamin = input.JenisKelamin
	asesmen.Tanggal = input.Tanggal
	asesmen.JamMasukRinap = input.JamMasukRinap
	asesmen.JamPengkajian = input.JamPengkajian
	asesmen.SumberData = input.SumberData
	asesmen.Rujukan = input.Rujukan
	asesmen.RujukanDi = input.RujukanDi
	asesmen.RujukanDiLainnya = input.RujukanDiLainnya
	asesmen.DiagnosisRujukan = input.DiagnosisRujukan
	asesmen.PendidikanIdentitas = input.PendidikanIdentitas
	asesmen.PekerjaanIdentitas = input.PekerjaanIdentitas
	asesmen.AgamaIdentitas = input.AgamaIdentitas
	asesmen.SukuIdentitas = input.SukuIdentitas
	asesmen.GolDarahIdentitas = input.GolDarahIdentitas
	asesmen.NamaKeluarga = input.NamaKeluarga
	asesmen.PendidikanKeluarga = input.PendidikanKeluarga
	asesmen.PekerjaanKeluarga = input.PekerjaanKeluarga
	asesmen.AgamaKeluarga = input.AgamaKeluarga
	asesmen.SukuKeluaga = input.SukuKeluaga
	asesmen.GolDarahKeluarga = input.GolDarahKeluarga
	asesmen.Alamat = input.Alamat
	asesmen.KeluhanUtama = input.KeluhanUtama
	asesmen.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	asesmen.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	asesmen.RiwayatPenyakitDahuluLainnya = input.RiwayatPenyakitDahuluLainnya
	asesmen.PernahDirawat = input.PernahDirawat
	asesmen.PernahDirawatDiagnosis = input.PernahDirawatDiagnosis
	asesmen.PernahDirawatKapan = input.PernahDirawatKapan
	asesmen.PernahDirawatDi = input.PernahDirawatDi
	asesmen.PernahDioperasi = input.PernahDioperasi
	asesmen.PernahDioperasiJenis = input.PernahDioperasiJenis
	asesmen.PernahDioperasiKapan = input.PernahDioperasiKapan
	asesmen.DalamPengobatan = input.DalamPengobatan
	asesmen.ObatApa = input.ObatApa
	asesmen.RiwayatPenyakitDalamKeluarga = input.RiwayatPenyakitDalamKeluarga
	asesmen.RiwayatPenyakitDalamKeluargaLainnya = input.RiwayatPenyakitDalamKeluargaLainnya
	asesmen.Ketergantungan = input.Ketergantungan
	asesmen.KetergantunganTerhadap = input.KetergantunganTerhadap
	asesmen.KetergantunganTerhadapLain = input.KetergantunganTerhadapLain
	asesmen.KetergantunganTerhadapLainnya = input.KetergantunganTerhadapLainnya
	asesmen.RiwayatPekerjaan = input.RiwayatPekerjaan
	asesmen.RiwayatPekerjaanLainnya = input.RiwayatPekerjaanLainnya
	asesmen.RiwayatAlergi = input.RiwayatAlergi
	asesmen.AlergiObat = input.AlergiObat
	asesmen.AlergiObatKet = input.AlergiObatKet
	asesmen.AlergiMakanan = input.AlergiMakanan
	asesmen.AlergiMakananKet = input.AlergiMakananKet
	asesmen.AlergiLainnya = input.AlergiLainnya
	asesmen.AlergiLainnyaKet = input.AlergiLainnyaKet
	asesmen.Reaksi = input.Reaksi
	asesmen.RiwayatPemakaianAlat = input.RiwayatPemakaianAlat
	asesmen.JenisPemakaian = input.JenisPemakaian
	asesmen.LamaPemakaian = input.LamaPemakaian
	asesmen.Keluhan = input.Keluhan
	asesmen.RiwayatPernikahan = input.RiwayatPernikahan
	asesmen.RiwayatPernikahanLainnya = input.RiwayatPernikahanLainnya
	asesmen.PertamaKawin = input.PertamaKawin
	asesmen.DenganSuami1 = input.DenganSuami1
	asesmen.Ke2_3 = input.Ke2_3
	asesmen.Umur = input.Umur
	asesmen.Siklus = input.Siklus
	asesmen.Siklusnya = input.Siklusnya
	asesmen.SiklusLainnya = input.SiklusLainnya
	asesmen.KeluhanHaid = input.KeluhanHaid
	asesmen.KeluhanHaidLainnya = input.KeluhanHaidLainnya
	asesmen.Hpht = input.Hpht
	asesmen.TaksiranPartus = input.TaksiranPartus
	asesmen.RiwayatPenyakitGinekologi = input.RiwayatPenyakitGinekologi
	asesmen.PenyakitGinekologi = input.PenyakitGinekologi
	asesmen.PenyakitGinekologiLain = input.PenyakitGinekologiLain
	asesmen.TglPartus = input.TglPartus
	asesmen.TempatPartus = input.TempatPartus
	asesmen.UmurKehamilan = input.UmurKehamilan
	asesmen.JenisPersalinan = input.JenisPersalinan
	asesmen.Penolong = input.Penolong
	asesmen.AnakJk = input.AnakJk
	asesmen.AnakBb = input.AnakBb
	asesmen.AnakPb = input.AnakPb
	asesmen.Nifas = input.Nifas
	asesmen.StatusPsikologis = input.StatusPsikologis
	asesmen.StatusPsikologisLainnya = input.StatusPsikologisLainnya
	asesmen.HubunganKeluarga = input.HubunganKeluarga
	asesmen.NamaKerabat = input.NamaKerabat
	asesmen.HubunganKerabat = input.HubunganKerabat
	asesmen.TeleponKerabat = input.TeleponKerabat
	asesmen.StatusEkonomi = input.StatusEkonomi
	asesmen.StatusEkonomiLainnya = input.StatusEkonomiLainnya
	asesmen.KegiatanKeagamaan = input.KegiatanKeagamaan
	asesmen.KegiatanSpiritual = input.KegiatanSpiritual
	asesmen.HambatanPembelajaran = input.HambatanPembelajaran
	asesmen.HambatanDalam = input.HambatanDalam
	asesmen.HambatanDalamLainnya = input.HambatanDalamLainnya
	asesmen.ButuhPenerjemah = input.ButuhPenerjemah
	asesmen.ButuhPenerjemahLainnya = input.ButuhPenerjemahLainnya
	asesmen.BahasaIsyarat = input.BahasaIsyarat
	asesmen.KebutuhanEdukasi = input.KebutuhanEdukasi
	asesmen.KebutuhanEdukasiLainnya = input.KebutuhanEdukasiLainnya
	asesmen.BersediaDikunjungi = input.BersediaDikunjungi
	asesmen.Dikunjungi = input.Dikunjungi
	asesmen.RisikoCedera = input.RisikoCedera
	asesmen.AktivitasMobilisasi = input.AktivitasMobilisasi
	asesmen.AktivitasMobilisasiLainnya = input.AktivitasMobilisasiLainnya
	asesmen.AlatBantu = input.AlatBantu
	asesmen.Nyeri = input.Nyeri
	asesmen.Skrining_nyeri = input.Skrining_nyeri
	asesmen.Nyeri_kronis = input.Nyeri_kronis
	asesmen.Lokasi = input.Lokasi
	asesmen.Frekuensi = input.Frekuensi
	asesmen.Durasi = input.Durasi
	asesmen.NyeriAkut = input.NyeriAkut
	asesmen.FrekuensiAkut = input.FrekuensiAkut
	asesmen.LokasiAkut = input.LokasiAkut
	asesmen.DurasiAkut = input.DurasiAkut
	asesmen.ScoreNyeri = input.ScoreNyeri
	asesmen.NyeriHilang = input.NyeriHilang
	asesmen.NyeriHilangLainnya = input.NyeriHilangLainnya
	asesmen.AsupanBerkurang = input.AsupanBerkurang
	asesmen.GangguanMetabolism = input.GangguanMetabolism
	asesmen.GangguanMetabolismLainnya = input.GangguanMetabolismLainnya
	asesmen.PerubahanBb = input.PerubahanBb
	asesmen.NilaiHb = input.NilaiHb
	asesmen.TanggalLapor = input.TanggalLapor
	asesmen.JamLapor = input.JamLapor
	asesmen.PenurunanBb = input.PenurunanBb
	asesmen.PenurunanKg = input.PenurunanKg
	asesmen.BerkurangNafsuMakan = input.BerkurangNafsuMakan
	asesmen.DiagnosaKhusus = input.DiagnosaKhusus
	asesmen.DiagnosaDengan = input.DiagnosaDengan
	asesmen.DiagnosaDenganLainnya = input.DiagnosaDenganLainnya
	asesmen.SudahLapor = input.SudahLapor
	asesmen.SudahLaporJam = input.SudahLaporJam
	asesmen.MasalahKebidanan = input.MasalahKebidanan
	asesmen.TujuanTarget = input.TujuanTarget
	asesmen.KdPetugasMedis = input.KdPetugasMedis
	asesmen.NamaPetugasMedis = input.NamaPetugasMedis
	asesmen.TipePetugasMedis = input.TipePetugasMedis
	asesmen.SumberDataLainnya = input.SumberDataLainnya
	asesmen.SudahLaporTanggal = input.SudahLaporTanggal
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalMedisKebidananService) Delete(id string) error {
	var asesmen AsesmenAwalMedisKebidanan

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalMedisKebidananService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisKebidanan, int64, error) {
	var asesmenList []AsesmenAwalMedisKebidanan
	var totalRow int64

	query := s.db.Model(&AsesmenAwalMedisKebidanan{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&asesmenList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenList, totalRow, nil
}

func (s *asesmenAwalMedisKebidananService) GetListKebidanan(noRegistrasi string) ([]AsesmenAwalMedisKebidanan, error) {
	var asesmenList []AsesmenAwalMedisKebidanan

	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&asesmenList).Error; err != nil {
		return nil, err
	}

	return asesmenList, nil

}
