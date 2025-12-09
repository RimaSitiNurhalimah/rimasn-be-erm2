package pengkajiananak

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianAnakService interface {
	Create(data *PengkajianAnakCreate) (*PengkajianAnak, error)
	UpdateStatus(data *PengkajianAnakUpdateStatus) (*PengkajianAnak, error)
	Update(id string, data *PengkajianAnakUpdate) (*PengkajianAnak, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAnak, int64, error)
}

type pengkajianAnakService struct {
	db *gorm.DB
}

func NewPengkajianAnakService(db *gorm.DB) PengkajianAnakService {
	return &pengkajianAnakService{
		db: db,
	}
}

func (s *pengkajianAnakService) Create(input *PengkajianAnakCreate) (*PengkajianAnak, error) {
	now := time.Now()
	pengkajianAnak := &PengkajianAnak{
		ID:                                  now.Format("20060102150405"),
		NoRegistrasi:                        input.NoRegistrasi,
		NoRm:                                input.NoRm,
		RiwayatAlergiObat:                   input.RiwayatAlergiObat,
		RiwayatAlergiMakanan:                input.RiwayatAlergiMakanan,
		RiwayatAlergiLainnya:                input.RiwayatAlergiLainnya,
		TipeReaksi:                          input.TipeReaksi,
		KeluhanUtama:                        input.KeluhanUtama,
		RiwayatPenyakitSekarang:             input.RiwayatPenyakitSekarang,
		RiwayatPenyakitDahulu:               input.RiwayatPenyakitDahulu,
		RiwayatPenyakitDalamKeluarga:        input.RiwayatPenyakitDalamKeluarga,
		RiwayatPenyakitDalamKeluargaLainnya: input.RiwayatPenyakitDalamKeluargaLainnya,
		RiwayatSosial:                       input.RiwayatSosial,
		RiwayatPengobat:                     input.RiwayatPengobat,
		RiwayatPersalinan:                   input.RiwayatPersalinan,
		DitolongOleh:                        input.DitolongOleh,
		DitolongOlehLainnya:                 input.DitolongOlehLainnya,
		BB:                                  input.BB,
		PB:                                  input.PB,
		LK:                                  input.LK,
		KeadaanSaatLahir:                    input.KeadaanSaatLahir,
		AsiEksklusif:                        input.AsiEksklusif,
		AsiDurasi:                           input.AsiDurasi,
		AsiFrekuensi:                        input.AsiFrekuensi,
		SusuFormulaSejakUsia:                input.SusuFormulaSejakUsia,
		SusuFormulaFrekuensi:                input.SusuFormulaFrekuensi,
		BuburSusuSejakUsia:                  input.BuburSusuSejakUsia,
		BuburSusuFrekuensi:                  input.BuburSusuFrekuensi,
		NasiTimSejakUsia:                    input.NasiTimSejakUsia,
		NasiTimFrekuensi:                    input.NasiTimFrekuensi,
		MakananSejakUsia:                    input.MakananSejakUsia,
		MakananDewasaFrekuensi:              input.MakananDewasaFrekuensi,
		MenegakkanKepala:                    input.MenegakkanKepala,
		MembalikBadan:                       input.MembalikBadan,
		Duduk:                               input.Duduk,
		Merangkak:                           input.Merangkak,
		KeadaanUmum:                         input.KeadaanUmum,
		GCSE:                                input.GCSE,
		GCSM:                                input.GCSM,
		GCSV:                                input.GCSV,
		BB2:                                 input.BB2,
		TPPB:                                input.TPPB,
		Tensi:                               input.Tensi,
		Suhu:                                input.Suhu,
		NadiIsi:                             input.NadiIsi,
		Respirasi:                           input.Respirasi,
		Tipe:                                input.Tipe,
		SaturasiOksigen:                     input.SaturasiOksigen,
		SaturasiOksigenCheckbox:             input.SaturasiOksigenCheckbox,
		SaturasiOksigenLainnya:              input.SaturasiOksigenLainnya,
		Kepala:                              input.Kepala,
		KepalaLain:                          input.KepalaLain,
		KonjungtivaPusat:                    input.KonjungtivaPusat,
		Hiperemi:                            input.Hiperemi,
		Sekret:                              input.Sekret,
		SkleraIkterik:                       input.SkleraIkterik,
		PupilIsokor:                         input.PupilIsokor,
		ReflekCahaya:                        input.ReflekCahaya,
		Oedema:                              input.Oedema,
		Telinga:                             input.Telinga,
		Ruang:                               input.Ruang,
		Hidung:                              input.Hidung,
		RuangLain:                           input.RuangLain,
		Tenggorokan:                         input.Tenggorokan,
		Faring:                              input.Faring,
		JVP:                                 input.JVP,
		PembesaranKelenjar:                  input.PembesaranKelenjar,
		Ukuran:                              input.Ukuran,
		UkuranCheckbox:                      input.UkuranCheckbox,
		KakuKuduk:                           input.KakuKuduk,
		LeherLainnya:                        input.LeherLainnya,
		Thoraks:                             input.Thoraks,
		S1S2:                                input.S1S2,
		S1S2Checkbox:                        input.S1S2Checkbox,
		Murmur:                              input.Murmur,
		CorLainnya:                          input.CorLainnya,
		SuaraNafas:                          input.SuaraNafas,
		Rales:                               input.Rales,
		Wheezing:                            input.Wheezing,
		PulmoLainnya:                        input.PulmoLainnya,
		Distensi:                            input.Distensi,
		NyeriTekan:                          input.NyeriTekan,
		Lokasi:                              input.Lokasi,
		Meterismus:                          input.Meterismus,
		Peristaltik:                         input.Peristaltik,
		Turgor:                              input.Turgor,
		Ascites:                             input.Ascites,
		Hepar:                               input.Hepar,
		Lien:                                input.Lien,
		Massa:                               input.Massa,
		EkstremitasHangatDingin:             input.EkstremitasHangatDingin,
		EkstremitasOedema:                   input.EkstremitasOedema,
		EkstremitasCRT:                      input.EkstremitasCRT,
		EkstremitasLainnya:                  input.EkstremitasLainnya,
		Kulit:                               input.Kulit,
		GenetaliaEksterna:                   input.GenetaliaEksterna,
		PerempuanM:                          input.PerempuanM,
		PerempuanP:                          input.PerempuanP,
		LakiLakiG:                           input.LakiLakiG,
		LakiLakiP:                           input.LakiLakiP,
		StatusAntropometriBBU:               input.StatusAntropometriBBU,
		StatusAntropometriTBU:               input.StatusAntropometriTBU,
		StatusAntropometriBBTB:              input.StatusAntropometriBBTB,
		StatusAntropometriBBI:               input.StatusAntropometriBBI,
		DiagnoseKerjaBanding:                input.DiagnoseKerjaBanding,
		Terapi:                              input.Terapi,
		DisposisiJamKeluar:                  input.DisposisiJamKeluar,
		DisposisiTanggal:                    input.DisposisiTanggal,
		KontrolPoliKlinikTanggal:            input.KontrolPoliKlinikTanggal,
		Direview:                            input.Direview,
		KDDokter:                            input.KDDokter,
		NamaDokter:                          input.NamaDokter,
		RiwayatAlergi:                       input.RiwayatAlergi,
		Status:                              "Draft",
	}

	if err := s.db.Create(pengkajianAnak).Error; err != nil {
		return nil, err
	}

	return pengkajianAnak, nil
}

