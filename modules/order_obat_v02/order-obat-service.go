package order_obat_v02

import (
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatService interface {
	DeleteTindakanLabRacikan(idLabRacikan string) error
	CreateOrderObat(input *OrderObatCreate) (*OrderObat, error)
	CreateOrderObatNonRacikan(input *OrderObatNonRacikanCreate) (*OrderObatNonRacikan, error)
	CreateOrderObatNonList(input *OrderObatNonListCreate) (*OrderObatNonList, error)
	CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error)
	CreateTindakanLabRacikan(input *TindakanLabRacikanCreate) (*TindakanLabRacikan, error)
	GetListOrderObat(noReg string, limit, offset, page int, search string) ([]OrderObat, int64, error)
	GetListOrderObatNonRacikan(noOrder string, limit, offset, page int, search string) ([]OrderObatNonRacikan, int64, error)
	GetListOrderObatNonList(noOrder string, limit, offset, page int, search string) ([]OrderObatNonList, int64, error)
	GetListTindakanLabRacikan(idRacikan string, limit, offset, page int, search string) ([]TindakanLabRacikan, int64, error)
	GetListOrderObatRacikan(noOrder string, limit, offset, page int, search string) ([]OrderObatRacikan, int64, error)
	UpdateRacikan(input *OrderObatRacikanUpdate) (*OrderObatRacikan, error)
}

type orderObatService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatService(database *gorm.DB, nc *nats.Conn) OrderObatService {
	return &orderObatService{
		database: database,
		nc:       nc,
	}
}

func (s *orderObatService) UpdateRacikan(input *OrderObatRacikanUpdate) (*OrderObatRacikan, error) {
	var orderracikan OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", input.IDRacikan).
		First(&orderracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id racikan %s tidak ditemukan", input.IDRacikan)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderracikan.NamaRacikan = input.NamaRacikan
	orderracikan.FrekuensiX = input.FrekuensiX
	orderracikan.FrekuensiHari = input.FrekuensiHari
	orderracikan.Catatan = input.Catatan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", input.IDRacikan).
		Updates(&orderracikan).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id racikan %s: %v", input.IDRacikan, err)
	}

	return &orderracikan, nil
}

func (s *orderObatService) CreateOrderObat(input *OrderObatCreate) (*OrderObat, error) {
	now := time.Now()
	orderObat := OrderObat{
		NomorResep:       now.Format("20060102150405"),
		NoRegistrasi:     input.NoRegistrasi,
		KdInstalasi:      input.KdInstalasi,
		NamaInstalasi:    input.NamaInstalasi,
		KdUnitLayanan:    input.KdUnitLayanan,
		TipePetugasMedis: input.TipePetugasMedis,
		KdPetugasMedis:   input.KdPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TanggalResep:     input.TanggalResep,
		Draf:             now.Format("01-02-2006 12:29:01"),
		CreatedAt:        time.Now(),
	}

	if err := s.database.Table("erm.order_obat").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) CreateOrderObatNonRacikan(input *OrderObatNonRacikanCreate) (*OrderObatNonRacikan, error) {

	now := time.Now()
	orderObat := OrderObatNonRacikan{
		IDNonRacikan:  now.Format("20060102150405"),
		NomorResep:    input.NomorResep,
		KodeObat:      input.KodeObat,
		NamaObat:      input.NamaObat,
		JumlahObat:    input.JumlahObat,
		Qty:           input.Qty,
		FrekuensiX:    input.FrekuensiX,
		FrekuensiHari: input.FrekuensiHari,
		KdAturanPakai: input.KdAturanPakai,
		AturanPakai:   input.AturanPakai,
		KdSatuanObat:  input.KdSatuanObat,
		SatuanObat:    input.SatuanObat,
		CreatedAt:     time.Now(),
	}

	if err := s.database.Table("erm.order_obat_non_racikan").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) CreateOrderObatNonList(input *OrderObatNonListCreate) (*OrderObatNonList, error) {

	now := time.Now()
	orderObat := OrderObatNonList{
		IDNonList:     now.Format("20060102150405"),
		NomorResep:    input.NomorResep,
		NamaObat:      input.NamaObat,
		JumlahObat:    input.JumlahObat,
		Qty:           input.Qty,
		FrekuensiX:    input.FrekuensiX,
		FrekuensiHari: input.FrekuensiHari,
		KdAturanPakai: input.KdAturanPakai,
		AturanPakai:   input.AturanPakai,
		KdSatuanObat:  input.KdSatuanObat,
		SatuanObat:    input.SatuanObat,
		Catatan:       input.Catatan,
		CreatedAt:     time.Now(),
	}

	if err := s.database.Table("erm.order_obat_non_list").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error) {

	now := time.Now()
	orderObat := OrderObatRacikan{
		IDRacikan:     now.Format("20060102150405"),
		NomorResep:    input.NomorResep,
		FrekuensiX:    input.FrekuensiX,
		FrekuensiHari: input.FrekuensiHari,
		Catatan:       input.Catatan,
		CreatedAt:     time.Now(),
	}

	if err := s.database.Table("erm.order_obat_racikan").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) CreateTindakanLabRacikan(input *TindakanLabRacikanCreate) (*TindakanLabRacikan, error) {

	now := time.Now()
	orderObat := TindakanLabRacikan{
		IDLabRacikan: now.Format("20060102150405"),
		IDRacikan:    input.IDRacikan,
		KodeObat:     input.KodeObat,
		NamaObat:     input.NamaObat,
		Qty:          input.Qty,
		KdSatuanObat: input.KdSatuanObat,
		SatuanObat:   input.SatuanObat,
		CreatedAt:    time.Now(),
	}

	if err := s.database.Table("erm.tindakan_lab_racikan").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) GetListOrderObat(noReg string, limit, offset, page int, search string) ([]OrderObat, int64, error) {
	var orders []OrderObat
	var totalRow int64

	query := s.database.Table("erm.order_obat").Model(&OrderObat{})
	query = query.Where("no_registrasi = ?", noReg)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderObatService) GetListOrderObatNonRacikan(noOrder string, limit, offset, page int, search string) ([]OrderObatNonRacikan, int64, error) {
	var tindakan_nonracikan []OrderObatNonRacikan
	var totalRow int64

	query := s.database.Table("erm.order_obat_non_racikan").Model(&OrderObatNonRacikan{})
	query = query.Where("nomor_resep = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakan_nonracikan).Error; err != nil {
		return nil, 0, err
	}

	return tindakan_nonracikan, totalRow, nil
}

