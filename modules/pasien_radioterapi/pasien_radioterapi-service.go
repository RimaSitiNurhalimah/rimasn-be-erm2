package pasienradioterapi

import (
	"be-erm/modules/simrs_client"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadioterapiService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRadioterapi, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	UpdateStatus(noRegistrasi string, status PasienRadioterapiStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienRadioterapi, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRadioterapi, error)
	SendStatus(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRadioterapi, int64, error)
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
}

type pasienRadioterapiService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienRadioterapiService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienRadioterapiService {
	return &pasienRadioterapiService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienRadioterapiService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRadioterapi, int64, error) {

	var pasienRadioterapi []PasienRadioterapi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	baseQuery := s.db.Model(&PasienRadioterapi{})

	if statusSelesaiLayanan != nil {
		baseQuery = baseQuery.Where("pasien_radioterapi.status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		baseQuery = baseQuery.Where("pasien_radioterapi.status_selesai_layanan = ? AND (pasien_radioterapi.status_layanan != ? OR pasien_radioterapi.status_layanan IS NULL OR pasien_radioterapi.status_layanan = '' OR pasien_radioterapi.status_layanan = 'proses')", false, "batal")
	}

	if kdDokter > 0 {
		baseQuery = baseQuery.Where("pasien_radioterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("pasien_radioterapi.dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("pasien_radioterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_radioterapi.nama_pasien) LIKE LOWER(?) OR pasien_radioterapi.no_rm LIKE ? OR pasien_radioterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("pasien_radioterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("pasien_radioterapi.kd_instalasi = ?", kdInstalasi)
	}
	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_radioterapi.cara_bayar) = ?", strings.ToLower(caraBayar))
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("pasien_radioterapi.status_layanan = ?", statusLayanan)
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("pasien_radioterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(pasien_radioterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
			pasien_radioterapi.*,
			COALESCE(cppt_count.count, 0) as cppt,
			COALESCE(radiologi_count.count, 0) as order_radiologi,
			COALESCE(lab_count.count, 0) as order_lab,
			COALESCE(obat_count.count, 0) as order_obat,
			COALESCE(diagnosa_dokter_count.count, 0) as diagnosa_dokter,
			COALESCE(diagnosa_perawat_count.count, 0) as diagnosa_perawat,
			COALESCE(tindakan_cppt_dokter_count.count, 0) as tindakan_cppt_dokter,
			COALESCE(tindakan_cppt_perawat_count.count, 0) as tindakan_cppt_perawat,
			COALESCE(bhp_count.count, 0) as order_bhp,
			COALESCE(amhp_count.count, 0) as order_amhp,
			COALESCE(tindakan_count.count, 0) as tindakan,
			COALESCE(asesmen_count.count, 0) as asesmen_awal_medis,
			COALESCE(koding_count.count, 0) as koding
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.cppt 
				GROUP BY no_registrasi
			) cppt_count ON cppt_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_radiologi 
				GROUP BY no_registrasi
			) radiologi_count ON radiologi_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_lab 
				GROUP BY no_registrasi
			) lab_count ON lab_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_obat 
				GROUP BY no_registrasi
			) obat_count ON obat_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder 
				GROUP BY noregistrasi
			) diagnosa_dokter_count ON diagnosa_dokter_count.noregistrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder_perawat 
				GROUP BY noregistrasi
			) diagnosa_perawat_count ON diagnosa_perawat_count.noregistrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_dokter 
				GROUP BY noregistrasi
			) tindakan_cppt_dokter_count ON tindakan_cppt_dokter_count.noregistrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_perawat 
				GROUP BY noregistrasi
			) tindakan_cppt_perawat_count ON tindakan_cppt_perawat_count.noregistrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_bhp 
				GROUP BY no_registrasi
			) bhp_count ON bhp_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_amhp 
				GROUP BY no_registrasi
			) amhp_count ON amhp_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.tindakan 
				GROUP BY no_registrasi
			) tindakan_count ON tindakan_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.asesmen_awal_medis 
				GROUP BY no_registrasi
			) asesmen_count ON asesmen_count.no_registrasi = pasien_radioterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT COALESCE(tindakan_count.no_registrasi, diagnosa_count.no_registrasi) as no_registrasi,
					GREATEST(
						COALESCE(tindakan_count.count, 0),
						COALESCE(diagnosa_count.count, 0)
					) as count
				FROM (
					SELECT no_registrasi, COUNT(*) as count 
					FROM erm.tindakan_cppt_dokter_rekam_medik 
					GROUP BY no_registrasi
				) tindakan_count
				FULL OUTER JOIN (
					SELECT no_registrasi, COUNT(*) as count 
					FROM erm.diagnosa_sekunder_rekam_medik 
					GROUP BY no_registrasi
				) diagnosa_count ON tindakan_count.no_registrasi = diagnosa_count.no_registrasi
			) koding_count ON koding_count.no_registrasi = pasien_radioterapi.no_registrasi
		`)

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienRadioterapi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadioterapi, totalRow, nil
}

func (s *pasienRadioterapiService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienRadioterapi{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("kd_instalasi = ?", kdInstalasi)
	}
	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("status_layanan = ?", statusLayanan)
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	todayQuery := baseQuery.Session(&gorm.Session{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	belumKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	sudahKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ? AND status_layanan = ?", true, "proses").Count(&sudahKonfirmasi)

	selesaiQuery := baseQuery.Session(&gorm.Session{})
	selesaiQuery.Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true).Count(&selesai)

	query := baseQuery.Session(&gorm.Session{}).
		Where("pasien_radioterapi.status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("pasien_radioterapi.status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("pasien_radioterapi.status_selesai_layanan = ? AND (pasien_radioterapi.status_layanan != ? OR pasien_radioterapi.status_layanan IS NULL OR pasien_radioterapi.status_layanan = '' OR pasien_radioterapi.status_layanan = 'proses')", false, "batal")
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	return totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRadioterapiService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienRadioterapi, int64, error) {
	var pasienRadioterapi []PasienRadioterapi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRadioterapi{}).
		Where("(pasien_radioterapi.status_selesai_layanan = ? OR pasien_radioterapi.status_layanan = ?) AND pasien_radioterapi.status_kedatangan = ?", true, "selesai", true)

	if kdDokter > 0 {
		query = query.Where("pasien_radioterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("pasien_radioterapi.dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("pasien_radioterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(pasien_radioterapi.nama_pasien) LIKE LOWER(?) OR pasien_radioterapi.no_rm LIKE ? OR pasien_radioterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		query = query.Where("pasien_radioterapi.status_layanan = ?", statusLayanan)
	}

	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("pasien_radioterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		query = query.Where("pasien_radioterapi.kd_instalasi = ?", kdInstalasi)
	}
	if statusLayanan != "" {
		query = query.Where("pasien_radioterapi.status_layanan = ?", statusLayanan)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("pasien_radioterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(pasien_radioterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("pasien_radioterapi.created_at ASC").Find(&pasienRadioterapi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadioterapi, totalRow, nil
}

func (s *pasienRadioterapiService) UpdateStatus(noRegistrasi string, status PasienRadioterapiStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if status.TanggalPulang == "" {
		return fmt.Errorf("tanggal pulang tidak boleh kosong")
	}

	// Ambil data pasien terlebih dahulu untuk mengecek waktu_selesai_layanan
	var pasien PasienRadioterapi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Cek apakah waktu_selesai_layanan sudah ada di database
	waktuSelesai := time.Now().Format("2006-01-02 15:04:05")
	updates := map[string]interface{}{
		"status_selesai_layanan": true,
		"tanggal_pulang":         status.TanggalPulang,
		"nomor_surat_meninggal":  status.NomorSuratMeninggal,
		"tanggal_meninggal":      status.TanggalMeninggal,
		"nomor_lp":               status.NomorLp,
		"keterangan":             status.Keterangan,
		"sebab_meninggal":        status.SebabMeninggal,
		"status_pulang":          status.StatusPulang,
		"selesai_dengan":         status.SelesaiDengan,
		"status_layanan":         "selesai",
	}

	// Hanya update waktu_selesai_layanan jika belum ada di database
	if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
		updates["waktu_selesai_layanan"] = waktuSelesai
		log.Printf("[INFO] Update waktu_selesai_layanan untuk no_registrasi %s: %s", noRegistrasi, waktuSelesai)
	} else {
		log.Printf("[INFO] Skip update waktu_selesai_layanan untuk no_registrasi %s karena sudah ada: %s", noRegistrasi, pasien.WaktuSelesaiLayanan)
	}

	jenisResep := ""

	var orderObat struct {
		NomorResep          string
		NomorAntrianFarmasi string
		Catatan             string
	}
	err := s.db.Table("erm.order_obat").
		Select("nomor_resep, nomor_antrian_farmasi").
		Where("pasien_radioterapi.no_registrasi = ?", noRegistrasi).
		Take(&orderObat).Error

	hasOrderObat := !errors.Is(err, gorm.ErrRecordNotFound)
	if hasOrderObat {
		var hasRacikan, hasNonRacikan bool
		var count int64

		s.db.Table("erm.order_obat_racikan").
			Where("nomor_resep = ?", orderObat.NomorResep).
			Count(&count)
		hasRacikan = count > 0

		s.db.Table("erm.order_obat_non_racikan").
			Where("nomor_resep = ?", orderObat.NomorResep).
			Count(&count)
		hasNonRacikan = count > 0

		if hasRacikan || hasNonRacikan {
			if hasRacikan {
				jenisResep = "Racikan"
			} else if hasNonRacikan {
				jenisResep = "Non racikan"
			}
		}
	}

	result := tx.Model(&PasienRadioterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	if pasien.KodeBooking != "" && (pasien.CaraBayar == "BPJS" || pasien.CaraBayar == "bpjs" || pasien.CaraBayar == "Bpjs") {
		log.Printf("[INFO] Mencoba update waktu antrian untuk kode booking: %s", pasien.KodeBooking)
		log.Printf("[INFO] JenisResep yang akan dikirim ke update waktu: '%s'", jenisResep)

		// Gunakan field daftar untuk menentukan apakah onsite atau online
		if pasien.Daftar == "onsite" || pasien.Daftar == "Onsite" || pasien.Daftar == "ONSITE" {
			statusPendaftaran, err := s.simrs.GetStatusPendaftaran(5)
			if err != nil {
				log.Printf("[ERROR] Gagal mendapatkan status pendaftaran: %v", err)
			} else if statusPendaftaran.Status == "on" || statusPendaftaran.Status == "On" {
				// cek history antrian
				historyResp, err := s.simrs.GetCekHistoryTambahAntrian(pasien.KodeBooking)
				if err != nil {
					log.Printf("[ERROR] Gagal mengecek history antrian: %v", err)
				}

				// kirim task 5 jika ada history
				if historyResp.TotalRow > 0 && historyResp.Data[0].Code == 200 {
					payload := simrs_client.UpdateWaktuAntrianPayload{
						Kodebooking: pasien.KodeBooking,
						Taskid:      5,
						Waktu:       time.Now().UnixMilli(),
						Jenisresep:  jenisResep,
					}

					log.Printf("[INFO] Mengirim payload update waktu antrian: %+v", payload)
					response, err := s.simrs.UpdateWaktuAntrian(payload)

					status := "failed"
					if response != nil && response.Metadata.Code == 200 {
						status = "success"
					}

					taskStatus := simrs_client.TaskStatusPayload{
						KodeBooking: pasien.KodeBooking,
						TaskId:      5,
						Waktu:       time.Now().UnixMilli(),
						JenisResep:  jenisResep,
						Message:     response.Metadata.Message,
						Code:        response.Metadata.Code,
						Status:      status,
					}

					if err != nil {
						if strings.Contains(err.Error(), "201") {
							log.Printf("[WARN] Update waktu antrian gagal: %v", err)
						} else {
							tx.Rollback()
							log.Printf("[ERROR] Gagal update waktu antrian: %v", err)
							return fmt.Errorf("gagal update waktu antrian: %v", err)
						}
					} else if response != nil && response.Metadata.Code == 201 {
					} else {
						log.Printf("[INFO] Berhasil update waktu antrian dengan jenisresep: %s", jenisResep)
					}

					if err := s.simrs.CreateTaskStatus(taskStatus); err != nil {
						log.Printf("[ERROR] Gagal mengirim task status: %v", err)
					}

					time.Sleep(1 * time.Second)

					// hanya tambah antrian farmasi jika ada history dan ada data farmasi
					if historyResp.TotalRow > 0 && hasOrderObat && jenisResep != "" {
						nomorAntrean := 0
						if orderObat.NomorAntrianFarmasi != "" {
							numStr := strings.Map(func(r rune) rune {
								if r >= '0' && r <= '9' {
									return r
								}
								return -1
							}, orderObat.NomorAntrianFarmasi)

							if len(numStr) > 3 {
								numStr = numStr[len(numStr)-3:]
							}

							if num, err := strconv.Atoi(numStr); err == nil {
								nomorAntrean = num
							}
						}

						payload := simrs_client.TambahAntrianFarmasiPayload{
							Kodebooking:  pasien.KodeBooking,
							Jenisresep:   jenisResep,
							Nomorantrean: nomorAntrean,
							Keterangan:   "minum sesuai anjuran dokter",
						}
						log.Printf("[INFO] Mengirim payload antrian farmasi: %+v", payload)

						if err := s.simrs.TambahAntrianFarmasi(payload); err != nil {
							log.Printf("[ERROR] Gagal tambah antrian farmasi: %v", err)
							// lanjutkan eksekusi meskipun ada error
						} else {
							log.Printf("[INFO] Berhasil menambahkan antrian farmasi")
						}
					} else if historyResp.TotalRow == 0 {
						log.Printf("[INFO] Skip tambah antrian farmasi karena sudah ada di history antrian (total_row: %d)", historyResp.TotalRow)
					}
				}
			}
		} else {
			log.Printf("[INFO] Skip update waktu antrian karena daftar bukan onsite: %s", pasien.Daftar)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	return nil
}

func (s *pasienRadioterapiService) GetByNoRegistrasi(noRegistrasi string) (*PasienRadioterapi, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadioterapi
	err := s.db.Model(&PasienRadioterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}

func (s *pasienRadioterapiService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadioterapi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRadioterapiStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusLayanan:        pasien.StatusLayanan,
		TanggalPulang:        pasien.TanggalPulang,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("pasien.radioterapi.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.radioterapi.status: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
	}

	return nil
}

func (s *pasienRadioterapiService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRadioterapi, int64, error) {
	var pasienRadioterapi []PasienRadioterapi
	var totalRow int64

	baseQuery := s.db.Model(&PasienRadioterapi{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if statusLayanan != "" {
		baseQuery = baseQuery.Where("status_layanan = ?", statusLayanan)
	}

	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("kd_instalasi = ?", kdInstalasi)
	}

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
		pasien_radioterapi.*,
		GREATEST(
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_radioterapi.no_registrasi),
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_radioterapi.no_registrasi)
		) as koding
		`).
		Where("status_kedatangan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", true, "batal")

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienRadioterapi).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRadioterapi {
		billingResp, err := s.simrs.GetBillingStatus(pasienRadioterapi[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRadioterapi[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRadioterapi[i].StatusBilling = "lengkap"
			} else {
				pasienRadioterapi[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRadioterapi[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRadioterapi, totalRow, nil
}

func (s *pasienRadioterapiService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_kedatangan":      true,
		"status_layanan":         "proses",
		"status_selesai_layanan": false,
	}

	result := s.db.Model(&PasienRadioterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	return nil
}

func (s *pasienRadioterapiService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	response, err := s.simrs.BatalPendaftaranRadioterapi(noRegistrasi)
	if err != nil {
		return err
	}

	if response == nil {
		return fmt.Errorf("response dari SIMRS kosong")
	}

	updates := map[string]interface{}{
		"status_layanan":         "batal",
		"status_selesai_layanan": false,
	}

	result := s.db.Model(&PasienRadioterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status di database lokal: %v", result.Error)
	}

	return nil
}

func (s *pasienRadioterapiService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadioterapi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	// Cek apakah waktu_selesai_layanan sudah ada
	if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
		return fmt.Errorf("tidak dapat menyelesaikan layanan dari sini karena belum pernah selesai layanan, ini untuk yang sudah pernah selesai layanan")
	}

	updates := map[string]interface{}{
		"status_selesai_layanan": true,
		"status_layanan":         "selesai",
	}

	result := s.db.Model(&PasienRadioterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	log.Printf("[INFO] Berhasil menyelesaikan layanan untuk no_registrasi %s", noRegistrasi)
	return nil
}
