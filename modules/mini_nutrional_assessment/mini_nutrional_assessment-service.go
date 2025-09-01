package mini_nutrional_assessment

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type MiniNutritionalAssessmentService interface {
	Create(data *MiniNutritionalAssessmentCreate) (*MiniNutritionalAssessment, error)
	Update(id string, data *MiniNutritionalAssessmentUpdate) (*MiniNutritionalAssessment, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]MiniNutritionalAssessment, int64, error)
	GetByID(id string) (*MiniNutritionalAssessment, error)
	GetByNoRM(noRm string) (*MiniNutritionalAssessment, error)
	GetByNoRegistrasi(noRegistrasi string) (*MiniNutritionalAssessment, error)
}

type miniNutritionalAssessmentService struct {
	db *gorm.DB
}

func NewMiniNutritionalAssessmentService(db *gorm.DB) MiniNutritionalAssessmentService {
	return &miniNutritionalAssessmentService{
		db: db,
	}
}

func (s *miniNutritionalAssessmentService) Create(input *MiniNutritionalAssessmentCreate) (*MiniNutritionalAssessment, error) {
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

	// Generate ID dengan format timestamp
	id := now.Format("20060102150405")

	assessment := &MiniNutritionalAssessment{
		ID:                   id,
		NoRegistrasi:         input.NoRegistrasi,
		NoRM:                 input.NoRM,
		NamaPasien:           input.NamaPasien,
		TanggalLahir:         input.TanggalLahir,
		JenisKelamin:         input.JenisKelamin,
		PenurunanAsupanMakan: input.PenurunanAsupanMakan,
		PenurunanBB:          input.PenurunanBB,
		Mobilitas:            input.Mobilitas,
		PenyakitPsikologis:   input.PenyakitPsikologis,
		MasalahNeuropsiko:    input.MasalahNeuropsiko,
		BMIKategori:          input.BMIKategori,
		TotalSkor:            input.TotalSkor,
		Hasil:                input.Hasil,
		KdPetugasMedis:       input.KdPetugasMedis,
		NamaPetugasMedis:     input.NamaPetugasMedis,
		TipePetugasMedis:     input.TipePetugasMedis,
		CreatedAt:            now,
	}

	if err := s.db.Create(assessment).Error; err != nil {
		return nil, err
	}

	return assessment, nil
}

func (s *miniNutritionalAssessmentService) Update(id string, input *MiniNutritionalAssessmentUpdate) (*MiniNutritionalAssessment, error) {
	var assessment MiniNutritionalAssessment

	if err := s.db.First(&assessment, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	assessment.NoRegistrasi = input.NoRegistrasi
	assessment.NoRM = input.NoRM
	assessment.NamaPasien = input.NamaPasien
	assessment.TanggalLahir = input.TanggalLahir
	assessment.JenisKelamin = input.JenisKelamin
	assessment.PenurunanAsupanMakan = input.PenurunanAsupanMakan
	assessment.PenurunanBB = input.PenurunanBB
	assessment.Mobilitas = input.Mobilitas
	assessment.PenyakitPsikologis = input.PenyakitPsikologis
	assessment.MasalahNeuropsiko = input.MasalahNeuropsiko
	assessment.BMIKategori = input.BMIKategori
	assessment.TotalSkor = input.TotalSkor
	assessment.Hasil = input.Hasil
	assessment.KdPetugasMedis = input.KdPetugasMedis
	assessment.NamaPetugasMedis = input.NamaPetugasMedis
	assessment.TipePetugasMedis = input.TipePetugasMedis
	assessment.UpdatedAt = time.Now()

	if err := s.db.Save(&assessment).Error; err != nil {
		return nil, err
	}

	return &assessment, nil
}

func (s *miniNutritionalAssessmentService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData MiniNutritionalAssessment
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

	if err := tx.Where("id = ?", id).Delete(&MiniNutritionalAssessment{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData MiniNutritionalAssessment
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *miniNutritionalAssessmentService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]MiniNutritionalAssessment, int64, error) {
	var assessments []MiniNutritionalAssessment
	var total int64

	query := s.db.Model(&MiniNutritionalAssessment{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(hasil) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&assessments).Error; err != nil {
		return nil, 0, err
	}

	return assessments, total, nil
}

func (s *miniNutritionalAssessmentService) GetByID(id string) (*MiniNutritionalAssessment, error) {
	var assessment MiniNutritionalAssessment
	if err := s.db.Where("id = ?", id).First(&assessment).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &assessment, nil
}

func (s *miniNutritionalAssessmentService) GetByNoRM(noRm string) (*MiniNutritionalAssessment, error) {
	var assessment MiniNutritionalAssessment
	if err := s.db.Where("no_rm = ?", noRm).First(&assessment).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &assessment, nil
}

func (s *miniNutritionalAssessmentService) GetByNoRegistrasi(noRegistrasi string) (*MiniNutritionalAssessment, error) {
	var assessment MiniNutritionalAssessment
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&assessment).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &assessment, nil
}
