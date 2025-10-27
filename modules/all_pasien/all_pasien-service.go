package allpasien

import (
	"be-erm/modules/simrs_client"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// komen
type AllPasienService interface {
	GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, tanggalRegistrasi string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string, kdInstalasiTujuan string, kdUnitLayananTujuan string, kdDokterTujuan string, kdDokterBpjsTujuan string, asalPasien string) ([]AllPasien, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalAwal, tanggalAkhir string, caraBayar string, tanggalRegistrasi string, statusSelesaiLayanan *bool, statusLayanan string, kdInstalasiTujuan string, kdUnitLayananTujuan string, kdDokterTujuan string, kdDokterBpjsTujuan string, asalPasien string) ([]AllPasien, int64, error)
}

type allPasienService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewAllPasienService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) AllPasienService {
	return &allPasienService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *allPasienService) GetList(
	limit, offset, page int,
	search string,
	kdDokter int64,
	dokter, kdDokterBpjs, kdUnitLayanan, kdInstansi,
	tanggalAwal, tanggalAkhir, tanggalRegistrasi string, statusSelesaiLayanan *bool,
	statusLayanan string,
	caraBayar string,
	kdInstalasiTujuan string,
	kdUnitLayananTujuan string,
	kdDokterTujuan string,
	kdDokterBpjsTujuan string, asalPasien string,
) ([]AllPasien, int64, error) {
	var allPasien []AllPasien
	var totalRow int64
	var kdUnitLayananArray []string

	// PERBAIKAN PAGING: Gunakan page untuk menghitung offset
	if page > 0 && limit > 0 {
		offset = (page - 1) * limit
	}

	// Set default values jika tidak ada
	if limit <= 0 {
		limit = 10 // default limit
	}
	if offset < 0 {
		offset = 0 // default offset
	}

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&AllPasien{})
	if statusSelesaiLayanan != nil {
		query = query.Where("all_pasien.status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("all_pasien.status_selesai_layanan = ? AND (all_pasien.status_layanan != ? OR all_pasien.status_layanan IS NULL OR all_pasien.status_layanan = '' OR all_pasien.status_layanan = 'proses')", false, "batal")
	}

	query = query.Select(`
	all_pasien.*,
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
	COALESCE(spri_count.count, 0) as spri,
	COALESCE(asesmen_count.count, 0) as asesmen_awal_medis,
	COALESCE(koding_count.count, 0) as koding
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.cppt 
		GROUP BY no_registrasi
	) cppt_count ON cppt_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.order_radiologi 
		GROUP BY no_registrasi
	) radiologi_count ON radiologi_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.order_lab 
		GROUP BY no_registrasi
	) lab_count ON lab_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.order_obat 
		GROUP BY no_registrasi
	) obat_count ON obat_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT noregistrasi, COUNT(*) as count 
		FROM erm.diagnosa_sekunder 
		GROUP BY noregistrasi
	) diagnosa_dokter_count ON diagnosa_dokter_count.noregistrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT noregistrasi, COUNT(*) as count 
		FROM erm.diagnosa_sekunder_perawat 
		GROUP BY noregistrasi
	) diagnosa_perawat_count ON diagnosa_perawat_count.noregistrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT noregistrasi, COUNT(*) as count 
		FROM erm.tindakan_cppt_dokter 
		GROUP BY noregistrasi
	) tindakan_cppt_dokter_count ON tindakan_cppt_dokter_count.noregistrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT noregistrasi, COUNT(*) as count 
		FROM erm.tindakan_cppt_perawat 
		GROUP BY noregistrasi
	) tindakan_cppt_perawat_count ON tindakan_cppt_perawat_count.noregistrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.order_bhp 
		GROUP BY no_registrasi
	) bhp_count ON bhp_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.order_amhp 
		GROUP BY no_registrasi
	) amhp_count ON amhp_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.tindakan 
		GROUP BY no_registrasi
	) tindakan_count ON tindakan_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.spri 
		GROUP BY no_registrasi
	) spri_count ON spri_count.no_registrasi = all_pasien.no_registrasi
`).
		Joins(`
	LEFT JOIN (
		SELECT no_registrasi, COUNT(*) as count 
		FROM erm.asesmen_awal_medis 
		GROUP BY no_registrasi
	) asesmen_count ON asesmen_count.no_registrasi = all_pasien.no_registrasi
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
	) koding_count ON koding_count.no_registrasi = all_pasien.no_registrasi
`)

	if search != "" {
		query = query.Where(`
			all_pasien.no_rm ILIKE ? OR 
			all_pasien.nama_pasien ILIKE ? OR 
			all_pasien.no_registrasi ILIKE ? 
		`, "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if asalPasien != "" {
		query = query.Where("LOWER(all_pasien.asal_pasien) = LOWER(?)", asalPasien)
	}

	if kdDokter != 0 {
		query = query.Where(`(
			CASE 
				WHEN LOWER(all_pasien.asal_pasien) IN ('konsul', 'rawat bersama', 'operasi') THEN
					(all_pasien.kd_dokter = ? OR 
					 all_pasien.kd_dokter_tujuan = ? OR 
					 all_pasien.kd_dokter_operator = ? OR 
					 all_pasien.kd_dokter_operator_dua = ? OR 
					 all_pasien.kd_dokter_operator_tiga = ? OR 
					 all_pasien.kd_dokter_operator_empat = ? OR 
					 all_pasien.kd_dokter_operator_lima = ? OR 
					 all_pasien.kd_dokter_anestesi = ?)
				ELSE
					all_pasien.kd_dokter = ?
			END
		)`, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter)
	}

	if dokter != "" {
		query = query.Where("all_pasien.dokter ILIKE ?", "%"+dokter+"%")
	}

	if kdDokterBpjs != "" {
		query = query.Where("all_pasien.kd_dokter_bpjs = ?", kdDokterBpjs)
	}

	if len(kdUnitLayananArray) > 0 {
		query = query.Where("all_pasien.kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if kdInstansi != "" {
		query = query.Where("all_pasien.kd_instalasi = ?", kdInstansi)
	}

	if tanggalAwal != "" && tanggalAkhir != "" {
		query = query.Where("all_pasien.tanggal_registrasi BETWEEN ? AND ?", tanggalAwal, tanggalAkhir)
	}

	if tanggalRegistrasi != "" {
		query = query.Where("all_pasien.tanggal_registrasi = ?", tanggalRegistrasi)
	}

	if statusLayanan != "" {
		query = query.Where("all_pasien.status_layanan = ?", statusLayanan)
	}

	if caraBayar != "" {
		query = query.Where("all_pasien.LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	if kdInstalasiTujuan != "" {
		query = query.Where("all_pasien.kd_instalasi_tujuan = ?", kdInstalasiTujuan)
	}

	if kdUnitLayananTujuan != "" {
		query = query.Where("all_pasien.kd_unit_layanan_tujuan = ?", kdUnitLayananTujuan)
	}

	if kdDokterTujuan != "" {
		query = query.Where("all_pasien.kd_dokter_tujuan = ?", kdDokterTujuan)
	}

	if kdDokterBpjsTujuan != "" {
		query = query.Where("all_pasien.kd_dokter_bpjs_tujuan = ?", kdDokterBpjsTujuan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset >= 0 { // Page 1 akan memiliki offset 0
		query = query.Offset(offset)
	}

	query = query.Order("all_pasien.created_at asc")

	err = query.Find(&allPasien).Error
	if err != nil {
		return nil, 0, err
	}

	return allPasien, totalRow, nil
}

func (s *allPasienService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&AllPasien{})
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
		baseQuery = baseQuery.Where("LOWER(all_pasien.nama_pasien) LIKE LOWER(?) OR all_pasien.no_rm LIKE ? OR all_pasien.no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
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


func (s *allPasienService) GetListSelesaiLayanan(
	limit, offset, page int,
	search string,
	kdDokter int64,
	dokter, kdDokterBpjs, kdUnitLayanan, kdInstansi,
	tanggalAwal, tanggalAkhir string,
	caraBayar string,
	tanggalRegistrasi string,
	statusSelesaiLayanan *bool,
	statusLayanan string,
	kdInstalasiTujuan string,
	kdUnitLayananTujuan string,
	kdDokterTujuan string,
	kdDokterBpjsTujuan string,
	asalPasien string,
) ([]AllPasien, int64, error) {
	var allPasien []AllPasien
	var totalRow int64
	var kdUnitLayananArray []string

	// PERBAIKAN PAGING: Gunakan page untuk menghitung offset
	if page > 0 && limit > 0 {
		offset = (page - 1) * limit
	}

	// Set default values jika tidak ada
	if limit <= 0 {
		limit = 10 // default limit
	}
	if offset < 0 {
		offset = 0 // default offset
	}

	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
	}

	query := s.db.Model(&AllPasien{})
	query = query.Where("all_pasien.status_selesai_layanan = ?", true)

	if search != "" {
		query = query.Where(`
			all_pasien.no_rm ILIKE ? OR 
			all_pasien.nama_pasien ILIKE ? OR 
			all_pasien.no_registrasi ILIKE ?
		`, "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if asalPasien != "" {
		query = query.Where("LOWER(all_pasien.asal_pasien) = LOWER(?)", asalPasien)
	}

	if kdDokter != 0 {
		query = query.Where(`(
			CASE 
				WHEN LOWER(all_pasien.asal_pasien) IN ('konsul', 'rawat bersama', 'operasi') THEN
					(all_pasien.kd_dokter = ? OR 
					 all_pasien.kd_dokter_tujuan = ? OR 
					 all_pasien.kd_dokter_operator = ? OR 
					 all_pasien.kd_dokter_operator_dua = ? OR 
					 all_pasien.kd_dokter_operator_tiga = ? OR 
					 all_pasien.kd_dokter_operator_empat = ? OR 
					 all_pasien.kd_dokter_operator_lima = ? OR 
					 all_pasien.kd_dokter_anestesi = ?)
				ELSE
					all_pasien.kd_dokter = ?
			END
		)`, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter, kdDokter)
	}

	if dokter != "" {
		query = query.Where("all_pasien.dokter ILIKE ?", "%"+dokter+"%")
	}

	if kdDokterBpjs != "" {
		query = query.Where("all_pasien.kd_dokter_bpjs = ?", kdDokterBpjs)
	}

	if len(kdUnitLayananArray) > 0 {
		query = query.Where("all_pasien.kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if kdInstansi != "" {
		query = query.Where("all_pasien.kd_instalasi = ?", kdInstansi)
	}

	if tanggalAwal != "" && tanggalAkhir != "" {
		query = query.Where("all_pasien.tanggal_registrasi BETWEEN ? AND ?", tanggalAwal, tanggalAkhir)
	}

	if tanggalRegistrasi != "" {
		query = query.Where("all_pasien.tanggal_registrasi = ?", tanggalRegistrasi)
	}

	if statusLayanan != "" {
		query = query.Where("all_pasien.status_layanan = ?", statusLayanan)
	}

	if caraBayar != "" {
		query = query.Where("all_pasien.cara_bayar = ?", caraBayar)
	}

	if kdInstalasiTujuan != "" {
		query = query.Where("all_pasien.kd_instalasi_tujuan = ?", kdInstalasiTujuan)
	}

	if kdUnitLayananTujuan != "" {
		query = query.Where("all_pasien.kd_unit_layanan_tujuan = ?", kdUnitLayananTujuan)
	}

	if kdDokterTujuan != "" {
		query = query.Where("all_pasien.kd_dokter_tujuan = ?", kdDokterTujuan)
	}

	if kdDokterBpjsTujuan != "" {
		query = query.Where("all_pasien.kd_dokter_bpjs_tujuan = ?", kdDokterBpjsTujuan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset >= 0 { // Page 1 akan memiliki offset 0
		query = query.Offset(offset)
	}

	query = query.Order("all_pasien.created_at asc")

	err = query.Find(&allPasien).Error
	if err != nil {
		return nil, 0, err
	}

	return allPasien, totalRow, nil
}
