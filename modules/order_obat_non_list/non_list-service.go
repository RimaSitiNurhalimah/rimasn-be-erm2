package orderobatnonlist

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatNonListService interface {
	CreateOrderObatNonlist(input *OrderObatNonListCreate) (*OrderObatNonList, error)
	GetList(limit, offset, page int, search string) ([]OrderObatNonList, int64, error)
	Publish(ID string) error
	Delete(ID string) error
	Update(ID string, input *OrderObatNonListUpdate) (*OrderObatNonList, error)
	GetByNoRegistrasi(noRegistrasi string) ([]OrderObatNonList, error)
}

type orderObatNonListService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatNonListService(database *gorm.DB, nc *nats.Conn) OrderObatNonListService {
	return &orderObatNonListService{
		database: database,
		nc:       nc,
	}
}

func (s *orderObatNonListService) CreateOrderObatNonlist(input *OrderObatNonListCreate) (*OrderObatNonList, error) {
	now := time.Now()
	orderObat := OrderObatNonList{
		ID:            now.Format("20060102150405"),
		NoRegistrasi:  input.NoRegistrasi,
		NoRm:          input.NoRm,
		KodeObat:      input.KodeObat,
		NamaObat:      input.NamaObat,
		JumlahObat:    input.JumlahObat,
		Qty:           input.Qty,
		AturanPakai:   input.AturanPakai,
		CaraMinum:     input.CaraMinum,
		Catatan:       input.Catatan,
		FrekuensiX:    input.FrekuensiX,
		FrekuensiHari: input.FrekuensiHari,
		KdSatuanObat:  input.KdSatuanObat,
		SatuanObat:    input.SatuanObat,
		KdAturanPakai: input.KdAturanPakai,
		Draf:          now.Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_obat_non_list").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatNonListService) GetList(limit, offset, page int, search string) ([]OrderObatNonList, int64, error) {
	var orderObat []OrderObatNonList
	var totalRow int64

	baseQuery := s.database.Table("erm.order_obat_non_list").Model(&OrderObatNonList{})
	if err := baseQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	query1 := s.database.Table("erm.order_obat_non_list").Model(&OrderObatNonList{})
	if search != "" {
		query1 = query1.Where("nama_obat LIKE ? ", "%"+search+"%")
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query1.Limit(limit).Offset(offset).Find(&orderObat).Error; err != nil {
		return nil, 0, err
	}

	return orderObat, totalRow, nil
}

func (s *orderObatNonListService) Publish(ID string) error {
	var orderObat OrderObatNonList

	if err := s.database.Table("erm.order_obat_non_list").Where("id = ?", ID).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("id tidak ditemukan: %s", ID)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	log.Printf("=== MULAI PROSES PUBLISH ORDER ===")
	log.Printf("id  : %s", orderObat.ID)
	log.Printf("Nama Obat   : %s", orderObat.NamaObat)
	log.Printf("Kode Obat   : %d", orderObat.KodeObat)

	payload := map[string]interface{}{
		"id":              orderObat.ID,
		"no_registrasi":   orderObat.NoRegistrasi,
		"no_rm":           orderObat.NoRm,
		"nama_obat":       orderObat.NamaObat,
		"kode_obat":       orderObat.KodeObat,
		"jumlah_obat":     orderObat.JumlahObat,
		"qty":             orderObat.Qty,
		"aturan_pakai":    orderObat.AturanPakai,
		"cara_minum":      orderObat.CaraMinum,
		"frekuensi_x":     orderObat.FrekuensiX,
		"frekuensi_hari":  orderObat.FrekuensiHari,
		"kd_satuan_obat":  orderObat.KdSatuanObat,
		"satuan_obat":     orderObat.SatuanObat,
		"catatan":         orderObat.Catatan,
		"kd_aturan_pakai": orderObat.KdAturanPakai,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima-order-obat-non-list"
	log.Printf("Mencoba publish ke topic: %s dengan payload: %s", topic, string(dataJson))

	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query := `UPDATE erm.order_obat_non_list
          SET kirim_ke_farmasi = ? 
          WHERE id = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query, formattedTime, ID).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}

func (s *orderObatNonListService) Delete(ID string) error {
	var orderObat OrderObatNonList

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id = ?", ID).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (service *orderObatNonListService) Update(ID string, input *OrderObatNonListUpdate) (*OrderObatNonList, error) {
	var orderobat OrderObatNonList

	if err := service.database.Table("erm.order_obat_non_list").
		Where("id = ?", ID).
		First(&orderobat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", ID, err)
		}
		return nil, fmt.Errorf("gagal menemukan data: %w", err)
	}

	orderobat.KodeObat = input.KodeObat
	orderobat.NamaObat = input.NamaObat
	orderobat.JumlahObat = input.JumlahObat
	orderobat.Qty = input.Qty
	orderobat.AturanPakai = input.AturanPakai
	orderobat.CaraMinum = input.CaraMinum
	orderobat.Catatan = input.Catatan
	orderobat.FrekuensiX = input.FrekuensiX
	orderobat.FrekuensiHari = input.FrekuensiHari
	orderobat.KdSatuanObat = input.KdSatuanObat
	orderobat.SatuanObat = input.SatuanObat
	orderobat.KdAturanPakai = input.KdAturanPakai

	if err := service.database.Table("erm.order_obat_non_list").
		Where("id = ?", ID).
		Updates(&orderobat).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id %s: %w", ID, err)
	}

	return &orderobat, nil
}

func (s *orderObatNonListService) GetByNoRegistrasi(noRegistrasi string) ([]OrderObatNonList, error) {
    var orders []OrderObatNonList

    if err := s.database.Table("erm.order_obat_non_list").
        Where("no_registrasi = ?", noRegistrasi).
        Find(&orders).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fmt.Errorf("data dengan no_registrasi %s tidak ditemukan", noRegistrasi)
        }
        return nil, fmt.Errorf("gagal mengambil data dari database: %v", err)
    }

    return orders, nil
}
