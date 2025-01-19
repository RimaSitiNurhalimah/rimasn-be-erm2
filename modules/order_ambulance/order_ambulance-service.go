package order_ambulance

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderAmbulanceService interface {
	CreateOrderAmbulance(input *OrderAmbulanceCreate) (*OrderAmbulance, error)
	GetListOrderAmbulance(noReg string, limit, offset, page int, search string) ([]OrderAmbulance, int64, error)
	UpdateOrder(input *OrderAmbulanceUpdate) (*OrderAmbulance, error)
	DeleteTindakan(idTindakan string) error
	PublishOrder(nomorOrder string) error
}

type orderAmbulanceService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderAmbulanceService(database *gorm.DB, nc *nats.Conn) OrderAmbulanceService {
	return &orderAmbulanceService{
		database: database,
		nc:       nc,
	}
}

func (s *orderAmbulanceService) CreateOrderAmbulance(input *OrderAmbulanceCreate) (*OrderAmbulance, error) {

	now := time.Now()
	orderAmbulance := OrderAmbulance{
		NomorOrder:            now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitPelayanan:       input.KdUnitPelayanan,
		NamaUnitPelayanan:     input.NamaUnitPelayanan,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Diagnosa:              input.Diagnosa,
		Draf:                  now.Format("01-02-2006 12:29:01"),
	}

	if err := s.database.Table("erm.order_Ambulance").Create(&orderAmbulance).Error; err != nil {
		return nil, err
	}

	return &orderAmbulance, nil
}

func (s *orderAmbulanceService) GetListOrderAmbulance(noReg string, limit, offset, page int, search string) ([]OrderAmbulance, int64, error) {
	var orders []OrderAmbulance
	var totalRow int64

	query := s.database.Table("erm.order_Ambulance").Model(&OrderAmbulance{})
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

func (s *orderAmbulanceService) UpdateOrder(input *OrderAmbulanceUpdate) (*OrderAmbulance, error) {
	var orderAmbulance OrderAmbulance

	if err := s.database.Table("erm.order_Ambulance").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderAmbulance.Diagnosa = input.Diagnosa
	orderAmbulance.RencanaPeriksa = input.RencanaPeriksa
	orderAmbulance.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderAmbulance.StatusPemeriksaan = input.StatusPemeriksaan

	if err := s.database.Table("erm.order_Ambulance").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderAmbulance).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}

	return &orderAmbulance, nil
}

func (s *orderAmbulanceService) GetListTindakanAmbulance(noOrder string, limit, offset, page int, search string) ([]TindakanOrderAmbulance, int64, error) {
	var tindakan_orders []TindakanOrderAmbulance
	var totalRow int64

	query := s.database.Table("erm.tindakan_order_Ambulance").Model(&TindakanOrderAmbulance{})
	query = query.Where("nomor_order = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakan_orders).Error; err != nil {
		return nil, 0, err
	}

	return tindakan_orders, totalRow, nil
}

func (s *orderAmbulanceService) CreateTindakanAmbulance(input *TindakanOrderAmbulanceCreate) (*TindakanOrderAmbulance, error) {

	now := time.Now()
	tindakanOrderAmbulance := TindakanOrderAmbulance{
		IdTindakan:   now.Format("20060102150405"),
		NomorOrder:   input.NomorOrder,
		KodeTindakan: input.KodeTindakan,
		NamaTindakan: input.NamaTindakan,
		Biaya:        input.Biaya,
	}

	if err := s.database.Table("erm.tindakan_order_Ambulance").Create(&tindakanOrderAmbulance).Error; err != nil {
		return nil, err
	}

	return &tindakanOrderAmbulance, nil
}

func (s *orderAmbulanceService) DeleteTindakan(idTindakan string) error {
	var tindakanOrderAmbulance TindakanOrderAmbulance

	if err := s.database.Table("erm.tindakan_order_Ambulance").
		Where("id_tindakan = ?", idTindakan).
		First(&tindakanOrderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id tindakan %s tidak ditemukan", idTindakan)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", idTindakan, err)
	}

	if err := s.database.Table("erm.tindakan_order_Ambulance").
		Where("id_tindakan = ?", idTindakan).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", idTindakan, err)
	}

	return nil
}

func (s *orderAmbulanceService) PublishOrder(nomorOrder string) error {

	var orderAmbulance OrderAmbulance
	var listTindakanOrderAmbulance []TindakanOrderAmbulance

	if err := s.database.Table("erm.order_Ambulance").Where("nomor_order = ?", nomorOrder).First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.tindakan_order_Ambulance").Model(&TindakanOrderAmbulance{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err2 := query.Find(&listTindakanOrderAmbulance).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	payload := PayloadTindakanOrderAmbulance{
		OrderAmbulance: OrderAmbulance{
			NomorOrder:            orderAmbulance.NomorOrder,
			NoRegistrasi:          orderAmbulance.NoRegistrasi,
			KdInstalasi:           orderAmbulance.KdInstalasi,
			NamaInstalasi:         orderAmbulance.NamaInstalasi,
			KdUnitPelayanan:       orderAmbulance.KdUnitPelayanan,
			NamaUnitPelayanan:     orderAmbulance.NamaUnitPelayanan,
			KdDokter:              orderAmbulance.KdDokter,
			NamaDokter:            orderAmbulance.NamaDokter,
			RencanaPeriksa:        orderAmbulance.RencanaPeriksa,
			TanggalRencanaPeriksa: orderAmbulance.TanggalRencanaPeriksa,
			StatusPemeriksaan:     orderAmbulance.StatusPemeriksaan,
			Diagnosa:              orderAmbulance.Diagnosa,
		},
		TindakanOrderAmbulanceList: listTindakanOrderAmbulance,
	}

	dataJson, err_mars := json.Marshal(payload)
	if err_mars != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err_mars)
	}

	topic := "terima-order-Ambulance"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_Ambulance
          SET kirim_ke_Ambulance = ?
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}
