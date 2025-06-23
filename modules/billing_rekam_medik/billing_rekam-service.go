package billingrekammedis

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type BillingRekamMedikService interface {
	GetAllBillingRekamMedik(limit, offset, page int) ([]BillingRekamMedik, int64, error)
	GetBillingRekamMedikBy(noRegistrasi string, limit, offset, page int) ([]BillingRekamMedik, int64, error)
	CreateBillingRekamMedik(input BillingRekamMedikCreate) (*BillingRekamMedik, error)
	UpdateBillingRekamMedik(id string, input *BillingRekamMedikEdit) (*BillingRekamMedik, error)
	DeleteBillingRekamMedik(id string) error
	GetBillingRekamMedikByIdBilling(idBilling string, limit, offset, page int) ([]BillingRekamMedik, int64, error)
	GetBillingRekamMedikByNoRegistrasi(noRegistrasi string) ([]BillingRekamMedik, int64, error)
}

type billingRekamMedikService struct {
	db *gorm.DB
}

func NewBillingRekamMedikService(db *gorm.DB) BillingRekamMedikService {
	return &billingRekamMedikService{
		db: db,
	}
}

func (s *billingRekamMedikService) GetAllBillingRekamMedik(limit, offset, page int) ([]BillingRekamMedik, int64, error) {
	var billingRekamMediks []BillingRekamMedik
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&BillingRekamMedik{}).Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingRekamMediks).Error

	if err != nil {
		return nil, 0, err
	}

	return billingRekamMediks, totalRow, nil
}

func (s *billingRekamMedikService) GetBillingRekamMedikBy(noRegistrasi string, limit, offset, page int) ([]BillingRekamMedik, int64, error) {
	var billingRekamMediks []BillingRekamMedik
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&BillingRekamMedik{})
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingRekamMediks).Error

	if err != nil {
		return nil, 0, err
	}

	return billingRekamMediks, totalRow, nil
}

func (s *billingRekamMedikService) CreateBillingRekamMedik(input BillingRekamMedikCreate) (*BillingRekamMedik, error) {
	now := time.Now()

	if input.KodeTindakan == "" {
		return nil, fmt.Errorf("KodeTindakan tidak boleh kosong")
	}
	if input.Nominal == 0 {
		return nil, fmt.Errorf("Nominal tidak boleh kosong atau nol")
	}
	billingRekamMedik := &BillingRekamMedik{
		ID:                now.Format("20060102150405"),
		IDBilling:         input.IDBilling,
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		KodeTindakan:      input.KodeTindakan,
		DeskripsiTindakan: input.DeskripsiTindakan,
		Nominal:           input.Nominal,
		NoRegistrasi:      input.NoRegistrasi,
		NamaPasien:        input.NamaPasien,
		TanggalBilling:    input.TanggalBilling,
		JamLayanan:        input.JamLayanan,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.db.Create(billingRekamMedik).Error; err != nil {
		return nil, err
	}

	return billingRekamMedik, nil
}

func (s *billingRekamMedikService) UpdateBillingRekamMedik(id string, input *BillingRekamMedikEdit) (*BillingRekamMedik, error) {
	var billingRekamMedik BillingRekamMedik

	if err := s.db.First(&billingRekamMedik, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	billingRekamMedik.KdInstalasi = input.KdInstalasi
	billingRekamMedik.IDBilling = input.IDBilling
	billingRekamMedik.NamaInstalasi = input.NamaInstalasi
	billingRekamMedik.KodeTindakan = input.KodeTindakan
	billingRekamMedik.DeskripsiTindakan = input.DeskripsiTindakan
	billingRekamMedik.Nominal = input.Nominal
	billingRekamMedik.NoRegistrasi = input.NoRegistrasi
	billingRekamMedik.NamaPasien = input.NamaPasien
	billingRekamMedik.TanggalBilling = input.TanggalBilling
	billingRekamMedik.JamLayanan = input.JamLayanan
	billingRekamMedik.UpdatedAt = time.Now()

	if err := s.db.Save(&billingRekamMedik).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &billingRekamMedik, nil
}

func (s *billingRekamMedikService) DeleteBillingRekamMedik(id string) error {
	var billingRekamMedik BillingRekamMedik
	if err := s.db.First(&billingRekamMedik, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if err := s.db.Delete(&billingRekamMedik).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}

	return nil
}

func (s *billingRekamMedikService) GetBillingRekamMedikByIdBilling(idBilling string, limit, offset, page int) ([]BillingRekamMedik, int64, error) {
	var billingRekamMediks []BillingRekamMedik
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&BillingRekamMedik{})
	if idBilling != "" {
		query = query.Where("id_billing = ?", idBilling)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingRekamMediks).Error

	if err != nil {
		return nil, 0, err
	}

	return billingRekamMediks, totalRow, nil
}

func (s *billingRekamMedikService) GetBillingRekamMedikByNoRegistrasi(noRegistrasi string) ([]BillingRekamMedik, int64, error) {
	var billingRekamMediks []BillingRekamMedik
	var totalRow int64

	query := s.db.Model(&BillingRekamMedik{}).Where("no_registrasi = ?", noRegistrasi)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Find(&billingRekamMediks).Error; err != nil {
		return nil, 0, err
	}

	return billingRekamMediks, totalRow, nil
}
