package order_lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabService interface {
	CreateOrderLab(input *OrderLabCreate) (*OrderLab, error)
	GetList(limit, offset, page int, search string) ([]OrderLab, int64, error)
	Publish(nomorOrderLab string) error
	Update(nomorOrderLab string, input *OrderLabUpdate) (*OrderLab, error)
	Delete(nomorOrderLab string) error
	GetByNoRegistrasi(noRegistrasi string) ([]OrderLab, error)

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

func (s *orderLabService) CreateOrderLab(input *OrderLabCreate) (*OrderLab, error) {
	tindakanLabJSON, err := json.Marshal(input.TindakanLab)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_lab ke JSON: %v", err)
	}

	now := time.Now()
	orderLab := OrderLab{
		NomorOrderLab:         now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		Diagnosa:              input.Diagnosa,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		JenisPemeriksaan:      input.JenisPemeriksaan,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Draf:                  now.Format("02-01-2006 15:04:05"),
		TindakanLab:           tindakanLabJSON,
	}

	if err := s.database.Table("erm.order_lab").Create(&orderLab).Error; err != nil {
		return nil, err
	}

	return &orderLab, nil
}

func (s *orderLabService) GetList(limit, offset, page int, search string) ([]OrderLab, int64, error) {
	var orders []OrderLab
	var totalRow int64

	query := s.database.Table("erm.order_lab").Model(&OrderLab{})
	if search != "" {
		query = query.Where("diagnosa LIKE ?", "%"+search+"%")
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

func (s *orderLabService) Publish(nomorOrderLab string) error {
	var orderObat OrderLab

	if err := s.database.Table("erm.order_lab").Where("nomor_order_lab = ?", nomorOrderLab).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrderLab)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := map[string]interface{}{
		"nomor_order_lab":         orderObat.NomorOrderLab,
		"no_registrasi":           orderObat.NoRegistrasi,
		"diagnosa":                orderObat.Diagnosa,
		"kd_dokter":               orderObat.KdDokter,
		"nama_dokter":             orderObat.NamaDokter,
		"rencana_periksa":         orderObat.RencanaPeriksa,
		"tanggal_rencana_periksa": orderObat.TanggalRencanaPeriksa,
		"jenis_pemeriksaan":       orderObat.JenisPemeriksaan,
		"status_pemeriksaan":      orderObat.StatusPemeriksaan,
		"tindakan_lab":            json.RawMessage(orderObat.TindakanLab),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima-order-lab"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query := `UPDATE erm.order_obat_lab
          SET kirim_ke_farmasi = ? 
          WHERE id = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query, formattedTime, nomorOrderLab).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}
	return nil
}

func (s *orderLabService) Update(nomorOrderLab string, input *OrderLabUpdate) (*OrderLab, error) {
	var orderLab OrderLab

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order_lab = ?", nomorOrderLab).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderLab)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderLab.KdDokter = input.KdDokter
	orderLab.NamaDokter = input.NamaDokter
	orderLab.Diagnosa = input.Diagnosa
	orderLab.RencanaPeriksa = input.RencanaPeriksa
	orderLab.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderLab.StatusPemeriksaan = input.StatusPemeriksaan
	orderLab.JenisPemeriksaan = input.JenisPemeriksaan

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
	orderLab.TindakanLab = tindakanLabJSON

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order_lab = ?", nomorOrderLab).
		Updates(&orderLab).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderLab, err)
	}

	return &orderLab, nil
}

func (s *orderLabService) Delete(KodeOrder string) error {
	var orderObat OrderLab

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order_lab = ?", KodeOrder).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan kode order %s tidak ditemukan", KodeOrder)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", KodeOrder, err)
	}

	if orderObat.Status == "terkirim" {
		return fmt.Errorf("data dengan kode order %s tidak boleh dihapus karena sudah 'terkirim'", KodeOrder)
	}

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order_lab = ?", KodeOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", KodeOrder, err)
	}

	return nil
}
func (s *orderLabService) GetByNoRegistrasi(noRegistrasi string) ([]OrderLab, error) {
	var orders []OrderLab

	if err := s.database.Table("erm.order_lab").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&orders).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data dengan no registrasi %s: %v", noRegistrasi, err)
	}

	for i, order := range orders {
		var tindakanLab []TindakanLab
		if err := json.Unmarshal(order.TindakanLab, &tindakanLab); err == nil {
			orders[i].TindakanLabDeserialized = tindakanLab
		} else {
			return nil, fmt.Errorf("gagal memproses tindakan_lab untuk order %s: %v", order.NomorOrderLab, err)
		}
	}

	return orders, nil
}
