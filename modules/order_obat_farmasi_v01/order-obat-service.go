package order_obat_farmasi_v01

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderFarmasiService interface {
	CreateOrderFarmasi(input *OrderFarmasiCreate) (*OrderFarmasi, error)
	GetList(limit, offset, page int, search string) ([]OrderFarmasi, int64, error)
	Publish(nomorOrderFarmasi string) error
	Update(nomorOrderFarmasi string, input *OrderFarmasiEdit) (*OrderFarmasi, error)
	Delete(nomorOrderFarmasi string) error
	GetByNoRegistrasi(noRegistrasi string) ([]OrderFarmasi, error)
}

type orderFarmasiService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderFarmasiService(database *gorm.DB, nc *nats.Conn) OrderFarmasiService {
	return &orderFarmasiService{
		database: database,
		nc:       nc,
	}
}

func (s *orderFarmasiService) CreateOrderFarmasi(input *OrderFarmasiCreate) (*OrderFarmasi, error) {

	nonRacikanJSON, err := json.Marshal(input.OrderObatNonRacikan)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi non racikan ke JSON: %v", err)
	}

	racikanJSON, err := json.Marshal(input.OrderObatRacikan)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi racikan ke JSON: %v", err)
	}

	nonListJSON, err := json.Marshal(input.OrderObatNonList)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi non list ke JSON: %v", err)
	}

	now := time.Now()
	status := "draf"

	orderFarmasi := OrderFarmasi{
		ID:   now.Format("20060102150405"),
		NoRegistrasi:        input.NoRegistrasi,
		NoRm:                input.NoRm,
		KdInstalasi:         input.KdInstalasi,
		NmInstalasi:         input.NmInstalasi,
		KdUnitLayanan:       input.KdUnitLayanan,
		NmUnitLayanan:       input.NmUnitLayanan,
		TipePetugasMedis:    input.TipePetugasMedis,
		KdPetugasMedis:      input.KdPetugasMedis,
		NmPetugasMedis:      input.NmPetugasMedis,
		NomorResep:          input.NomorResep,
		TanggalResep:        input.TanggalResep,
		OrderObatRacikan:    racikanJSON,
		OrderObatNonRacikan: nonRacikanJSON,
		OrderObatNonList:    nonListJSON,
		Status:              status,
		Draf:                now.Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_Farmasi").Create(&orderFarmasi).Error; err != nil {
		return nil, err
	}

	return &orderFarmasi, nil
}

func (s *orderFarmasiService) GetList(limit, offset, page int, search string) ([]OrderFarmasi, int64, error) {
	var orders []OrderFarmasi
	var totalRow int64

	query := s.database.Table("erm.order_Farmasi").Model(&OrderFarmasi{})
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
		var tindakanFarmasi []TindakanFarmasi
		if err := json.Unmarshal(order.TindakanFarmasi, &tindakanFarmasi); err == nil {
			orders[i].TindakanFarmasiDeserialized = tindakanFarmasi
		}
	}

	return orders, totalRow, nil
}

func (s *orderFarmasiService) Publish(nomorOrderFarmasi string) error {
	var orderObat OrderFarmasi

	if err := s.database.Table("erm.order_Farmasi").Where("nomor_order_Farmasi = ?", nomorOrderFarmasi).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrderFarmasi)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := map[string]interface{}{
		"nomor_order_Farmasi":   orderObat.NomorOrderFarmasi,
		"no_registrasi":           orderObat.NoRegistrasi,
		"diagnosa":                orderObat.Diagnosa,
		"kd_dokter":               orderObat.KdDokter,
		"nama_dokter":             orderObat.NamaDokter,
		"rencana_periksa":         orderObat.RencanaPeriksa,
		"tanggal_rencana_periksa": orderObat.TanggalRencanaPeriksa,
		"jenis_pemeriksaan":       orderObat.JenisPemeriksaan,
		"status_pemeriksaan":      orderObat.StatusPemeriksaan,
		"tindakan_Farmasi":      json.RawMessage(orderObat.TindakanFarmasi),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima-order-farmasi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query := `UPDATE erm.order_Farmasi
          SET kirim_ke_farmasi = ? 
          WHERE nomor_order_Farmasi = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(query, formattedTime, nomorOrderFarmasi).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}

func (s *orderFarmasiService) Update(nomorOrderFarmasi string, input *OrderFarmasiUpdate) (*OrderFarmasi, error) {
	var orderFarmasi OrderFarmasi

	if err := s.database.Table("erm.order_Farmasi").
		Where("nomor_order_Farmasi = ?", nomorOrderFarmasi).
		First(&orderFarmasi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderFarmasi)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderFarmasi.KdDokter = input.KdDokter
	orderFarmasi.NamaDokter = input.NamaDokter
	orderFarmasi.Diagnosa = input.Diagnosa
	orderFarmasi.RencanaPeriksa = input.RencanaPeriksa
	orderFarmasi.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderFarmasi.StatusPemeriksaan = input.StatusPemeriksaan
	orderFarmasi.JenisPemeriksaan = input.JenisPemeriksaan

	var tindakanFarmasiToSave []TindakanFarmasi
	for _, tindakan := range input.TindakanFarmasi {
		if tindakan.IsDelete == "y" || tindakan.IsDelete == "Y" {
			continue
		}

		if tindakan.IsNew == "y" || tindakan.IsNew == "Y" {
			tindakanFarmasiToSave = append(tindakanFarmasiToSave, tindakan)
			continue
		}

		tindakanFarmasiToSave = append(tindakanFarmasiToSave, tindakan)
	}

	tindakanFarmasiJSON, err := json.Marshal(tindakanFarmasiToSave)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi tindakan_Farmasi ke JSON: %v", err)
	}
	orderFarmasi.TindakanFarmasi = tindakanFarmasiJSON

	if err := s.database.Table("erm.order_Farmasi").
		Where("nomor_order_Farmasi = ?", nomorOrderFarmasi).
		Updates(&orderFarmasi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderFarmasi, err)
	}

	return &orderFarmasi, nil
}

func (s *orderFarmasiService) Delete(KodeOrder string) error {
	var orderObat OrderFarmasi

	if err := s.database.Table("erm.order_Farmasi").
		Where("nomor_order_Farmasi = ?", KodeOrder).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan kode order %s tidak ditemukan", KodeOrder)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", KodeOrder, err)
	}

	if orderObat.Status == "terkirim" {
		return fmt.Errorf("data dengan kode order %s tidak boleh dihapus karena sudah 'terkirim'", KodeOrder)
	}

	if err := s.database.Table("erm.order_Farmasi").
		Where("nomor_order_Farmasi = ?", KodeOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", KodeOrder, err)
	}

	return nil
}

func (s *orderFarmasiService) GetByNoRegistrasi(noRegistrasi string) ([]OrderFarmasi, error) {
	var orders []OrderFarmasi

	if err := s.database.Table("erm.order_Farmasi").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&orders).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	for i, order := range orders {
		var tindakanFarmasi []TindakanFarmasi
		if err := json.Unmarshal(order.TindakanFarmasi, &tindakanFarmasi); err == nil {
			orders[i].TindakanFarmasiDeserialized = tindakanFarmasi
		} else {
			return nil, fmt.Errorf("gagal mendeserialize TindakanFarmasi: %v", err)
		}
	}

	return orders, nil
}
