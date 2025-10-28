package pasienrawatinap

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

type PasienRawatInapService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string, InterpretasiSkor, SkorSkriningLanjutan string) ([]PasienRawatInap, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	UpdateStatus(noRegistrasi string, status PasienRawatInapStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, statusLayanan string, tanggalPulang string) ([]PasienRawatInap, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error)
	SendStatus(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string, interpretasiSkor string, SkorSkriningLanjutan string) ([]PasienRawatInap, int64, error)
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
	GetByNoReferensi(noReferensi string) (*PasienRawatInap, error)
}

type pasienRawatInapService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienRawatInapService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienRawatInapService {
	return &pasienRawatInapService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienRawatInapService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string, InterpretasiSkor, SkorSkriningLanjutan string) ([]PasienRawatInap, int64, error) {
	// Optimasi query tanpa cache - menggunakan database indexing dan query optimization

	var pasienRawatInap []PasienRawatInap
	var totalRow int64
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&PasienRawatInap{}).
		Select(`
			pasien_rawat_inap.*,
			COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') as interpretasi_skor,
			COALESCE(skrining_lanjutan.total_skor, '') as skor_skrining_lanjutan,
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
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi)
			) as koding,
			COALESCE(asesmen_count.count, 0) as asesmen_awal_medis
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.cppt 
				GROUP BY no_registrasi
			) cppt_count ON cppt_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_radiologi 
				GROUP BY no_registrasi
			) radiologi_count ON radiologi_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_lab 
				GROUP BY no_registrasi
			) lab_count ON lab_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_obat 
				GROUP BY no_registrasi
			) obat_count ON obat_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder 
				GROUP BY noregistrasi
			) diagnosa_dokter_count ON diagnosa_dokter_count.noregistrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.diagnosa_sekunder_perawat 
				GROUP BY noregistrasi
			) diagnosa_perawat_count ON diagnosa_perawat_count.noregistrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_dokter 
				GROUP BY noregistrasi
			) tindakan_cppt_dokter_count ON tindakan_cppt_dokter_count.noregistrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT noregistrasi, COUNT(*) as count 
				FROM erm.tindakan_cppt_perawat 
				GROUP BY noregistrasi
			) tindakan_cppt_perawat_count ON tindakan_cppt_perawat_count.noregistrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_bhp 
				GROUP BY no_registrasi
			) bhp_count ON bhp_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.order_amhp 
				GROUP BY no_registrasi
			) amhp_count ON amhp_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.tindakan 
				GROUP BY no_registrasi
			) tindakan_count ON tindakan_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT no_registrasi, COUNT(*) as count 
				FROM erm.asesmen_awal_medis 
				GROUP BY no_registrasi
			) asesmen_count ON asesmen_count.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN (
				SELECT DISTINCT ON (no_registrasi) 
					no_registrasi, 
					total_skor,
					created_at
				FROM erm.skrining_lanjutan 
				ORDER BY no_registrasi, created_at DESC
			) skrining_lanjutan ON skrining_lanjutan.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_risiko_malnutrisi 
			ON skrining_risiko_malnutrisi.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_gizi_mst 
			ON skrining_gizi_mst.no_registrasi = pasien_rawat_inap.no_registrasi
		`)

	// Tambahkan filter conditions
	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		query = query.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		query = query.Where("LOWER(pasien_rawat_inap.nama_pasien) LIKE LOWER(?) OR pasien_rawat_inap.no_rm LIKE ? OR pasien_rawat_inap.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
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
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query = query.Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	// Filter untuk interpretasi_skor dan skor_skrining_lanjutan setelah semua JOIN selesai
	if InterpretasiSkor != "" {
		query = query.Where("COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') = ?", InterpretasiSkor)
	}
	if SkorSkriningLanjutan != "" {
		query = query.Where("COALESCE(skrining_lanjutan.total_skor, '') = ?", SkorSkriningLanjutan)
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

	err = query.Order("created_at ASC").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	// Untuk rawat inap, tidak perlu cek billing status
	// karena fokus pada status layanan dan progress pasien

	return pasienRawatInap, totalRow, nil
}

// Optimasi query tanpa cache - menggunakan database indexing dan query optimization

func (s *pasienRawatInapService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienRawatInap{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		baseQuery = baseQuery.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_rawat_inap.nama_pasien) LIKE LOWER(?) OR pasien_rawat_inap.no_rm LIKE ? OR pasien_rawat_inap.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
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
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	return totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRawatInapService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, statusLayanan string, tanggalPulang string) ([]PasienRawatInap, int64, error) {
	// Optimasi query tanpa cache - menggunakan database indexing dan query optimization

	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatInap{}).
		Select(`
			pasien_rawat_inap.*,
			COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') as interpretasi_skor,
			COALESCE(skrining_lanjutan.total_skor, '') as skor_skrining_lanjutan
		`).
		Joins(`
			LEFT JOIN (
				SELECT DISTINCT ON (no_registrasi) 
					no_registrasi, 
					total_skor,
					created_at
				FROM erm.skrining_lanjutan 
				ORDER BY no_registrasi, created_at DESC
			) skrining_lanjutan ON skrining_lanjutan.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_risiko_malnutrisi 
			ON skrining_risiko_malnutrisi.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_gizi_mst 
			ON skrining_gizi_mst.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		query = query.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		query = query.Where("LOWER(pasien_rawat_inap.nama_pasien) LIKE LOWER(?) OR pasien_rawat_inap.no_rm LIKE ? OR pasien_rawat_inap.no_registrasi LIKE ? OR pasien_rawat_inap.kode_booking LIKE ? OR LOWER(pasien_rawat_inap.nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if tanggalPulang != "" {
		query = query.Where("tanggal_pulang = ?", tanggalPulang)
	}
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		// Split the KDUnitLayanan string by comma and create an array of values
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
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

	err = query.Order("created_at asc").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) UpdateStatus(noRegistrasi string, status PasienRawatInapStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if status.TanggalPulang == "" {
		return fmt.Errorf("tanggal pulang tidak boleh kosong")
	}

	// Ambil data pasien terlebih dahulu untuk mengecek waktu_selesai_layanan
	var pasien PasienRawatInap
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

	result := s.db.Model(&PasienRawatInap{}).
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

func (s *pasienRawatInapService) GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	err := s.db.Model(&PasienRawatInap{}).
		Select(`
			pasien_rawat_inap.*,
			COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') as interpretasi_skor,
			COALESCE(skrining_lanjutan.total_skor, '') as skor_skrining_lanjutan
		`).
		Joins(`
			LEFT JOIN (
				SELECT DISTINCT ON (no_registrasi) 
					no_registrasi, 
					total_skor,
					created_at
				FROM erm.skrining_lanjutan 
				ORDER BY no_registrasi, created_at DESC
			) skrining_lanjutan ON skrining_lanjutan.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_risiko_malnutrisi 
			ON skrining_risiko_malnutrisi.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_gizi_mst 
			ON skrining_gizi_mst.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Where("pasien_rawat_inap.no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}

func (s *pasienRawatInapService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	pasien, err := s.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRawatInapStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		KdGedung:             pasien.KdGedung,
		Gedung:               pasien.Gedung,
		KdRuangan:            pasien.KdRuangan,
		Ruangan:              pasien.Ruangan,
		KdKategoriKamar:      pasien.KdKategoriKamar,
		KategoriKamar:        pasien.KategoriKamar,
		KdKamar:              pasien.KdKamar,
		Kamar:                pasien.Kamar,
		KdBed:                pasien.KdBed,
		Bed:                  pasien.Bed,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusLayanan:        pasien.StatusLayanan,
		TanggalPulang:        pasien.TanggalPulang,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("rawat.inap.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.inap.status: %v", err)
	}

	_, err = s.nc.Request("sync.data", dataJson, 500*time.Millisecond)
	if err != nil {
		log.Printf("gagal mengirim status ke sync.data: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
	}

	return nil
}

func (s *pasienRawatInapService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string, interpretasiSkor string, SkorSkriningLanjutan string) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	baseQuery := s.db.Model(&PasienRawatInap{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		baseQuery = baseQuery.Where("kd_ruangan = ?", kd_ruangan)
	}
	// Filter untuk interpretasi_skor dan skor_skrining_lanjutan akan diterapkan setelah JOIN

	if search != "" {
		baseQuery = baseQuery.Where("LOWER(pasien_rawat_inap.nama_pasien) LIKE LOWER(?) OR pasien_rawat_inap.no_rm LIKE ? OR pasien_rawat_inap.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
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
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
			pasien_rawat_inap.*,
			COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') as interpretasi_skor,
			COALESCE(skrining_lanjutan.total_skor, '') as skor_skrining_lanjutan,
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi)
			) as koding
		`).
		Joins(`
			LEFT JOIN (
				SELECT DISTINCT ON (no_registrasi) 
					no_registrasi, 
					total_skor,
					created_at
				FROM erm.skrining_lanjutan 
				ORDER BY no_registrasi, created_at DESC
			) skrining_lanjutan ON skrining_lanjutan.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_risiko_malnutrisi 
			ON skrining_risiko_malnutrisi.no_registrasi = pasien_rawat_inap.no_registrasi
		`).
		Joins(`
			LEFT JOIN erm.skrining_gizi_mst 
			ON skrining_gizi_mst.no_registrasi = pasien_rawat_inap.no_registrasi
		`)

	query = query.Where("status_kedatangan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", true, "batal")

	// if statusSelesaiLayanan != nil {
	// 	if *statusSelesaiLayanan == true {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", true, "selesai")
	// 	} else if *statusSelesaiLayanan == false {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", false, "proses")
	// 	}
	// }

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	// Filter untuk interpretasi_skor dan skor_skrining_lanjutan menggunakan subquery
	if interpretasiSkor != "" {
		query = query.Where("COALESCE(skrining_gizi_mst.total_skor, skrining_risiko_malnutrisi.interpretasi_skor, '') = ?", interpretasiSkor)
	}
	if SkorSkriningLanjutan != "" {
		query = query.Where("COALESCE(skrining_lanjutan.total_skor, '') = ?", SkorSkriningLanjutan)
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

	err = query.Order("created_at ASC").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(map[string]interface{}{
			"status_selesai_layanan": false,
			"status_layanan":         "proses",
		})

	if result.Error != nil {
		return fmt.Errorf("gagal membuka layanan: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return s.SendStatus(noRegistrasi)
}

func (s *pasienRawatInapService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	response, err := s.simrs.BatalPendaftaranRawatInap(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal membatalkan pendaftaran: %v", err)
	}

	if response == nil {
		return fmt.Errorf("response dari SIMRS kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(map[string]interface{}{
			"status_layanan":         "batal",
			"status_selesai_layanan": false,
		})

	if result.Error != nil {
		return fmt.Errorf("gagal membatalkan layanan: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return s.SendStatus(noRegistrasi)
}

func (s *pasienRawatInapService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatInap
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

	result := s.db.Model(&PasienRawatInap{}).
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

func (s *pasienRawatInapService) GetByNoReferensi(noReferensi string) (*PasienRawatInap, error) {
	if noReferensi == "" {
		return nil, fmt.Errorf("no_referensi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	err := s.db.Model(&PasienRawatInap{}).
		Where("no_referensi = ?", noReferensi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_referensi %s tidak ditemukan", noReferensi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}
