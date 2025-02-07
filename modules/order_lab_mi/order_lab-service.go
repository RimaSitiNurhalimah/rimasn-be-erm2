package order_lab_mi

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabService interface {
	CreateOrderLab(input *OrderLabMiCreate) (*OrderLabMi, error)
	CreateOrderLabMiItems(input *OrderLabMiItemsCreate) (*OrderLabMiItems, error)
	GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderLabMi, int64, error)
	GetListOrderLabMiItems(noOrderLab string, limit, offset, page int, search string) ([]OrderLabMiItems, int64, error)
	Publish(nomorOrderLab string) error
	Update(nomorOrderLab string, input *OrderLabMiUpdate) (*OrderLabMi, error)
	DeleteOrderLabMiItems(ID string) error
}

type orderLabService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderLabService(database *gorm.DB, nc *nats.Conn) OrderLabService {
	return &orderLabService{
		database: database,
		nc:       nc,
	}
}

func (s *orderLabService) CreateOrderLab(input *OrderLabMiCreate) (*OrderLabMi, error) {
	now := time.Now()
	orderLab := OrderLabMi{
		NomorOrder:            now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		NoRm:                  input.NoRm,
		CaraBayar:             input.CaraBayar,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitPelayanan:       input.KdUnitPelayanan,
		NamaUnitPelayanan:     input.NamaUnitPelayanan,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		Diagnosa:              input.Diagnosa,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		JenisPemeriksaan:      input.JenisPemeriksaan,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		KDRuangan:             input.KDRuangan,
		Ruangan:               input.Ruangan,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
		Draf:                  now.Format("02-01-2006 15:04:05"),
		TanggalOrder:          now.Format("01-02-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_lab_mi").Create(&orderLab).Error; err != nil {
		return nil, err
	}

	return &orderLab, nil
}

func (s *orderLabService) CreateOrderLabMiItems(input *OrderLabMiItemsCreate) (*OrderLabMiItems, error) {
	now := time.Now()
	tindakan := OrderLabMiItems{
		ID:           now.Format("20060102150405"),
		IDItem:       input.IDItem,
		NomorOrder:   input.NomorOrder,
		NamaItem:     input.NamaItem,
		KategoriItem: input.KategoriItem,
	}

	if err := s.database.Table("erm.order_lab_mi_items").Create(&tindakan).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *orderLabService) Publish(nomorOrderLab string) error {
	var orderObat OrderLabMi
	var listOrderLabMiItems []OrderLabMiItems

	if err := s.database.Table("erm.order_lab_mi").Where("nomor_order = ?", nomorOrderLab).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order lab tidak ditemukan: %s", nomorOrderLab)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_lab_mi_items").Model(&TindakanLabMi{})
	query = query.Where("nomor_order = ?", nomorOrderLab)
	if err2 := query.Find(&listOrderLabMiItems).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	payload := PayloadTindakanLab{
		OrderLab: OrderLabMi{
			NomorOrder:            orderObat.NomorOrder,
			NoRegistrasi:          orderObat.NoRegistrasi,
			NoRm:                  orderObat.NoRm,
			CaraBayar:             orderObat.CaraBayar,
			KdInstalasi:           orderObat.KdInstalasi,
			NamaInstalasi:         orderObat.NamaInstalasi,
			KdUnitPelayanan:       orderObat.KdUnitPelayanan,
			NamaUnitPelayanan:     orderObat.NamaUnitPelayanan,
			KdDokter:              orderObat.KdDokter,
			NamaDokter:            orderObat.NamaDokter,
			RencanaPeriksa:        orderObat.RencanaPeriksa,
			TanggalRencanaPeriksa: orderObat.TanggalRencanaPeriksa,
			Diagnosa:              orderObat.Diagnosa,
			JenisPemeriksaan:      orderObat.JenisPemeriksaan,
			TanggalOrder:          orderObat.TanggalOrder,
			KDRuangan:             orderObat.KDRuangan,
			Ruangan:               orderObat.Ruangan,
			StandarPelayanan:      orderObat.StandarPelayanan,
			Kelas:                 orderObat.Kelas,
		},
		ListOrderLabMiItems: listOrderLabMiItems,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.lab.mi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_lab_mi
          SET kirim_ke_lab = ? 
          WHERE nomor_order = ?`
	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query2, formattedTime, nomorOrderLab).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeLab: %v", err)
	}
	return nil
}

func (s *orderLabService) Update(nomorOrderLab string, input *OrderLabMiUpdate) (*OrderLabMi, error) {
	var orderLab OrderLabMi

	if err := s.database.Table("erm.order_lab_mi").
		Where("nomor_order = ?", nomorOrderLab).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderLab)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}
    
	orderLab.Diagnosa = input.Diagnosa
	orderLab.RencanaPeriksa = input.RencanaPeriksa
	orderLab.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderLab.StatusPemeriksaan = input.StatusPemeriksaan
	orderLab.JenisPemeriksaan = input.JenisPemeriksaan

	if err := s.database.Table("erm.order_lab_mi").
		Where("nomor_order = ?", nomorOrderLab).
		Updates(&orderLab).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderLab, err)
	}

	return &orderLab, nil
}

func (s *orderLabService) DeleteOrderLabMiItems(ID string) error {
	var orderLabMiItems OrderLabMiItems

	if err := s.database.Table("erm.order_lab_mi_items").
		Where("id = ?", ID).
		First(&orderLabMiItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_lab_mi_items").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (s *orderLabService) GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderLabMi, int64, error) {
	var orders []OrderLabMi
	var totalRow int64

	query := s.database.Table("erm.order_lab_mi").Model(&OrderLabMi{})
	query = query.Where("no_registrasi = ?", noReg)

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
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

func (s *orderLabService) GetListOrderLabMiItems(noOrderLab string, limit, offset, page int, search string) ([]OrderLabMiItems, int64, error) {
	var orders []OrderLabMiItems
	var totalRow int64

	query := s.database.Table("erm.order_lab_mi_items").Model(&OrderLabMi{})
	query = query.Where("nomor_order = ?", noOrderLab)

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
