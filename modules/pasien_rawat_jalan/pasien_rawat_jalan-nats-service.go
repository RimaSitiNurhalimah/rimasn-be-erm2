package pasien_rawat_jalan

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type PasienRajalNatsService interface {
	CreateAntrian(payload PayloadPasienRawatJalan)
	//SubscribeToAntrian()
}

type pasienRajalNatsService struct {
	conn *gorm.DB
}

func NewPasienRajalNatsService(db *gorm.DB) PasienRajalNatsService {
	return &pasienRajalNatsService{
		conn: db,
	}
}

func (service *pasienRajalNatsService) CreateAntrian(payload PayloadPasienRawatJalan) {
	simpanData := PasienRawatJalan{
		NoRegistrasi:      payload.NoRegistrasi,
		TanggalRegistrasi: payload.TanggalRegistrasi,
		NoAntrian:         payload.NoAntrian,
		NoRm:              payload.NoRm,
		NoPesertaBpjs:     payload.NoPesertaBpjs,
		JenisPesertaBpjs:  payload.JenisPesertaBpjs,
		TanggalAntrian:    payload.TanggalAntrian,
		NamaPasien:        payload.NamaPasien,
		TempatLahir:       payload.TempatLahir,
		TanggalLahir:      payload.TanggalLahir,
		Umur:              payload.Umur,
		KdJenisKelamin:    payload.KdJenisKelamin,
		JenisKelamin:      payload.JenisKelamin,
		StandarPelayanan:  payload.StandarPelayanan,
		Kelas:             payload.Kelas,
		Referensi:         payload.Referensi,
		NoReferensi:       payload.NoReferensi,
		KDUnitLayanan:     payload.KDUnitLayanan,
		UnitLayanan:       payload.UnitLayanan,
		KDDokter:          payload.KDDokter,
		Dokter:            payload.Dokter,
		KdCaraBayar:       payload.KdCaraBayar,
		CaraBayar:         payload.CaraBayar,
		NoRekening:        payload.NoRekening,
		NoSep:             payload.NoSep,
		PihakKerjasama:    payload.PihakKerjasama,
		NomorPeserta:      payload.NomorPeserta,
		CreatedAt:         time.Now(),
	}

	log.Printf("Saving to database: %+v", simpanData)

	if err := service.conn.Create(&simpanData).Error; err != nil {
		log.Printf("gagal menyimpan data antrian ke database: %v", err)
	} else {
		log.Printf("Data antrian berhasil disimpan: %+v", simpanData)
	}
}

// func (service *pasienRajalNatsService) SubscribeToAntrian() {
// 	topics := "adm-rawat-jalan"

// 	service.nc.Subscribe(topics, func(m *nats.Msg) {
// 		var payload PayloadPasienRawatJalan
// 		if err := json.Unmarshal(m.Data, &payload); err != nil {
// 			log.Printf("Error unmarshalling message: %v", err)
// 			return
// 		}
// 		service.CreateAntrian(payload)
// 	})
// 	if err != nil {
// 		log.Fatalf("Error subscribing to NATS: %v", err)
// 	}
// 	defer sub.Unsubscribe()
// }