func (s *pengkajianAnakService) Update(id string, input *PengkajianAnakUpdate) (*PengkajianAnak, error) {
	var pengkajianAnak PengkajianAnak

	if err := s.db.First(&pengkajianAnak, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if pengkajianAnak.Status == "active" {
		return nil, fmt.Errorf("data dengan status active tidak dapat diupdate")
	}

	pengkajianAnak.RiwayatAlergiObat = input.RiwayatAlergiObat
	pengkajianAnak.RiwayatAlergiMakanan = input.RiwayatAlergiMakanan
	pengkajianAnak.RiwayatAlergiLainnya = input.RiwayatAlergiLainnya
	pengkajianAnak.TipeReaksi = input.TipeReaksi
	pengkajianAnak.KeluhanUtama = input.KeluhanUtama
	pengkajianAnak.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	pengkajianAnak.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	pengkajianAnak.RiwayatPenyakitDalamKeluarga = input.RiwayatPenyakitDalamKeluarga
	pengkajianAnak.RiwayatPenyakitDalamKeluargaLainnya = input.RiwayatPenyakitDalamKeluargaLainnya
	pengkajianAnak.RiwayatSosial = input.RiwayatSosial
	pengkajianAnak.RiwayatPengobat = input.RiwayatPengobat
	pengkajianAnak.RiwayatPersalinan = input.RiwayatPersalinan
	pengkajianAnak.DitolongOleh = input.DitolongOleh
	pengkajianAnak.DitolongOlehLainnya = input.DitolongOlehLainnya
	pengkajianAnak.BB = input.BB
	pengkajianAnak.PB = input.PB
	pengkajianAnak.LK = input.LK
	pengkajianAnak.KeadaanSaatLahir = input.KeadaanSaatLahir
	pengkajianAnak.AsiEksklusif = input.AsiEksklusif
	pengkajianAnak.AsiDurasi = input.AsiDurasi
	pengkajianAnak.AsiFrekuensi = input.AsiFrekuensi
	pengkajianAnak.Ruang = input.Ruang
	pengkajianAnak.RuangLain = input.RuangLain
	pengkajianAnak.SusuFormulaSejakUsia = input.SusuFormulaSejakUsia
	pengkajianAnak.SusuFormulaFrekuensi = input.SusuFormulaFrekuensi
	pengkajianAnak.BuburSusuSejakUsia = input.BuburSusuSejakUsia
	pengkajianAnak.BuburSusuFrekuensi = input.BuburSusuFrekuensi
	pengkajianAnak.NasiTimSejakUsia = input.NasiTimSejakUsia
	pengkajianAnak.NasiTimFrekuensi = input.NasiTimFrekuensi
	pengkajianAnak.MakananSejakUsia = input.MakananSejakUsia
	pengkajianAnak.MakananDewasaFrekuensi = input.MakananDewasaFrekuensi
	pengkajianAnak.MenegakkanKepala = input.MenegakkanKepala
	pengkajianAnak.MembalikBadan = input.MembalikBadan
	pengkajianAnak.Duduk = input.Duduk
	pengkajianAnak.Merangkak = input.Merangkak
	pengkajianAnak.KeadaanUmum = input.KeadaanUmum
	pengkajianAnak.GCSE = input.GCSE
	pengkajianAnak.GCSM = input.GCSM
	pengkajianAnak.GCSV = input.GCSV
	pengkajianAnak.BB2 = input.BB2
	pengkajianAnak.TPPB = input.TPPB
	pengkajianAnak.Tensi = input.Tensi
	pengkajianAnak.Suhu = input.Suhu
	pengkajianAnak.NadiIsi = input.NadiIsi
	pengkajianAnak.Respirasi = input.Respirasi
	pengkajianAnak.Tipe = input.Tipe
	pengkajianAnak.SaturasiOksigen = input.SaturasiOksigen
	pengkajianAnak.SaturasiOksigenCheckbox = input.SaturasiOksigenCheckbox
	pengkajianAnak.SaturasiOksigenLainnya = input.SaturasiOksigenLainnya
	pengkajianAnak.Kepala = input.Kepala
	pengkajianAnak.KepalaLain = input.KepalaLain
	pengkajianAnak.KonjungtivaPusat = input.KonjungtivaPusat
	pengkajianAnak.Hiperemi = input.Hiperemi
	pengkajianAnak.Sekret = input.Sekret
	pengkajianAnak.SkleraIkterik = input.SkleraIkterik
	pengkajianAnak.PupilIsokor = input.PupilIsokor
	pengkajianAnak.ReflekCahaya = input.ReflekCahaya
	pengkajianAnak.Oedema = input.Oedema
	pengkajianAnak.Telinga = input.Telinga
	pengkajianAnak.Hidung = input.Hidung
	pengkajianAnak.Tenggorokan = input.Tenggorokan
	pengkajianAnak.Faring = input.Faring
	pengkajianAnak.JVP = input.JVP
	pengkajianAnak.PembesaranKelenjar = input.PembesaranKelenjar
	pengkajianAnak.Ukuran = input.Ukuran
	pengkajianAnak.UkuranCheckbox = input.UkuranCheckbox
	pengkajianAnak.KakuKuduk = input.KakuKuduk
	pengkajianAnak.LeherLainnya = input.LeherLainnya
	pengkajianAnak.Thoraks = input.Thoraks
	pengkajianAnak.S1S2 = input.S1S2
	pengkajianAnak.S1S2Checkbox = input.S1S2Checkbox
	pengkajianAnak.Murmur = input.Murmur
	pengkajianAnak.CorLainnya = input.CorLainnya
	pengkajianAnak.SuaraNafas = input.SuaraNafas
	pengkajianAnak.Rales = input.Rales
	pengkajianAnak.Wheezing = input.Wheezing
	pengkajianAnak.PulmoLainnya = input.PulmoLainnya
	pengkajianAnak.Distensi = input.Distensi
	pengkajianAnak.NyeriTekan = input.NyeriTekan
	pengkajianAnak.Lokasi = input.Lokasi
	pengkajianAnak.Meterismus = input.Meterismus
	pengkajianAnak.Peristaltik = input.Peristaltik
	pengkajianAnak.Turgor = input.Turgor
	pengkajianAnak.Ascites = input.Ascites
	pengkajianAnak.Hepar = input.Hepar
	pengkajianAnak.Lien = input.Lien
	pengkajianAnak.Massa = input.Massa
	pengkajianAnak.EkstremitasHangatDingin = input.EkstremitasHangatDingin
	pengkajianAnak.EkstremitasOedema = input.EkstremitasOedema
	pengkajianAnak.EkstremitasCRT = input.EkstremitasCRT
	pengkajianAnak.EkstremitasLainnya = input.EkstremitasLainnya
	pengkajianAnak.Kulit = input.Kulit
	pengkajianAnak.GenetaliaEksterna = input.GenetaliaEksterna
	pengkajianAnak.PerempuanM = input.PerempuanM
	pengkajianAnak.PerempuanP = input.PerempuanP
	pengkajianAnak.LakiLakiG = input.LakiLakiG
	pengkajianAnak.LakiLakiP = input.LakiLakiP
	pengkajianAnak.StatusAntropometriBBU = input.StatusAntropometriBBU
	pengkajianAnak.StatusAntropometriTBU = input.StatusAntropometriTBU
	pengkajianAnak.StatusAntropometriBBTB = input.StatusAntropometriBBTB
	pengkajianAnak.StatusAntropometriBBI = input.StatusAntropometriBBI
	pengkajianAnak.DiagnoseKerjaBanding = input.DiagnoseKerjaBanding
	pengkajianAnak.Terapi = input.Terapi
	pengkajianAnak.DisposisiJamKeluar = input.DisposisiJamKeluar
	pengkajianAnak.DisposisiTanggal = input.DisposisiTanggal
	pengkajianAnak.KontrolPoliKlinikTanggal = input.KontrolPoliKlinikTanggal
	pengkajianAnak.RuangLain = input.RuangLain
	pengkajianAnak.Direview = input.Direview
	pengkajianAnak.KDDokter = input.KDDokter
	pengkajianAnak.NamaDokter = input.NamaDokter
	pengkajianAnak.RiwayatAlergi = input.RiwayatAlergi

	if err := s.db.Save(&pengkajianAnak).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &pengkajianAnak, nil
}

func (s *pengkajianAnakService) Delete(id string) error {
	var pengkajianAnak PengkajianAnak

	if err := s.db.First(&pengkajianAnak, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if pengkajianAnak.Status == "active" {
		return fmt.Errorf("data dengan status active tidak dapat dihapus")
	}

	if err := s.db.Delete(&PengkajianAnak{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *pengkajianAnakService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAnak, int64, error) {
	var pengkajianAnakList []PengkajianAnak
	var totalRow int64

	query := s.db.Model(&PengkajianAnak{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?", "%"+strings.ToLower(search)+"%", "%"+strings.ToLower(search)+"%")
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

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&pengkajianAnakList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return pengkajianAnakList, totalRow, nil
}

func (s *pengkajianAnakService) UpdateStatus(data *PengkajianAnakUpdateStatus) (*PengkajianAnak, error) {
	var pengkajianAnak PengkajianAnak

	if err := s.db.First(&pengkajianAnak, "id = ?", data.Id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", data.Id, err)
	}

	pengkajianAnak.Status = data.Status

	if err := s.db.Save(&pengkajianAnak).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan status untuk ID %s: %w", data.Id, err)
	}

	return &pengkajianAnak, nil
}
