package pasienigd

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm"
)

type PasienIGDNatsService interface {
	CreateIGD(payload PayloadPasienIgd)
	CreatePasienTriase(payload PayloadPasienIgd)
}

type pasienIGDNatsService struct {
	conn *gorm.DB
}

func NewPasienIGDNatsService(db *gorm.DB) PasienIGDNatsService {
	return &pasienIGDNatsService{
		conn: db,
	}
}

func (service *pasienIGDNatsService) CreatePasienTriase(payload PayloadPasienIgd) {
	var existingPasien PasienIgd
	if err := service.conn.Table("erm.pasien_igd").
		Where("nomor_triase = ?", payload.NomorTriase).
		First(&existingPasien).Error; err == nil {

		if existingPasien.NoRegistrasi == payload.NoRegistrasi {
			log.Printf("No registrasi %s sudah terdaftar untuk triase %s",
				payload.NoRegistrasi, payload.NomorTriase)
			return
		}

		if existingPasien.NoRegistrasi != "" {
			log.Printf("nomor triase %s sudah memiliki no registrasi: %s",
				payload.NomorTriase, existingPasien.NoRegistrasi)
			return
		}

		updateData := map[string]interface{}{
			"no_registrasi": payload.NoRegistrasi,
			"updated_at":    time.Now(),
		}

		if err := service.conn.Table("erm.pasien_igd").
			Where("nomor_triase = ?", payload.NomorTriase).
			Updates(updateData).Error; err != nil {
			log.Printf("gagal update data triase: %v", err)
			return
		}
		log.Printf("Data triase berhasil diupdate: %s dengan no_registrasi: %s",
			payload.NomorTriase, payload.NoRegistrasi)
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("Error saat mengecek nomor triase: %v", err)
		return
	}

	sumberKedatangan := "triase"
	simpanData := PasienIgd{
		NoRegistrasi:      payload.NoRegistrasi,
		TanggalRegistrasi: payload.TanggalRegistrasi,
		NomorTriase:       payload.NomorTriase,
		SumberKedatangan:  sumberKedatangan,
		NamaAlias:         payload.NamaAlias,
		NIK:               payload.NIK,
		KdJenisKelamin:    payload.KdJenisKelamin,
		JenisKelamin:      payload.JenisKelamin,
	}
	log.Printf("Saving to database: %+v", simpanData)
	if err := service.conn.Create(&simpanData).Error; err != nil {
		log.Printf("gagal menyimpan data IGD ke database: %v", err)
	}
}

