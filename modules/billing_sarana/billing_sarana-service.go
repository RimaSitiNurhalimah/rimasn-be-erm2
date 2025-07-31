package billingsarana

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type BillingSaranaService interface {
	GetAllBillingSarana(limit, offset, page int) ([]BillingSarana, int64, error)
	GetBillingSaranaBy(noRegistrasi string, limit, offset, page int) ([]BillingSarana, int64, error)
	CreateBillingSarana(input BillingSaranaCreate) (*BillingSarana, error)
	UpdateBillingSarana(id string, input *BillingSaranaEdit) (*BillingSarana, error)
	DeleteBillingSarana(id string) error
	GetBillingSaranaByIdBilling(idBilling string, limit, offset, page int) ([]BillingSarana, int64, error)
}

type billingSaranaService struct {
	db *gorm.DB
}

func NewBillingSaranaService(db *gorm.DB) BillingSaranaService {
	return &billingSaranaService{
		db: db,
	}
}

func (s *billingSaranaService) GetAllBillingSarana(limit, offset, page int) ([]BillingSarana, int64, error) {
	var billingSaranas []BillingSarana
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&BillingSarana{}).Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingSaranas).Error

	if err != nil {
		return nil, 0, err
	}

	return billingSaranas, totalRow, nil
}

func (s *billingSaranaService) GetBillingSaranaBy(noRegistrasi string, limit, offset, page int) ([]BillingSarana, int64, error) {
	var billingSaranas []BillingSarana
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&BillingSarana{})
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingSaranas).Error

	if err != nil {
		return nil, 0, err
	}

	return billingSaranas, totalRow, nil
}

func (s *billingSaranaService) CreateBillingSarana(input BillingSaranaCreate) (*BillingSarana, error) {
	// Validasi apakah sudah ada data dengan tanggal billing dan id billing yang sama
	err := s.db.Where("tanggal_billing = ? AND id_billing = ?", input.TanggalBilling, input.IDBilling).First(&BillingSarana{}).Error
	if err == nil {
		return nil, fmt.Errorf("data billing sarana dengan tanggal billing %s dan id billing %s sudah ada", input.TanggalBilling, input.IDBilling)
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("error saat validasi data: %w", err)
	}

	now := time.Now()
	billingSarana := &BillingSarana{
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
		CaraBayar:         input.CaraBayar,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.db.Create(billingSarana).Error; err != nil {
		return nil, err
	}

	return billingSarana, nil
}

func (s *billingSaranaService) UpdateBillingSarana(id string, input *BillingSaranaEdit) (*BillingSarana, error) {
	var billingSarana BillingSarana

	if err := s.db.First(&billingSarana, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Validasi apakah sudah ada data dengan tanggal billing dan id billing yang sama (kecuali data yang sedang diupdate)
	err := s.db.Where("tanggal_billing = ? AND id_billing = ? AND id != ?", input.TanggalBilling, input.IDBilling, id).First(&BillingSarana{}).Error
	if err == nil {
		return nil, fmt.Errorf("data billing sarana dengan tanggal billing %s dan id billing %s sudah ada", input.TanggalBilling, input.IDBilling)
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("error saat validasi data: %w", err)
	}

	billingSarana.KdInstalasi = input.KdInstalasi
	billingSarana.IDBilling = input.IDBilling
	billingSarana.NamaInstalasi = input.NamaInstalasi
	billingSarana.KodeTindakan = input.KodeTindakan
	billingSarana.DeskripsiTindakan = input.DeskripsiTindakan
	billingSarana.Nominal = input.Nominal
	billingSarana.NoRegistrasi = input.NoRegistrasi
	billingSarana.NamaPasien = input.NamaPasien
	billingSarana.TanggalBilling = input.TanggalBilling
	billingSarana.JamLayanan = input.JamLayanan
	billingSarana.CaraBayar = input.CaraBayar
	billingSarana.UpdatedAt = time.Now()

	if err := s.db.Save(&billingSarana).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &billingSarana, nil
}

func (s *billingSaranaService) DeleteBillingSarana(id string) error {
	return s.db.Delete(&BillingSarana{}, "id = ?", id).Error
}

func (s *billingSaranaService) GetBillingSaranaByIdBilling(idBilling string, limit, offset, page int) ([]BillingSarana, int64, error) {
	var billingSaranas []BillingSarana
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&BillingSarana{})
	if idBilling != "" {
		query = query.Where("id_billing = ?", idBilling)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&billingSaranas).Error

	if err != nil {
		return nil, 0, err
	}

	return billingSaranas, totalRow, nil
}
