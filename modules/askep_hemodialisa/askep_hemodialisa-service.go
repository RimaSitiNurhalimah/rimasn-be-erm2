package askep_hemodialisa

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AskepHdService interface {
	Create(data *AskepHdCreate) (*AskepHd, error)
	Update(id string, data *AskepHdUpdate) (*AskepHd, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AskepHd, int64, error)
	GetByNoRegistrasi(noRegistrasi string) ([]AskepHd, error)
	GetById(id string) (*AskepHd, error)
}

type askepHdService struct {
	db *gorm.DB
}

func NewAskepHdService(db *gorm.DB) AskepHdService {
	return &askepHdService{
		db: db,
	}
}

func (s *askepHdService) GetByNoRegistrasi(noRegistrasi string) ([]AskepHd, error) {
	var askepHd []AskepHd
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&askepHd).Error; err != nil {
		return nil, err
	}

	return askepHd, nil
}

func (s *askepHdService) Create(input *AskepHdCreate) (*AskepHd, error) {
	now := time.Now()
	askepHd := &AskepHd{
		Id:                           now.Format("20060102150405"),
		NoRegistrasi:                 input.NoRegistrasi,
		JenisKelamin:                 input.JenisKelamin,
		NoRM:                         input.NoRM,
		Nama:                         input.Nama,
		TglLahir:                     input.TglLahir,
		TanggalJam:                   input.TanggalJam,
		NoMesin:                      input.NoMesin,
		HemodialisisKe:               input.HemodialisisKe,
		TipeDialisiserNR:             input.TipeDialisiserNR,
		DxMedis:                      input.DxMedis,
		RiwAlergiObat:                input.RiwAlergiObat,
		CaraBayar:                    input.CaraBayar,
		Pekerjaan:                    input.Pekerjaan,
		KeluhanUtama:                 input.KeluhanUtama,
		NyeriVASScale:                input.NyeriVASScale,
		TingkatNyeri:                 input.TingkatNyeri,
		JenisNyeri:                   input.JenisNyeri,
		KeadaanUmum:                  input.KeadaanUmum,
		TekananDarah:                 input.TekananDarah,
		MAP:                          input.MAP,
		Suhu:                         input.Suhu,
		Nadi:                         input.Nadi,
		FrekuensiNadi:                input.FrekuensiNadi,
		Respirasi:                    input.Respirasi,
		RespirasiLainnya:             input.RespirasiLainnya,
		FrekuensiRespirasi:           input.FrekuensiRespirasi,
		Konjungtiva:                  input.Konjungtiva,
		KonjungtivaLainnya:           input.KonjungtivaLainnya,
		Ekstrimitas:                  input.Ekstrimitas,
		BeratBadanPreHD:              input.BeratBadanPreHD,
		BeratBadanPostHDLalu:         input.BeratBadanPostHDLalu,
		BeratBadanKering:             input.BeratBadanKering,
		BeratBadanPostHD:             input.BeratBadanPostHD,
		Kesadaran:                    input.Kesadaran,
		KesadaranLainnya:             input.KesadaranLainnya,
		AksesVaskular:                input.AksesVaskular,
		HDKateter:                    input.HDKateter,
		ResikoJatuh:                  input.ResikoJatuh,
		PemeriksaanPenunjang:         input.PemeriksaanPenunjang,
		GiziTanggal:                  input.GiziTanggal,
		GiziMISScoreTotal:            input.GiziMISScoreTotal,
		GiziKesimpulan:               input.GiziKesimpulan,
		GiziRekomendasi:              input.GiziRekomendasi,
		KeyakinanTradisi:             input.KeyakinanTradisi,
		KendalaKomunikasiAda:         input.KendalaKomunikasiAda,
		KendalaKomunikasiKet:         input.KendalaKomunikasiKet,
		PerawatDirumahAda:            input.PerawatDirumahAda,
		PerawatDirumahKet:            input.PerawatDirumahKet,
		KendalaSaatIni:               input.KendalaSaatIni,
		DiagnosaKeperawatan:          input.DiagnosaKeperawatan,
		DxLainnya:                    input.DxLainnya,
		DxKeseimbanganAsamBasaKet:    input.DxKeseimbanganAsamBasaKet,
		Intervensi:                   input.Intervensi,
		IntPenkes:                    input.IntPenkes,
		IntLainnya:                   input.IntLainnya,
		Kolab:                        input.Kolab,
		KolabLainnya:                 input.KolabLainnya,
		InstruksiMedik:               input.InstruksiMedik,
		InstruksiLainnya:             input.InstruksiLainnya,
		ResepTD:                      input.ResepTD,
		ResepQB:                      input.ResepQB,
		ResepQD:                      input.ResepQD,
		ResepUFGoal:                  input.ResepUFGoal,
		ProfilingNa:                  input.ProfilingNa,
		ProfilingUF:                  input.ProfilingUF,
		ProfilingBicarbonat:          input.ProfilingBicarbonat,
		DialisatBicarbonat:           input.DialisatBicarbonat,
		DialisatConductivity:         input.DialisatConductivity,
		DialisatTemperatur:           input.DialisatTemperatur,
		HeparinisasiDosisSirkulasi:   input.HeparinisasiDosisSirkulasi,
		HeparinisasiDosisAwal:        input.HeparinisasiDosisAwal,
		HeparinisasiDosisMaintenance: input.HeparinisasiDosisMaintenance,
		Continues:                    input.Continues,
		Intermitten:                  input.Intermitten,
		LMWH:                         input.LMWH,
		TanpaHeparin:                 input.TanpaHeparin,
		ProgramBilas:                 input.ProgramBilas,
		KdDokter:                     input.KdDokter,
		NamaDokter:                   input.NamaDokter,
		CatatanLain:                  input.CatatanLain,
		JamPreHD:                     input.JamPreHD,
		QBPreHD:                      input.QBPreHD,
		UFRatePreHD:                  input.UFRatePreHD,
		TekDrhPreHD:                  input.TekDrhPreHD,
		NadiPreHD:                    input.NadiPreHD,
		SuhuPreHD:                    input.SuhuPreHD,
		RespPreHD:                    input.RespPreHD,
		JamIntraHD:                   input.JamIntraHD,
		QBIntraHD:                    input.QBIntraHD,
		UFRateIntraHD:                input.UFRateIntraHD,
		TekDrhIntraHD:                input.TekDrhIntraHD,
		NadiIntraHD:                  input.NadiIntraHD,
		SuhuIntraHD:                  input.SuhuIntraHD,
		RespIntraHD:                  input.RespIntraHD,
		JamPostHD:                    input.JamPostHD,
		QBPostHD:                     input.QBPostHD,
		UFRatePostHD:                 input.UFRatePostHD,
		TekDrhPostHD:                 input.TekDrhPostHD,
		NadiPostHD:                   input.NadiPostHD,
		SuhuPostHD:                   input.SuhuPostHD,
		RespPostHD:                   input.RespPostHD,
		IntakeNaclPreHD:              input.IntakeNaclPreHD,
		DexPreHD:                     input.DexPreHD,
		MakanMinumPreHD:              input.MakanMinumPreHD,
		LainPreHD:                    input.LainPreHD,
		IntakeNaclIntraHD:            input.IntakeNaclIntraHD,
		DexIntraHD:                   input.DexIntraHD,
		MakanMinumIntraHD:            input.MakanMinumIntraHD,
		LainIntraHD:                  input.LainIntraHD,
		IntakeNaclPostHD:             input.IntakeNaclPostHD,
		DexPostHD:                    input.DexPostHD,
		MakanMinumPostHD:             input.MakanMinumPostHD,
		LainPostHD:                   input.LainPostHD,
		OutputPreHD:                  input.OutputPreHD,
		OutputIntraHD:                input.OutputIntraHD,
		OutputPostHD:                 input.OutputPostHD,
		TotalOutputUF:                input.TotalOutputUF,
		KetPreHD:                     input.KetPreHD,
		KetIntraHD:                   input.KetIntraHD,
		KetPostHD:                    input.KetPostHD,
		NamaPreHD:                    input.NamaPreHD,
		NamaIntraHD:                  input.NamaIntraHD,
		NamaPostHD:                   input.NamaPostHD,
		JumlahNacl:                   input.JumlahNacl,
		JumlahDex:                    input.JumlahDex,
		JumlahMakanMinum:             input.JumlahMakanMinum,
		JumlahLain:                   input.JumlahLain,
		PenyulitSelamaHD:             input.PenyulitSelamaHD,
		Demam:                        input.Demam,
		DemamLain:                    input.DemamLain,
		AksesVaskularOleh:            input.AksesVaskularOleh,
		KdPerawat:                    input.KdPerawat,
		NamaPerawat:                  input.NamaPerawat,
		Obat:                         input.Obat,
		CatatanMedis:                 input.CatatanMedis,
		PenyulitSelamaHDLainnya:      input.PenyulitSelamaHDLainnya,
		CaraBayarLainnya:             input.CaraBayarLainnya,
		SkriningNyeri:                input.SkriningNyeri,
		RiwAlergiObatKet:             input.RiwAlergiObatKet,
		KeluhanUtamaLainnya:          input.KeluhanUtamaLainnya,
		KeadaanUmumLainnya:           input.KeadaanUmumLainnya,
	}

	if err := s.db.Create(askepHd).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data: %w", err)
	}

	return askepHd, nil
}

