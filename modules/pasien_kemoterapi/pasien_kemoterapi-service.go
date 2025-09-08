package pasienkemoterapi

import (
	"be-erm/modules/simrs_client"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKemoterapiService interface {
	GetListKemoterapi(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienKemoterapi, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	UpdateStatusKemoterapi(noRegistrasi string, status PasienKemoterapiStatus) error
	GetListSelesaiKemoterapi(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienKemoterapi, int64, error)
	GetByNoRegistrasiKemoterapi(noRegistrasi string) (*PasienKemoterapi, error)
	SendStatus(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienKemoterapi, int64, error)
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
}

type pasienKemoterapiService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienKemoterapiService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienKemoterapiService {
	return &pasienKemoterapiService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienKemoterapiService) GetListKemoterapi(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienKemoterapi, int64, error) {
	// Optimasi query tanpa cache - menggunakan database indexing dan query optimization
	// Menghapus cek billing untuk performa yang lebih baik

	var pasienKemoterapi []PasienKemoterapi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Base query dengan optimasi
	baseQuery := s.db.Model(&PasienKemoterapi{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.nama_pasien) LIKE LOWER(?) OR pasien_kemoterapi.no_rm LIKE ? OR pasien_kemoterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.status_layanan = ?", statusLayanan)
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_instalasi = ?", kdInstalasi)
	}

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(pasien_kemoterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	// Query yang dioptimasi dengan LEFT JOIN - seperti pasien_rawat_jalan
	query := baseQuery.Session(&gorm.Session{}).
		Select(`
			pasien_kemoterapi.*,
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
			) cppt_count ON cppt_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_radiologi 
				GROUP BY no_registrasi
			) radiologi_count ON radiologi_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_lab 
				GROUP BY no_registrasi
			) lab_count ON lab_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_obat 
				GROUP BY no_registrasi
			) obat_count ON obat_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder 
				GROUP BY noregistrasi
			) diagnosa_dokter_count ON diagnosa_dokter_count.noregistrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder_perawat 
				GROUP BY noregistrasi
			) diagnosa_perawat_count ON diagnosa_perawat_count.noregistrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_dokter 
				GROUP BY noregistrasi
			) tindakan_cppt_dokter_count ON tindakan_cppt_dokter_count.noregistrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_perawat 
				GROUP BY noregistrasi
			) tindakan_cppt_perawat_count ON tindakan_cppt_perawat_count.noregistrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_bhp 
				GROUP BY no_registrasi
			) bhp_count ON bhp_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_amhp 
				GROUP BY no_registrasi
			) amhp_count ON amhp_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.tindakan 
				GROUP BY no_registrasi
			) tindakan_count ON tindakan_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.asesmen_awal_medis 
				GROUP BY no_registrasi
			) asesmen_count ON asesmen_count.no_registrasi = pasien_kemoterapi.no_registrasi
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
			) koding_count ON koding_count.no_registrasi = pasien_kemoterapi.no_registrasi
		`)

	// Apply status filters
	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	// Execute count query
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	// Execute main query with pagination
	err = query.Order("created_at ASC").Find(&pasienKemoterapi).Error
	if err != nil {
		return nil, 0, err
	}

	// Set default status billing (tanpa cek billing untuk performa)
	for i := range pasienKemoterapi {
		pasienKemoterapi[i].StatusBilling = "belum lengkap" // Default value
	}

	return pasienKemoterapi, totalRow, nil
}

func (s *pasienKemoterapiService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienKemoterapi{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.nama_pasien) LIKE LOWER(?) OR pasien_kemoterapi.no_rm LIKE ? OR pasien_kemoterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.status_layanan = ?", statusLayanan)
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_instalasi = ?", kdInstalasi)
	}

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(pasien_kemoterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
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

func (s *pasienKemoterapiService) GetListSelesaiKemoterapi(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusLayanan string) ([]PasienKemoterapi, int64, error) {
	var pasienKemoterapi []PasienKemoterapi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienKemoterapi{}).
		Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true)

	if kdDokter > 0 {
		query = query.Where("pasien_kemoterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("pasien_kemoterapi.dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("pasien_kemoterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(pasien_kemoterapi.nama_pasien) LIKE LOWER(?) OR pasien_kemoterapi.no_rm LIKE ? OR pasien_kemoterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("pasien_kemoterapi.kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("pasien_kemoterapi.kd_instalasi = ?", kdInstalasi)
	}
	if statusLayanan != "" {
		query = query.Where("pasien_kemoterapi.status_layanan = ?", statusLayanan)
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("pasien_kemoterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if tanggalRegistrasi != "" {
		query = query.Where("pasien_kemoterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(pasien_kemoterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}
	if caraBayar != "" {
		query = query.Where("LOWER(pasien_kemoterapi.cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienKemoterapi).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienKemoterapi {
		billingResp, err := s.simrs.GetBillingStatus(pasienKemoterapi[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienKemoterapi[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienKemoterapi[i].StatusBilling = "lengkap"
			} else {
				pasienKemoterapi[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienKemoterapi[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienKemoterapi, totalRow, nil
}

func (s *pasienKemoterapiService) UpdateStatusKemoterapi(noRegistrasi string, status PasienKemoterapiStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	// Ambil data pasien terlebih dahulu untuk mengecek waktu_selesai_layanan
	var pasien PasienKemoterapi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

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
		"status_layanan":         "selesai",
		"selesai_dengan":         status.SelesaiDengan,
	}

	// Hanya update waktu_selesai_layanan jika belum ada di database
	if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
		updates["waktu_selesai_layanan"] = waktuSelesai
		log.Printf("[INFO] Update waktu_selesai_layanan untuk no_registrasi %s: %s", noRegistrasi, waktuSelesai)
	} else {
		log.Printf("[INFO] Skip update waktu_selesai_layanan untuk no_registrasi %s karena sudah ada: %s", noRegistrasi, pasien.WaktuSelesaiLayanan)
	}

	result := s.db.Model(&PasienKemoterapi{}).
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

func (s *pasienKemoterapiService) GetByNoRegistrasiKemoterapi(noRegistrasi string) (*PasienKemoterapi, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienKemoterapi
	err := s.db.Model(&PasienKemoterapi{}).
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

func (s *pasienKemoterapiService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienKemoterapi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienKemoterapiStatus{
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

	_, err = s.nc.Request("pasien.kemoterapi.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.kemoterapi.status: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
	}

	return nil
}

func (s *pasienKemoterapiService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienKemoterapi, int64, error) {
	var pasienKemoterapi []PasienKemoterapi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	baseQuery := s.db.Model(&PasienKemoterapi{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.nama_pasien) LIKE LOWER(?) OR pasien_kemoterapi.no_rm LIKE ? OR pasien_kemoterapi.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if statusLayanan != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.status_layanan = ?", statusLayanan)
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.kd_instalasi = ?", kdInstalasi)
	}

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_kemoterapi.cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("pasien_kemoterapi.tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(pasien_kemoterapi.tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
	pasien_kemoterapi.*,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_kemoterapi.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_kemoterapi.no_registrasi)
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

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienKemoterapi).Error
	if err != nil {
		return nil, 0, err
	}

	// for i := range pasienKemoterapi {
	// 	billingResp, err := s.simrs.GetBillingStatus(pasienKemoterapi[i].NoRegistrasi)
	// 	if err != nil {
	// 		log.Printf("Error getting billing status for %s: %v", pasienKemoterapi[i].NoRegistrasi, err)
	// 		continue
	// 	}

	// 	if len(billingResp.Data) > 0 {
	// 		if billingResp.Data[0].KirimKasir != "" {
	// 			pasienKemoterapi[i].StatusBilling = "lengkap"
	// 		} else {
	// 			pasienKemoterapi[i].StatusBilling = "belum lengkap"
	// 		}
	// 	} else {
	// 		pasienKemoterapi[i].StatusBilling = "belum lengkap"
	// 	}
	// }

	return pasienKemoterapi, totalRow, nil
}

func (s *pasienKemoterapiService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_layanan":         "proses",
		"status_selesai_layanan": false,
	}

	result := s.db.Model(&PasienKemoterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	return nil
}

func (s *pasienKemoterapiService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_layanan":         "batal",
		"status_selesai_layanan": false,
	}

	_, err := s.simrs.BatalPendaftaranKemoterapi(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal membatalkan pendaftaran di SIMRS: %v", err)
	}

	result := s.db.Model(&PasienKemoterapi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	return nil
}

func (s *pasienKemoterapiService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienKemoterapi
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

	result := s.db.Model(&PasienKemoterapi{}).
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
