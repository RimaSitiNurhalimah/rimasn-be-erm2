package tindakan

import (
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanNatsService interface {
	UpdateStatus(payload PayloadAdm)
}

type tindakanNatsService struct {
	conn *gorm.DB
	nc   *nats.Conn
}

func NewTindakanNatsService(db *gorm.DB, nc *nats.Conn) TindakanNatsService {
	return &tindakanNatsService{
		conn: db,
		nc:   nc,
	}
}

func (service *tindakanNatsService) Publish(order Tindakan) {
	if order.NoRegistrasi == "" || order.KdInstalasi == "" || order.NamaPasien == "" || order.KdTindakan == "" {
		log.Printf("Data tindakan tidak valid untuk dipublikasikan. Detail: %+v", order)
		return
	}

	if order.Status == "Terkirim" {
		log.Printf("Data sudah pernah dikirim sebelumnya. NoRegistrasi: %s", order.NoRegistrasi)
		return
	}

	topic := "kirim-tindakan"
	payload := map[string]interface{}{
		"kd_instalasi":       order.KdInstalasi,
		"nama_instalasi":     order.NamaInstalasi,
		"no_registrasi":      order.NoRegistrasi,
		"no_rm":              order.NoRm,
		"nama_pasien":        order.NamaPasien,
		"kd_unit_layanan":    order.KdUnitLayanan,
		"nama_unit_layanan":  order.NamaUnitLayanan,
		"petugas_medis":      order.PetugasMedis,
		"kd_petugas_medis":   order.KdPetugasMedis,
		"nik_petugas_medis":  order.NikPetugasMedis,
		"nama_petugas_medis": order.NamaPetugasMedis,
		"kd_tindakan":        order.KdTindakan,
		"deskripsi_tindakan": order.DeskripsiTindakan,
		"nominal":            order.Nominal,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error saat melakukan serialisasi payload: %v", err)
		return
	}

	tx := service.conn.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("Panic recovered dalam transaksi: %v", r)
		}
	}()

	_, err_req := service.nc.Request(topic, data, 500*time.Millisecond)
	if err_req != nil {
		log.Printf("Error saat mempublikasikan data ke topik %s: %v", topic, err_req)
		tx.Rollback()
		return
	}

	err = tx.Table("erm.tindakan").
		Where("no_registrasi = ?", order.NoRegistrasi).
		Update("status", "Terkirim").Error
	if err != nil {
		log.Printf("Error saat memperbarui status menjadi 'Terkirim' untuk NoRegistrasi %s: %v", order.NoRegistrasi, err)
		tx.Rollback()
		return
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("Error saat commit transaksi untuk NoRegistrasi %s: %v", order.NoRegistrasi, err)
		return
	}

	log.Printf("Berhasil mempublikasikan data dan memperbarui status untuk NoRegistrasi %s", order.NoRegistrasi)
}

func (service *tindakanNatsService) UpdateStatus(payload PayloadAdm) {
	var existingOrder Tindakan

	err := service.conn.Table("erm.tindakan").
		Where("no_registrasi = ?", payload.NoRegistrasi).
		First(&existingOrder).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("NoRegistrasi tidak ditemukan: %s", payload.NoRegistrasi)
		return
	}

	if err != nil {
		log.Printf("Error saat mencari NoRegistrasi: %v", err)
		return
	}

	if existingOrder.NoRegistrasi == "" || existingOrder.KdTindakan == "" ||
		existingOrder.NamaPasien == "" || existingOrder.KdInstalasi == "" {
		log.Printf("Data tindakan tidak valid untuk diproses. Detail: %+v", existingOrder)
		return
	}

	if existingOrder.Status == "ada" {
		log.Printf("Status valid untuk NoRegistrasi: %s, memulai publikasi data...", payload.NoRegistrasi)
		service.Publish(existingOrder)
	}

}
