package resepkacamata

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ResepKacaMataService interface {
	Create(data *ResepKacaMataCreate) (*ResepKacaMata, error)
	Update(id string, data *ResepKacaMataUpdate) (*ResepKacaMata, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResepKacaMata, int64, error)
	GetByID(id string) (*ResepKacaMata, error)
	GetByNoRM(noRm string) (*ResepKacaMata, error)
	GetByNoRegistrasi(noRegistrasi string) (*ResepKacaMata, error)
}

type resepKacaMataService struct {
	db *gorm.DB
}

func NewResepKacaMataService(db *gorm.DB) ResepKacaMataService {
	return &resepKacaMataService{
		db: db,
	}
}

func (s *resepKacaMataService) Create(input *ResepKacaMataCreate) (*ResepKacaMata, error) {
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

	resep := &ResepKacaMata{
		ID:                  now.Format("20060102150405"),
		NoRegistrasi:        input.NoRegistrasi,
		NamaPasien:          input.NamaPasien,
		NoRM:                input.NoRM,
		TanggalLahir:        input.TanggalLahir,
		JenisKelamin:        input.JenisKelamin,
		Alamat:              input.Alamat,
		MataKananJauh:       input.MataKananJauh,
		MataKananDekat:      input.MataKananDekat,
		MataKananJarakPupil: input.MataKananJarakPupil,
		MataKiriJauh:        input.MataKiriJauh,
		MataKiriDekat:       input.MataKiriDekat,
		MataKiriJarakPupil:  input.MataKiriJarakPupil,
		KDDokter:            input.KDDokter,
		Dokter:              input.Dokter,
		CreatedAt:           now,
	}

	if err := s.db.Create(resep).Error; err != nil {
		return nil, err
	}

	return resep, nil
}

func (s *resepKacaMataService) Update(id string, input *ResepKacaMataUpdate) (*ResepKacaMata, error) {
	var resep ResepKacaMata

	if err := s.db.First(&resep, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	resep.NoRegistrasi = input.NoRegistrasi
	resep.NamaPasien = input.NamaPasien
	resep.NoRM = input.NoRM
	resep.TanggalLahir = input.TanggalLahir
	resep.JenisKelamin = input.JenisKelamin
	resep.Alamat = input.Alamat
	resep.MataKananJauh = input.MataKananJauh
	resep.MataKananDekat = input.MataKananDekat
	resep.MataKananJarakPupil = input.MataKananJarakPupil
	resep.MataKiriJauh = input.MataKiriJauh
	resep.MataKiriDekat = input.MataKiriDekat
	resep.MataKiriJarakPupil = input.MataKiriJarakPupil
	resep.KDDokter = input.KDDokter
	resep.Dokter = input.Dokter
	resep.UpdatedAt = time.Now()

	if err := s.db.Save(&resep).Error; err != nil {
		return nil, err
	}

	return &resep, nil
}

func (s *resepKacaMataService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData ResepKacaMata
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

	if err := tx.Where("id = ?", id).Delete(&ResepKacaMata{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData ResepKacaMata
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *resepKacaMataService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResepKacaMata, int64, error) {
	resep := []ResepKacaMata{}
	var total int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&ResepKacaMata{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(alamat) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&resep).Error; err != nil {
		return nil, 0, err
	}

	return resep, total, nil
}

func (s *resepKacaMataService) GetByID(id string) (*ResepKacaMata, error) {
	var resep ResepKacaMata
	if err := s.db.Where("id = ?", id).First(&resep).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &resep, nil
}

func (s *resepKacaMataService) GetByNoRM(noRm string) (*ResepKacaMata, error) {
	var resep ResepKacaMata
	if err := s.db.Where("no_rm = ?", noRm).First(&resep).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &resep, nil
}

func (s *resepKacaMataService) GetByNoRegistrasi(noRegistrasi string) (*ResepKacaMata, error) {
	var resep ResepKacaMata
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&resep).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &resep, nil
}
