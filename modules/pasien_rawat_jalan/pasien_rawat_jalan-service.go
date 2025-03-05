package pasien_rawat_jalan

import (
	"be-erm/modules/simrs_client"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatJalanService interface {
	GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalRegistrasi string) ([]PasienRawatJalan, int64, error)
	GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string) ([]PasienRawatJalan, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error)
	SendStatus(noRegistrasi string) error
	GetAllPatientsCount(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi string) (map[string]interface{}, error)
	GetByKodeBooking(kodeBooking, noRegistrasi string, statusKedatangan, statusSelesaiLayanan *bool) (PasienRawatJalan, error)
}

type pasienRawatJalanService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienRawatJalanService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienRawatJalanService {
	return &pasienRawatJalanService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienRawatJalanService) GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalRegistrasi string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ? AND status_kedatangan = ?", false, true)

	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if KDDokter != 0 {
		query = query.Where("kd_dokter = ?", KDDokter)
	}
	if Dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+Dokter+"%")
	}
	if KDDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", KDDokterBpjs)
	}
	if KDUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", KDUnitLayanan)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instalasi = ?", KDInstansi)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&admLayanans).Error
	if err != nil {
		return nil, 0, err
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ?", true)

	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if KDDokter != 0 {
		query = query.Where("kd_dokter = ?", KDDokter)
	}
	if Dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+Dokter+"%")
	}
	if KDDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", KDDokterBpjs)
	}
	if KDUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", KDUnitLayanan)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instansi = ?", KDInstansi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&admLayanans).Error
	if err != nil {
		return nil, 0, err
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	waktuSelesai := time.Now().Format("2006-01-02 15:04:05")
	jenisResep := ""

	result := tx.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(map[string]interface{}{
			"status_selesai_layanan": true,
			"waktu_selesai_layanan":  waktuSelesai,
		})

	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	var orderObat struct {
		NomorResep          string
		NomorAntrianFarmasi string
		Catatan             string
	}
	err := s.db.Table("erm.order_obat").
		Select("nomor_resep, nomor_antrian_farmasi").
		Where("no_registrasi = ?", noRegistrasi).
		Take(&orderObat).Error

	hasOrderObat := !errors.Is(err, gorm.ErrRecordNotFound)
	log.Printf("[INFO] No Registrasi: %s - Has Order Obat: %v", noRegistrasi, hasOrderObat)

	if hasOrderObat {
		var hasRacikan, hasNonRacikan bool
		var count int64

		s.db.Table("erm.order_obat_racikan").
			Where("nomor_resep = ?", orderObat.NomorResep).
			Count(&count)
		hasRacikan = count > 0
		log.Printf("[INFO] Nomor Resep: %s - Has Racikan: %v (count: %d)", orderObat.NomorResep, hasRacikan, count)

		s.db.Table("erm.order_obat_non_racikan").
			Where("nomor_resep = ?", orderObat.NomorResep).
			Count(&count)
		hasNonRacikan = count > 0
		log.Printf("[INFO] Nomor Resep: %s - Has Non-Racikan: %v (count: %d)", orderObat.NomorResep, hasNonRacikan, count)

		// Jika ada obat, tambahkan ke antrian farmasi
		if hasRacikan || hasNonRacikan {
			if hasRacikan && hasNonRacikan {
				jenisResep = "racikan"
			} else if hasRacikan {
				jenisResep = "racikan"
			} else if hasNonRacikan {
				jenisResep = "non racikan"
			}
			log.Printf("[INFO] Jenis Resep yang akan dikirim: %s", jenisResep)

			if pasien.KodeBooking != "" && jenisResep != "" {
				// Ekstrak 3 digit terakhir dari nomor antrian farmasi
				nomorAntrean := 0
				if orderObat.NomorAntrianFarmasi != "" {
					// Log nomor antrian farmasi original
					log.Printf("[INFO] Nomor Antrian Farmasi Original: %s", orderObat.NomorAntrianFarmasi)

					// Hapus semua karakter non-digit
					numStr := strings.Map(func(r rune) rune {
						if r >= '0' && r <= '9' {
							return r
						}
						return -1
					}, orderObat.NomorAntrianFarmasi)
					log.Printf("[INFO] Nomor Antrian setelah filter digit: %s", numStr)

					// Ambil 3 digit terakhir
					if len(numStr) > 3 {
						numStr = numStr[len(numStr)-3:]
					}
					log.Printf("[INFO] 3 digit terakhir: %s", numStr)

					if num, err := strconv.Atoi(numStr); err == nil {
						nomorAntrean = num
						log.Printf("[INFO] Nomor Antrean final: %d", nomorAntrean)
					} else {
						log.Printf("[ERROR] Konversi nomor antrian gagal: %v", err)
					}
				}

				// Tambah antrian farmasi with catatan
				payload := simrs_client.TambahAntrianFarmasiPayload{
					Kodebooking:  pasien.KodeBooking,
					Jenisresep:   jenisResep,
					Nomorantrean: nomorAntrean,
					Keterangan:   jenisResep,
				}
				log.Printf("[INFO] Mengirim payload antrian farmasi: %+v", payload)

				if err := s.simrs.TambahAntrianFarmasi(payload); err != nil {
					log.Printf("[ERROR] Gagal tambah antrian farmasi: %v", err)
					log.Printf("[INFO] Melanjutkan ke proses update waktu antrian meskipun gagal tambah antrian farmasi")
				}
			} else {
				log.Printf("[INFO] Skip tambah antrian farmasi - KodeBooking: %s, JenisResep: %s",
					pasien.KodeBooking, jenisResep)
			}
		} else {
			log.Printf("[INFO] Skip tambah antrian farmasi - tidak ada obat racikan/non-racikan")
		}
	}

	// Tambah log sebelum cek kode booking
	log.Printf("[INFO] Checking kode booking untuk update waktu antrian: '%s'", pasien.KodeBooking)

	if pasien.KodeBooking != "" {
		log.Printf("[INFO] Mencoba update waktu antrian untuk kode booking: %s", pasien.KodeBooking)
		log.Printf("[INFO] JenisResep yang akan dikirim ke update waktu: '%s'", jenisResep)

		payload := simrs_client.UpdateWaktuAntrianPayload{
			Kodebooking: pasien.KodeBooking,
			Taskid:      5,
			Waktu:       time.Now().UnixMilli(),
			Jenisresep:  jenisResep,
		}

		log.Printf("[INFO] Mengirim payload update waktu antrian: %+v", payload)
		if err := s.simrs.UpdateWaktuAntrian(payload); err != nil {
			log.Printf("[ERROR] Gagal update waktu antrian: %v", err)
			tx.Rollback()
			return fmt.Errorf("gagal update waktu antrian: %v", err)
		}
		log.Printf("[INFO] Berhasil update waktu antrian dengan jenisresep: %s", jenisResep)
	} else {
		log.Printf("[INFO] Skip update waktu antrian - kode booking kosong")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	return nil
}

func (s *pasienRawatJalanService) GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error) {
	var pasien PasienRawatJalan

	if noRegistrasi == "" {
		return pasien, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	err := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		return pasien, fmt.Errorf("pasien dengan no_registrasi %s tidak ditemukan: %v", noRegistrasi, err)
	}

	return pasien, nil
}

