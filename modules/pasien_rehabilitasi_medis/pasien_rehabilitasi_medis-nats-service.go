package pasienrehabilitasimedis

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisNatsService interface {
	CreateRehabilitasiMedis(payload PayloadPasienRehabilitasiMedis)
	SubscribeToRehabilitasiMedis()
}

type pasienRehabilitasiMedisNatsService struct {
	conn *gorm.DB
	js   nats.JetStreamContext
}

func NewPasienRehabilitasiMedisNatsService(db *gorm.DB, js nats.JetStreamContext) PasienRehabilitasiMedisNatsService {
	return &pasienRehabilitasiMedisNatsService{
		conn: db,
		js:   js,
	}
}

func (service *pasienRehabilitasiMedisNatsService) CreateRehabilitasiMedis(payload PayloadPasienRehabilitasiMedis) {
	simpanData := PasienRehabilitasiMedis{
		ID:                       payload.ID,
		NoRegistrasi:             payload.NoRegistrasi,
		TanggalRegistrasi:        payload.TanggalRegistrasi,
		NoAntrian:                payload.NoAntrian,
		TanggalAntrian:           payload.TanggalAntrian,
		NoRm:                     payload.NoRm,
		NoPesertaBpjs:            payload.NoPesertaBpjs,
		JenisPesertaBpjs:         payload.JenisPesertaBpjs,
		NamaPasien:               payload.NamaPasien,
		TempatLahir:              payload.TempatLahir,
		TanggalLahir:             payload.TanggalLahir,
		Umur:                     payload.Umur,
		NIK:                      payload.NIK,
		KdJenisKelamin:           payload.KdJenisKelamin,
		JenisKelamin:             payload.JenisKelamin,
		GolDarah:                 payload.GolDarah,
		Resus:                    payload.Resus,
		Kewarganegaraan:          payload.Kewarganegaraan,
		KdNegara:                 payload.KdNegara,
		Negara:                   payload.Negara,
		JnsIdentitas:             payload.JnsIdentitas,
		NoIdentitas:              payload.NoIdentitas,
		KdSuku:                   payload.KdSuku,
		Suku:                     payload.Suku,
		Bahasa:                   payload.Bahasa,
		KdStatusPernikahan:       payload.KdStatusPernikahan,
		StatusPernikahan:         payload.StatusPernikahan,
		KdAgama:                  payload.KdAgama,
		Agama:                    payload.Agama,
		KdPendidikan:             payload.KdPendidikan,
		Pendidikan:               payload.Pendidikan,
		NamaAyah:                 payload.NamaAyah,
		NamaIbu:                  payload.NamaIbu,
		KategoriPasien:           payload.KategoriPasien,
		KdPekerjaan:              payload.KdPekerjaan,
		Pekerjaan:                payload.Pekerjaan,
		WaktuDaftar:              payload.WaktuDaftar,
		KdProvinsiIdentitas:      payload.KdProvinsiIdentitas,
		ProvinsiIdentitas:        payload.ProvinsiIdentitas,
		KdKabKotIdentitas:        payload.KdKabKotIdentitas,
		KabKotIdentitas:          payload.KabKotIdentitas,
		KdKecIdentitas:           payload.KdKecIdentitas,
		KecIdentitas:             payload.KecIdentitas,
		KdDesaIdentitas:          payload.KdDesaIdentitas,
		DesaIdentitas:            payload.DesaIdentitas,
		RT:                       payload.RT,
		RW:                       payload.RW,
		AlamatIdentitas:          payload.AlamatIdentitas,
		KdPosIdentitas:           payload.KdPosIdentitas,
		TelpIdentitas:            payload.TelpIdentitas,
		KdProvinsiDomisili:       payload.KdProvinsiDomisili,
		ProvinsiDomisili:         payload.ProvinsiDomisili,
		KdKabKotDomisili:         payload.KdKabKotDomisili,
		KabKotDomisili:           payload.KabKotDomisili,
		KdKecDomisili:            payload.KdKecDomisili,
		KecDomisili:              payload.KecDomisili,
		KdDesaDomisili:           payload.KdDesaDomisili,
		DesaDomisili:             payload.DesaDomisili,
		AlamatDomisili:           payload.AlamatDomisili,
		PosDomisili:              payload.PosDomisili,
		TelpDomisili:             payload.TelpDomisili,
		NamaLengkapKeluarga:      payload.NamaLengkapKeluarga,
		NoKtpKKKeluarga:          payload.NoKtpKKKeluarga,
		PekerjaanKeluarga:        payload.PekerjaanKeluarga,
		KontakKeluarga:           payload.KontakKeluarga,
		HubunganKeluarga:         payload.HubunganKeluarga,
		AlamatKeluarga:           payload.AlamatKeluarga,
		NmLengkapPenanggungJawab: payload.NmLengkapPenanggungJawab,
		NoKtpKKPenanggungJawab:   payload.NoKtpKKPenanggungJawab,
		PekerjaanPenanggungJawab: payload.PekerjaanPenanggungJawab,
		KontakPenanggungJawab:    payload.KontakPenanggungJawab,
		HubunganPenanggungJawab:  payload.HubunganPenanggungJawab,
		AlamatPenanggungJawab:    payload.AlamatPenanggungJawab,
		StatusMeninggal:          payload.StatusMeninggal,
		FotoPasien:               payload.FotoPasien,
		FotoIdentitas:            payload.FotoIdentitas,
		StandarPelayanan:         payload.StandarPelayanan,
		Kelas:                    payload.Kelas,
		Referensi:                payload.Referensi,
		NoReferensi:              payload.NoReferensi,
		JenisPelayanan:           payload.JenisPelayanan,
		KdCaraBayar:              payload.KdCaraBayar,
		CaraBayar:                payload.CaraBayar,
		NoRekening:               payload.NoRekening,
		Biometric:                payload.Biometric,
		NoSep:                    payload.NoSep,
		NotifikasiSep:            payload.NotifikasiSep,
		PihakKerjasama:           payload.PihakKerjasama,
		NomorPeserta:             payload.NomorPeserta,
		FotoURLPasien:            payload.FotoURLPasien,
		FotoURLIdentitas:         payload.FotoURLIdentitas,
		CreatedAt:                time.Now(),
	}

	log.Printf("Saving to database: %+v", simpanData)

	if err := service.conn.Create(&simpanData).Error; err != nil {
		log.Printf("gagal menyimpan data rehabilitasi medis ke database: %v", err)
	}
}

func (service *pasienRehabilitasiMedisNatsService) SubscribeToRehabilitasiMedis() {
	topics := "pendaftaran-rehabilitasi-medis"

	sub, err := service.js.Subscribe(topics, func(m *nats.Msg) {
		var payload PayloadPasienRehabilitasiMedis
		if err := json.Unmarshal(m.Data, &payload); err != nil {
			log.Printf("Error unmarshalling message: %v", err)
			return
		}
		service.CreateRehabilitasiMedis(payload)
	})
	if err != nil {
		log.Fatalf("Error subscribing to NATS: %v dengan topic: %s", err, topics)
	}
	defer sub.Unsubscribe()
}
