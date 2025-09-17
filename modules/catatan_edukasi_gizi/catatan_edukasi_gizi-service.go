package catatan_edukasi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CatatanEdukasiService interface {
	Create(data *CatatanEdukasiCreate) (*CatatanEdukasi, error)
	Update(id string, data *CatatanEdukasiUpdate) (*CatatanEdukasi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, id string) ([]CatatanEdukasi, int64, error)
	GetByID(id string) (*CatatanEdukasi, error)
	GetByNoRM(noRm string) (*CatatanEdukasi, error)
	GetByNoRegistrasi(noRegistrasi string) (*CatatanEdukasi, error)
	GetByEdukasiPasienID(edukasiPasienID string, limit, offset, page int) ([]CatatanEdukasi, int64, error)
}

type catatanEdukasiService struct {
	db *gorm.DB
}

func NewCatatanEdukasiService(db *gorm.DB) CatatanEdukasiService {
	return &catatanEdukasiService{
		db: db,
	}
}

func (s *catatanEdukasiService) Create(input *CatatanEdukasiCreate) (*CatatanEdukasi, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}
	if input.TanggalJam == "" {
		return nil, fmt.Errorf("tanggal jam tidak boleh kosong")
	}
	if input.TopikEdukasi == "" {
		return nil, fmt.Errorf("topik edukasi tidak boleh kosong")
	}
	if input.EdukasiPasienID == "" {
		return nil, fmt.Errorf("edukasi pasien id tidak boleh kosong")
	}

	catatan := &CatatanEdukasi{
		ID:                   now.Format("20060102150405"),
		NoRegistrasi:         input.NoRegistrasi,
		NamaPasien:           input.NamaPasien,
		NoRM:                 input.NoRM,
		EdukasiPasienID:      input.EdukasiPasienID,
		TanggalJam:           input.TanggalJam,
		TopikEdukasi:         input.TopikEdukasi,
		PenerimaEdukasi:      input.PenerimaEdukasi,
		MetodeEdukasi:        input.MetodeEdukasi,
		MetodePembelajaran:   input.MetodePembelajaran,
		EvaluasiPembelajaran: input.EvaluasiPembelajaran,
		KdEdukator:           input.KdEdukator,
		NamaEdukator:         input.NamaEdukator,
		NamaPenerima:         input.NamaPenerima,
		Keterangan:           input.Keterangan,
	}

	if err := s.db.Create(catatan).Error; err != nil {
		return nil, err
	}

	return catatan, nil
}

func (s *catatanEdukasiService) Update(id string, input *CatatanEdukasiUpdate) (*CatatanEdukasi, error) {
	var catatan CatatanEdukasi

	if err := s.db.First(&catatan, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	catatan.NoRegistrasi = input.NoRegistrasi
	catatan.NamaPasien = input.NamaPasien
	catatan.NoRM = input.NoRM
	catatan.EdukasiPasienID = input.EdukasiPasienID
	catatan.TanggalJam = input.TanggalJam
	catatan.TopikEdukasi = input.TopikEdukasi
	catatan.PenerimaEdukasi = input.PenerimaEdukasi
	catatan.MetodeEdukasi = input.MetodeEdukasi
	catatan.MetodePembelajaran = input.MetodePembelajaran
	catatan.EvaluasiPembelajaran = input.EvaluasiPembelajaran
	catatan.KdEdukator = input.KdEdukator
	catatan.NamaEdukator = input.NamaEdukator
	catatan.NamaPenerima = input.NamaPenerima
	catatan.Keterangan = input.Keterangan

	if err := s.db.Save(&catatan).Error; err != nil {
		return nil, err
	}

	return &catatan, nil
}

func (s *catatanEdukasiService) Delete(id string) error {
	var existingData CatatanEdukasi
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	if err := tx.Where("id = ?", id).Delete(&CatatanEdukasi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData CatatanEdukasi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *catatanEdukasiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, id string) ([]CatatanEdukasi, int64, error) {
	var catatan []CatatanEdukasi
	var total int64

	query := s.db.Model(&CatatanEdukasi{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if id != "" {
		query = query.Where("id = ?", id)
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(topik_edukasi) LIKE ? OR LOWER(nama_edukator) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&catatan).Error; err != nil {
		return nil, 0, err
	}

	return catatan, total, nil
}

func (s *catatanEdukasiService) GetByID(id string) (*CatatanEdukasi, error) {
	var catatan CatatanEdukasi
	if err := s.db.Where("id = ?", id).First(&catatan).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &catatan, nil
}

func (s *catatanEdukasiService) GetByNoRM(noRm string) (*CatatanEdukasi, error) {
	var catatan CatatanEdukasi
	if err := s.db.Where("no_rm = ?", noRm).First(&catatan).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &catatan, nil
}

func (s *catatanEdukasiService) GetByNoRegistrasi(noRegistrasi string) (*CatatanEdukasi, error) {
	var catatan CatatanEdukasi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&catatan).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &catatan, nil
}

func (s *catatanEdukasiService) GetByEdukasiPasienID(edukasiPasienID string, limit, offset, page int) ([]CatatanEdukasi, int64, error) {
	var catatan []CatatanEdukasi
	var total int64

	query := s.db.Model(&CatatanEdukasi{})

	query = query.Where("edukasi_pasien_id = ?", edukasiPasienID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&catatan).Error; err != nil {
		return nil, 0, err
	}

	return catatan, total, nil
}