func (service *pasienIGDNatsService) CreateIGD(payload PayloadPasienIgd) {
	var existingPasien PasienIgd
	err := service.conn.Where("no_registrasi = ?", payload.NoRegistrasi).First(&existingPasien).Error

	if err == nil {
		updateData := map[string]interface{}{
			"tanggal_registrasi":             payload.TanggalRegistrasi,
			"no_rm":                          payload.NoRm,
			"nomor_triase":                   payload.NomorTriase,
			"no_peserta_bpjs":                payload.NoPesertaBpjs,
			"nama_pasien":                    payload.NamaPasien,
			"nik":                            payload.NIK,
			"tempat_lahir":                   payload.TempatLahir,
			"tanggal_lahir":                  payload.TanggalLahir,
			"kd_jenis_kelamin":               payload.KdJenisKelamin,
			"jenis_kelamin":                  payload.JenisKelamin,
			"gol_darah":                      payload.GolDarah,
			"resus":                          payload.Resus,
			"kewarganegaraan":                payload.Kewarganegaraan,
			"kd_negara":                      payload.KdNegara,
			"negara":                         payload.Negara,
			"jns_identitas":                  payload.JnsIdentitas,
			"no_identitas":                   payload.NoIdentitas,
			"kd_suku":                        payload.KdSuku,
			"suku":                           payload.Suku,
			"bahasa":                         payload.Bahasa,
			"kd_status_pernikahan":           payload.KdStatusPernikahan,
			"status_pernikahan":              payload.StatusPernikahan,
			"kd_agama":                       payload.KdAgama,
			"agama":                          payload.Agama,
			"kd_pendidikan":                  payload.KdPendidikan,
			"pendidikan":                     payload.Pendidikan,
			"nama_ayah":                      payload.NamaAyah,
			"nama_ibu":                       payload.NamaIbu,
			"kategori_pasien":                payload.KategoriPasien,
			"kd_pekerjaan":                   payload.KdPekerjaan,
			"pekerjaan":                      payload.Pekerjaan,
			"waktu_daftar":                   payload.WaktuDaftar,
			"kd_provinsi_identitas":          payload.KdProvinsiIdentitas,
			"provinsi_identitas":             payload.ProvinsiIdentitas,
			"kd_kab_kot_identitas":           payload.KdKabKotIdentitas,
			"kab_kot_identitas":              payload.KabKotIdentitas,
			"kd_kec_identitas":               payload.KdKecIdentitas,
			"kec_identitas":                  payload.KecIdentitas,
			"kd_desa_identitas":              payload.KdDesaIdentitas,
			"desa_identitas":                 payload.DesaIdentitas,
			"rt":                             payload.RT,
			"rw":                             payload.RW,
			"alamat_identitas":               payload.AlamatIdentitas,
			"kd_pos_identitas":               payload.KdPosIdentitas,
			"telp_identitas":                 payload.TelpIdentitas,
			"kd_provinsi_domisili":           payload.KdProvinsiDomisili,
			"provinsi_domisili":              payload.ProvinsiDomisili,
			"kd_kab_kot_domisili":            payload.KdKabKotDomisili,
			"kab_kot_domisili":               payload.KabKotDomisili,
			"kd_kec_domisili":                payload.KdKecDomisili,
			"kec_domisili":                   payload.KecDomisili,
			"kd_desa_domisili":               payload.KdDesaDomisili,
			"desa_domisili":                  payload.DesaDomisili,
			"alamat_domisili":                payload.AlamatDomisili,
			"pos_domisili":                   payload.PosDomisili,
			"telp_domisili":                  payload.TelpDomisili,
			"nama_lengkap_keluarga":          payload.NamaLengkapKeluarga,
			"no_ktp_kk_keluarga":             payload.NoKtpKKKeluarga,
			"pekerjaan_keluarga":             payload.PekerjaanKeluarga,
			"kontak_keluarga":                payload.KontakKeluarga,
			"hubungan_keluarga":              payload.HubunganKeluarga,
			"alamat_keluarga":                payload.AlamatKeluarga,
			"nm_lengkap_penanggung_jawab":    payload.NmLengkapPenanggungJawab,
			"no_ktp_kk_penanggung_jawab":     payload.NoKtpKKPenanggungJawab,
			"pekerjaan_penanggung_jawab":     payload.PekerjaanPenanggungJawab,
			"kontak_penanggung_jawab":        payload.KontakPenanggungJawab,
			"hubungan_penanggung_jawab":      payload.HubunganPenanggungJawab,
			"alamat_penanggung_jawab":        payload.AlamatPenanggungJawab,
			"status_meninggal":               payload.StatusMeninggal,
			"foto_pasien":                    payload.FotoPasien,
			"foto_identitas":                 payload.FotoIdentitas,
			"kd_dokter":                      payload.KdDokter,
			"nama_dokter":                    payload.NamaDokter,
			"tanggal_masuk":                  payload.TanggalMasuk,
			"jam_masuk":                      payload.JamMasuk,
			"sarana_transportasi_kedatangan": payload.SaranaTransportasiKedatangan,
			"dikirim_oleh":                   payload.DikirimOleh,
			"diantar_oleh":                   payload.DiantarOleh,
			"saat_datang":                    payload.SaatDatang,
			"kategori_triase":                payload.KategoriTriase,
			"level_kesadaran":                payload.LevelKesadaran,
			"anamnesa":                       payload.Anamnesa,
			"diagnosa":                       payload.Diagnosa,
			"jenis_kasus":                    payload.JenisKasus,
			"penjamin":                       payload.Penjamin,
			"tanggal_kejadian":               payload.TanggalKejadian,
			"keterangan":                     payload.Keterangan,
			"suplesi":                        payload.Suplesi,
			"no_sep_suplesi":                 payload.NoSepSuplesi,
			"kd_provinsi_kejadian":           payload.KDProvinsiKejadian,
			"provinsi_kejadian":              payload.ProvinsiKejadian,
			"kd_kabkota_kejadian":            payload.KDKabkotaKejadian,
			"kabkota_kejadian":               payload.KabkotaKejadian,
			"kd_kecamatan_kejadian":          payload.KDKecamatanKejadian,
			"kecamatan_kejadian":             payload.KecamatanKejadian,
			"kd_ruangan":                     payload.KDRuangan,
			"ruangan":                        payload.Ruangan,
			"kd_kamar":                       payload.KDKamar,
			"kamar":                          payload.Kamar,
			"kd_bed":                         payload.KDBed,
			"bed":                            payload.Bed,
			"kd_cara_bayar":                  payload.KdCaraBayar,
			"cara_bayar":                     payload.CaraBayar,
			"no_rekening":                    payload.NoRekening,
			"biometric":                      payload.Biometric,
			"tujuan_kunjungan":               payload.TujuanKunjungan,
			"flag_prosedur":                  payload.FlagProsedur,
			"kode_penunjang":                 payload.KodePenunjang,
			"assesment":                      payload.Assesment,
			"no_sep":                         payload.NoSep,
			"notifikasi_sep":                 payload.NotifikasiSep,
			"pihak_kerjasama":                payload.PihakKerjasama,
			"nomor_peserta":                  payload.NomorPeserta,
			"nama_alias":                     payload.NamaAlias,
			"foto_triase":                    payload.FotoTriase,
			"foto_url_pasien":                payload.FotoURLPasien,
			"foto_url_identitas":             payload.FotoURLIdentitas,
			"foto_url_triase":                payload.FotoURLTriase,
			"kd_unit_layanan":                payload.KdUnitLayanan,
			"kd_instalasi":                   payload.KdInstalasi,
			"kd_unit_bpjs":                   payload.KdUnitBpjs,
			"standar_pelayanan":              payload.StandarPelayanan,
			"kelas":                          payload.Kelas,

			"updated_at": time.Now(),
		}

		if err := service.conn.Model(&existingPasien).Updates(updateData).Error; err != nil {
			log.Printf("Gagal memperbarui data IGD: %v", err)
			return
		}

		log.Printf("Data IGD berhasil diperbarui: %s", payload.NoRegistrasi)
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("Error saat mengecek NoRegistrasi: %v", err)
		return
	}

	sumberKedatangan := "pendaftaran"
	simpanData := PasienIgd{
		NoRegistrasi:                 payload.NoRegistrasi,
		TanggalRegistrasi:            payload.TanggalRegistrasi,
		NoRm:                         payload.NoRm,
		NomorTriase:                  payload.NomorTriase,
		NoPesertaBpjs:                payload.NoPesertaBpjs,
		NamaPasien:                   payload.NamaPasien,
		NIK:                          payload.NIK,
		TempatLahir:                  payload.TempatLahir,
		TanggalLahir:                 payload.TanggalLahir,
		KdJenisKelamin:               payload.KdJenisKelamin,
		JenisKelamin:                 payload.JenisKelamin,
		GolDarah:                     payload.GolDarah,
		Resus:                        payload.Resus,
		Kewarganegaraan:              payload.Kewarganegaraan,
		KdNegara:                     payload.KdNegara,
		Negara:                       payload.Negara,
		JnsIdentitas:                 payload.JnsIdentitas,
		NoIdentitas:                  payload.NoIdentitas,
		KdSuku:                       payload.KdSuku,
		Suku:                         payload.Suku,
		Bahasa:                       payload.Bahasa,
		KdStatusPernikahan:           payload.KdStatusPernikahan,
		StatusPernikahan:             payload.StatusPernikahan,
		KdAgama:                      payload.KdAgama,
		Agama:                        payload.Agama,
		KdPendidikan:                 payload.KdPendidikan,
		Pendidikan:                   payload.Pendidikan,
		NamaAyah:                     payload.NamaAyah,
		NamaIbu:                      payload.NamaIbu,
		KategoriPasien:               payload.KategoriPasien,
		KdPekerjaan:                  payload.KdPekerjaan,
		Pekerjaan:                    payload.Pekerjaan,
		WaktuDaftar:                  payload.WaktuDaftar,
		KdProvinsiIdentitas:          payload.KdProvinsiIdentitas,
		ProvinsiIdentitas:            payload.ProvinsiIdentitas,
		KdKabKotIdentitas:            payload.KdKabKotIdentitas,
		KabKotIdentitas:              payload.KabKotIdentitas,
		KdKecIdentitas:               payload.KdKecIdentitas,
		KecIdentitas:                 payload.KecIdentitas,
		KdDesaIdentitas:              payload.KdDesaIdentitas,
		DesaIdentitas:                payload.DesaIdentitas,
		RT:                           payload.RT,
		RW:                           payload.RW,
		AlamatIdentitas:              payload.AlamatIdentitas,
		KdPosIdentitas:               payload.KdPosIdentitas,
		TelpIdentitas:                payload.TelpIdentitas,
		KdProvinsiDomisili:           payload.KdProvinsiDomisili,
		ProvinsiDomisili:             payload.ProvinsiDomisili,
		KdKabKotDomisili:             payload.KdKabKotDomisili,
		KabKotDomisili:               payload.KabKotDomisili,
		KdKecDomisili:                payload.KdKecDomisili,
		KecDomisili:                  payload.KecDomisili,
		KdDesaDomisili:               payload.KdDesaDomisili,
		DesaDomisili:                 payload.DesaDomisili,
		AlamatDomisili:               payload.AlamatDomisili,
		PosDomisili:                  payload.PosDomisili,
		TelpDomisili:                 payload.TelpDomisili,
		NamaLengkapKeluarga:          payload.NamaLengkapKeluarga,
		NoKtpKKKeluarga:              payload.NoKtpKKKeluarga,
		PekerjaanKeluarga:            payload.PekerjaanKeluarga,
		KontakKeluarga:               payload.KontakKeluarga,
		HubunganKeluarga:             payload.HubunganKeluarga,
		AlamatKeluarga:               payload.AlamatKeluarga,
		NmLengkapPenanggungJawab:     payload.NmLengkapPenanggungJawab,
		NoKtpKKPenanggungJawab:       payload.NoKtpKKPenanggungJawab,
		PekerjaanPenanggungJawab:     payload.PekerjaanPenanggungJawab,
		KontakPenanggungJawab:        payload.KontakPenanggungJawab,
		HubunganPenanggungJawab:      payload.HubunganPenanggungJawab,
		AlamatPenanggungJawab:        payload.AlamatPenanggungJawab,
		StatusMeninggal:              payload.StatusMeninggal,
		FotoPasien:                   payload.FotoPasien,
		FotoIdentitas:                payload.FotoIdentitas,
		KdDokter:                     payload.KdDokter,
		NamaDokter:                   payload.NamaDokter,
		TanggalMasuk:                 payload.TanggalMasuk,
		JamMasuk:                     payload.JamMasuk,
		SaranaTransportasiKedatangan: payload.SaranaTransportasiKedatangan,
		DikirimOleh:                  payload.DikirimOleh,
		DiantarOleh:                  payload.DiantarOleh,
		SaatDatang:                   payload.SaatDatang,
		KategoriTriase:               payload.KategoriTriase,
		LevelKesadaran:               payload.LevelKesadaran,
		Anamnesa:                     payload.Anamnesa,
		Diagnosa:                     payload.Diagnosa,
		JenisKasus:                   payload.JenisKasus,
		Penjamin:                     payload.Penjamin,
		TanggalKejadian:              payload.TanggalKejadian,
		Keterangan:                   payload.Keterangan,
		Suplesi:                      payload.Suplesi,
		NoSepSuplesi:                 payload.NoSepSuplesi,
		KDProvinsiKejadian:           payload.KDProvinsiKejadian,
		ProvinsiKejadian:             payload.ProvinsiKejadian,
		KDKabkotaKejadian:            payload.KDKabkotaKejadian,
		KabkotaKejadian:              payload.KabkotaKejadian,
		KDKecamatanKejadian:          payload.KDKecamatanKejadian,
		KecamatanKejadian:            payload.KecamatanKejadian,
		KDRuangan:                    payload.KDRuangan,
		Ruangan:                      payload.Ruangan,
		KDKamar:                      payload.KDKamar,
		Kamar:                        payload.Kamar,
		KDBed:                        payload.KDBed,
		Bed:                          payload.Bed,
		KdCaraBayar:                  payload.KdCaraBayar,
		CaraBayar:                    payload.CaraBayar,
		NoRekening:                   payload.NoRekening,
		Biometric:                    payload.Biometric,
		TujuanKunjungan:              payload.TujuanKunjungan,
		FlagProsedur:                 payload.FlagProsedur,
		KodePenunjang:                payload.KodePenunjang,
		Assesment:                    payload.Assesment,
		NoSep:                        payload.NoSep,
		NotifikasiSep:                payload.NotifikasiSep,
		PihakKerjasama:               payload.PihakKerjasama,
		NomorPeserta:                 payload.NomorPeserta,
		NamaAlias:                    payload.Nama,
		FotoTriase:                   payload.FotoTriase,
		FotoURLPasien:                payload.FotoURLPasien,
		FotoURLIdentitas:             payload.FotoURLIdentitas,
		FotoURLTriase:                payload.FotoURLTriase,
		KdUnitLayanan:                payload.KdUnitLayanan,
		KdInstalasi:                  payload.KdInstalasi,
		KdUnitBpjs:                   payload.KdUnitBpjs,
		StandarPelayanan:             payload.StandarPelayanan,
		Kelas:                        payload.Kelas,
		SumberKedatangan:             sumberKedatangan,

		CreatedAt: time.Now(),
	}
	log.Printf("Menyimpan ke database: %+v", simpanData)

	if err := service.conn.Create(&simpanData).Error; err != nil {
		log.Printf("Gagal menyimpan data IGD ke database: %v", err)
	} else {
		log.Printf("Data IGD berhasil disimpan: %s", payload.NoRegistrasi)
	}
}
