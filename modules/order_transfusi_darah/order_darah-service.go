package billingdarah

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderTransfusiDarahService interface {
	CreateOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarahCreate) (*OrderJasaTransfusiDarah, error)
	CreateOrderTransfusiDarah(input *OrderTransfusiDarahCreate) (*OrderTransfusiDarah, error)
	UpdateOrderTransfusiDarah(input *OrderTransfusiDarah) (*OrderTransfusiDarah, error)
	UpdateOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarahUpdate) (*OrderJasaTransfusiDarah, error)
	DeleteOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarah) (*OrderJasaTransfusiDarah, error)
	GetOrderJasaTransfusiDarahByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderJasaTransfusiDarah, int64, error)
	GetListOrderTransfusiDarahJasa(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderTransfusiDarahWithJasaResponse, int64, error)
	GetListOrderTransfusiDarahJasaStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderTransfusiDarahWithJasaResponse, int64, error)
	SendOrderTransfusiDarah(nomorOrder string) error
	SendBillingTransfusiDarah(nomorOrder string) error
	CreateOrderTransfusiDarahBilling(input *OrderTransfusiDarahCreate) (*OrderTransfusiDarah, error)
	CreateOrderTransfusiDarahBillingJasa(input *OrderJasaTransfusiDarahCreate) (*OrderJasaTransfusiDarah, error)
	CreateOrderItemsTransfusiDarah(input *OrderItemsTransfusiDarahCreate) (*OrderItemsTransfusiDarah, error)
	UpdateOrderItemsTransfusiDarah(input *OrderItemsTransfusiDarahUpdate) (*OrderItemsTransfusiDarah, error)
	DeleteOrderItemsTransfusiDarah(id string) error
	DeleteOrderTransfusiDarah(nomorOrder string) error
	GetOrderItemsTransfusiDarahByNomorOrder(nomorOrder string) ([]OrderItemsTransfusiDarah, error)
}

type orderTransfusiDarahService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewOrderTransfusiDarahService(db *gorm.DB, nc *nats.Conn) OrderTransfusiDarahService {
	return &orderTransfusiDarahService{
		db: db,
		nc: nc,
	}
}

