package orderobatracikan

import (
	"errors"
	"log"

	"gorm.io/gorm"
)

type OrderObatRacikanNatsService interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatRacikanNatsService struct {
	conn *gorm.DB
}

func NewOrderObatRacikanNatsService(db *gorm.DB) OrderObatRacikanNatsService {
	return &orderObatRacikanNatsService{
		conn: db,
	}
}

func (service *orderObatRacikanNatsService) UpdateStatus(payload PayloadFarmasi) {
	var existingOrder OrderObatRacikan

	if err := service.conn.Table("erm.order_obat_racikan").
		Where("id = ?", payload.ID).
		First(&existingOrder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Data tidak ditemukan untuk id: %s", payload.ID)
		} else {
			log.Printf("Error saat mencari no_registrasi: %v", err)
		}
		return
	}

	updateData := map[string]interface{}{}

	if payload.Proses != "" && payload.Proses != existingOrder.Proses {
		updateData["proses"] = payload.Proses
	}
	if payload.Selesai != "" && payload.Selesai != existingOrder.Selesai {
		updateData["selesai"] = payload.Selesai
	}
	if payload.Diterima != "" && payload.Diterima != existingOrder.Diterima {
		updateData["diterima"] = payload.Diterima
	}
	if payload.DiterimaPasien != "" && payload.DiterimaPasien != existingOrder.DiterimaPasien {
		updateData["diterima_pasien"] = payload.DiterimaPasien
	}

	if len(updateData) == 0 {
		log.Printf("Tidak ada data yang perlu diperbarui untuk id: %s", payload.ID)
		return
	}

	if err := service.conn.Table("erm.order_obat_racikan").
		Where("id = ?", payload.ID).
		Updates(updateData).Error; err != nil {
		log.Printf("Gagal mengupdate data untuk id: %s, error: %v", payload.ID, err)
		return
	}

	log.Printf("Data berhasil diupdate untuk id: %s", payload.ID)
}
