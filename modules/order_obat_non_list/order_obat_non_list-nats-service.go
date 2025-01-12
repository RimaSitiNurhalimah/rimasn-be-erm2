package orderobatnonlist

import (
	"errors"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatNonListNatsService interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatNonListNatsService struct {
	database *gorm.DB
	js       nats.JetStreamContext
}

func NewOrderObatNonListNatsService(db *gorm.DB) OrderObatNonListNatsService {
	return &orderObatNonListNatsService{
		database: db,
	}
}

func (service *orderObatNonListNatsService) UpdateStatus(payload PayloadFarmasi) {
	var existingOrder OrderObatNonList

	if err := service.database.Table("erm.order_obat_non_list").
		Where("id = ?", payload.ID).
		First(&existingOrder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Data tidak ditemukan untuk id: %s", payload.ID)
		} else {
			log.Printf("Error saat mencari id: %v", err)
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

	if err := service.database.Table("erm.order_obat_non_list").
		Where("id = ?", payload.ID).
		Updates(updateData).Error; err != nil {
		log.Printf("Gagal mengupdate data untuk id: %s, error: %v", payload.ID, err)
		return
	}

	log.Printf("Data berhasil diupdate untuk id: %s", payload.ID)
}