func (s *pasienRawatJalanService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRawatJalanStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		KodeBooking:          pasien.KodeBooking,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("rawat.jalan.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.jalan.status: %v", err)
	}

	return nil
}

func (s *pasienRawatJalanService) GetAllPatientsCount(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi string) (map[string]interface{}, error) {
	totalSelesai := int64(0)
	totalBelumSelesai := int64(0)
	var nextPatient string
	var antreanPanggil string

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_hemodialisa",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_mcu",
		"erm.pasien_radiologi",
		"erm.pasien_radioterapi",
	}

	var earliestTime *time.Time

	for _, table := range tables {
		var selesai, belumSelesai int64

		err := s.db.Table(table).
			Where("status_selesai_layanan = ?", true).
			Scopes(filterByParams(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi)).
			Count(&selesai).Error
		if err != nil {
			return nil, fmt.Errorf("Gagal menghitung pasien selesai di tabel %s: %v", table, err)
		}
		totalSelesai += selesai

		err = s.db.Table(table).
			Where("status_selesai_layanan = ?", false).
			Scopes(filterByParams(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi)).
			Count(&belumSelesai).Error
		if err != nil {
			return nil, fmt.Errorf("Gagal menghitung pasien belum selesai di tabel %s: %v", table, err)
		}
		totalBelumSelesai += belumSelesai

		var patient PasienRawatJalan
		err = s.db.Table(table).
			Where("status_selesai_layanan = ? AND status_kedatangan = ?", false, true).
			Scopes(filterByParams(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi)).
			Order("created_at ASC").
			First(&patient).Error
		if err == nil {
			if earliestTime == nil || patient.CreatedAt.Before(*earliestTime) {
				nextPatient = patient.NoRegistrasi
				antreanPanggil = patient.NomorAntrianPoli
				earliestTime = &patient.CreatedAt
			}
		}
	}

	return map[string]interface{}{
		"totalantrean":    totalSelesai + totalBelumSelesai,
		"no_registrasi":   nextPatient,
		"sisaantrean":     totalBelumSelesai,
		"antrian_selesai": totalSelesai,
		"antreanpanggil":  antreanPanggil,
	}, nil
}

func filterByParams(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if kdUnitBpjs != "" {
			db = db.Where("kd_unit_bpjs = ?", kdUnitBpjs)
		}
		if kdDokterBpjs != "" {
			db = db.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
		}
		if tanggalRegistrasi != "" {
			db = db.Where("tanggal_registrasi = ?", tanggalRegistrasi)
		}
		return db
	}
}

func (s *pasienRawatJalanService) GetByKodeBooking(kodeBooking, noRegistrasi string, statusKedatangan, statusSelesaiLayanan *bool) (PasienRawatJalan, error) {
	var pasien PasienRawatJalan

	if kodeBooking == "" && noRegistrasi == "" {
		return pasien, fmt.Errorf("kode_booking atau no_registrasi harus diisi")
	}

	query := s.db.Model(&PasienRawatJalan{})

	if kodeBooking != "" {
		query = query.Where("kode_booking = ?", kodeBooking)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if statusKedatangan != nil {
		query = query.Where("status_kedatangan = ?", *statusKedatangan)
	}

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	err := query.First(&pasien).Error
	if err != nil {
		return pasien, fmt.Errorf("pasien tidak ditemukan: %v", err)
	}

	return pasien, nil
}
