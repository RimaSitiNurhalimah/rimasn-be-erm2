package orderobat

import (
	"errors"
	"log"

	"gorm.io/gorm"
)

type OrderObatNonRacikanService interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatNonRacikanService struct {
	conn *gorm.DB
}

func NewOrderObatNonRacikanService(db *gorm.DB) OrderObatNonRacikanService {
	return &orderObatNonRacikanService{
		conn: db,
	}
}

func (service *orderObatNonRacikanService) UpdateStatus(payload PayloadFarmasi) {
	var existingOrder OrderObatNonRacikan

	if err := service.conn.Table("erm.order_obat_non_racikan").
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
		log.Printf("Tidak ada data yang perlu diperbarui untuk no_registrasi: %s", payload.ID)

		return
	}

	if err := service.conn.Table("erm.order_obat_non_racikan").
		Where("id = ?", payload.ID).
		Updates(updateData).Error; err != nil {
		log.Printf("Gagal mengupdate data untuk no_registrasi: %s, error: %v", payload.ID, err)
		return
	}

	log.Printf("Data berhasil diupdate untuk no_registrasi: %s", payload.ID)
}
