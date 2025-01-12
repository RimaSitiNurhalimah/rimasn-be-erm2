package triase_v01

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm"
)

type TriaseNatsService interface {
	CreateTriase(payload PayloadTriase)
}

type triaseNatsService struct {
	conn *gorm.DB
}

func NewTriaseNatsService(db *gorm.DB) TriaseNatsService {
	return &triaseNatsService{
		conn: db,
	}
}

func (service *triaseNatsService) CreateTriase(payload PayloadTriase) {
	log.Printf("Processing triase update for nomor_triase: %s with no_registrasi: %s",
		payload.NomorTriase, payload.NoRegistrasi)

	var existingTriase Triase
	if err := service.conn.Table("erm.triase").
		Where("nomor_triase = ?", payload.NomorTriase).
		First(&existingTriase).Error; err == nil {

		if existingTriase.NoRegistrasi == payload.NoRegistrasi {
			log.Printf("No registrasi %s sudah terdaftar untuk triase %s",
				payload.NoRegistrasi, payload.NomorTriase)
			return
		}

		if existingTriase.NoRegistrasi != "" {
			log.Printf("Triase %s sudah memiliki no registrasi: %s",
				payload.NomorTriase, existingTriase.NoRegistrasi)
			return
		}

		log.Printf("Updating triase %s with no_registrasi: %s",
			payload.NomorTriase, payload.NoRegistrasi)

		updateData := map[string]interface{}{
			"no_registrasi":      payload.NoRegistrasi,
			"tanggal_registrasi": time.Now().Format("02-01-2006"),
			"updated_at":         time.Now(),
		}

		if err := service.conn.Table("erm.triase").
			Where("nomor_triase = ?", payload.NomorTriase).
			Updates(updateData).Error; err != nil {
			log.Printf("Gagal update data triase: %v", err)
			return
		}

		log.Printf("Berhasil update data triase %s dengan no_registrasi: %s",
			payload.NomorTriase, payload.NoRegistrasi)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("Error saat mengecek nomor triase: %v", err)
		return
	}

	simpanData := Triase{
		NomorTriase:    payload.NomorTriase,
		NoRegistrasi:   payload.NoRegistrasi,
		NamaAlias:      payload.NamaAlias,
		NIK:            payload.NIK,
		KdJenisKelamin: payload.KdJenisKelamin,
		JenisKelamin:   payload.JenisKelamin,
		CreatedAt:      time.Now(),
	}

	log.Printf("Menyimpan data triase baru: %+v", simpanData)

	if err := service.conn.Create(&simpanData).Error; err != nil {
		log.Printf("gagal menyimpan data triase ke database: %v", err)
	} else {
		log.Printf("Data triase berhasil disimpan dengan nomor: %s dan no_registrasi: %s",
			simpanData.NomorTriase, simpanData.NoRegistrasi)
	}
}

// func (service *triaseNatsService) SubscribeToTriase(svr chan string) {
// 	topics := "pendaftaran-igd-triase"

// 	_, err := service.js.Subscribe(topics, func(m *nats.Msg) {
// 		var payload PayloadTriase
// 		if err := json.Unmarshal(m.Data, &payload); err != nil {
// 			log.Printf("Error unmarshalling message: %v", err)
// 			return
// 		}

// 		log.Printf("Received triase update: %+v", payload)

// 		service.CreateTriase(payload)

// 		if err := m.Ack(); err != nil {
// 			log.Printf("Error acknowledging message: %v", err)
// 		}
// 	}, nats.DeliverAll())

// 	if err != nil {
// 		log.Printf("Error subscribing to NATS: %v dengan topic: %s", err, topics)

// 		svr <- "pendaftaran-igd-triase"

// 		return
// 	}

// 	// log.Printf("Successfully subscribed to topic: %s", topics)
// }
