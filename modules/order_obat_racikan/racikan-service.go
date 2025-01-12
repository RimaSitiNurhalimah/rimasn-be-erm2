package orderobatracikan

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatRacikanService interface {
	CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error)
	GetList(limit, offset, page int, search string) ([]OrderObatRacikan, int64, error)
	Publish(ID string) error
	Update(ID string, input *OrderObatRacikanUpdate) (*OrderObatRacikan, error)
	Delete(ID string) error
	GetByNoRegistrasi(noRegistrasi string) ([]OrderObatRacikan, error)
}

type orderObatRacikanService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatRacikanService(database *gorm.DB, nc *nats.Conn) OrderObatRacikanService {
	return &orderObatRacikanService{
		database: database,
		nc:       nc,
	}
}

func (s *orderObatRacikanService) CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error) {

	tindakanLabJSON, err := json.Marshal(input.TindakanLab)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_lab ke JSON: %v", err)
	}
	now := time.Now()

	orderObat := OrderObatRacikan{
		ID:            now.Format("20060102150405"),
		NoRegistrasi:  input.NoRegistrasi,
		NoRm:          input.NoRm,
		Signa:         input.Signa,
		NamaRacikan:   input.NamaRacikan,
		Catatan:       input.Catatan,
		FrekuensiX:    input.FrekuensiX,
		FrekuensiHari: input.FrekuensiHari,
		KdSatuanObat:  input.KdSatuanObat,
		SatuanObat:    input.SatuanObat,
		Draf:          now.Format("02-01-2006 15:04:05"),
		TindakanLab:   tindakanLabJSON,
	}

	if err := s.database.Table("erm.order_obat_racikan").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatRacikanService) GetList(limit, offset, page int, search string) ([]OrderObatRacikan, int64, error) {
	var orders []OrderObatRacikan
	var totalRow int64

	query := s.database.Table("erm.order_obat_racikan").Model(&OrderObatRacikan{})
	if search != "" {
		query = query.Where("catatan LIKE ?", "%"+search+"%")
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

	for i, order := range orders {
		var tindakanLab []TindakanLab
		if err := json.Unmarshal(order.TindakanLab, &tindakanLab); err == nil {
			orders[i].TindakanLabDeserialized = tindakanLab
		}
	}

	return orders, totalRow, nil
}

func (s *orderObatRacikanService) Publish(ID string) error {
	var orderObat OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").Where("id = ?", ID).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("id tidak ditemukan: %s", ID)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := map[string]interface{}{
		"id":             orderObat.ID,
		"no_rm":          orderObat.NoRm,
		"no_registrasi":  orderObat.NoRegistrasi,
		"nama_racikan":   orderObat.NamaRacikan,
		"signa":          orderObat.Signa,
		"catatan":        orderObat.Catatan,
		"frekuensi_x":    orderObat.FrekuensiX,
		"frekuensi_hari": orderObat.FrekuensiHari,
		"kd_satuan_obat": orderObat.KdSatuanObat,
		"satuan_obat":    orderObat.SatuanObat,
		"tindakan_lab":   json.RawMessage(orderObat.TindakanLab),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima-order-obat-racikan"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}
	query := `UPDATE erm.order_obat_racikan
          SET kirim_ke_farmasi = ? 
          WHERE id = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query, formattedTime, ID).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}

func (s *orderObatRacikanService) Update(ID string, input *OrderObatRacikanUpdate) (*OrderObatRacikan, error) {
	var orderObat OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id = ?", ID).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderObat.Signa = input.Signa
	orderObat.Catatan = input.Catatan
	orderObat.NamaRacikan = input.NamaRacikan
	orderObat.FrekuensiX = input.FrekuensiX
	orderObat.FrekuensiHari = input.FrekuensiHari
	orderObat.KdSatuanObat = input.KdSatuanObat
	orderObat.SatuanObat = input.SatuanObat

	var tindakanLabToSave []TindakanLab
	for _, tindakan := range input.TindakanLab {
		if tindakan.IsDelete == "y" || tindakan.IsDelete == "Y" {
			continue
		}

		if tindakan.IsNew == "y" || tindakan.IsNew == "Y" {
			tindakanLabToSave = append(tindakanLabToSave, tindakan)
			continue
		}

		tindakanLabToSave = append(tindakanLabToSave, tindakan)
	}

	tindakanLabJSON, err := json.Marshal(tindakanLabToSave)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_lab ke JSON: %v", err)
	}
	orderObat.TindakanLab = tindakanLabJSON

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id = ?", ID).
		Updates(&orderObat).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id %s: %v", ID, err)
	}

	return &orderObat, nil
}

func (s *orderObatRacikanService) Delete(ID string) error {
	var orderObat OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id = ?", ID).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (s *orderObatRacikanService) GetByNoRegistrasi(noRegistrasi string) ([]OrderObatRacikan, error) {
	var orders []OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&orders).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	for i, order := range orders {
		var tindakanLab []TindakanLab
		if err := json.Unmarshal(order.TindakanLab, &tindakanLab); err == nil {
			orders[i].TindakanLabDeserialized = tindakanLab
		} else {
			return nil, fmt.Errorf("gagal mendeserialize TindakanLab: %v", err)
		}
	}

	return orders, nil
}