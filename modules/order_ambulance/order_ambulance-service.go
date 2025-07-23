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
	GetOrderByNomorOrder(nomorOrder string) (*OrderAmbulance, error)
	UpdateOrder(input *OrderAmbulanceUpdate) (*OrderAmbulance, error)
	PublishOrder(nomorOrder string) error
	PublishOrderWithItems(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
	// Item functions
	CreateOrderAmbulanceItem(input *OrderAmbulanceItemsCreate) (*OrderAmbulanceItems, error)
	GetListOrderAmbulanceItem(nomorOrder string, limit, offset, page int, search string) ([]OrderAmbulanceItems, int64, error)
	GetOrderAmbulanceItemByID(id string) (*OrderAmbulanceItems, error)
	UpdateOrderAmbulanceItem(input *OrderAmbulanceItemsUpdate) (*OrderAmbulanceItems, error)
	DeleteOrderAmbulanceItem(id string) error

	// petugas ambulance
	CreatePetugasAmbulance(input *PetugasMedisAmbulance) (*PetugasMedisAmbulance, error)
	GetListPetugasAmbulance(nomorOrder string, limit, offset, page int, search string) ([]PetugasMedisAmbulance, int64, error)
	GetPetugasAmbulanceByID(id string) (*PetugasMedisAmbulance, error)
	UpdatePetugasAmbulance(input *PetugasMedisAmbulance) (*PetugasMedisAmbulance, error)
	DeletePetugasAmbulance(id string) error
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
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if input.CaraBayar == "" {
		return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	}

	now := time.Now()
	orderAmbulance := OrderAmbulance{
		NomorOrder:        now.Format("20060102150405"),
		NamaPasien:        input.NamaPasien,
		KdPetugas:         input.KdPetugas,
		NamaPetugas:       input.NamaPetugas,
		NoRegistrasi:      input.NoRegistrasi,
		CaraBayar:         input.CaraBayar,
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		KdUnitPelayanan:   input.KdUnitPelayanan,
		NamaUnitPelayanan: input.NamaUnitPelayanan,
		Tanggal:           input.Tanggal,
		Jam:               input.Jam,
		Alamat:            input.Alamat,
		NoRm:              input.NoRm,
		Kelas:             input.Kelas,
		StandarPelayanan:  input.StandarPelayanan,
		TitikPenjemputan:  input.TitikPenjemputan,
		TipeMobil:         input.TipeMobil,
		JasaPendamping:    input.JasaPendamping,
		WaktuOrder:        now.Format("15:04:05"),
		Draf:              now.Format("02-01-2006 12:29:01"),
		TanggalOrder:      now.Format("02-01-2006"),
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

	if err := query.Limit(limit).Offset(offset).Order("nomor_order DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderAmbulanceService) GetOrderByNomorOrder(nomorOrder string) (*OrderAmbulance, error) {
	var orderAmbulance OrderAmbulance

	if err := s.database.Table("erm.order_ambulance").Where("nomor_order = ?", nomorOrder).First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}

	return &orderAmbulance, nil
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
	orderAmbulance.TitikPenjemputan = input.TitikPenjemputan
	orderAmbulance.TipeMobil = input.TipeMobil
	orderAmbulance.JasaPendamping = input.JasaPendamping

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
		KdPetugas:         orderAmbulance.KdPetugas,
		NamaPetugas:       orderAmbulance.NamaPetugas,
		TipeMobil:         orderAmbulance.TipeMobil,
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
		  , status_order = 'terkirim ke instalasi'
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status kirim_ke_Ambulance: %v", err)
	}

	return nil
}

