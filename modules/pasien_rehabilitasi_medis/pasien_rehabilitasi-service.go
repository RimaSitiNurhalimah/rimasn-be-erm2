package pasienrehabilitasimedis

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

type PasienRehabilitasiMedisService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	UpdateStatus(noRegistrasi string, status PasienRehabilitasiMedisStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRehabilitasiMedis, error)
	SendStatus(noRegistrasi string) error
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error)
}

type pasienRehabilitasiMedisService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienRehabilitasiMedisService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienRehabilitasiMedisService {
	return &pasienRehabilitasiMedisService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienRehabilitasiMedisService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRehabilitasiMedis{}).
		Select(`
			pasien_rehabilitasi_medis.*,
			(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as cppt,
			(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_radiologi,
			(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_lab,
			(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_obat,
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as diagnosa_dokter,
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as diagnosa_perawat,
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan_cppt_dokter,
			(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan_cppt_perawat,
			(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_bhp,
			(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_amhp,
			(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan,
			(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as asesmen_awal_medis,
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi)
			) as koding
		`)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRehabilitasiMedis {
		billingResp, err := s.simrs.GetBillingStatus(pasienRehabilitasiMedis[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRehabilitasiMedis[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRehabilitasiMedis[i].StatusBilling = "lengkap"
			} else {
				pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (s *pasienRehabilitasiMedisService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienRehabilitasiMedis{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("status_layanan = ?", statusLayanan)
	}
	if kdUnitLayanan != "" {
		baseQuery = baseQuery.Where("kd_unit_layanan = ?", kdUnitLayanan)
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
			return 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	todayQuery := s.db.Model(&PasienRehabilitasiMedis{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	belumKonfirmasiQuery := s.db.Model(&PasienRehabilitasiMedis{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	sudahKonfirmasiQuery := s.db.Model(&PasienRehabilitasiMedis{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ?", true).Count(&sudahKonfirmasi)

	selesaiQuery := s.db.Model(&PasienRehabilitasiMedis{})
	selesaiQuery.Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true).Count(&selesai)

	query := baseQuery.Session(&gorm.Session{}).
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	return totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRehabilitasiMedisService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRehabilitasiMedis{}).
		Select(`
	pasien_rehabilitasi_medis.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rehabilitasi_medis.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi)
	) as koding
`).Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}
	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRehabilitasiMedis {
		billingResp, err := s.simrs.GetBillingStatus(pasienRehabilitasiMedis[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRehabilitasiMedis[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRehabilitasiMedis[i].StatusBilling = "lengkap"
			} else {
				pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (s *pasienRehabilitasiMedisService) UpdateStatus(noRegistrasi string, status PasienRehabilitasiMedisStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if status.TanggalPulang == "" {
		return fmt.Errorf("tanggal pulang tidak boleh kosong")
	}

	// Ambil data pasien terlebih dahulu untuk mengecek waktu_selesai_layanan
	var pasien PasienRehabilitasiMedis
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
		Where("no_registrasi = ?", noRegistrasi).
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

	result := tx.Model(&PasienRehabilitasiMedis{}).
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

		// Untuk rehabilitasi medis, selalu gunakan onsite karena tidak ada field daftar
		// atau bisa disesuaikan dengan kebutuhan bisnis
		if true { // Asumsi selalu onsite untuk rehabilitasi medis
			statusPendaftaran, err := s.simrs.GetStatusPendaftaran(1)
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
		}
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	return nil
}

func (s *pasienRehabilitasiMedisService) GetByNoRegistrasi(noRegistrasi string) (*PasienRehabilitasiMedis, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRehabilitasiMedis
	err := s.db.Model(&PasienRehabilitasiMedis{}).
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

func (s *pasienRehabilitasiMedisService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRehabilitasiMedis
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRehabilitasiMedisStatus{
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

	_, err = s.nc.Request("pasien.rehabilitasi.medis.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.rehabilitasi.medis.status: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
	}

	return nil
}

func (s *pasienRehabilitasiMedisService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRehabilitasiMedis{}).
		Select(`
			pasien_rehabilitasi_medis.*,
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rehabilitasi_medis.no_registrasi)
			) as koding
		`).Where("status_kedatangan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", true, "batal")

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if len(kdUnitLayananArray) > 0 {
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRehabilitasiMedis {
		billingResp, err := s.simrs.GetBillingStatus(pasienRehabilitasiMedis[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRehabilitasiMedis[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRehabilitasiMedis[i].StatusBilling = "lengkap"
			} else {
				pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRehabilitasiMedis[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (s *pasienRehabilitasiMedisService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_layanan":         "proses",
		"status_selesai_layanan": false,
	}

	result := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return nil
}

func (s *pasienRehabilitasiMedisService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	_, err := s.simrs.BatalPendaftaranRehab(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal membatalkan pendaftaran di SIMRS: %v", err)
	}

	updates := map[string]interface{}{
		"status_layanan":    "batal",
		"status_kedatangan": false,
	}

	result := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	return nil
}

func (s *pasienRehabilitasiMedisService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRehabilitasiMedis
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

	result := s.db.Model(&PasienRehabilitasiMedis{}).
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
