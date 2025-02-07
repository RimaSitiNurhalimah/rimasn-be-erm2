package billingbarang

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type BillingBarangService interface {
	GetAllBillingBarang(limit, offset, page int) ([]BillingBarang, int64, error)
	GetBillingBarangBy(noRegistrasi string, limit, offset, page int) ([]BillingBarang, int64, error)
	CreateBillingBarang(input BillingBarangCreate) (*BillingBarang, error)
	UpdateBillingBarang(id string, input *BillingBarangEdit) (*BillingBarang, error)
	DeleteBillingBarang(id string) error
}

type billingBarangService struct {
	db *gorm.DB
}

func NewBillingBarangService(db *gorm.DB) BillingBarangService {
	return &billingBarangService{
		db: db,
	}
}

func (s *billingBarangService) GetAllBillingBarang(limit, offset, page int) ([]BillingBarang, int64, error) {
	var billingBarangs []BillingBarang
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&BillingBarang{}).Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingBarangs).Error

	if err != nil {
		return nil, 0, err
	}

	return billingBarangs, totalRow, nil
}

func (s *billingBarangService) GetBillingBarangBy(noRegistrasi string, limit, offset, page int) ([]BillingBarang, int64, error) {
	var billingBarangs []BillingBarang
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&BillingBarang{})
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingBarangs).Error

	if err != nil {
		return nil, 0, err
	}

	return billingBarangs, totalRow, nil
}

func (s *billingBarangService) CreateBillingBarang(input BillingBarangCreate) (*BillingBarang, error) {
	now := time.Now()

	billingBarang := &BillingBarang{
		ID:               now.Format("20060102150405"),
		KdInstalasi:      input.KdInstalasi,
		NamaInstalasi:    input.NamaInstalasi,
		TipePetugas:      input.TipePetugas,
		KdPetugasMedis:   input.KdPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
		KdUnitLayanan:    input.KdUnitLayanan,
		NamaUnitLayanan:  input.NamaUnitLayanan,
		NamaBarang:       input.NamaBarang,
		Satuan:           input.Satuan,
		Qty:              input.Qty,
		HargaSatuan:      input.HargaSatuan,
		NoRegistrasi:     input.NoRegistrasi,
		NamaPasien:       input.NamaPasien,
		TanggalBilling:   input.TanggalBilling,
		JamLayanan:        input.JamLayanan,
		TglCreated:       now.Format("02-01-2006"),
		TglModified:      now.Format("02-01-2006"),
	}

	if err := s.db.Create(billingBarang).Error; err != nil {
		return nil, err
	}

	return billingBarang, nil
}

func (s *billingBarangService) UpdateBillingBarang(id string, input *BillingBarangEdit) (*BillingBarang, error) {
	var billingBarang BillingBarang

	if err := s.db.First(&billingBarang, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	billingBarang.TipePetugas = input.TipePetugas
	billingBarang.KdPetugasMedis = input.KdPetugasMedis
	billingBarang.NamaPetugasMedis = input.NamaPetugasMedis
	billingBarang.KdInstalasi = input.KdInstalasi
	billingBarang.NamaInstalasi = input.NamaInstalasi
	billingBarang.KdUnitLayanan = input.KdUnitLayanan
	billingBarang.NamaUnitLayanan = input.NamaUnitLayanan
	billingBarang.NamaBarang = input.NamaBarang
	billingBarang.Satuan = input.Satuan
	billingBarang.Qty = input.Qty
	billingBarang.HargaSatuan = input.HargaSatuan
	billingBarang.NoRegistrasi = input.NoRegistrasi
	billingBarang.NamaPasien = input.NamaPasien
	billingBarang.TanggalBilling = input.TanggalBilling
	billingBarang.JamLayanan = input.JamLayanan
	billingBarang.TglModified = time.Now().Format("02-01-2006")

	if err := s.db.Save(&billingBarang).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &billingBarang, nil
}

func (s *billingBarangService) DeleteBillingBarang(id string) error {
	return s.db.Delete(&BillingBarang{}, "id = ?", id).Error
}
