package order_lab_pk

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabService interface {
	CreateOrderLab(input *OrderLabPkCreate) (*OrderLabPk, error)
	CreateOrderLabPkItems(input *OrderLabPkItemsCreate) (*OrderLabPkItems, error)
	GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderLabPk, int64, error)
	GetListOrderLabPkItems(noOrderLab string, limit, offset, page int, search string) ([]OrderLabPkItems, int64, error)
	Publish(nomorOrderLab string) error
	Update(nomorOrderLab string, input *OrderLabPkUpdate) (*OrderLabPk, error)
	DeleteOrderLabPkItems(id string) error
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

func (s *orderLabService) CreateOrderLab(input *OrderLabPkCreate) (*OrderLabPk, error) {
	now := time.Now()
	orderLab := OrderLabPk{
		NomorOrder:            now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		NoRm:                  input.NoRm,
		CaraBayar:             input.CaraBayar,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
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
		Draf:                  now.Format("02-01-2006 15:04:05"),
		TanggalOrder:          now.Format("01-02-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_lab_pk").Create(&orderLab).Error; err != nil {
		return nil, err
	}

	return &orderLab, nil
}

func (s *orderLabService) CreateOrderLabPkItems(input *OrderLabPkItemsCreate) (*OrderLabPkItems, error) {
	now := time.Now()
	tindakan := OrderLabPkItems{
		ID:           now.Format("20060102150405"),
		IDItem:       input.IDItem,
		NomorOrder:   input.NomorOrder,
		NamaItem:     input.NamaItem,
		KategoriItem: input.KategoriItem,
	}

	if err := s.database.Table("erm.order_lab_pk_items").Create(&tindakan).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *orderLabService) Publish(nomorOrderLab string) error {
	var orderObat OrderLabPk
	var listOrderLabPkItems []OrderLabPkItems

	if err := s.database.Table("erm.order_lab_pk").Where("nomor_order = ?", nomorOrderLab).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order lab tidak ditemukan: %s", nomorOrderLab)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_lab_pk_items").Model(&TindakanLabPk{})
	query = query.Where("nomor_order = ?", nomorOrderLab)
	if err2 := query.Find(&listOrderLabPkItems).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	payload := PayloadTindakanLab{
		OrderLab: OrderLabPk{
			NomorOrder:            orderObat.NomorOrder,
			NoRegistrasi:          orderObat.NoRegistrasi,
			NoRm:                  orderObat.NoRm,
			CaraBayar:             orderObat.CaraBayar,
			StandarPelayanan:      orderObat.StandarPelayanan,
			Kelas:                 orderObat.Kelas,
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
		},
		ListOrderLabPkItems: listOrderLabPkItems,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.lab.pk"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_lab_pk
          SET kirim_ke_lab = ? 
          WHERE nomor_order = ?`
	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query2, formattedTime, nomorOrderLab).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeLab: %v", err)
	}
	return nil
}

func (s *orderLabService) Update(nomorOrderLab string, input *OrderLabPkUpdate) (*OrderLabPk, error) {
	var orderLab OrderLabPk

	if err := s.database.Table("erm.order_lab_pk").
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
	orderLab.KDRuangan = input.KDRuangan
	orderLab.Ruangan = input.Ruangan

	if err := s.database.Table("erm.order_lab_pk").
		Where("nomor_order = ?", nomorOrderLab).
		Updates(&orderLab).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderLab, err)
	}

	return &orderLab, nil
}

func (s *orderLabService) DeleteOrderLabPkItems(ID string) error {
	var orderLabPaItems OrderLabPkItems

	if err := s.database.Table("erm.order_lab_pk_items").
		Where("id = ?", ID).
		First(&orderLabPaItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_lab_pk_items").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (s *orderLabService) GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderLabPk, int64, error) {
	var orders []OrderLabPk
	var totalRow int64

	query := s.database.Table("erm.order_lab_pk").Model(&OrderLabPk{})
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

func (s *orderLabService) GetListOrderLabPkItems(noOrderLab string, limit, offset, page int, search string) ([]OrderLabPkItems, int64, error) {
	var orders []OrderLabPkItems
	var totalRow int64

	query := s.database.Table("erm.order_lab_pk_items").Model(&OrderLabPk{})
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
