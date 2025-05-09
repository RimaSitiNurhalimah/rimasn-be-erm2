package assesmenawalrehabmedis

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalRehabMedisService interface {
	Create(data *AsesmenAwalRehabMedisCreate) (*AsesmenAwalRehabMedis, error)
	Update(nomorOrder string, data *AsesmenAwalRehabMedisUpdate) (*AsesmenAwalRehabMedis, error)
	Delete(nomorOrder string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, statusProgramTerapi string, jenisKelamin string, carabayar string) ([]AsesmenAwalRehabMedis, int64, error)
	GetByNoRm(noRm string, statusProgramTerapi string, limit, offset, page int) ([]AsesmenAwalRehabMedis, int64, error)
	// Terapi Pasien Rehab Medis
	UpdateStatusProgramTerapi(nomorOrder string, data *AsesmenAwalRehabMedisUpdateStatus) (*AsesmenAwalRehabMedis, error)
	CreateTerapiPasienRehabMedis(data *TerapiPasienRehabMedisCreate) (*TerapiPasienRehabMedis, error)
	UpdateTerapiPasienRehabMedis(id string, data *TerapiPasienRehabMedisUpdate) (*TerapiPasienRehabMedis, error)
	DeleteTerapiPasienRehabMedis(id string) error
	UpdateHasilTerapiPasienRehabMedis(id string, data *TerapiPasienRehabMedisUpdateHasil) (*TerapiPasienRehabMedis, error)
	GetTerapiPasienRehabMedisByNomorOrder(nomorOrder string, limit, offset, page int) ([]TerapiPasienRehabMedis, int64, error)
}

type asesmenAwalRehabMedisService struct {
	db *gorm.DB
}

func NewAsesmenAwalRehabMedisService(db *gorm.DB) AsesmenAwalRehabMedisService {
	return &asesmenAwalRehabMedisService{
		db: db,
	}
}

func (s *asesmenAwalRehabMedisService) Create(input *AsesmenAwalRehabMedisCreate) (*AsesmenAwalRehabMedis, error) {
	// Check if there's an active or pending program therapy for this patient
	var existingRecord AsesmenAwalRehabMedis
	if err := s.db.Where("no_rm = ? AND status_program_terapi IN (?, ?)", input.NoRm, "Aktif").First(&existingRecord).Error; err == nil {
		return nil, fmt.Errorf("pasien dengan no RM %s masih memiliki program terapi yang aktif", input.NoRm)
	}

	now := time.Now()
	asesmenAwalRehabMedis := &AsesmenAwalRehabMedis{
		NomorOrder:                         now.Format("20060102150405"),
		NoRegistrasi:                       input.NoRegistrasi,
		NoRm:                               input.NoRm,
		KDDokter:                           input.KDDokter,
		NamaDokter:                         input.NamaDokter,
		Anamnesa:                           input.Anamnesa,
		PemeriksaanFisikDanUjiFungsi:       input.PemeriksaanFisikDanUjiFungsi,
		KDDiagnosisMedis:                   input.KDDiagnosisMedis,
		DiagnosisMedis:                     input.DiagnosisMedis,
		KdDiagnosisFungsi:                  input.KdDiagnosisFungsi,
		DiagnosisFungsi:                    input.DiagnosisFungsi,
		PemeriksaanPenunjang:               input.PemeriksaanPenunjang,
		TataLaksanaKpr:                     input.TataLaksanaKpr,
		Anjuran:                            input.Anjuran,
		Evaluasi:                           input.Evaluasi,
		DeskripsiSuspekPenyakitAkibatKerja: input.DeskripsiSuspekPenyakitAkibatKerja,
		SuspekPenyakitAkibatKerja:          input.SuspekPenyakitAkibatKerja,
		NamaPasien:                         input.NamaPasien,
		JenisKelamin:                       input.JenisKelamin,
		CaraBayar:                          input.CaraBayar,
		NoSep:                              input.NoSep,
		StatusProgramTerapi:                "Belum Aktif",
		KDTataPelaksanaKpr:                 input.KDTataPelaksanaKpr,
		CreatedAt:                          now,
		UpdatedAt:                          now,
	}

	if err := s.db.Create(asesmenAwalRehabMedis).Error; err != nil {
		return nil, err
	}

	return asesmenAwalRehabMedis, nil
}