func (s *orderObatService) GetListOrderObatNonList(noOrder string, limit, offset, page int, search string) ([]OrderObatNonList, int64, error) {
	var tindakan_nonlist []OrderObatNonList
	var totalRow int64

	query := s.database.Table("erm.order_obat_non_list").Model(&OrderObatNonList{})
	query = query.Where("nomor_resep = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakan_nonlist).Error; err != nil {
		return nil, 0, err
	}

	return tindakan_nonlist, totalRow, nil
}

func (s *orderObatService) GetListOrderObatRacikan(noOrder string, limit, offset, page int, search string) ([]OrderObatRacikan, int64, error) {
	var obat_racikan []OrderObatRacikan
	var totalRow int64

	query := s.database.Table("erm.order_obat_racikan").Model(&OrderObatRacikan{})
	query = query.Where("nomor_resep = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&obat_racikan).Error; err != nil {
		return nil, 0, err
	}

	return obat_racikan, totalRow, nil
}
func (s *orderObatService) GetListTindakanLabRacikan(idRacikan string, limit, offset, page int, search string) ([]TindakanLabRacikan, int64, error) {
	var lab_racikan []TindakanLabRacikan
	var totalRow int64

	query := s.database.Table("erm.tindakan_lab_racikan").Model(&TindakanLabRacikan{})
	query = query.Where("id_racikan = ?", idRacikan)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&lab_racikan).Error; err != nil {
		return nil, 0, err
	}

	return lab_racikan, totalRow, nil
}

func (s *orderObatService) DeleteTindakanLabRacikan(idLabRacikan string) error {
	var tindakanlabracikan TindakanLabRacikan

	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("id_lab_racikan = ?", idLabRacikan).
		First(&tindakanlabracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id tindakan %s tidak ditemukan", idLabRacikan)
		}
		return fmt.Errorf("gagal mencari data dengan id tindakan %s: %v", idLabRacikan, err)
	}

	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("id_lab_racikan = ?", idLabRacikan).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan tindakan %s: %v", idLabRacikan, err)
	}

	return nil
}

// func (s *orderObatService) DeleteNonRacikan(idNonRacikan string) error {
// 	var orderobatnonracikan OrderObatNonRacikan

// 	if err := s.database.Table("erm.order_obat_non_racikan").
// 		Where("id_non_racikan = ?", idNonRacikan).
// 		First(&orderobatnonracikan).Error; err != nil {
// 		if errors.Is(err, gorm.ErrRecordNotFound) {
// 			return fmt.Errorf("data dengan id tindakan %s tidak ditemukan", idNonRacikan)
// 		}
// 		return fmt.Errorf("gagal mencari data dengan id non racikan %s: %v", idNonRacikan, err)
// 	}

// 	if err := s.database.Table("erm.order_obat_non_racikan").
// 		Where("id_non_racikan = ?", idNonRacikan).
// 		Delete(nil).Error; err != nil {
// 		return fmt.Errorf("gagal menghapus data dengan id non racikan  %s: %v", idNonRacikan, err)
// 	}

// 	return nil
// }

// func (s *orderObatService) DeleteNonList(idNonList string) error {
// 	var orderobatnonlist OrderObatNonRacikan

// 	if err := s.database.Table("erm.order_obat_non_racikan").
// 		Where("id_non_racikan = ?", idNonList).
// 		First(&orderobatnonlist).Error; err != nil {
// 		if errors.Is(err, gorm.ErrRecordNotFound) {
// 			return fmt.Errorf("data dengan id tindakan %s tidak ditemukan", idNonList)
// 		}
// 		return fmt.Errorf("gagal mencari data dengan id non racikan %s: %v", idNonList, err)
// 	}

// 	if err := s.database.Table("erm.order_obat_non_racikan").
// 		Where("id_non_racikan = ?", idNonList).
// 		Delete(nil).Error; err != nil {
// 		return fmt.Errorf("gagal menghapus data dengan id non racikan  %s: %v", idNonList, err)
// 	}

// 	return nil
// }