func (s *askepHdService) Update(id string, input *AskepHdUpdate) (*AskepHd, error) {
	askepHd := AskepHd{}

	if err := s.db.First(&askepHd, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data tidak ditemukan untuk ID %s: %w", id, err)
	}

	askepHd.NoRegistrasi = input.NoRegistrasi
	askepHd.JenisKelamin = input.JenisKelamin
	askepHd.NoRM = input.NoRM
	askepHd.Nama = input.Nama
	askepHd.TglLahir = input.TglLahir
	askepHd.TanggalJam = input.TanggalJam
	askepHd.NoMesin = input.NoMesin
	askepHd.HemodialisisKe = input.HemodialisisKe
	askepHd.TipeDialisiserNR = input.TipeDialisiserNR
	askepHd.DxMedis = input.DxMedis
	askepHd.RiwAlergiObat = input.RiwAlergiObat
	askepHd.CaraBayar = input.CaraBayar
	askepHd.Pekerjaan = input.Pekerjaan
	askepHd.KeluhanUtama = input.KeluhanUtama
	askepHd.NyeriVASScale = input.NyeriVASScale
	askepHd.TingkatNyeri = input.TingkatNyeri
	askepHd.JenisNyeri = input.JenisNyeri
	askepHd.KeadaanUmum = input.KeadaanUmum
	askepHd.TekananDarah = input.TekananDarah
	askepHd.MAP = input.MAP
	askepHd.Suhu = input.Suhu
	askepHd.Nadi = input.Nadi
	askepHd.FrekuensiNadi = input.FrekuensiNadi
	askepHd.Respirasi = input.Respirasi
	askepHd.RespirasiLainnya = input.RespirasiLainnya
	askepHd.FrekuensiRespirasi = input.FrekuensiRespirasi
	askepHd.Konjungtiva = input.Konjungtiva
	askepHd.KonjungtivaLainnya = input.KonjungtivaLainnya
	askepHd.Ekstrimitas = input.Ekstrimitas
	askepHd.BeratBadanPreHD = input.BeratBadanPreHD
	askepHd.BeratBadanPostHDLalu = input.BeratBadanPostHDLalu
	askepHd.BeratBadanKering = input.BeratBadanKering
	askepHd.BeratBadanPostHD = input.BeratBadanPostHD
	askepHd.Kesadaran = input.Kesadaran
	askepHd.KesadaranLainnya = input.KesadaranLainnya
	askepHd.AksesVaskular = input.AksesVaskular
	askepHd.HDKateter = input.HDKateter
	askepHd.ResikoJatuh = input.ResikoJatuh
	askepHd.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	askepHd.GiziTanggal = input.GiziTanggal
	askepHd.GiziMISScoreTotal = input.GiziMISScoreTotal
	askepHd.GiziKesimpulan = input.GiziKesimpulan
	askepHd.GiziRekomendasi = input.GiziRekomendasi
	askepHd.KeyakinanTradisi = input.KeyakinanTradisi
	askepHd.KendalaKomunikasiAda = input.KendalaKomunikasiAda
	askepHd.KendalaKomunikasiKet = input.KendalaKomunikasiKet
	askepHd.PerawatDirumahAda = input.PerawatDirumahAda
	askepHd.PerawatDirumahKet = input.PerawatDirumahKet
	askepHd.KendalaSaatIni = input.KendalaSaatIni
	askepHd.DiagnosaKeperawatan = input.DiagnosaKeperawatan
	askepHd.DxLainnya = input.DxLainnya
	askepHd.DxKeseimbanganAsamBasaKet = input.DxKeseimbanganAsamBasaKet
	askepHd.Intervensi = input.Intervensi
	askepHd.IntPenkes = input.IntPenkes
	askepHd.IntLainnya = input.IntLainnya
	askepHd.Kolab = input.Kolab
	askepHd.KolabLainnya = input.KolabLainnya
	askepHd.InstruksiMedik = input.InstruksiMedik
	askepHd.InstruksiLainnya = input.InstruksiLainnya
	askepHd.ResepTD = input.ResepTD
	askepHd.ResepQB = input.ResepQB
	askepHd.ResepQD = input.ResepQD
	askepHd.ResepUFGoal = input.ResepUFGoal
	askepHd.ProfilingNa = input.ProfilingNa
	askepHd.ProfilingUF = input.ProfilingUF
	askepHd.ProfilingBicarbonat = input.ProfilingBicarbonat
	askepHd.DialisatBicarbonat = input.DialisatBicarbonat
	askepHd.HeparinisasiDosisSirkulasi = input.HeparinisasiDosisSirkulasi
	askepHd.HeparinisasiDosisAwal = input.HeparinisasiDosisAwal
	askepHd.HeparinisasiDosisMaintenance = input.HeparinisasiDosisMaintenance
	askepHd.Continues = input.Continues
	askepHd.Intermitten = input.Intermitten
	askepHd.LMWH = input.LMWH
	askepHd.TanpaHeparin = input.TanpaHeparin
	askepHd.ProgramBilas = input.ProgramBilas
	askepHd.KdDokter = input.KdDokter
	askepHd.NamaDokter = input.NamaDokter
	askepHd.CatatanLain = input.CatatanLain
	askepHd.JamPreHD = input.JamPreHD
	askepHd.QBPreHD = input.QBPreHD
	askepHd.UFRatePreHD = input.UFRatePreHD
	askepHd.TekDrhPreHD = input.TekDrhPreHD
	askepHd.NadiPreHD = input.NadiPreHD
	askepHd.SuhuPreHD = input.SuhuPreHD
	askepHd.RespPreHD = input.RespPreHD
	askepHd.JamIntraHD = input.JamIntraHD
	askepHd.QBIntraHD = input.QBIntraHD
	askepHd.UFRateIntraHD = input.UFRateIntraHD
	askepHd.TekDrhIntraHD = input.TekDrhIntraHD
	askepHd.NadiIntraHD = input.NadiIntraHD
	askepHd.SuhuIntraHD = input.SuhuIntraHD
	askepHd.RespIntraHD = input.RespIntraHD
	askepHd.JamPostHD = input.JamPostHD
	askepHd.QBPostHD = input.QBPostHD
	askepHd.UFRatePostHD = input.UFRatePostHD
	askepHd.TekDrhPostHD = input.TekDrhPostHD
	askepHd.NadiPostHD = input.NadiPostHD
	askepHd.SuhuPostHD = input.SuhuPostHD
	askepHd.RespPostHD = input.RespPostHD
	askepHd.IntakeNaclPreHD = input.IntakeNaclPreHD
	askepHd.DexPreHD = input.DexPreHD
	askepHd.MakanMinumPreHD = input.MakanMinumPreHD
	askepHd.LainPreHD = input.LainPreHD
	askepHd.IntakeNaclIntraHD = input.IntakeNaclIntraHD
	askepHd.DexIntraHD = input.DexIntraHD
	askepHd.MakanMinumIntraHD = input.MakanMinumIntraHD
	askepHd.LainIntraHD = input.LainIntraHD
	askepHd.IntakeNaclPostHD = input.IntakeNaclPostHD
	askepHd.DexPostHD = input.DexPostHD
	askepHd.MakanMinumPostHD = input.MakanMinumPostHD
	askepHd.LainPostHD = input.LainPostHD
	askepHd.OutputPreHD = input.OutputPreHD
	askepHd.OutputIntraHD = input.OutputIntraHD
	askepHd.OutputPostHD = input.OutputPostHD
	askepHd.TotalOutputUF = input.TotalOutputUF
	askepHd.KetPreHD = input.KetPreHD
	askepHd.KetIntraHD = input.KetIntraHD
	askepHd.KetPostHD = input.KetPostHD
	askepHd.NamaPreHD = input.NamaPreHD
	askepHd.NamaIntraHD = input.NamaIntraHD
	askepHd.NamaPostHD = input.NamaPostHD
	askepHd.JumlahNacl = input.JumlahNacl
	askepHd.JumlahDex = input.JumlahDex
	askepHd.JumlahMakanMinum = input.JumlahMakanMinum
	askepHd.JumlahLain = input.JumlahLain
	askepHd.PenyulitSelamaHD = input.PenyulitSelamaHD
	askepHd.Demam = input.Demam
	askepHd.DemamLain = input.DemamLain
	askepHd.AksesVaskularOleh = input.AksesVaskularOleh
	askepHd.KdPerawat = input.KdPerawat
	askepHd.NamaPerawat = input.NamaPerawat
	askepHd.Obat = input.Obat
	askepHd.CatatanMedis = input.CatatanMedis
	askepHd.PenyulitSelamaHDLainnya = input.PenyulitSelamaHDLainnya
	askepHd.CaraBayarLainnya = input.CaraBayarLainnya
	askepHd.SkriningNyeri = input.SkriningNyeri
	askepHd.RiwAlergiObatKet = input.RiwAlergiObatKet
	askepHd.KeluhanUtamaLainnya = input.KeluhanUtamaLainnya
	askepHd.KeadaanUmumLainnya = input.KeadaanUmumLainnya

	if err := s.db.Save(&askepHd).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &askepHd, nil
}

func (s *askepHdService) Delete(id string) error {
	if err := s.db.Delete(&AskepHd{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *askepHdService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AskepHd, int64, error) {
	var askepHdList []AskepHd
	var totalRow int64

	query := s.db.Model(&AskepHd{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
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

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&askepHdList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return askepHdList, totalRow, nil
}

func (s *askepHdService) GetById(id string) (*AskepHd, error) {
	var askepHd AskepHd
	if err := s.db.Where("id = ?", id).First(&askepHd).Error; err != nil {
		return nil, err
	}
	return &askepHd, nil
}
