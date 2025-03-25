package resumemedisrawatinap

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ResumeMedisRawatInapService interface {
	Create(data *ResumeMedisRawatInapCreate) (*ResumeMedisRawatInap, error)
	Update(id string, data *ResumeMedisRawatInapUpdate) (*ResumeMedisRawatInap, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisRawatInap, int64, error)
	GetByNoRegistrasi(noRegistrasi string) ([]ResumeMedisRawatInap, error)
	GetById(id string) (*ResumeMedisRawatInap, error)
}

type resumeMedisRawatInapService struct {
	db *gorm.DB
}

func NewResumeMedisRawatInapService(db *gorm.DB) ResumeMedisRawatInapService {
	return &resumeMedisRawatInapService{
		db: db,
	}
}

func (s *resumeMedisRawatInapService) Create(input *ResumeMedisRawatInapCreate) (*ResumeMedisRawatInap, error) {
	now := time.Now()
	resumeMedis := &ResumeMedisRawatInap{
		ID:                        now.Format("20060102150405"),
		NoRm:                      input.NoRm,
		NoTelepon:                 input.NoTelepon,
		NoRegistrasi:              input.NoRegistrasi,
		Nama:                      input.Nama,
		TanggalLahir:              input.TanggalLahir,
		JenisKelamin:              input.JenisKelamin,
		NoIdentitas:               input.NoIdentitas,
		Alamat:                    input.Alamat,
		RuangPerawatan:            input.RuangPerawatan,
		JumlahHariRawat:           input.JumlahHariRawat,
		NoSEP:                     input.NoSEP,
		NoKartu:                   input.NoKartu,
		IndikasiMrs:               input.IndikasiMrs,
		TanggalMRS:                input.TanggalMRS,
		TanggalKRS:                input.TanggalKRS,
		TanggalDijaminSEP:         input.TanggalDijaminSEP,
		KeluhanUtama:              input.KeluhanUtama,
		LamaKeluhan:               input.LamaKeluhan,
		KeluhanLain:               input.KeluhanLain,
		RiwayatPenyakitPenyobatan: input.RiwayatPenyakitPenyobatan,
		Fisik:                     input.Fisik,
		Laboratorium:              input.Laboratorium,
		PatologiAnatomi:           input.PatologiAnatomi,
		Mikrobiologi:              input.Mikrobiologi,
		Radiologi:                 input.Radiologi,
		PemeriksaanPenunjangLain:  input.PemeriksaanPenunjangLain,
		DiagnosisUtama:            input.DiagnosisUtama,
		DiagnosisSekunder:         input.DiagnosisSekunder,
		DiagnosaKomplikasi:        input.DiagnosaKomplikasi,
		DiagnosaKoMorbiditas:      input.DiagnosaKoMorbiditas,
		DiagnosisPA:               input.DiagnosisPA,
		MasalahUtamaYgDiHadapi:    input.MasalahUtamaYgDiHadapi,
		Konsultasi:                input.Konsultasi,
		TerapiMedisOperatif:       input.TerapiMedisOperatif,
		TerapiMedisNonOperatif:    input.TerapiMedisNonOperatif,
		NoResep:                   input.NoResep,
		NamaObat:                  input.NamaObat,
		Frekuensi:                 input.Frekuensi,
		Dosis:                     input.Dosis,
		CaraMinum:                 input.CaraMinum,
		WaktuMinum:                input.WaktuMinum,
		Jumlah:                    input.Jumlah,
		EfekResidual:              input.EfekResidual,
		KeadaanWaktuKrsKet:        input.KeadaanWaktuKrsKet,
		SebabMeninggal:            input.SebabMeninggal,
		WaktuMeninggal:            input.WaktuMeninggal,
		RumahSakit:                input.RumahSakit,
		Tanggal:                   input.Tanggal,
		Poli:                      input.Poli,
		LainLain:                  input.LainLain,
		KDPetugasMenyerahkan:      input.KDPetugasMenyerahkan,
		PetugasMenyerahkan:        input.PetugasMenyerahkan,
		TanggalMenyerahkan:        input.TanggalMenyerahkan,
		nik:                       input.nik,
		nip:                       input.nip,
	}

	if err := s.db.Create(resumeMedis).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data: %w", err)
	}

	return resumeMedis, nil
}

