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
	GetList(limit, offset, page int, search string) ([]OrderRadiologi, int64, error)
	Publish(nomorOrderRadiologi string) error
	Update(nomorOrderRadiologi string, input *OrderRadiologiUpdate) (*OrderRadiologi, error)
	Delete(nomorOrderRadiologi string) error
	GetByNoRegistrasi(noRegistrasi string) ([]OrderRadiologi, error)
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

	tindakanRadiologiJSON, err := json.Marshal(input.TindakanRadiologi)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_radiologi ke JSON: %v", err)
	}

	now := time.Now()
	status := "draf"
	orderRadiologi := OrderRadiologi{
		NomorOrderRadiologi:   now.Format("20060102150405"),
		NoRegistrasi:          input.NoRegistrasi,
		Diagnosa:              input.Diagnosa,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		JenisPemeriksaan:      input.JenisPemeriksaan,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Status:                status,
		Draf:                  now.Format("02-01-2006 15:04:05"),
		TindakanRadiologi:     tindakanRadiologiJSON,
	}

	if err := s.database.Table("erm.order_radiologi").Create(&orderRadiologi).Error; err != nil {
		return nil, err
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) GetList(limit, offset, page int, search string) ([]OrderRadiologi, int64, error) {
	var orders []OrderRadiologi
	var totalRow int64

	query := s.database.Table("erm.order_radiologi").Model(&OrderRadiologi{})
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
		var tindakanRadiologi []TindakanRadiologi
		if err := json.Unmarshal(order.TindakanRadiologi, &tindakanRadiologi); err == nil {
			orders[i].TindakanRadiologiDeserialized = tindakanRadiologi
		}
	}

	return orders, totalRow, nil
}

func (s *orderRadiologiService) Publish(nomorOrderRadiologi string) error {
	var orderObat OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").Where("nomor_order_radiologi = ?", nomorOrderRadiologi).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrderRadiologi)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := map[string]interface{}{
		"nomor_order_radiologi":   orderObat.NomorOrderRadiologi,
		"no_registrasi":           orderObat.NoRegistrasi,
		"diagnosa":                orderObat.Diagnosa,
		"kd_dokter":               orderObat.KdDokter,
		"nama_dokter":             orderObat.NamaDokter,
		"rencana_periksa":         orderObat.RencanaPeriksa,
		"tanggal_rencana_periksa": orderObat.TanggalRencanaPeriksa,
		"jenis_pemeriksaan":       orderObat.JenisPemeriksaan,
		"status_pemeriksaan":      orderObat.StatusPemeriksaan,
		"tindakan_radiologi":      json.RawMessage(orderObat.TindakanRadiologi),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima-order-radiologi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query := `UPDATE erm.order_radiologi
          SET kirim_ke_farmasi = ? 
          WHERE nomor_order_radiologi = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query, formattedTime, nomorOrderRadiologi).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}

func (s *orderRadiologiService) Update(nomorOrderRadiologi string, input *OrderRadiologiUpdate) (*OrderRadiologi, error) {
	var orderRadiologi OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", nomorOrderRadiologi).
		First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderRadiologi)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderRadiologi.KdDokter = input.KdDokter
	orderRadiologi.NamaDokter = input.NamaDokter
	orderRadiologi.Diagnosa = input.Diagnosa
	orderRadiologi.RencanaPeriksa = input.RencanaPeriksa
	orderRadiologi.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderRadiologi.StatusPemeriksaan = input.StatusPemeriksaan
	orderRadiologi.JenisPemeriksaan = input.JenisPemeriksaan

	var tindakanRadiologiToSave []TindakanRadiologi
	for _, tindakan := range input.TindakanRadiologi {
		if tindakan.IsDelete == "y" || tindakan.IsDelete == "Y" {
			continue
		}

		if tindakan.IsNew == "y" || tindakan.IsNew == "Y" {
			tindakanRadiologiToSave = append(tindakanRadiologiToSave, tindakan)
			continue
		}

		tindakanRadiologiToSave = append(tindakanRadiologiToSave, tindakan)
	}

	tindakanRadiologiJSON, err := json.Marshal(tindakanRadiologiToSave)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_radiologi ke JSON: %v", err)
	}
	orderRadiologi.TindakanRadiologi = tindakanRadiologiJSON

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", nomorOrderRadiologi).
		Updates(&orderRadiologi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderRadiologi, err)
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) Delete(KodeOrder string) error {
	var orderObat OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", KodeOrder).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan kode order %s tidak ditemukan", KodeOrder)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", KodeOrder, err)
	}

	if orderObat.Status == "terkirim" {
		return fmt.Errorf("data dengan kode order %s tidak boleh dihapus karena sudah 'terkirim'", KodeOrder)
	}

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", KodeOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", KodeOrder, err)
	}

	return nil
}

func (s *orderRadiologiService) GetByNoRegistrasi(noRegistrasi string) ([]OrderRadiologi, error) {
	var orders []OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&orders).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	for i, order := range orders {
		var tindakanRadiologi []TindakanRadiologi
		if err := json.Unmarshal(order.TindakanRadiologi, &tindakanRadiologi); err == nil {
			orders[i].TindakanRadiologiDeserialized = tindakanRadiologi
		} else {
			return nil, fmt.Errorf("gagal mendeserialize TindakanRadiologi: %v", err)
		}
	}

	return orders, nil
}
