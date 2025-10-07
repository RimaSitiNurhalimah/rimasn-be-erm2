package order_mcu

import (
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderMCUService interface {
	GetListOrderMCU(limit, offset, page int, search string, nomorOrder string, noRegistrasi string, statusOrder string, caraBayar string) ([]OrderMCU, int64, error)
	GetOrderMCUByNomorOrder(nomorOrder string) (*OrderMCUWithItems, error)
	GetOrderMCUByNoRegistrasi(noRegistrasi string) (*OrderMCUListWithItems, error)
	GetListOrderMCUItems(limit, offset, page int, search string, nomorOrder string, tipeItem string) ([]OrderMCUItem, int64, error)
	GetOrderMCUItemsByNomorOrder(nomorOrder string) ([]OrderMCUItem, error)
	GetOrderMCUItemByID(id string) (*OrderMCUItem, error)
	UpdateOrderMCUItem(input *OrderMCUItemUpdate) (*OrderMCUItem, error)
	UpdateOrderMCUItemKirimKeTujuan(id string, input *OrderMCUItemUpdate) (*OrderMCUItem, error)
}

type orderMCUService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderMCUService(db *gorm.DB, nc *nats.Conn) OrderMCUService {
	return &orderMCUService{
		database: db,
		nc:       nc,
	}
}

func (service *orderMCUService) GetListOrderMCU(limit, offset, page int, search string, nomorOrder string, noRegistrasi string, statusOrder string, caraBayar string) ([]OrderMCU, int64, error) {
	var orderMCUList []OrderMCU
	var totalRow int64

	query := service.database.Model(&OrderMCU{}).Session(&gorm.Session{NewDB: true})

	if nomorOrder != "" {
		query = query.Where("nomor_order = ?", nomorOrder)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if caraBayar != "" {
		query = query.Where("cara_bayar = ?", caraBayar)
	}

	query.Count(&totalRow)

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(nomor_order) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	var startIndex int
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	err := query.Limit(int(limit)).Offset(int(startIndex)).Find(&orderMCUList).Error
	if err != nil {
		return nil, 0, err
	}

	return orderMCUList, totalRow, nil
}

func (s *orderMCUService) GetOrderMCUByNomorOrder(nomorOrder string) (*OrderMCUWithItems, error) {
	var orderMCU OrderMCU
	var orderMCUItems []OrderMCUItem

	if nomorOrder == "" {
		return nil, fmt.Errorf("nomor_order tidak boleh kosong")
	}

	query := s.database.Model(&OrderMCU{}).Session(&gorm.Session{NewDB: true})
	err := query.Where("nomor_order = ?", nomorOrder).First(&orderMCU).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("nomor order '%s' tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mengambil data order MCU: %v", err)
	}

	queryItems := s.database.Model(&OrderMCUItem{}).Session(&gorm.Session{NewDB: true})
	err = queryItems.Where("nomor_order = ?", nomorOrder).Find(&orderMCUItems).Error
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data items order MCU: %v", err)
	}

	result := &OrderMCUWithItems{
		OrderMCU:          orderMCU,
		ListOrderMCUItems: orderMCUItems,
	}

	return result, nil
}

func (s *orderMCUService) GetOrderMCUByNoRegistrasi(noRegistrasi string) (*OrderMCUListWithItems, error) {
	var orderMCUList []OrderMCU

	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	query := s.database.Model(&OrderMCU{}).Session(&gorm.Session{NewDB: true})
	err := query.Where("no_registrasi = ?", noRegistrasi).Find(&orderMCUList).Error

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data order MCU berdasarkan no registrasi: %v", err)
	}

	if len(orderMCUList) == 0 {
		return nil, fmt.Errorf("tidak ada order MCU ditemukan untuk no registrasi '%s'", noRegistrasi)
	}

	var result []OrderMCUWithItems
	for _, orderMCU := range orderMCUList {
		var orderMCUItems []OrderMCUItem
		queryItems := s.database.Model(&OrderMCUItem{}).Session(&gorm.Session{NewDB: true})
		err = queryItems.Where("nomor_order = ?", orderMCU.NomorOrder).Find(&orderMCUItems).Error
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil data items untuk order '%s': %v", orderMCU.NomorOrder, err)
		}

		result = append(result, OrderMCUWithItems{
			OrderMCU:          orderMCU,
			ListOrderMCUItems: orderMCUItems,
		})
	}

	return &OrderMCUListWithItems{OrderMCUList: result}, nil
}

