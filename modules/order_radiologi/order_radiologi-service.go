package order_radiologi

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderRadiologiService interface {
	CreateOrderRadiologi(input *OrderRadiologiCreate) (*OrderRadiologi, error)
	GetListOrderRadiologi(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderRadiologi, int64, error)
	UpdateOrder(input *OrderRadiologiUpdate) (*OrderRadiologi, error)
	GetListOrderRadiologiItems(noOrder string, limit, offset, page int, search string) ([]OrderRadiologiItems, int64, error)
	CreateOrderRadiologiItems(input *OrderRadiologiItemsCreate) (*OrderRadiologiItems, error)
	DeleteOrderRadiologiItems(id string) error
	PublishOrder(nomorOrder string) error
}

type orderRadiologiService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderRadiologiService(database *gorm.DB, nc *nats.Conn) OrderRadiologiService {
	return &orderRadiologiService{
		database: database,
		nc:       nc,
	}
}

func (s *orderRadiologiService) CreateOrderRadiologi(input *OrderRadiologiCreate) (*OrderRadiologi, error) {

	now := time.Now()
	orderRadiologi := OrderRadiologi{
		NomorOrder:            now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		NamaPasien:            input.NamaPasien,
		CaraBayar:             input.CaraBayar,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitPelayanan:       input.KdUnitPelayanan,
		NamaUnitPelayanan:     input.NamaUnitPelayanan,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Diagnosa:              input.Diagnosa,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
		KDGedung:              input.KDGedung,
		Gedung:                input.Gedung,
		KDRuangan:             input.KDRuangan,
		Ruangan:               input.Ruangan,
		KDKamar:               input.KDKamar,
		Kamar:                 input.Kamar,
		KDKategoriKamar:       input.KDKategoriKamar,
		KategoriKamar:         input.KategoriKamar,
		KDBed:                 input.KDBed,
		Bed:                   input.Bed,
		WaktuOrder:            now.Format("12:29:01"),
		Draf:                  now.Format("02-01-2006 12:29:01"),
		TanggalOrder:          now.Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_radiologi").Create(&orderRadiologi).Error; err != nil {
		return nil, err
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) GetListOrderRadiologi(noReg string, limit, offset, page int, search string, statusOrder string) ([]OrderRadiologi, int64, error) {
	var orders []OrderRadiologi
	var totalRow int64

	query := s.database.Table("erm.order_radiologi").Model(&OrderRadiologi{})
	query = query.Where("no_registrasi = ?", noReg)

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if search != "" {
		query = query.Where("nomor_order LIKE ?", "%"+search+"%")
	}

	query = query.Order("tanggal_rencana_periksa ASC")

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

func (s *orderRadiologiService) UpdateOrder(input *OrderRadiologiUpdate) (*OrderRadiologi, error) {
	var orderRadiologi OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderRadiologi.Diagnosa = input.Diagnosa
	orderRadiologi.RencanaPeriksa = input.RencanaPeriksa
	orderRadiologi.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderRadiologi.StatusPemeriksaan = input.StatusPemeriksaan
	orderRadiologi.StandarPelayanan = input.StandarPelayanan
	orderRadiologi.Kelas = input.Kelas

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderRadiologi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) GetListOrderRadiologiItems(noOrder string, limit, offset, page int, search string) ([]OrderRadiologiItems, int64, error) {
	var order_radiologi []OrderRadiologiItems
	var totalRow int64

	query := s.database.Table("erm.order_radiologi_items").Model(&OrderRadiologiItems{})
	query = query.Where("nomor_order = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&order_radiologi).Error; err != nil {
		return nil, 0, err
	}

	return order_radiologi, totalRow, nil
}

func (s *orderRadiologiService) CreateOrderRadiologiItems(input *OrderRadiologiItemsCreate) (*OrderRadiologiItems, error) {

	now := time.Now()
	orderRadiologiItems := OrderRadiologiItems{
		ID:           now.Format("20060102150405"),
		NomorOrder:   input.NomorOrder,
		IDItem:       input.IDItem,
		NamaItem:     input.NamaItem,
		KategoriItem: input.KategoriItem,
	}

	if err := s.database.Table("erm.order_radiologi_items").Create(&orderRadiologiItems).Error; err != nil {
		return nil, err
	}

	return &orderRadiologiItems, nil
}

func (s *orderRadiologiService) DeleteOrderRadiologiItems(id string) error {
	var orderRadiologiItems OrderRadiologiItems

	if err := s.database.Table("erm.order_radiologi_items").
		Where("id = ?", id).First(&orderRadiologiItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", id, err)
	}

	if err := s.database.Table("erm.order_radiologi_items").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", id, err)
	}

	return nil
}

func (s *orderRadiologiService) PublishOrder(nomorOrder string) error {

	var orderRadiologi OrderRadiologi
	var orderRadiologiItems []OrderRadiologiItems

	if err := s.database.Table("erm.order_radiologi").Where("nomor_order = ?", nomorOrder).First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_radiologi_items").Model(&OrderRadiologiItems{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err2 := query.Find(&orderRadiologiItems).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	payload := PayloadTindakanOrderRadiologi{
		OrderRadiologi: OrderRadiologi{
			NomorOrder:            orderRadiologi.NomorOrder,
			NoRegistrasi:          orderRadiologi.NoRegistrasi,
			NamaPasien:            orderRadiologi.NamaPasien,
			CaraBayar:             orderRadiologi.CaraBayar,
			KdInstalasi:           orderRadiologi.KdInstalasi,
			NamaInstalasi:         orderRadiologi.NamaInstalasi,
			KdUnitPelayanan:       orderRadiologi.KdUnitPelayanan,
			NamaUnitPelayanan:     orderRadiologi.NamaUnitPelayanan,
			TipePetugasMedis:      orderRadiologi.TipePetugasMedis,
			KdDokter:              orderRadiologi.KdDokter,
			NamaDokter:            orderRadiologi.NamaDokter,
			RencanaPeriksa:        orderRadiologi.RencanaPeriksa,
			TanggalRencanaPeriksa: orderRadiologi.TanggalRencanaPeriksa,
			StatusPemeriksaan:     orderRadiologi.StatusPemeriksaan,
			Diagnosa:              orderRadiologi.Diagnosa,
			TanggalOrder:          orderRadiologi.TanggalOrder,
			StandarPelayanan:      orderRadiologi.StandarPelayanan,
			Kelas:                 orderRadiologi.Kelas,
			WaktuOrder:            orderRadiologi.WaktuOrder,
			KDGedung:              orderRadiologi.KDGedung,
			Gedung:                orderRadiologi.Gedung,
			KDRuangan:             orderRadiologi.KDRuangan,
			Ruangan:               orderRadiologi.Ruangan,
			KDKategoriKamar:       orderRadiologi.KDKategoriKamar,
			KategoriKamar:         orderRadiologi.KategoriKamar,
			KDKamar:               orderRadiologi.KDKamar,
			Kamar:                 orderRadiologi.Kamar,
			KDBed:                 orderRadiologi.KDBed,
			Bed:                   orderRadiologi.Bed,
		},
		ListOrderRadiologiItems: orderRadiologiItems,
	}

	dataJson, err_mars := json.Marshal(payload)
	if err_mars != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err_mars)
	}

	topic := "terima.order.radiologi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_radiologi
          SET kirim_ke_radiologi = ?
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}
