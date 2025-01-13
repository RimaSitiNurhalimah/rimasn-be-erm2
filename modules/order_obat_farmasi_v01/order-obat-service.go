package order_obat_farmasi_v01

import (
	"log"
	"strings"
	"time"
	"errors"
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"

	"be-erm/helper"

	"gorm.io/gorm"
)

type OrderFarmasiService interface {
	GetList(limit int64, offset int64, page int64, sort string, order string, search string) ([]OrderFarmasi, int64)
	GetByNoRegistrasi(noRegistrasi string) OrderFarmasi
	GetById(id string) OrderFarmasi
	Create(OrderFarmasi) (OrderFarmasi, error)
	Delete(orderFarmasi OrderFarmasi) error
	Update(OrderFarmasi) (OrderFarmasi, error)
	SendToErm(id string) (*OrderFarmasi, error)
}

type orderFarmasiService struct {
	conn *gorm.DB
	nc   *nats.Conn
}

func NewOrderFarmasiService(db *gorm.DB, nc *nats.Conn) OrderFarmasiService {
	configEnv, errEnv := helper.LoadConfig("../.")
	if errEnv != nil {
		log.Fatal("cannot load config:", errEnv)
	}

	if configEnv.IsMigrate == "Y" {
		err := db.AutoMigrate(&OrderFarmasi{})
		if err != nil {
			log.Printf("Failed to auto migrate Triase: %v", err)
		}
	}

	return &orderFarmasiService{
		conn: db,
		nc: nc,
	}
}

func (service *orderFarmasiService) Delete(orderFarmasi OrderFarmasi) error {
	err := service.conn.Model(&OrderFarmasi{}).Delete(&orderFarmasi).Error
	if err != nil {
		return errors.New("Terjadi kesalahan saat menghapus data farmasi, silakan coba lagi")
	}
	return nil
}

func (s *orderFarmasiService) GetList(limit int64, offset int64, page int64, sort string, order string, search string) ([]OrderFarmasi, int64) {
	var orderFarmasis []OrderFarmasi
	var totalData int64

	query := s.conn.Table("erm.order_farmasi").
	Model(&OrderFarmasi{}).
	Preload("Racikan").
	Preload("NonRacikan").
	Preload("NonList")

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	query.Count(&totalData)

	if sort != "" && order != "" {
		query = query.Order(sort + " " + order)
	}

	var startIndex int64
	if page > 0 {
		startIndex = (page - 1) * limit
	}

	query.Limit(int(limit)).Offset(int(startIndex)).Find(&orderFarmasis)

	return orderFarmasis, totalData
}

func (s *orderFarmasiService) GetByNoRegistrasi(noRegistrasi string) OrderFarmasi {
	var orderFarmasi OrderFarmasi
	s.conn.Table("erm.order_farmasi").Where("no_registrasi = ?", noRegistrasi).First(&orderFarmasi)
	return orderFarmasi
}

func (service *orderFarmasiService) Create(orderFarmasi OrderFarmasi) (OrderFarmasi, error) {
	orderFarmasi.NomorResep = time.Now().Format("20060102150405")
	orderFarmasi.CreatedAt = time.Now()

	err := service.conn.Create(&orderFarmasi).Error
	if err != nil {
		return OrderFarmasi{}, errors.New("Terjadi kesalahan saat menyimpan jadwal, silakan coba lagi")
	}

	return service.GetById(orderFarmasi.NomorResep), nil
}

func (service *orderFarmasiService) Update(orderFarmasi OrderFarmasi) (OrderFarmasi, error) {
	orderFarmasi.UpdatedAt = time.Now()

	err := service.conn.Model(&OrderFarmasi{}).
		Where("nomor_resep = ?", orderFarmasi.NomorResep).
		Updates(&orderFarmasi).Error

	if err != nil {
		return OrderFarmasi{}, errors.New("Terjadi kesalahan saat memperbarui jadwal, silakan coba lagi")
	}

	return service.GetById(orderFarmasi.NomorResep), nil
}

func (service *orderFarmasiService) GetById(id string) OrderFarmasi {
	var orderFarmasi OrderFarmasi

	service.conn.Model(&OrderFarmasi{}).
		Preload("Racikan").
		Preload("NonRacikan").
		Preload("NonList").
		Where("nomor_resep = ?", id).
		First(&orderFarmasi)

	return orderFarmasi
}

func (s *orderFarmasiService) SendToErm(id string) (*OrderFarmasi, error) {
	var orderObatFarmasi OrderFarmasi

	if err := s.conn.Table("erm.order_farmasi").Where("nomor_resep = ?", id).Preload("NonRacikan").Preload("Racikan").Preload("NonList").First(&orderObatFarmasi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data order obat farmasi dengan ID %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data order obat farmasi: %v", err)
	}

	payload := map[string]interface{}{
		"nomor_resep":       orderObatFarmasi.NomorResep,
		"no_registrasi":     orderObatFarmasi.NoRegistrasi,
		"no_rm":             orderObatFarmasi.NoRm,
		"kd_instalasi":      orderObatFarmasi.KdInstalasi,
		"nm_instalasi":      orderObatFarmasi.NmInstalasi,
		"kd_unit_layanan":   orderObatFarmasi.KdUnitLayanan,
		"nm_unit_layanan":   orderObatFarmasi.NmUnitLayanan,
		"tipe_petugas_medis": orderObatFarmasi.TipePetugasMedis,
		"kd_petugas_medis":  orderObatFarmasi.KdPetugasMedis,
		"nm_petugas_medis":  orderObatFarmasi.NmPetugasMedis,
		"tanggal_resep":     orderObatFarmasi.TanggalResep,
		"non_racikan":       orderObatFarmasi.NonRacikan,  
		"racikan":           orderObatFarmasi.Racikan,     
		"non_list":          orderObatFarmasi.NonList,  
		"diterima":          orderObatFarmasi.Diterima,
		"proses":            orderObatFarmasi.Proses,
		"selesai":           orderObatFarmasi.Selesai,
		"diterima_pasien":   orderObatFarmasi.DiterimaPasien,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err_sub := s.nc.Request("terima-order-obat-farmasi", dataJson, 500000*time.Millisecond)
	if err_sub != nil {
		return nil, fmt.Errorf("gagal publish data ke NATS: %v", err_sub)
	}

	query := `UPDATE erm.order_farmasi
          SET kirim_ke_farmasi = ? 
          WHERE nomor_resep = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")
	if err := s.conn.Exec(query, formattedTime, orderObatFarmasi.NomorResep).Error; err != nil {
		return nil, fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return &orderObatFarmasi, nil
}