func (s *orderTransfusiDarahService) CreateOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarahCreate) (*OrderJasaTransfusiDarah, error) {
	maxRetries := 4
	// if input.CaraBayar == "" {
	// 	return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	// }
	if input.KodeTindakan == "" {
		return nil, fmt.Errorf("kode tindakan tidak boleh kosong")
	}
	if input.NamaTindakan == "" {
		return nil, fmt.Errorf("nama tindakan tidak boleh kosong")
	}

	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		orderID := now.Format("20060102150405")

		orderJasaTransfusiDarah := OrderJasaTransfusiDarah{
			ID:           orderID,
			NomorOrder:   input.NomorOrder,
			KodeTindakan: input.KodeTindakan,
			NamaTindakan: input.NamaTindakan,
			Harga:        input.Harga,
			JumlahTd:     input.JumlahTd,
			CaraBayar:    input.CaraBayar,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		err := s.db.Create(&orderJasaTransfusiDarah).Error
		if err == nil {
			return &orderJasaTransfusiDarah, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	orderID := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderJasaTransfusiDarah := OrderJasaTransfusiDarah{
		ID:           orderID,
		NomorOrder:   input.NomorOrder,
		KodeTindakan: input.KodeTindakan,
		NamaTindakan: input.NamaTindakan,
		Harga:        input.Harga,
		JumlahTd:     input.JumlahTd,
		CaraBayar:    input.CaraBayar,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.db.Create(&orderJasaTransfusiDarah).Error; err != nil {
		return nil, err
	}

	return &orderJasaTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) CreateOrderTransfusiDarah(input *OrderTransfusiDarahCreate) (*OrderTransfusiDarah, error) {
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderTransfusiDarah := OrderTransfusiDarah{
			NomorOrder:         nomorOrder,
			NoRegistrasi:       input.NoRegistrasi,
			NoRm:               input.NoRm,
			NamaPasien:         input.NamaPasien,
			KdInstalasi:        input.KdInstalasi,
			NamaInstalasi:      input.NamaInstalasi,
			KdUnitlayanan:      input.KdUnitlayanan,
			NamaUnitlayanan:    input.NamaUnitlayanan,
			TipePetugasMedis:   input.TipePetugasMedis,
			KdPetugasMedis:     input.KdPetugasMedis,
			NamaPetugasMedis:   input.NamaPetugasMedis,
			KDGedung:           input.KDGedung,
			Gedung:             input.Gedung,
			KDRuangan:          input.KDRuangan,
			Ruangan:            input.Ruangan,
			KDKamar:            input.KDKamar,
			Kamar:              input.Kamar,
			KDBed:              input.KDBed,
			Bed:                input.Bed,
			CaraBayar:          input.CaraBayar,
			TanggalOrder:       input.TanggalOrder,
			WaktuOrder:         input.WaktuOrder,
			TanggalPelaksanaan: input.TanggalPelaksanaan,
			WaktuPelaksanaan:   input.WaktuPelaksanaan,
			TanggalPengambilan: input.TanggalPengambilan,
			WaktuPengambilan:   input.WaktuPengambilan,
			TanggalRegistrasi:  input.TanggalRegistrasi,
			StandarPelayanan:   input.StandarPelayanan,
			Kelas:              input.Kelas,
			TanggalLahir:       input.TanggalLahir,
			JenisKelamin:       input.JenisKelamin,
			StatusOrder:        "draft",
			KirimKeTd:          now.Format("2006-01-02 15:04:05"),
			NoAntrian:          input.NoAntrian,
			CreatedAt:          now,
			UpdatedAt:          now,
		}

		err := s.db.Create(&orderTransfusiDarah).Error
		if err == nil {
			return &orderTransfusiDarah, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderTransfusiDarah := OrderTransfusiDarah{
		NomorOrder:         nomorOrder,
		NoRegistrasi:       input.NoRegistrasi,
		NoRm:               input.NoRm,
		NamaPasien:         input.NamaPasien,
		KdInstalasi:        input.KdInstalasi,
		NamaInstalasi:      input.NamaInstalasi,
		KdUnitlayanan:      input.KdUnitlayanan,
		NamaUnitlayanan:    input.NamaUnitlayanan,
		TipePetugasMedis:   input.TipePetugasMedis,
		KdPetugasMedis:     input.KdPetugasMedis,
		NamaPetugasMedis:   input.NamaPetugasMedis,
		KDGedung:           input.KDGedung,
		Gedung:             input.Gedung,
		KDRuangan:          input.KDRuangan,
		Ruangan:            input.Ruangan,
		KDKamar:            input.KDKamar,
		Kamar:              input.Kamar,
		KDBed:              input.KDBed,
		Bed:                input.Bed,
		CaraBayar:          input.CaraBayar,
		TanggalOrder:       input.TanggalOrder,
		WaktuOrder:         input.WaktuOrder,
		TanggalPelaksanaan: input.TanggalPelaksanaan,
		WaktuPelaksanaan:   input.WaktuPelaksanaan,
		TanggalPengambilan: input.TanggalPengambilan,
		WaktuPengambilan:   input.WaktuPengambilan,
		StatusOrder:        "draft",
		KirimKeTd:          input.TanggalOrder,
		NoAntrian:          input.NoAntrian,
		CreatedAt:          now,
		TanggalRegistrasi:  input.TanggalRegistrasi,
		StandarPelayanan:   input.StandarPelayanan,
		Kelas:              input.Kelas,
		TanggalLahir:       input.TanggalLahir,
		JenisKelamin:       input.JenisKelamin,
		UpdatedAt:          now,
	}

	if err := s.db.Create(&orderTransfusiDarah).Error; err != nil {
		return nil, err
	}

	return &orderTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) UpdateOrderTransfusiDarah(input *OrderTransfusiDarah) (*OrderTransfusiDarah, error) {
	var orderTransfusiDarah OrderTransfusiDarah

	if err := s.db.Table("erm.order_transfusi_darah").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderTransfusiDarah.NoRegistrasi = input.NoRegistrasi
	orderTransfusiDarah.NamaPasien = input.NamaPasien
	orderTransfusiDarah.CaraBayar = input.CaraBayar
	orderTransfusiDarah.KdInstalasi = input.KdInstalasi
	orderTransfusiDarah.NamaInstalasi = input.NamaInstalasi
	orderTransfusiDarah.KdUnitlayanan = input.KdUnitlayanan
	orderTransfusiDarah.NamaUnitlayanan = input.NamaUnitlayanan
	orderTransfusiDarah.TipePetugasMedis = input.TipePetugasMedis
	orderTransfusiDarah.KdPetugasMedis = input.KdPetugasMedis
	orderTransfusiDarah.NamaPetugasMedis = input.NamaPetugasMedis
	orderTransfusiDarah.KDGedung = input.KDGedung
	orderTransfusiDarah.Gedung = input.Gedung
	orderTransfusiDarah.KDRuangan = input.KDRuangan
	orderTransfusiDarah.Ruangan = input.Ruangan
	orderTransfusiDarah.KDKamar = input.KDKamar
	orderTransfusiDarah.Kamar = input.Kamar
	orderTransfusiDarah.KDBed = input.KDBed
	orderTransfusiDarah.Bed = input.Bed
	orderTransfusiDarah.UpdatedAt = time.Now()

	if err := s.db.Save(&orderTransfusiDarah).Error; err != nil {
		return nil, err
	}

	return &orderTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) UpdateOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarahUpdate) (*OrderJasaTransfusiDarah, error) {
	var orderJasaTransfusiDarah OrderJasaTransfusiDarah

	if err := s.db.Table("erm.order_jasa_transfusi_darah").
		Where("id = ?", input.ID).
		First(&orderJasaTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// if input.CaraBayar == "" {
	// 	return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	// }

	orderJasaTransfusiDarah.NomorOrder = input.NomorOrder
	orderJasaTransfusiDarah.KodeTindakan = input.KodeTindakan
	orderJasaTransfusiDarah.NamaTindakan = input.NamaTindakan
	orderJasaTransfusiDarah.Harga = input.Harga
	orderJasaTransfusiDarah.JumlahTd = input.JumlahTd
	orderJasaTransfusiDarah.CaraBayar = input.CaraBayar
	orderJasaTransfusiDarah.UpdatedAt = time.Now()

	if err := s.db.Save(&orderJasaTransfusiDarah).Error; err != nil {
		return nil, err
	}

	return &orderJasaTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) DeleteOrderJasaTransfusiDarah(input *OrderJasaTransfusiDarah) (*OrderJasaTransfusiDarah, error) {
	var orderJasaTransfusiDarah OrderJasaTransfusiDarah

	if err := s.db.Table("erm.order_jasa_transfusi_darah").
		Where("id = ?", input.ID).
		First(&orderJasaTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mencari data: %v", err)
	}

	if err := s.db.Table("erm.order_jasa_transfusi_darah").
		Where("id = ?", input.ID).
		Delete(nil).Error; err != nil {
		return nil, fmt.Errorf("gagal menghapus data: %v", err)
	}

	return &orderJasaTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) GetOrderJasaTransfusiDarahByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderJasaTransfusiDarah, int64, error) {
	var orders []OrderJasaTransfusiDarah
	var totalRow int64

	query := s.db.Table("erm.order_jasa_transfusi_darah").Model(&OrderJasaTransfusiDarah{})
	query = query.Where("nomor_order = ?", nomorOrder)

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

func (s *orderTransfusiDarahService) GetListOrderTransfusiDarahJasa(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderTransfusiDarahWithJasaResponse, int64, error) {
	var orders []OrderTransfusiDarah
	var totalRow int64
	var result []OrderTransfusiDarahWithJasaResponse

	query := s.db.Table("erm.order_transfusi_darah").Model(&OrderTransfusiDarah{})

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if noRm != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ? AND status_order = ?", noRm, noReg, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if search != "" {
		query = query.Where("nomor_order ILIKE ?", "%"+search+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	for _, order := range orders {
		var jasaList []OrderJasaTransfusiDarah
		if err := s.db.Table("erm.order_jasa_transfusi_darah").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&jasaList).Error; err != nil {
			return nil, 0, err
		}

		orderWithJasa := OrderTransfusiDarahWithJasaResponse{
			OrderTransfusiDarah:     order,
			OrderJasaTransfusiDarah: jasaList,
		}
		result = append(result, orderWithJasa)
	}

	return result, totalRow, nil
}

func (s *orderTransfusiDarahService) GetListOrderTransfusiDarahJasaStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderTransfusiDarahWithJasaResponse, int64, error) {
	var orders []OrderTransfusiDarah
	var totalRow int64
	var result []OrderTransfusiDarahWithJasaResponse

	query := s.db.Table("erm.order_transfusi_darah").Model(&OrderTransfusiDarah{})

	if noRm != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noReg)
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if search != "" {
		query = query.Where("nomor_order ILIKE ?", "%"+search+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	for _, order := range orders {
		var jasaList []OrderJasaTransfusiDarah
		if err := s.db.Table("erm.order_jasa_transfusi_darah").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&jasaList).Error; err != nil {
			return nil, 0, err
		}

		orderWithJasa := OrderTransfusiDarahWithJasaResponse{
			OrderTransfusiDarah:     order,
			OrderJasaTransfusiDarah: jasaList,
		}
		result = append(result, orderWithJasa)
	}

	return result, totalRow, nil
}

func (s *orderTransfusiDarahService) SendOrderTransfusiDarah(nomorOrder string) error {
	var orderTransfusiDarah OrderTransfusiDarah
	var listOrderJasaTransfusiDarah []OrderJasaTransfusiDarah

	if err := s.db.Table("erm.order_transfusi_darah").Where("nomor_order = ?", nomorOrder).First(&orderTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	var listOrderItemsTransfusiDarah []OrderItemsTransfusiDarah
	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Find(&listOrderItemsTransfusiDarah).Error; err != nil {
		return fmt.Errorf("gagal mencari data items transfusi: %v", err)
	}

	query := s.db.Table("erm.order_jasa_transfusi_darah").Model(&OrderJasaTransfusiDarah{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err := query.Find(&listOrderJasaTransfusiDarah).Error; err != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := PayloadOrderTransfusiDarah{
		OrderTransfusiDarah:      orderTransfusiDarah,
		OrderJasaTransfusiDarah:  listOrderJasaTransfusiDarah,
		OrderItemsTransfusiDarah: listOrderItemsTransfusiDarah,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.transfusi.darah"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_transfusi_darah
		  SET status_order = 'dikirim',
			  kirim_ke_td = ? 
		  WHERE nomor_order = ?`
	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.db.Exec(query2, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status kirim ke td: %v", err)
	}

	return nil
}

func (s *orderTransfusiDarahService) SendBillingTransfusiDarah(nomorOrder string) error {
	var orderTransfusiDarah OrderTransfusiDarah
	var listOrderJasaTransfusiDarah []OrderJasaTransfusiDarah

	if err := s.db.Table("erm.order_transfusi_darah").Where("nomor_order = ?", nomorOrder).First(&orderTransfusiDarah).Error; err != nil {
		return fmt.Errorf("order tidak ditemukan: %v", err)
	}

	if err := s.db.Table("erm.order_jasa_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Find(&listOrderJasaTransfusiDarah).Error; err != nil {
		return fmt.Errorf("gagal mencari data jasa transfusi: %v", err)
	}

	var listOrderItemsTransfusiDarah []OrderItemsTransfusiDarah
	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Find(&listOrderItemsTransfusiDarah).Error; err != nil {
		return fmt.Errorf("gagal mencari data items transfusi: %v", err)
	}

	now := time.Now()

	payload := PayloadOrderTransfusiDarah{
		OrderTransfusiDarah: OrderTransfusiDarah{
			NomorOrder:         orderTransfusiDarah.NomorOrder,
			NoRegistrasi:       orderTransfusiDarah.NoRegistrasi,
			NoRm:               orderTransfusiDarah.NoRm,
			NamaPasien:         orderTransfusiDarah.NamaPasien,
			KdInstalasi:        orderTransfusiDarah.KdInstalasi,
			NamaInstalasi:      orderTransfusiDarah.NamaInstalasi,
			KdUnitlayanan:      orderTransfusiDarah.KdUnitlayanan,
			NamaUnitlayanan:    orderTransfusiDarah.NamaUnitlayanan,
			TipePetugasMedis:   orderTransfusiDarah.TipePetugasMedis,
			KdPetugasMedis:     orderTransfusiDarah.KdPetugasMedis,
			NamaPetugasMedis:   orderTransfusiDarah.NamaPetugasMedis,
			KdPetugasTd:        orderTransfusiDarah.KdPetugasTd,
			NamaPetugasTd:      orderTransfusiDarah.NamaPetugasTd,
			TanggalOrder:       orderTransfusiDarah.TanggalOrder,
			WaktuOrder:         orderTransfusiDarah.WaktuOrder,
			CaraBayar:          orderTransfusiDarah.CaraBayar,
			TanggalPelaksanaan: orderTransfusiDarah.TanggalPelaksanaan,
			WaktuPelaksanaan:   orderTransfusiDarah.WaktuPelaksanaan,
			TanggalPengambilan: orderTransfusiDarah.TanggalPengambilan,
			WaktuPengambilan:   orderTransfusiDarah.WaktuPengambilan,
			KDGedung:           orderTransfusiDarah.KDGedung,
			Gedung:             orderTransfusiDarah.Gedung,
			KDRuangan:          orderTransfusiDarah.KDRuangan,
			Ruangan:            orderTransfusiDarah.Ruangan,
			KDKamar:            orderTransfusiDarah.KDKamar,
			Kamar:              orderTransfusiDarah.Kamar,
			KDBed:              orderTransfusiDarah.KDBed,
			Bed:                orderTransfusiDarah.Bed,
			Diterima:           orderTransfusiDarah.Diterima,
			Selesai:            orderTransfusiDarah.Selesai,
			StandarPelayanan:   orderTransfusiDarah.StandarPelayanan,
			Kelas:              orderTransfusiDarah.Kelas,
			TanggalLahir:       orderTransfusiDarah.TanggalLahir,
			JenisKelamin:       orderTransfusiDarah.JenisKelamin,
			StatusOrder:        "selesai",
			KirimKeTd:          orderTransfusiDarah.KirimKeTd,
			TanggalRegistrasi:  orderTransfusiDarah.TanggalRegistrasi,
		},
		OrderJasaTransfusiDarah:  listOrderJasaTransfusiDarah,
		OrderItemsTransfusiDarah: listOrderItemsTransfusiDarah,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.transfusi.darah"
	if _, err := s.nc.Request(topic, dataJson, 500*time.Millisecond); err != nil {
		return fmt.Errorf("gagal mengirim ke NATS: %v", err)
	}

	query := `UPDATE erm.order_transfusi_darah 
			  SET status_order = 'selesai', selesai = ? 
			  WHERE nomor_order = ?`

	if err := s.db.Exec(query, now.Format("02-01-2006 15:04:05"), nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status selesai: %v", err)
	}

	return nil
}

func (s *orderTransfusiDarahService) DeleteOrderTransfusiDarah(nomorOrder string) error {
	var orderTransfusiDarah OrderTransfusiDarah

	if err := s.db.Table("erm.order_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		First(&orderTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_jasa_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	return nil
}

func (s *orderTransfusiDarahService) CreateOrderTransfusiDarahBilling(input *OrderTransfusiDarahCreate) (*OrderTransfusiDarah, error) {
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderTransfusiDarah := OrderTransfusiDarah{
			NomorOrder:         nomorOrder,
			NoRegistrasi:       input.NoRegistrasi,
			NoRm:               input.NoRm,
			NamaPasien:         input.NamaPasien,
			KdInstalasi:        input.KdInstalasi,
			NamaInstalasi:      input.NamaInstalasi,
			KdUnitlayanan:      input.KdUnitlayanan,
			NamaUnitlayanan:    input.NamaUnitlayanan,
			TipePetugasMedis:   input.TipePetugasMedis,
			KdPetugasMedis:     input.KdPetugasMedis,
			NamaPetugasMedis:   input.NamaPetugasMedis,
			KdPetugasTd:        input.KdPetugasTd,
			NamaPetugasTd:      input.NamaPetugasTd,
			KDGedung:           input.KDGedung,
			Gedung:             input.Gedung,
			KDRuangan:          input.KDRuangan,
			Ruangan:            input.Ruangan,
			KDKamar:            input.KDKamar,
			Kamar:              input.Kamar,
			KDBed:              input.KDBed,
			Bed:                input.Bed,
			CaraBayar:          input.CaraBayar,
			TanggalOrder:       input.TanggalOrder,
			WaktuOrder:         input.WaktuOrder,
			TanggalPelaksanaan: input.TanggalPelaksanaan,
			WaktuPelaksanaan:   input.WaktuPelaksanaan,
			TanggalPengambilan: input.TanggalPengambilan,
			WaktuPengambilan:   input.WaktuPengambilan,
			Diterima:           input.WaktuPelaksanaan,
			Selesai:            input.WaktuPengambilan,
			StatusOrder:        "draft",
			KirimKeTd:          input.TanggalOrder,
			TanggalRegistrasi:  input.TanggalRegistrasi,
			StandarPelayanan:   input.StandarPelayanan,
			Kelas:              input.Kelas,
			TanggalLahir:       input.TanggalLahir,
			JenisKelamin:       input.JenisKelamin,
			CreatedAt:          now,
			UpdatedAt:          now,
		}

		err := s.db.Create(&orderTransfusiDarah).Error
		if err == nil {
			return &orderTransfusiDarah, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderTransfusiDarah := OrderTransfusiDarah{
		NomorOrder:         nomorOrder,
		NoRegistrasi:       input.NoRegistrasi,
		NoRm:               input.NoRm,
		NamaPasien:         input.NamaPasien,
		KdInstalasi:        input.KdInstalasi,
		NamaInstalasi:      input.NamaInstalasi,
		KdUnitlayanan:      input.KdUnitlayanan,
		NamaUnitlayanan:    input.NamaUnitlayanan,
		TipePetugasMedis:   input.TipePetugasMedis,
		KdPetugasMedis:     input.KdPetugasMedis,
		NamaPetugasMedis:   input.NamaPetugasMedis,
		KdPetugasTd:        input.KdPetugasTd,
		NamaPetugasTd:      input.NamaPetugasTd,
		KDGedung:           input.KDGedung,
		Gedung:             input.Gedung,
		KDRuangan:          input.KDRuangan,
		Ruangan:            input.Ruangan,
		KDKamar:            input.KDKamar,
		Kamar:              input.Kamar,
		KDBed:              input.KDBed,
		Bed:                input.Bed,
		CaraBayar:          input.CaraBayar,
		TanggalOrder:       input.TanggalOrder,
		WaktuOrder:         input.WaktuOrder,
		TanggalPelaksanaan: input.TanggalPelaksanaan,
		WaktuPelaksanaan:   input.WaktuPelaksanaan,
		TanggalPengambilan: input.TanggalPengambilan,
		WaktuPengambilan:   input.WaktuPengambilan,
		StatusOrder:        "draft",
		TanggalRegistrasi:  input.TanggalRegistrasi,
		Diterima:           input.WaktuPelaksanaan,
		Selesai:            input.WaktuPengambilan,
		KirimKeTd:          input.TanggalOrder,
		StandarPelayanan:   input.StandarPelayanan,
		Kelas:              input.Kelas,
		TanggalLahir:       input.TanggalLahir,
		JenisKelamin:       input.JenisKelamin,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.db.Create(&orderTransfusiDarah).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat order transfusi darah: %v", err)
	}

	return &orderTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) CreateOrderTransfusiDarahBillingJasa(input *OrderJasaTransfusiDarahCreate) (*OrderJasaTransfusiDarah, error) {
	maxRetries := 4
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		orderID := now.Format("20060102150405")

		orderJasaTransfusiDarah := OrderJasaTransfusiDarah{
			ID:               orderID,
			NomorOrder:       input.NomorOrder,
			KodeTindakan:     input.KodeTindakan,
			NamaTindakan:     input.NamaTindakan,
			Harga:            input.Harga,
			JumlahTd:         input.JumlahTd,
			JumlahTdDipenuhi: input.JumlahTdDipenuhi,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		err := s.db.Create(&orderJasaTransfusiDarah).Error
		if err == nil {
			return &orderJasaTransfusiDarah, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	orderID := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderJasaTransfusiDarah := OrderJasaTransfusiDarah{
		ID:           orderID,
		NomorOrder:   input.NomorOrder,
		KodeTindakan: input.KodeTindakan,
		NamaTindakan: input.NamaTindakan,
		Harga:        input.Harga,
		JumlahTd:     input.JumlahTd,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.db.Create(&orderJasaTransfusiDarah).Error; err != nil {
		return nil, err
	}

	return &orderJasaTransfusiDarah, nil
}

func (s *orderTransfusiDarahService) CreateOrderItemsTransfusiDarah(input *OrderItemsTransfusiDarahCreate) (*OrderItemsTransfusiDarah, error) {
	// Check if item already exists for this order
	var existingItem OrderItemsTransfusiDarah
	err := s.db.Table("erm.order_items_transfusi_darah").
		Where("nomor_order = ? AND id_item = ?", input.NomorOrder, input.IDItem).
		First(&existingItem).Error

	if err == nil {
		// Item exists, update quantity
		existingItem.JumlahTd += input.JumlahTd
		existingItem.UpdatedAt = time.Now()

		if err := s.db.Save(&existingItem).Error; err != nil {
			return nil, fmt.Errorf("gagal mengupdate jumlah item: %v", err)
		}

		return &existingItem, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Error other than not found
		return nil, fmt.Errorf("gagal mencari item: %v", err)
	}

	// Item doesn't exist, create new
	maxRetries := 4
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		orderID := now.Format("20060102150405")

		orderItemsTransfusiDarah := OrderItemsTransfusiDarah{
			ID:         orderID,
			NomorOrder: input.NomorOrder,
			IDItem:     input.IDItem,
			NamaItem:   input.NamaItem,
			JumlahTd:   input.JumlahTd,
			CreatedAt:  now,
			UpdatedAt:  now,
		}

		err := s.db.Create(&orderItemsTransfusiDarah).Error
		if err == nil {
			return &orderItemsTransfusiDarah, nil
		}

		time.Sleep(time.Second)
	}

	return nil, fmt.Errorf("gagal membuat order items transfusi darah")
}

func (s *orderTransfusiDarahService) UpdateOrderItemsTransfusiDarah(input *OrderItemsTransfusiDarahUpdate) (*OrderItemsTransfusiDarah, error) {
	var existingItem OrderItemsTransfusiDarah
	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("id = ?", input.ID).
		First(&existingItem).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("item dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mencari item: %v", err)
	}

	existingItem.NamaItem = input.NamaItem
	existingItem.JumlahTd = input.JumlahTd
	existingItem.UpdatedAt = time.Now()

	if err := s.db.Save(&existingItem).Error; err != nil {
		return nil, fmt.Errorf("gagal mengupdate item: %v", err)
	}

	return &existingItem, nil
}

func (s *orderTransfusiDarahService) DeleteOrderItemsTransfusiDarah(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var orderItemsTransfusiDarah OrderItemsTransfusiDarah
	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("id = ?", id).
		First(&orderItemsTransfusiDarah).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", id, err)
	}

	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", id, err)
	}

	return nil
}

func (s *orderTransfusiDarahService) GetOrderItemsTransfusiDarahByNomorOrder(nomorOrder string) ([]OrderItemsTransfusiDarah, error) {
	var orderItemsTransfusiDarah []OrderItemsTransfusiDarah
	if err := s.db.Table("erm.order_items_transfusi_darah").
		Where("nomor_order = ?", nomorOrder).
		Find(&orderItemsTransfusiDarah).Error; err != nil {
		return []OrderItemsTransfusiDarah{}, err
	}

	return orderItemsTransfusiDarah, nil
}