func (s *asesmenAwalRehabMedisService) Update(nomorOrder string, input *AsesmenAwalRehabMedisUpdate) (*AsesmenAwalRehabMedis, error) {
	var asesmenAwalRehabMedis AsesmenAwalRehabMedis

	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&asesmenAwalRehabMedis).Error; err != nil {
		return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
	}

	asesmenAwalRehabMedis.NomorOrder = input.NomorOrder
	asesmenAwalRehabMedis.NoRegistrasi = input.NoRegistrasi
	asesmenAwalRehabMedis.NoRm = input.NoRm
	asesmenAwalRehabMedis.KDDokter = input.KDDokter
	asesmenAwalRehabMedis.NamaDokter = input.NamaDokter
	asesmenAwalRehabMedis.Anamnesa = input.Anamnesa
	asesmenAwalRehabMedis.PemeriksaanFisikDanUjiFungsi = input.PemeriksaanFisikDanUjiFungsi
	asesmenAwalRehabMedis.KDDiagnosisMedis = input.KDDiagnosisMedis
	asesmenAwalRehabMedis.DiagnosisMedis = input.DiagnosisMedis
	asesmenAwalRehabMedis.KdDiagnosisFungsi = input.KdDiagnosisFungsi
	asesmenAwalRehabMedis.DiagnosisFungsi = input.DiagnosisFungsi
	asesmenAwalRehabMedis.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	asesmenAwalRehabMedis.TataLaksanaKpr = input.TataLaksanaKpr
	asesmenAwalRehabMedis.Anjuran = input.Anjuran
	asesmenAwalRehabMedis.Evaluasi = input.Evaluasi
	asesmenAwalRehabMedis.DeskripsiSuspekPenyakitAkibatKerja = input.DeskripsiSuspekPenyakitAkibatKerja
	asesmenAwalRehabMedis.SuspekPenyakitAkibatKerja = input.SuspekPenyakitAkibatKerja
	asesmenAwalRehabMedis.NamaPasien = input.NamaPasien
	asesmenAwalRehabMedis.JenisKelamin = input.JenisKelamin
	asesmenAwalRehabMedis.CaraBayar = input.CaraBayar
	asesmenAwalRehabMedis.UpdatedAt = time.Now()
	asesmenAwalRehabMedis.KDTataPelaksanaKpr = input.KDTataPelaksanaKpr

	if err := s.db.Where("nomor_order = ?", nomorOrder).Save(&asesmenAwalRehabMedis).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk nomor order %s: %w", nomorOrder, err)
	}

	return &asesmenAwalRehabMedis, nil
}

func (s *asesmenAwalRehabMedisService) Delete(nomorOrder string) error {
	if nomorOrder == "" {
		return fmt.Errorf("nomor order tidak boleh kosong")
	}

	var asesmenAwalRehabMedis AsesmenAwalRehabMedis

	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&asesmenAwalRehabMedis).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	if err := s.db.Where("nomor_order = ?", nomorOrder).Delete(&asesmenAwalRehabMedis).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %w", nomorOrder, err)
	}
	return nil
}

