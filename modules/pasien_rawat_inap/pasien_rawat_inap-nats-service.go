package pasienrawatinap

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type PasienRawatInapNatsService interface {
	CreateRawatInap(payload PayloadPasienRawatInap)
}

type pasienRawatInapNatsService struct {
	conn *gorm.DB
}

func NewPasienRawatInapNatsService(db *gorm.DB) PasienRawatInapNatsService {
	return &pasienRawatInapNatsService{
		conn: db,
	}
}

func (service *pasienRawatInapNatsService) CreateRawatInap(payload PayloadPasienRawatInap) {
	simpanData := PasienRawatInap{
		NoRegistrasi:      payload.NoRegistrasi,
		TanggalRegistrasi: payload.TanggalRegistrasi,
		NoAntrian:         payload.NoAntrian,
		TanggalAntrian:    payload.TanggalAntrian,
		NoRm:              payload.NoRm,
		NoPesertaBpjs:     payload.NoPesertaBpjs,
		JenisPesertaBpjs:  payload.JenisPesertaBpjs,
		NamaPasien:        payload.NamaPasien,
		TempatLahir:       payload.TempatLahir,
		TanggalLahir:      payload.TanggalLahir,
		Umur:              payload.Umur,
		KdJenisKelamin:    payload.KdJenisKelamin,
		JenisKelamin:      payload.JenisKelamin,
		StandarPelayanan:  payload.StandarPelayanan,
		Kelas:             payload.Kelas,
		NoSpri:            payload.NoSpri,
		KDKategoriKamar:   payload.KDKategoriKamar,
		KategoriKamar:     payload.KategoriKamar,
		KDRuangan:         payload.KDKategoriKamar,
		Ruangan:           payload.Ruangan,
		KDKamar:           payload.KDKamar,
		Kamar:             payload.Kamar,
		KDBed:             payload.KDBed,
		Bed:               payload.Bed,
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

// func (service *pasienRawatInapNatsService) SubscribeToRawatInap() {
// 	topics := "adm-layanan-rawatinap"

// 	sub, err := service.js.Subscribe(topics, func(m *nats.Msg) {
// 		var payload PayloadPasienRawatInap
// 		if err := json.Unmarshal(m.Data, &payload); err != nil {
// 			log.Printf("Error unmarshalling message: %v", err)
// 			return
// 		}
// 		service.CreateRawatInap(payload)
// 	})
// 	if err != nil {
// 		log.Fatalf("Error subscribing to NATS  %v dengan topic :  %s", err,topics)
// 	}
// 	defer sub.Unsubscribe()
// }
