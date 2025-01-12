package order_radiologi

import (
	"errors"
	"log"

	"gorm.io/gorm"
)

type OrderRadiologiNatsService interface {
	UpdateStatus(payload PayloadRadiologi)
}

type orderRadiologiNatsService struct {
	database *gorm.DB
}

func NewOrderRadiologiNatsService(db *gorm.DB) OrderRadiologiNatsService {
	return &orderRadiologiNatsService{
		database: db,
	}
}

func (service *orderRadiologiNatsService) UpdateStatus(payload PayloadRadiologi) {
	var existingOrder OrderRadiologi

	if err := service.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", payload.NomorOrderRadiologi).
		First(&existingOrder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Data tidak ditemukan untuk nomor_order_radiologi: %s", payload.NomorOrderRadiologi)
		} else {
			log.Printf("Error saat mencari nomor_order_radiologi: %v", err)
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
		log.Printf("Tidak ada data yang perlu diperbarui untuk nomor_order_radiologi: %s", payload.NomorOrderRadiologi)
		return
	}

	if err := service.database.Table("erm.order_radiologi").
		Where("nomor_order_radiologi = ?", payload.NomorOrderRadiologi).
		Updates(updateData).Error; err != nil {
		log.Printf("Gagal mengupdate data untuk nomor_order_radiologi: %s, error: %v", payload.NomorOrderRadiologi, err)
		return
	}

	log.Printf("Data berhasil diupdate untuk nomor_order_radiologi: %s", payload.NomorOrderRadiologi)
}