func (service *orderMCUService) GetListOrderMCUItems(limit, offset, page int, search string, nomorOrder string, tipeItem string) ([]OrderMCUItem, int64, error) {
	var orderMCUItemsList []OrderMCUItem
	var totalRow int64

	query := service.database.Model(&OrderMCUItem{}).Session(&gorm.Session{NewDB: true})

	if nomorOrder != "" {
		query = query.Where("nomor_order = ?", nomorOrder)
	}

	if tipeItem != "" {
		query = query.Where("tipe_item = ?", tipeItem)
	}

	query.Count(&totalRow)

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(nama_item) LIKE ? OR LOWER(tipe_item) LIKE ?",
			searchQuery, searchQuery,
		)
	}

	var startIndex int
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	err := query.Limit(int(limit)).Offset(int(startIndex)).Find(&orderMCUItemsList).Error
	if err != nil {
		return nil, 0, err
	}

	return orderMCUItemsList, totalRow, nil
}

func (s *orderMCUService) GetOrderMCUItemsByNomorOrder(nomorOrder string) ([]OrderMCUItem, error) {
	var orderMCUItemsList []OrderMCUItem

	if nomorOrder == "" {
		return nil, fmt.Errorf("nomor_order tidak boleh kosong")
	}

	query := s.database.Model(&OrderMCUItem{}).Session(&gorm.Session{NewDB: true})
	err := query.Where("nomor_order = ?", nomorOrder).Find(&orderMCUItemsList).Error

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data items order MCU: %v", err)
	}

	if len(orderMCUItemsList) == 0 {
		return nil, fmt.Errorf("tidak ada items ditemukan untuk nomor order '%s'", nomorOrder)
	}

	return orderMCUItemsList, nil
}

func (s *orderMCUService) GetOrderMCUItemByID(id string) (*OrderMCUItem, error) {
	var orderMCUItem OrderMCUItem

	if id == "" {
		return nil, fmt.Errorf("id tidak boleh kosong")
	}

	query := s.database.Model(&OrderMCUItem{}).Session(&gorm.Session{NewDB: true})
	err := query.Where("id = ?", id).First(&orderMCUItem).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("order MCU item dengan id '%s' tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data order MCU item: %v", err)
	}

	return &orderMCUItem, nil
}

func (s *orderMCUService) UpdateOrderMCUItem(input *OrderMCUItemUpdate) (*OrderMCUItem, error) {
	var existingOrderMCUItem OrderMCUItem
	dbSession := s.database.Session(&gorm.Session{NewDB: true})
	tx := dbSession.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %v", tx.Error)
	}

	err := tx.Model(&OrderMCUItem{}).Where("id = ?", input.ID).First(&existingOrderMCUItem).Error
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal mengambil data items order MCU: %v", err)
	}

	existingOrderMCUItem.HasilPemeriksaan = input.HasilPemeriksaan

	err = tx.Save(&existingOrderMCUItem).Error
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan data items order MCU: %v", err)
	}

	return &existingOrderMCUItem, tx.Commit().Error
}

func (s *orderMCUService) UpdateOrderMCUItemKirimKeTujuan(id string, input *OrderMCUItemUpdate) (*OrderMCUItem, error) {
	var existingOrderMCUItem OrderMCUItem
	dbSession := s.database.Session(&gorm.Session{NewDB: true})
	tx := dbSession.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %v", tx.Error)
	}

	err := tx.Model(&OrderMCUItem{}).Where("id = ?", id).First(&existingOrderMCUItem).Error
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal mengambil data items order MCU: %v", err)
	}

	existingOrderMCUItem.KirimKeTujuan = time.Now().Format("2006-01-02 15:04:05")

	err = tx.Save(&existingOrderMCUItem).Error
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan data items order MCU: %v", err)
	}

	return &existingOrderMCUItem, tx.Commit().Error
}