func (s *resumeMedisRawatInapService) Update(id string, input *ResumeMedisRawatInapUpdate) (*ResumeMedisRawatInap, error) {
	resumeMedis := ResumeMedisRawatInap{}

	if err := s.db.First(&resumeMedis, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data tidak ditemukan untuk ID %s: %w", id, err)
	}

	// Update all fields
	resumeMedis.NoRm = input.NoRm
	resumeMedis.NoTelepon = input.NoTelepon
	resumeMedis.NoRegistrasi = input.NoRegistrasi
	resumeMedis.Nama = input.Nama
	resumeMedis.TanggalLahir = input.TanggalLahir
	resumeMedis.JenisKelamin = input.JenisKelamin
	resumeMedis.NoIdentitas = input.NoIdentitas
	resumeMedis.Alamat = input.Alamat
	resumeMedis.RuangPerawatan = input.RuangPerawatan
	resumeMedis.JumlahHariRawat = input.JumlahHariRawat
	resumeMedis.NoSEP = input.NoSEP
	resumeMedis.NoKartu = input.NoKartu
	resumeMedis.IndikasiMrs = input.IndikasiMrs
	resumeMedis.TanggalMRS = input.TanggalMRS
	resumeMedis.TanggalKRS = input.TanggalKRS
	resumeMedis.TanggalDijaminSEP = input.TanggalDijaminSEP
	resumeMedis.KeluhanUtama = input.KeluhanUtama
	resumeMedis.LamaKeluhan = input.LamaKeluhan
	resumeMedis.KeluhanLain = input.KeluhanLain
	resumeMedis.RiwayatPenyakitPenyobatan = input.RiwayatPenyakitPenyobatan
	resumeMedis.Fisik = input.Fisik
	resumeMedis.Laboratorium = input.Laboratorium
	resumeMedis.PatologiAnatomi = input.PatologiAnatomi
	resumeMedis.Mikrobiologi = input.Mikrobiologi
	resumeMedis.Radiologi = input.Radiologi
	resumeMedis.PemeriksaanPenunjangLain = input.PemeriksaanPenunjangLain
	resumeMedis.DiagnosisUtama = input.DiagnosisUtama
	resumeMedis.DiagnosisSekunder = input.DiagnosisSekunder
	resumeMedis.DiagnosaKomplikasi = input.DiagnosaKomplikasi
	resumeMedis.DiagnosaKoMorbiditas = input.DiagnosaKoMorbiditas
	resumeMedis.DiagnosisPA = input.DiagnosisPA
	resumeMedis.MasalahUtamaYgDiHadapi = input.MasalahUtamaYgDiHadapi
	resumeMedis.Konsultasi = input.Konsultasi
	resumeMedis.TerapiMedisOperatif = input.TerapiMedisOperatif
	resumeMedis.TerapiMedisNonOperatif = input.TerapiMedisNonOperatif
	resumeMedis.NoResep = input.NoResep
	resumeMedis.NamaObat = input.NamaObat
	resumeMedis.Frekuensi = input.Frekuensi
	resumeMedis.Dosis = input.Dosis
	resumeMedis.CaraMinum = input.CaraMinum
	resumeMedis.WaktuMinum = input.WaktuMinum
	resumeMedis.Jumlah = input.Jumlah
	resumeMedis.EfekResidual = input.EfekResidual
	resumeMedis.KeadaanWaktuKrsKet = input.KeadaanWaktuKrsKet
	resumeMedis.SebabMeninggal = input.SebabMeninggal
	resumeMedis.WaktuMeninggal = input.WaktuMeninggal
	resumeMedis.RumahSakit = input.RumahSakit
	resumeMedis.Tanggal = input.Tanggal
	resumeMedis.Poli = input.Poli
	resumeMedis.LainLain = input.LainLain
	resumeMedis.KDPetugasMenyerahkan = input.KDPetugasMenyerahkan
	resumeMedis.PetugasMenyerahkan = input.PetugasMenyerahkan
	resumeMedis.TanggalMenyerahkan = input.TanggalMenyerahkan
	resumeMedis.nik = input.nik
	resumeMedis.nip = input.nip

	if err := s.db.Save(&resumeMedis).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &resumeMedis, nil
}

func (s *resumeMedisRawatInapService) Delete(id string) error {
	if err := s.db.Delete(&ResumeMedisRawatInap{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *resumeMedisRawatInapService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisRawatInap, int64, error) {
	var resumeMedisList []ResumeMedisRawatInap
	var totalRow int64

	query := s.db.Model(&ResumeMedisRawatInap{})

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

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&resumeMedisList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return resumeMedisList, totalRow, nil
}

func (s *resumeMedisRawatInapService) GetByNoRegistrasi(noRegistrasi string) ([]ResumeMedisRawatInap, error) {
	var resumeMedisList []ResumeMedisRawatInap
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}
	return resumeMedisList, nil
}

func (s *resumeMedisRawatInapService) GetById(id string) (*ResumeMedisRawatInap, error) {
	var resumeMedis ResumeMedisRawatInap
	if err := s.db.Where("id = ?", id).First(&resumeMedis).Error; err != nil {
		return nil, err
	}
	return &resumeMedis, nil
}
