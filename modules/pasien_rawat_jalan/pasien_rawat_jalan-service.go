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
	GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatJalan, int64, error)
	GetListBelumLengkap(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatJalan, int64, error)
	GetCount(search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, caraBayar string, tanggalRegistrasi string, statusSelesaiLayanan *bool, statusLayanan string) ([]PasienRawatJalan, int64, error)
	UpdateStatus(noRegistrasi string, status PasienRawatJalanStatus) error
	BatchUpdateStatus(payload BatchUpdateStatusPayload) (BatchUpdateStatusResponse, error)
	GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error)
	GetByNoRegistrasiALL(noRegistrasi string) (PasienRawatJalan, error)
	GetByNoReferensiALL(noReferensi string) (PasienRawatJalan, error)
	SendStatus(noRegistrasi string) error
	GetAllPatientsCount(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi string) (map[string]interface{}, error)
	GetByKodeBooking(kodeBooking, noRegistrasi string, statusKedatangan, statusSelesaiLayanan *bool) (PasienRawatJalan, error)
	UpdateStatusSpri(noSep string, statusSpri PasienRawatJalanStatusSpri) error
	UpdateKirimCasemix(payload UpdateKirimCasemixPayload) error
	GetListKhususCasemix(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatJalan, int64, error)
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
	GetStatusByNoReg(noReg string) (map[string]interface{}, error)
	BatalKirimCasemix(noRegistrasi string) error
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