func (s *orderAmbulanceService) PublishOrderWithItems(nomorOrder string) error {
	var orderAmbulance OrderAmbulance

	if err := s.database.Table("erm.order_ambulance").Where("nomor_order = ?", nomorOrder).First(&orderAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	// Get items for this order
	var orderAmbulanceItems []OrderAmbulanceItems
	if err := s.database.Table("erm.order_ambulance_items").
		Where("nomor_order = ?", nomorOrder).
		Find(&orderAmbulanceItems).Error; err != nil {
		return fmt.Errorf("gagal mencari data items ambulance: %v", err)
	}
	var petugasAmbulance []PetugasMedisAmbulance
	if err := s.database.Table("erm.petugas_medis_ambulance").
		Where("nomor_order = ?", nomorOrder).
		Find(&petugasAmbulance).Error; err != nil {
		return fmt.Errorf("gagal mencari data petugas ambulance: %v", err)
	}

	payload := PayloadOrderAmbulance{
		OrderAmbulance:        orderAmbulance,
		OrderAmbulanceItems:   orderAmbulanceItems,
		PetugasMedisAmbulance: petugasAmbulance,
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
          SET kirim_ke_Ambulance = ? , status_order = 'terkirim ke instalasi'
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

func (s *orderAmbulanceService) CreateOrderAmbulanceItem(input *OrderAmbulanceItemsCreate) (*OrderAmbulanceItems, error) {
	var existingItem OrderAmbulanceItems
	err := s.database.Table("erm.order_ambulance_items").
		Where("nomor_order = ? AND id_item = ?", input.NomorOrder, input.IDItem).
		First(&existingItem).Error

	if err == nil {
		return nil, fmt.Errorf("item dengan nomor order %s dan id item %d sudah ada", input.NomorOrder, input.IDItem)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("gagal mencari item: %v", err)
	}

	if input.IDItem == 0 {
		return nil, fmt.Errorf("id item tidak boleh 0")
	}

	if input.NamaItem == "" {
		return nil, fmt.Errorf("nama item tidak boleh kosong")
	}

	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	maxRetries := 4
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		orderID := now.Format("20060102150405")

		orderAmbulanceItem := OrderAmbulanceItems{
			ID:                      orderID,
			NomorOrder:              input.NomorOrder,
			IDItem:                  input.IDItem,
			NamaItem:                input.NamaItem,
			KategoriItem:            input.KategoriItem,
			IDItemDisesuaikan:       input.IDItemDisesuaikan,
			NamaItemDisesuaikan:     input.NamaItemDisesuaikan,
			KategoriItemDisesuaikan: input.KategoriItemDisesuaikan,
			CreatedAt:               now,
			UpdatedAt:               now,
		}

		err := s.database.Table("erm.order_ambulance_items").Create(&orderAmbulanceItem).Error
		if err == nil {
			return &orderAmbulanceItem, nil
		}

		time.Sleep(time.Second)
	}

	return nil, fmt.Errorf("gagal membuat order ambulance item")
}

func (s *orderAmbulanceService) GetListOrderAmbulanceItem(nomorOrder string, limit, offset, page int, search string) ([]OrderAmbulanceItems, int64, error) {
	var items []OrderAmbulanceItems
	var totalRow int64

	query := s.database.Table("erm.order_ambulance_items").Model(&OrderAmbulanceItems{})

	if nomorOrder != "" {
		query = query.Where("nomor_order = ?", nomorOrder)
	}

	if search != "" {
		query = query.Where("nama_item LIKE ? OR nama_item_disesuaikan LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Order("id DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, totalRow, nil
}

func (s *orderAmbulanceService) GetOrderAmbulanceItemByID(id string) (*OrderAmbulanceItems, error) {
	var item OrderAmbulanceItems

	if err := s.database.Table("erm.order_ambulance_items").
		Where("id = ?", id).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	return &item, nil
}

func (s *orderAmbulanceService) UpdateOrderAmbulanceItem(input *OrderAmbulanceItemsUpdate) (*OrderAmbulanceItems, error) {
	var item OrderAmbulanceItems

	if err := s.database.Table("erm.order_ambulance_items").
		Where("id = ?", input.ID).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	item.NomorOrder = input.NomorOrder
	item.IDItem = input.IDItem
	item.NamaItem = input.NamaItem
	item.KategoriItem = input.KategoriItem
	item.IDItemDisesuaikan = input.IDItemDisesuaikan
	item.NamaItemDisesuaikan = input.NamaItemDisesuaikan
	item.KategoriItemDisesuaikan = input.KategoriItemDisesuaikan
	item.UpdatedAt = time.Now()

	if err := s.database.Table("erm.order_ambulance_items").
		Where("id = ?", input.ID).
		Updates(&item).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id %s: %v", input.ID, err)
	}

	return &item, nil
}

func (s *orderAmbulanceService) DeleteOrderAmbulanceItem(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var item OrderAmbulanceItems
	if err := s.database.Table("erm.order_ambulance_items").Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	if err := s.database.Table("erm.order_ambulance_items").Where("id = ?", id).Delete(&OrderAmbulanceItems{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", id, err)
	}

	return nil
}

func (s *orderAmbulanceService) CreatePetugasAmbulance(input *PetugasMedisAmbulance) (*PetugasMedisAmbulance, error) {
	var existingPetugas PetugasMedisAmbulance
	err := s.database.Table("erm.petugas_medis_ambulance").
		Where("nomor_order = ? AND tipe_petugas_medis = ? AND kd_petugas_medis = ?", input.NomorOrder, input.TipePetugasMedis, input.KDPetugasMedis).
		First(&existingPetugas).Error

	if err == nil {
		return nil, fmt.Errorf("petugas medis dengan nomor order %s dan tipe %s sudah ada kd_petugas_medis %d", input.NomorOrder, input.TipePetugasMedis, input.KDPetugasMedis)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("gagal mencari petugas medis: %v", err)
	}

	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	if input.TipePetugasMedis == "" {
		return nil, fmt.Errorf("tipe petugas medis tidak boleh kosong")
	}

	if input.KDPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh 0")
	}

	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}

	now := time.Now().Format("20060102150405")

	petugasMedisAmbulance := PetugasMedisAmbulance{
		ID:               now,
		NomorOrder:       input.NomorOrder,
		TipePetugasMedis: input.TipePetugasMedis,
		KDPetugasMedis:   input.KDPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
	}

	if err := s.database.Table("erm.petugas_medis_ambulance").Create(&petugasMedisAmbulance).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat petugas medis ambulance: %v", err)
	}

	return &petugasMedisAmbulance, nil
}

func (s *orderAmbulanceService) GetListPetugasAmbulance(nomorOrder string, limit, offset, page int, search string) ([]PetugasMedisAmbulance, int64, error) {
	var petugasMedisAmbulance []PetugasMedisAmbulance
	var totalRow int64

	query := s.database.Table("erm.petugas_medis_ambulance").Model(&PetugasMedisAmbulance{})

	if nomorOrder != "" {
		query = query.Where("nomor_order = ?", nomorOrder)
	}

	if search != "" {
		query = query.Where("nama_petugas_medis LIKE ? OR tipe_petugas_medis LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mencari petugas medis ambulance: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Order("id DESC").Find(&petugasMedisAmbulance).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data petugas medis ambulance: %v", err)
	}

	return petugasMedisAmbulance, totalRow, nil
}

func (s *orderAmbulanceService) GetPetugasAmbulanceByID(id string) (*PetugasMedisAmbulance, error) {
	var petugasMedisAmbulance PetugasMedisAmbulance

	if err := s.database.Table("erm.petugas_medis_ambulance").Where("id = ?", id).First(&petugasMedisAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari petugas medis ambulance: %v", err)
	}

	return &petugasMedisAmbulance, nil
}

func (s *orderAmbulanceService) UpdatePetugasAmbulance(input *PetugasMedisAmbulance) (*PetugasMedisAmbulance, error) {
	var petugasMedisAmbulance PetugasMedisAmbulance

	if err := s.database.Table("erm.petugas_medis_ambulance").
		Where("id = ?", input.ID).
		First(&petugasMedisAmbulance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	petugasMedisAmbulance.NomorOrder = input.NomorOrder
	petugasMedisAmbulance.TipePetugasMedis = input.TipePetugasMedis
	petugasMedisAmbulance.KDPetugasMedis = input.KDPetugasMedis
	petugasMedisAmbulance.NamaPetugasMedis = input.NamaPetugasMedis

	if err := s.database.Table("erm.petugas_medis_ambulance").
		Where("id = ?", input.ID).
		Updates(&petugasMedisAmbulance).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id %s: %v", input.ID, err)
	}

	return &petugasMedisAmbulance, nil
}

func (s *orderAmbulanceService) DeletePetugasAmbulance(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	if err := s.database.Table("erm.petugas_medis_ambulance").Where("id = ?", id).Delete(&PetugasMedisAmbulance{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus petugas medis ambulance: %v", err)
	}

	return nil
}