func (s *asesmenAwalRehabMedisService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, statusProgramTerapi string, jenisKelamin string, carabayar string) ([]AsesmenAwalRehabMedis, int64, error) {
	var asesmenAwalRehabMedisList []AsesmenAwalRehabMedis
	var totalRow int64

	query := s.db.Model(&AsesmenAwalRehabMedis{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if jenisKelamin != "" {
		query = query.Where("LOWER(jenis_kelamin) = ?", strings.ToLower(jenisKelamin))
	}

	if carabayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(carabayar))
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if statusProgramTerapi != "" {
		query = query.Where("status_program_terapi = ?", statusProgramTerapi)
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

	if err := query.Order("nomor_order desc").Limit(limit).Offset(offset).Find(&asesmenAwalRehabMedisList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenAwalRehabMedisList, totalRow, nil
}

func (s *asesmenAwalRehabMedisService) GetByNoRm(noRm string, statusProgramTerapi string, limit, offset, page int) ([]AsesmenAwalRehabMedis, int64, error) {
	var asesmenAwalRehabMedis []AsesmenAwalRehabMedis
	var totalRow int64

	query := s.db.Model(&AsesmenAwalRehabMedis{}).Where("no_rm = ?", noRm)

	if statusProgramTerapi != "" {
		query = query.Where("status_program_terapi = ?", statusProgramTerapi)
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

	if err := query.Order("nomor_order desc").Limit(limit).Offset(offset).Find(&asesmenAwalRehabMedis).Error; err != nil {
		return nil, 0, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}

	return asesmenAwalRehabMedis, totalRow, nil
}

type AsesmenAwalRehabMedisUpdateStatus struct {
	StatusProgramTerapi string `json:"status_program_terapi"`
}

func (s *asesmenAwalRehabMedisService) UpdateStatusProgramTerapi(nomorOrder string, data *AsesmenAwalRehabMedisUpdateStatus) (*AsesmenAwalRehabMedis, error) {
	var asesmenAwalRehabMedis AsesmenAwalRehabMedis

	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&asesmenAwalRehabMedis).Error; err != nil {
		return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
	}

	asesmenAwalRehabMedis.StatusProgramTerapi = data.StatusProgramTerapi
	asesmenAwalRehabMedis.UpdatedAt = time.Now()

	if err := s.db.Where("nomor_order = ?", nomorOrder).Save(&asesmenAwalRehabMedis).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk nomor order %s: %w", nomorOrder, err)
	}

	return &asesmenAwalRehabMedis, nil
}

func (s *asesmenAwalRehabMedisService) CreateTerapiPasienRehabMedis(data *TerapiPasienRehabMedisCreate) (*TerapiPasienRehabMedis, error) {
	now := time.Now()
	terapiPasien := &TerapiPasienRehabMedis{
		ID:            now.Format("20060102150405"),
		NomorOrder:    data.NomorOrder,
		Tanggal:       data.Tanggal,
		KdProgram:     data.KdProgram,
		Program:       data.Program,
		KDPetugas:     data.KDPetugas,
		NamaPetugas:   data.NamaPetugas,
		DilakukanOleh: data.DilakukanOleh,
		NoSep:         data.NoSep,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.db.Create(terapiPasien).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat terapi pasien: %w", err)
	}

	return terapiPasien, nil
}

func (s *asesmenAwalRehabMedisService) DeleteTerapiPasienRehabMedis(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var terapiPasien TerapiPasienRehabMedis
	if err := s.db.Where("id = ?", id).First(&terapiPasien).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data terapi pasien dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	if err := s.db.Where("id = ?", id).Delete(&terapiPasien).Error; err != nil {
		return fmt.Errorf("gagal menghapus data terapi pasien dengan id %s: %w", id, err)
	}

	return nil
}

func (s *asesmenAwalRehabMedisService) GetTerapiPasienRehabMedisByNomorOrder(nomorOrder string, limit, offset, page int) ([]TerapiPasienRehabMedis, int64, error) {
	var terapiPasien []TerapiPasienRehabMedis
	var totalRow int64

	query := s.db.Model(&TerapiPasienRehabMedis{}).Where("nomor_order = ?", nomorOrder)
	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}
	if err := query.Order("tanggal desc").Limit(limit).Offset(offset).Find(&terapiPasien).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data terapi pasien: %w", err)
	}
	return terapiPasien, totalRow, nil
}

func (s *asesmenAwalRehabMedisService) UpdateHasilTerapiPasienRehabMedis(id string, data *TerapiPasienRehabMedisUpdateHasil) (*TerapiPasienRehabMedis, error) {
	var terapiPasien TerapiPasienRehabMedis

	if err := s.db.Where("id = ?", id).First(&terapiPasien).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data terapi pasien dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari data: %w", err)
	}

	terapiPasien.HasilDiDapat = data.HasilDiDapat
	terapiPasien.Kesimpulan = data.Kesimpulan
	terapiPasien.Rekomendasi = data.Rekomendasi
	terapiPasien.UpdatedAt = time.Now()

	if err := s.db.Save(&terapiPasien).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan hasil terapi pasien: %w", err)
	}

	return &terapiPasien, nil
}

func (s *asesmenAwalRehabMedisService) UpdateTerapiPasienRehabMedis(id string, data *TerapiPasienRehabMedisUpdate) (*TerapiPasienRehabMedis, error) {
	var terapiPasien TerapiPasienRehabMedis

	if err := s.db.Where("id = ?", id).First(&terapiPasien).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data terapi pasien dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari data: %w", err)
	}

	terapiPasien.NomorOrder = data.NomorOrder
	terapiPasien.Tanggal = data.Tanggal
	terapiPasien.KdProgram = data.KdProgram
	terapiPasien.Program = data.Program
	terapiPasien.KDPetugas = data.KDPetugas
	terapiPasien.NamaPetugas = data.NamaPetugas
	terapiPasien.DilakukanOleh = data.DilakukanOleh
	terapiPasien.UpdatedAt = time.Now()

	if err := s.db.Save(&terapiPasien).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan terapi pasien: %w", err)
	}

	return &terapiPasien, nil
}
