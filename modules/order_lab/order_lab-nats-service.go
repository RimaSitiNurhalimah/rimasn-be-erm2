package order_lab

import (
	"errors"
	"log"

	"gorm.io/gorm"
)

type OrderLabNatsService interface {
	UpdateStatus(payload PayloadLab)
}

type orderLabNatsService struct {
	database *gorm.DB
}

func NewOrderLabNatsService(db *gorm.DB) OrderLabNatsService {
	return &orderLabNatsService{
		database: db,
	}
}

func (service *orderLabNatsService) UpdateStatus(payload PayloadLab) {
	var existingOrder OrderLab

	if err := service.database.Table("erm.order_lab").
		Where("id = ?", payload.NomorOrderLab).
		First(&existingOrder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Data tidak ditemukan untuk id: %s", payload.NomorOrderLab)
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
		log.Printf("Tidak ada data yang perlu diperbarui untuk id: %s", payload.NomorOrderLab)
		return
	}

	if err := service.database.Table("erm.order_lab").
		Where("id = ?", payload.NomorOrderLab).
		Updates(updateData).Error; err != nil {
		log.Printf("Gagal mengupdate data untuk id: %s, error: %v", payload.NomorOrderLab, err)
		return
	}

	log.Printf("Data berhasil diupdate untuk id: %s", payload.NomorOrderLab)
}
