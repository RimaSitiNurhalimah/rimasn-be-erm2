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
	GetListOrderAmbulance(noReg string, limit, offset, page int, search string, statusOrder string, statusKirim string) ([]OrderAmbulance, int64, error)
	UpdateOrder(input *OrderAmbulanceUpdate) (*OrderAmbulance, error)
	PublishOrder(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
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
		NomorOrder:        now.Format("20060102150405"),
		NoRegistrasi:      input.NoRegistrasi,
		CaraBayar:         input.CaraBayar,
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		KdUnitPelayanan:   input.KdUnitPelayanan,
		NamaUnitPelayanan: input.NamaUnitPelayanan,
		Tanggal:           input.Tanggal,
		Jam:               input.Jam,
		Alamat:            input.Alamat,
		Draf:              now.Format("01-02-2006 12:29:01"),
		TanggalOrder:      now.Format("01-02-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_ambulance").Create(&orderAmbulance).Error; err != nil {
		return nil, err
	}

	return &orderAmbulance, nil
}

func (s *orderAmbulanceService) GetListOrderAmbulance(noReg string, limit, offset, page int, search string, statusOrder string, statusKirim string) ([]OrderAmbulance, int64, error) {
	var orders []OrderAmbulance
	var totalRow int64

	query := s.database.Table("erm.order_ambulance").Model(&OrderAmbulance{})
	query = query.Where("no_registrasi = ?", noReg)

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if statusKirim != "" {
		switch statusKirim {
		case "belum_dikirim":
			query = query.Where("kirim_ke_ambulance IS NULL OR kirim_ke_ambulance = ''")
		case "terkirim":
			query = query.Where("kirim_ke_ambulance IS NOT NULL AND kirim_ke_ambulance != ''")
		}
	}

	if search != "" {
		query = query.Where("nomor_order LIKE ?", "%"+search+"%")
	}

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

	if err := s.database.Table("erm.order_ambulance").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderAmbulance.Tanggal = input.Tanggal
	orderAmbulance.Jam = input.Jam
	orderAmbulance.Alamat = input.Alamat

	if err := s.database.Table("erm.order_ambulance").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderAmbulance).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}

	return &orderAmbulance, nil
}

func (s *orderAmbulanceService) PublishOrder(nomorOrder string) error {

	var orderAmbulance OrderAmbulance

	if err := s.database.Table("erm.order_ambulance").Where("nomor_order = ?", nomorOrder).First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := OrderAmbulance{
		NomorOrder:        orderAmbulance.NomorOrder,
		NoRegistrasi:      orderAmbulance.NoRegistrasi,
		CaraBayar:         orderAmbulance.CaraBayar,
		KdInstalasi:       orderAmbulance.KdInstalasi,
		NamaInstalasi:     orderAmbulance.NamaInstalasi,
		KdUnitPelayanan:   orderAmbulance.KdUnitPelayanan,
		NamaUnitPelayanan: orderAmbulance.NamaUnitPelayanan,
		Tanggal:           orderAmbulance.Tanggal,
		Jam:               orderAmbulance.Jam,
		Alamat:            orderAmbulance.Alamat,
		TanggalOrder:      orderAmbulance.TanggalOrder,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal membuat payload JSON: %v", err)
	}

	topic := "terima.order.ambulance"
	if err := s.nc.Publish(topic, payloadBytes); err != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err)
	}

	queryU := `UPDATE erm.order_ambulance
          SET kirim_ke_Ambulance = ?
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status kirim_ke_Ambulance: %v", err)
	}

	return nil
}

func (s *orderAmbulanceService) DeleteOrder(nomorOrder string) error {
	var orderAmbulance OrderAmbulance
	if err := s.database.Table("erm.order_ambulance").Where("nomor_order = ?", nomorOrder).First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	if err := s.database.Table("erm.order_ambulance").Where("nomor_order = ?", nomorOrder).Delete(&OrderAmbulance{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	return nil
}