func (s *pasienRawatJalanService) GetList(
	limit, offset, page int,
	search string,
	kdDokter int64,
	dokter, kdDokterBpjs, kdUnitLayanan, kdInstansi,
	tanggalAwal, tanggalAkhir, tanggalRegistrasi string, statusSelesaiLayanan *bool,
	statusLayanan string,
	caraBayar string,
) ([]PasienRawatJalan, int64, error) {
	var pasienRawatJalan []PasienRawatJalan
	var totalRow int64
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Select(`
	pasien_rawat_jalan.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_jalan.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_jalan.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_jalan.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_jalan.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_jalan.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_jalan.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.spri WHERE spri.no_registrasi = pasien_rawat_jalan.no_registrasi) as spri,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_jalan.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi)
		) as koding
		`)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if search != "" {
		if len(search) >= 10 && search[0:2] == "02" {
			query = query.Where("no_registrasi = ? OR nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				search, "%"+search+"%", "%"+search+"%", "%"+search+"%")
		} else {
			query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}
	}
	if kdDokter != 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstansi != "" {
		query = query.Where("kd_instalasi = ?", kdInstansi)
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

	// Hitung totalRow
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Jika ada search, abaikan pagination dan tampilkan semua hasil
	if search != "" {
		err = query.Order("created_at ASC").Find(&pasienRawatJalan).Error
	} else {
		// Jika tidak ada search, gunakan pagination normal
		if page > 0 {
			offset = (page - 1) * limit
		}
		err = query.Order("created_at ASC").Limit(limit).Offset(offset).Find(&pasienRawatJalan).Error
	}
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRawatJalan {
		if pasienRawatJalan[i].NoRegistrasi == "" {
			log.Printf("[WARN] Skipping empty NoRegistrasi at index %d", i)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		billingResp, err := s.simrs.GetBillingStatus(pasienRawatJalan[i].NoRegistrasi)
		if err != nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Error: %v", pasienRawatJalan[i].NoRegistrasi, err)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		if billingResp == nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Billing Response is nil", pasienRawatJalan[i].NoRegistrasi)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRawatJalan[i].StatusBilling = "lengkap"
			} else {
				pasienRawatJalan[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRawatJalan, totalRow, nil
}

func (s *pasienRawatJalanService) GetCount(
	search string,
	kdDokter int64,
	dokter, kdDokterBpjs, kdUnitLayanan, kdInstansi,
	tanggalAwal, tanggalAkhir, tanggalRegistrasi string, statusSelesaiLayanan *bool,
	statusLayanan string,
	caraBayar string,
) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if search != "" {
		// Cari berdasarkan nama pasien, no RM, atau no registrasi
		// Gunakan exact match untuk no_registrasi jika formatnya sesuai
		if len(search) >= 10 && search[0:2] == "02" {
			// Jika search terlihat seperti no_registrasi, coba exact match dulu
			query = query.Where("no_registrasi = ? OR nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				search, "%"+search+"%", "%"+search+"%", "%"+search+"%")
		} else {
			query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}
	}
	if kdDokter != 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstansi != "" {
		query = query.Where("kd_instalasi = ?", kdInstansi)
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	todayQuery := s.db.Model(&PasienRawatJalan{})
	if tanggalRegistrasi != "" {
		todayQuery = todayQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" && tanggalAkhir != "" {
		todayQuery = todayQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}
	if search != "" {
		// Cari berdasarkan nama pasien, no RM, atau no registrasi
		// Gunakan exact match untuk no_registrasi jika formatnya sesuai
		if len(search) >= 10 && search[0:2] == "02" {
			// Jika search terlihat seperti no_registrasi, coba exact match dulu
			todayQuery = todayQuery.Where("no_registrasi = ? OR nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				search, "%"+search+"%", "%"+search+"%", "%"+search+"%")
		} else {
			todayQuery = todayQuery.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}
	}
	if kdDokter != 0 {
		todayQuery = todayQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		todayQuery = todayQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		todayQuery = todayQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdUnitLayanan != "" {
		todayQuery = todayQuery.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstansi != "" {
		todayQuery = todayQuery.Where("kd_instalasi = ?", kdInstansi)
	}
	if statusLayanan != "" {
		todayQuery = todayQuery.Where("status_layanan = ?", statusLayanan)
	}
	if caraBayar != "" {
		todayQuery = todayQuery.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	belumKonfirmasiQuery := todayQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	sudahKonfirmasiQuery := todayQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ? AND status_layanan = ?", true, "proses").Count(&sudahKonfirmasi)

	totalTodayQuery := todayQuery.Session(&gorm.Session{})
	totalTodayQuery.Where("tanggal_registrasi = ? ",
		time.Now().Format("02-01-2006")).Count(&totalToday)

	selesaiQuery := todayQuery.Session(&gorm.Session{})
	selesaiQuery.Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true).Count(&selesai)

	return totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRawatJalanService) GetListBelumLengkap(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatJalan, int64, error) {
	var pasienRawatJalan []PasienRawatJalan
	var totalRow int64
	var kdUnitLayananArray []string

	if KDUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(KDUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	// Dapatkan tanggal hari ini dalam format DD-MM-YYYY
	tanggalHariIni := time.Now().Format("02-01-2006")

	query := s.db.Model(&PasienRawatJalan{}).Where("status_kedatangan = ?", true).Where("status_selesai_layanan = ?", false).Where("status_layanan = ?", "proses")

	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// Filter tanggal registrasi - prioritas: tanggalRegistrasi > tanggalAwal/tanggalAkhir > hari ini
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	} else {
		// Default: hanya pasien hari ini
		query = query.Where("tanggal_registrasi = ?", tanggalHariIni)
		log.Printf("[INFO] Filtering pasien dengan tanggal registrasi hari ini: %s", tanggalHariIni)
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
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instalasi = ?", KDInstansi)
	}

	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	if KDDokter != 0 {
		log.Printf("Filtering by KDDokter: %d", KDDokter)

		var allPasien []PasienRawatJalan
		err := query.Order("created_at asc").Find(&allPasien).Error
		if err != nil {
			return nil, 0, err
		}

		log.Printf("Loaded %d pasien dari database, mulai cek billing status", len(allPasien))

		var filteredPasien []PasienRawatJalan
		var totalFiltered int64

		for i, pasien := range allPasien {
			log.Printf("Processing pasien [%d/%d]: %s", i+1, len(allPasien), pasien.NoRegistrasi)

			billingResp, err := s.simrs.GetBillingStatus(pasien.NoRegistrasi)
			if err != nil {
				log.Printf("Gagal mendapatkan data unit billing untuk pasien %s: %v", pasien.NoRegistrasi, err)
				continue
			}

			hasMatchingBilling := false
			for _, data := range billingResp.Data {
				if data.KdPetugasMedis == KDDokter &&
					data.TipeBilling == "tindakan" &&
					(data.AsalBilling == "" || data.AsalBilling == "adm") {
					hasMatchingBilling = true
					break
				}
			}

			if hasMatchingBilling {
				filteredPasien = append(filteredPasien, pasien)
				totalFiltered++
				log.Printf("[INFO] Pasien %s memiliki data unit billing yang sesuai filter (total filtered: %d)",
					pasien.NoRegistrasi, totalFiltered)

				if len(filteredPasien) >= 5 {
					log.Printf("[INFO] Sudah dapat 5 data pasien, berhenti memproses (total filtered: %d)",
						len(filteredPasien))
					break
				}
			} else {
				log.Printf("[INFO] Pasien %s TIDAK memiliki data unit billing yang sesuai filter", pasien.NoRegistrasi)
			}
		}

		pasienRawatJalan = filteredPasien
		totalRow = totalFiltered
		log.Printf("[INFO] Total pasien yang sesuai filter: %d", totalFiltered)

		if limit > 0 {
			start := offset
			end := offset + limit
			if start >= len(filteredPasien) {
				pasienRawatJalan = []PasienRawatJalan{}
			} else if end > len(filteredPasien) {
				pasienRawatJalan = filteredPasien[start:]
			} else {
				pasienRawatJalan = filteredPasien[start:end]
			}
		}
	} else {
		err := query.Count(&totalRow).Error
		if err != nil {
			return nil, 0, err
		}

		if limit > 0 {
			query = query.Limit(limit).Offset(offset)
		}

		err = query.Order("created_at asc").Find(&pasienRawatJalan).Error
		if err != nil {
			return nil, 0, err
		}
	}

	return pasienRawatJalan, totalRow, nil
}

func (s *pasienRawatJalanService) GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, caraBayar string, tanggalRegistrasi string, statusSelesaiLayanan *bool, statusLayanan string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64
	var kdUnitLayananArray []string

	if KDUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(KDUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Select(`
	pasien_rawat_jalan.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_jalan.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_jalan.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_jalan.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_jalan.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_jalan.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_jalan.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_jalan.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.spri WHERE spri.no_registrasi = pasien_rawat_jalan.no_registrasi) as spri,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_jalan.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi)
	) as koding
`).Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true)

	if search != "" {
		// Cari berdasarkan nama pasien, no RM, atau no registrasi
		// Gunakan exact match untuk no_registrasi jika formatnya sesuai
		if len(search) >= 10 && search[0:2] == "02" {
			// Jika search terlihat seperti no_registrasi, coba exact match dulu
			query = query.Where("no_registrasi = ? OR LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?",
				search, "%"+search+"%", "%"+search+"%", "%"+search+"%")
		} else {
			query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}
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
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instalasi = ?", KDInstansi)
	}

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", statusSelesaiLayanan)
	}

	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Jika ada search, abaikan pagination dan tampilkan semua hasil
	if search != "" {
		err = query.Order("created_at asc").Find(&admLayanans).Error
	} else {
		// Jika tidak ada search, gunakan pagination normal
		if limit > 0 {
			query = query.Limit(limit).Offset(offset)
		}
		err = query.Order("created_at asc").Find(&admLayanans).Error
	}
	if err != nil {
		return nil, 0, err
	}

	for i := range admLayanans {
		billingResp, err := s.simrs.GetBillingStatus(admLayanans[i].NoRegistrasi)
		if err != nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Error: %v", admLayanans[i].NoRegistrasi, err)
			admLayanans[i].StatusBilling = "belum lengkap"
			continue
		}

		if billingResp == nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Billing Response is nil", admLayanans[i].NoRegistrasi)
			admLayanans[i].StatusBilling = "belum lengkap"
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				admLayanans[i].StatusBilling = "lengkap"
			} else {
				admLayanans[i].StatusBilling = "belum lengkap"
			}
		} else {
			admLayanans[i].StatusBilling = "belum lengkap"
		}
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) UpdateStatus(noRegistrasi string, status PasienRawatJalanStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	if status.TanggalPulang == "" {
		return fmt.Errorf("tanggal pulang tidak boleh kosong")
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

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

	result := tx.Model(&PasienRawatJalan{}).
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

		if pasien.Daftar == "onsite" || pasien.Daftar == "Onsite" {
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
		} else {
			// Untuk non-onsite, cek status pendaftaran dengan parameter 2
			statusPendaftaran, err := s.simrs.GetStatusPendaftaran(2)
			if err != nil {
				log.Printf("[ERROR] Gagal mendapatkan status pendaftaran: %v", err)
			} else if statusPendaftaran.Status == "on" || statusPendaftaran.Status == "On" {
				// Untuk non-onsite, langsung kirim task 5 tanpa cek history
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

				// Untuk non-onsite, langsung tambah antrian farmasi jika ada data farmasi
				if hasOrderObat && jenisResep != "" {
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
				}
			}
		}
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
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusLayanan:        pasien.StatusLayanan,
		TanggalPulang:        pasien.TanggalPulang,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("rawat.jalan.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.jalan.status: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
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
			kdUnitBpjsArray := strings.Split(kdUnitBpjs, ",")
			for i, v := range kdUnitBpjsArray {
				kdUnitBpjsArray[i] = strings.TrimSpace(v)
			}
			db = db.Where("kd_unit_bpjs IN ?", kdUnitBpjsArray)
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
		kodeBookingArray := strings.Split(kodeBooking, ",")
		for i, v := range kodeBookingArray {
			kodeBookingArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kode_booking IN ?", kodeBookingArray)
	}

	if noRegistrasi != "" {
		noRegistrasiArray := strings.Split(noRegistrasi, ",")
		for i, v := range noRegistrasiArray {
			noRegistrasiArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("no_registrasi IN ?", noRegistrasiArray)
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

func (s *pasienRawatJalanService) UpdateStatusSpri(noSep string, statusSpri PasienRawatJalanStatusSpri) error {
	if noSep == "" {
		return fmt.Errorf("no_sep tidak boleh kosong")
	}
	tables := []string{"erm.pasien_rawat_jalan", "erm.pasien_hemodialisa", "erm.pasien_kemoterapi", "erm.pasien_rehabilitasi_medis", "erm.pasien_radioterapi"}

	found := false
	for _, table := range tables {
		result := s.db.Table(table).
			Where("no_sep = ?", noSep).
			Update("status_sep", statusSpri.StatusSep)

		if result.Error != nil {
			return fmt.Errorf("gagal mengupdate status SEP: %v", result.Error)
		}

		if result.RowsAffected > 0 {
			found = true
			log.Printf("[INFO] Update %s: %d baris terpengaruh", table, result.RowsAffected)
			log.Printf("[INFO] Berhasil mengupdate status SEP: %s", noSep)
		}
	}
	if !found {
		return fmt.Errorf("no_sep %s tidak ditemukan", noSep)
	}
	return nil
}

type UpdateKirimCasemixPayload struct {
	NoRegistrasi      string `json:"no_registrasi"`
	KirimCasemix      string `json:"kirim_casemix"`
	KeteranganKoreksi string `json:"keterangan_koreksi"`
}

func (s *pasienRawatJalanService) UpdateKirimCasemix(payload UpdateKirimCasemixPayload) error {
	if payload.NoRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("[ERROR] Panic recovered in UpdateKirimCasemix: %v", r)
		}
	}()

	tables := []string{"erm.pasien_rawat_jalan", "erm.pasien_rawat_inap", "erm.pasien_igd", "erm.pasien_hemodialisa", "erm.pasien_kemoterapi", "erm.pasien_rehabilitasi_medis", "erm.pasien_radioterapi"}

	anyRecordsFound := false

	for _, table := range tables {
		updates := map[string]interface{}{
			"kirim_casemix":      payload.KirimCasemix,
			"keterangan_koreksi": payload.KeteranganKoreksi,
		}

		result := tx.Table(table).
			Where("no_registrasi = ?", payload.NoRegistrasi).
			Updates(updates)

		if result.Error != nil {
			tx.Rollback()
			log.Printf("[ERROR] Gagal mengupdate %s untuk no_registrasi %s: %v", table, payload.NoRegistrasi, result.Error)
			return fmt.Errorf("gagal mengupdate %s: %v", table, result.Error)
		}

		if result.RowsAffected > 0 {
			anyRecordsFound = true
			log.Printf("[INFO] Update %s: %d baris terpengaruh", table, result.RowsAffected)
		}
	}

	if !anyRecordsFound {
		tx.Rollback()
		log.Printf("[ERROR] Tidak ditemukan pasien dengan no_registrasi %s di semua tabel", payload.NoRegistrasi)
		return fmt.Errorf("tidak ditemukan pasien dengan no_registrasi %s", payload.NoRegistrasi)
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("[ERROR] Gagal commit transaksi untuk no_registrasi %s: %v", payload.NoRegistrasi, err)
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	log.Printf("[INFO] Berhasil mengupdate kirim_casemix untuk no_registrasi %s", payload.NoRegistrasi)
	return nil
}

func (s *pasienRawatJalanService) GetListKhususCasemix(
	limit, offset, page int,
	search string,
	kdDokter int64,
	dokter, kdDokterBpjs, kdUnitLayanan, kdInstansi,
	tanggalAwal, tanggalAkhir, tanggalRegistrasi string, statusSelesaiLayanan *bool,
	caraBayar string,
	statusLayanan string,
) ([]PasienRawatJalan, int64, error) {
	var pasienRawatJalan []PasienRawatJalan
	var totalRow int64
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Select(`	pasien_rawat_jalan.*,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_jalan.no_registrasi)
		) as koding
		`).Where("status_kedatangan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", true, "batal")

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	if search != "" {
		// Cari berdasarkan nama pasien, no RM, atau no registrasi
		// Gunakan exact match untuk no_registrasi jika formatnya sesuai
		if len(search) >= 10 && search[0:2] == "02" {
			// Jika search terlihat seperti no_registrasi, coba exact match dulu
			query = query.Where("no_registrasi = ? OR nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				search, "%"+search+"%", "%"+search+"%", "%"+search+"%")
		} else {
			query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}
	}
	if kdDokter != 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstansi != "" {
		query = query.Where("kd_instalasi = ?", kdInstansi)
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

	// Hitung totalRow sebelum Limit/Offset
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Jika ada search, abaikan pagination dan tampilkan semua hasil
	if search != "" {
		err = query.Order("created_at ASC").Find(&pasienRawatJalan).Error
	} else {
		// Jika tidak ada search, gunakan pagination normal
		if page > 0 {
			offset = (page - 1) * limit
		}
		err = query.Order("created_at ASC").Limit(limit).Offset(offset).Find(&pasienRawatJalan).Error
	}
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRawatJalan {
		if pasienRawatJalan[i].NoRegistrasi == "" {
			log.Printf("[WARN] Skipping empty NoRegistrasi at index %d", i)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		billingResp, err := s.simrs.GetBillingStatus(pasienRawatJalan[i].NoRegistrasi)
		if err != nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Error: %v", pasienRawatJalan[i].NoRegistrasi, err)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		if billingResp == nil {
			log.Printf("[DEBUG] NoRegistrasi: %s, Billing Response is nil", pasienRawatJalan[i].NoRegistrasi)
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRawatJalan[i].StatusBilling = "lengkap"
			} else {
				pasienRawatJalan[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRawatJalan[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRawatJalan, totalRow, nil
}

func (s *pasienRawatJalanService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_layanan":         "proses",
		"status_kedatangan":      true,
		"status_selesai_layanan": false,
	}

	result := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	return nil
}

func (s *pasienRawatJalanService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	response, err := s.simrs.BatalPendaftaranRawatJalan(pasien.NoRegistrasi)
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

	result := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status di database lokal: %v", result.Error)
	}

	return nil
}

func (s *pasienRawatJalanService) GetByNoRegistrasiALL(noRegistrasi string) (PasienRawatJalan, error) {
	if noRegistrasi == "" {
		return PasienRawatJalan{}, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_igd",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_hemodialisa",
		"erm.pasien_radioterapi",
		"erm.pasien_rawat_inap",
	}

	for _, table := range tables {
		var pasien PasienRawatJalan
		err := s.db.Table(table).
			Where("no_registrasi = ?", noRegistrasi).
			First(&pasien).Error

		if err == nil {
			// Return the patient data directly
			return pasien, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			// If it's not a "record not found" error, log it but continue
			log.Printf("[WARN] Error querying table %s for no_registrasi %s: %v", table, noRegistrasi, err)
		}
	}

	return PasienRawatJalan{}, fmt.Errorf("pasien dengan no_registrasi %s tidak ditemukan di semua tabel", noRegistrasi)
}

func (s *pasienRawatJalanService) GetByNoReferensiALL(noReferensi string) (PasienRawatJalan, error) {
	if noReferensi == "" {
		return PasienRawatJalan{}, fmt.Errorf("no_referensi tidak boleh kosong")
	}

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_igd",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_hemodialisa",
		"erm.pasien_radioterapi",
		"erm.pasien_rawat_inap",
	}

	for _, table := range tables {
		var pasien PasienRawatJalan
		err := s.db.Table(table).
			Where("no_referensi = ?", noReferensi).
			First(&pasien).Error

		if err == nil {
			// Return the patient data directly
			return pasien, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			// If it's not a "record not found" error, log it but continue
			log.Printf("[WARN] Error querying table %s for no_referensi %s: %v", table, noReferensi, err)
		}
	}

	return PasienRawatJalan{}, fmt.Errorf("pasien dengan no_referensi %s tidak ditemukan di semua tabel", noReferensi)
}

func (s *pasienRawatJalanService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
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

	result := s.db.Model(&PasienRawatJalan{}).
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

func (s *pasienRawatJalanService) GetStatusByNoReg(noReg string) (map[string]interface{}, error) {
	if noReg == "" {
		return nil, fmt.Errorf("nomor registrasi tidak boleh kosong")
	}

	// Daftar tabel yang akan dicek
	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_rawat_inap",
		"erm.pasien_hemodialisa",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_radioterapi",
		"erm.pasien_igd",
	}

	var tanggalRegistrasi string
	var found bool

	// Cek di semua tabel
	for _, table := range tables {
		var pasien PasienRawatJalan
		err := s.db.Table(table).
			Where("no_registrasi = ?", noReg).
			First(&pasien).Error

		if err == nil {
			tanggalRegistrasi = pasien.WaktuSelesaiLayanan
			found = true
			log.Printf("[INFO] Data ditemukan di tabel %s untuk no_registrasi %s", table, noReg)
			break
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[WARN] Error querying table %s for no_registrasi %s: %v", table, noReg, err)
		}
	}

	if !found {
		return nil, fmt.Errorf("tidak ada data pasien untuk nomor registrasi %s di semua tabel", noReg)
	}

	// Jika waktu_selesai_layanan kosong, status = "open"
	if tanggalRegistrasi == "" || tanggalRegistrasi == "0001-01-01 00:00:00" {
		result := map[string]interface{}{
			"waktu_selesai_layanan": tanggalRegistrasi,
			"status":                "open",
		}
		return result, nil
	}

	// Parse tanggal jika ada data
	tanggalReg, err := time.Parse("2006-01-02 15:04:05", tanggalRegistrasi)
	if err != nil {
		// Coba format alternatif jika format pertama gagal
		tanggalReg, err = time.Parse("02-01-2006", tanggalRegistrasi)
		if err != nil {
			return nil, fmt.Errorf("format tanggal registrasi tidak valid: %v", err)
		}
	}

	now := time.Now()
	selisihHari := int(now.Sub(tanggalReg).Hours() / 24)

	var status string
	if selisihHari <= 7 {
		status = "open"
	} else {
		status = "close"
	}

	result := map[string]interface{}{
		"waktu_selesai_layanan": tanggalRegistrasi,
		"status":                status,
	}

	return result, nil
}

func (s *pasienRawatJalanService) BatalKirimCasemix(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	// Coba hapus dari SIMRS
	response, err := s.simrs.DeleteCasemix(noRegistrasi)
	if err != nil {
		// Cek apakah error mengandung pesan "sudah final claim"
		if strings.Contains(strings.ToLower(err.Error()), "final claim") ||
			strings.Contains(strings.ToLower(err.Error()), "sudah final") {
			log.Printf("[WARN] Casemix sudah final claim untuk no_registrasi %s: %v", noRegistrasi, err)
			return fmt.Errorf("tidak dapat membatalkan casemix karena sudah final claim: %v", err)
		}
		// Cek apakah error mengandung pesan "tidak ditemukan"
		if strings.Contains(strings.ToLower(err.Error()), "tidak ditemukan") ||
			strings.Contains(strings.ToLower(err.Error()), "not found") {
			log.Printf("[WARN] Casemix tidak ditemukan di SIMRS untuk no_registrasi %s: %v", noRegistrasi, err)
			// Tidak return error, lanjutkan ke update database lokal
		} else {
			log.Printf("[WARN] Gagal menghapus casemix dari SIMRS: %v", err)
			return fmt.Errorf("gagal menghapus casemix dari SIMRS: %v", err)
		}
	} else {
		// Cek response dari SIMRS untuk pesan "sudah final claim"
		if response != nil && (strings.Contains(strings.ToLower(response.Message), "final claim") ||
			strings.Contains(strings.ToLower(response.Message), "sudah final")) {
			log.Printf("[WARN] Casemix sudah final claim untuk no_registrasi %s: %s", noRegistrasi, response.Message)
			return fmt.Errorf("tidak dapat membatalkan casemix karena sudah final claim: %s", response.Message)
		}
		log.Printf("[INFO] Berhasil menghapus casemix dari SIMRS untuk no_registrasi %s", noRegistrasi)
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("[ERROR] Panic recovered in BatalKirimCasemix: %v", r)
		}
	}()

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_hemodialisa",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_radioterapi",
	}

	anyRecordsFound := false

	for _, table := range tables {
		updates := map[string]interface{}{
			"kirim_casemix":      "",
			"keterangan_koreksi": "",
		}

		result := tx.Table(table).
			Where("no_registrasi = ?", noRegistrasi).
			Updates(updates)

		if result.Error != nil {
			tx.Rollback()
			log.Printf("[ERROR] Gagal mengupdate %s untuk no_registrasi %s: %v", table, noRegistrasi, result.Error)
			return fmt.Errorf("gagal mengupdate %s: %v", table, result.Error)
		}

		if result.RowsAffected > 0 {
			anyRecordsFound = true
			log.Printf("[INFO] Update %s: %d baris terpengaruh", table, result.RowsAffected)
		}
	}

	if !anyRecordsFound {
		log.Printf("[WARN] Tidak ditemukan pasien dengan no_registrasi %s di semua tabel", noRegistrasi)
		// Tidak return error, lanjutkan commit transaksi
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("[ERROR] Gagal commit transaksi untuk no_registrasi %s: %v", noRegistrasi, err)
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	log.Printf("[INFO] Berhasil membatalkan kirim casemix untuk no_registrasi %s", noRegistrasi)
	return nil
}

func (s *pasienRawatJalanService) BatchUpdateStatus(payload BatchUpdateStatusPayload) (BatchUpdateStatusResponse, error) {
	response := BatchUpdateStatusResponse{
		Success: make([]string, 0),
		Failed:  make([]BatchUpdateError, 0),
		Total:   len(payload.Data),
	}

	if len(payload.Data) == 0 {
		return response, fmt.Errorf("array data tidak boleh kosong")
	}

	for _, item := range payload.Data {
		if item.NoRegistrasi == "" {
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        "no_registrasi tidak boleh kosong",
			})
			continue
		}

		if item.TanggalPulang == "" {
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        "tanggal pulang tidak boleh kosong",
			})
			continue
		}

		var pasien PasienRawatJalan
		if err := s.db.Where("no_registrasi = ?", item.NoRegistrasi).First(&pasien).Error; err != nil {
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        fmt.Sprintf("gagal mendapatkan data pasien: %v", err),
			})
			continue
		}

		tx := s.db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		waktuSelesai := time.Now().Format("2006-01-02 15:04:05")
		updates := map[string]interface{}{
			"status_selesai_layanan": true,
			"tanggal_pulang":         item.TanggalPulang,
			"nomor_surat_meninggal":  item.NomorSuratMeninggal,
			"tanggal_meninggal":      item.TanggalMeninggal,
			"nomor_lp":               item.NomorLp,
			"keterangan":             item.Keterangan,
			"sebab_meninggal":        item.SebabMeninggal,
			"status_pulang":          item.StatusPulang,
			"selesai_dengan":         item.SelesaiDengan,
			"status_layanan":         "selesai",
		}

		if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
			updates["waktu_selesai_layanan"] = waktuSelesai
			log.Printf("[INFO] Update waktu_selesai_layanan untuk no_registrasi %s: %s", item.NoRegistrasi, waktuSelesai)
		} else {
			log.Printf("[INFO] Skip update waktu_selesai_layanan untuk no_registrasi %s karena sudah ada: %s", item.NoRegistrasi, pasien.WaktuSelesaiLayanan)
		}

		jenisResep := ""
		var orderObat struct {
			NomorResep          string
			NomorAntrianFarmasi string
			Catatan             string
		}
		err := s.db.Table("erm.order_obat").
			Select("nomor_resep, nomor_antrian_farmasi").
			Where("no_registrasi = ?", item.NoRegistrasi).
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

		result := tx.Model(&PasienRawatJalan{}).
			Where("no_registrasi = ?", item.NoRegistrasi).
			Updates(updates)

		if result.Error != nil {
			tx.Rollback()
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        fmt.Sprintf("gagal mengupdate status: %v", result.Error),
			})
			continue
		}

		if result.RowsAffected == 0 {
			tx.Rollback()
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        fmt.Sprintf("no_registrasi %s tidak ditemukan", item.NoRegistrasi),
			})
			continue
		}

		if pasien.KodeBooking != "" && (pasien.CaraBayar == "BPJS" || pasien.CaraBayar == "bpjs" || pasien.CaraBayar == "Bpjs") {
			log.Printf("[INFO] Mencoba update waktu antrian untuk kode booking: %s", pasien.KodeBooking)
			log.Printf("[INFO] JenisResep yang akan dikirim ke update waktu: '%s'", jenisResep)

			if pasien.Daftar == "onsite" || pasien.Daftar == "Onsite" {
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
								log.Printf("[ERROR] Gagal update waktu antrian: %v", err)
								// Tidak rollback transaksi karena ini hanya warning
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
				// Untuk non-onsite, cek status pendaftaran dengan parameter 2
				statusPendaftaran, err := s.simrs.GetStatusPendaftaran(2)
				if err != nil {
					log.Printf("[ERROR] Gagal mendapatkan status pendaftaran: %v", err)
				} else if statusPendaftaran.Status == "on" || statusPendaftaran.Status == "On" {
					// Untuk non-onsite, langsung kirim task 5 tanpa cek history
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
							log.Printf("[ERROR] Gagal update waktu antrian: %v", err)
							// Tidak rollback transaksi karena ini hanya warning
						}
					} else if response != nil && response.Metadata.Code == 201 {
					} else {
						log.Printf("[INFO] Berhasil update waktu antrian dengan jenisresep: %s", jenisResep)
					}

					if err := s.simrs.CreateTaskStatus(taskStatus); err != nil {
						log.Printf("[ERROR] Gagal mengirim task status: %v", err)
					}

					time.Sleep(1 * time.Second)

					// Untuk non-onsite, langsung tambah antrian farmasi jika ada data farmasi
					if hasOrderObat && jenisResep != "" {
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
					}
				}
			}
		}

		// Commit transaksi
		if err := tx.Commit().Error; err != nil {
			response.Failed = append(response.Failed, BatchUpdateError{
				NoRegistrasi: item.NoRegistrasi,
				Error:        fmt.Sprintf("gagal commit transaksi: %v", err),
			})
			continue
		}

		// Kirim status ke NATS
		if sendErr := s.SendStatus(item.NoRegistrasi); sendErr != nil {
			log.Printf("[WARN] Gagal send status untuk no_registrasi %s: %v", item.NoRegistrasi, sendErr)
		}

		response.Success = append(response.Success, item.NoRegistrasi)
	}

	response.SuccessCount = len(response.Success)
	response.FailedCount = len(response.Failed)

	return response, nil
}
