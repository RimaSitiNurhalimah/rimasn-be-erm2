package laporanindekspenyakit

import (
	"be-erm/helper"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LaporanIndeksPenyakitService interface {
	GetLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporan, error)
	GetAllLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporanAll, error)
}

type laporanIndeksPenyakitService struct {
	db     *gorm.DB
	config *helper.Config
}

func NewLaporanIndeksPenyakitService(db *gorm.DB, config *helper.Config) LaporanIndeksPenyakitService {
	return &laporanIndeksPenyakitService{
		db:     db,
		config: config,
	}
}

func (s *laporanIndeksPenyakitService) GetLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporan, error) {
	var err error

	if filter == nil {
		filter = &FilterLaporan{}
	}

	filter.CaraBayar = strings.TrimSpace(filter.CaraBayar)
	filter.KdInstalasi = strings.TrimSpace(filter.KdInstalasi)
	filter.KdUnitLayanan = strings.TrimSpace(filter.KdUnitLayanan)
	filter.UnitLayanan = strings.TrimSpace(filter.UnitLayanan)
	filter.TanggalAwal = strings.TrimSpace(filter.TanggalAwal)
	filter.TanggalAkhir = strings.TrimSpace(filter.TanggalAkhir)
	filter.Search = strings.TrimSpace(filter.Search)

	// Tentukan query berdasarkan kd_instalasi
	var query string
	var countQuery string

	if filter.KdInstalasi == "2" {
		// Hanya pasien rawat inap - Optimized
		var dateConditionRawatInap string
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			// Validasi format tanggal
			_, err := s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}

			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateConditionRawatInap = fmt.Sprintf(" AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		// Optimized query untuk rawat inap dengan JOIN yang lebih efisien
		baseQuery := `
			FROM erm.pasien_rawat_inap p
			WHERE p.status_selesai_layanan = true
			AND p.tanggal_registrasi IS NOT NULL 
			AND p.tanggal_pulang IS NOT NULL
			AND EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
			)` + dateConditionRawatInap

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			p.tanggal_pulang as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_inap' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	} else if filter.KdInstalasi == "1" {
		// Hanya pasien rawat jalan
		dateFilterCondition := ""
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			_, err := s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}
			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateFilterCondition = fmt.Sprintf(" AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		baseQuery := `
			FROM erm.pasien_rawat_jalan p
			WHERE p.tanggal_registrasi IS NOT NULL
			AND (EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
				AND d.created_at >= CURRENT_DATE - INTERVAL '1 year'
			) OR EXISTS (
				SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
				WHERE t.no_registrasi = p.no_registrasi 
				AND t.kd_icd_9 IS NOT NULL AND t.kd_icd_9 != ''
				AND t.created_at >= CURRENT_DATE - INTERVAL '1 year'
			))` + dateFilterCondition

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			COALESCE(p.tanggal_pulang, p.tanggal_registrasi) as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_jalan' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	} else {
		// Semua pasien selain rawat inap dan rawat jalan - Optimized dengan UNION yang lebih efisien
		dateFilterCondition := ""
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			// Validasi format tanggal
			var err error
			_, err = s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}

			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateFilterCondition = fmt.Sprintf(" AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		// Optimized base query dengan EXISTS untuk performa lebih cepat
		baseQuery := `
			FROM (
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_igd
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_hemodialisa
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_kemoterapi
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_radioterapi
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, 'Rehabilitasi Medis' as nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_rehabilitasi_medis
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
			) p
			WHERE (EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
			) OR EXISTS (
				SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
				WHERE t.no_registrasi = p.no_registrasi 
				AND t.kd_icd_9 IS NOT NULL AND t.kd_icd_9 != ''
			))`

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			p.tanggal_pulang as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_jalan' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	}

	var args []interface{}
	var whereConditions []string

	// Filter cara_bayar
	if filter.CaraBayar != "" {
		whereConditions = append(whereConditions, "LOWER(p.cara_bayar) = LOWER(?)")
		args = append(args, filter.CaraBayar)
	}

	// Filter kd_instalasi (hanya jika bukan filter khusus untuk rawat inap)
	if filter.KdInstalasi != "" && filter.KdInstalasi != "2" {
		whereConditions = append(whereConditions, "p.kd_instalasi = ?")
		args = append(args, filter.KdInstalasi)
	}

	// Filter kd_unit_layanan
	if filter.KdUnitLayanan != "" {
		whereConditions = append(whereConditions, "p.kd_unit_layanan = ?")
		args = append(args, filter.KdUnitLayanan)
	}

	// Filter unit_layanan
	if filter.UnitLayanan != "" {
		whereConditions = append(whereConditions, "LOWER(p.unit_layanan) ILIKE LOWER(?)")
		args = append(args, "%"+filter.UnitLayanan+"%")
	}

	// Filter Search (No RM, Nama Pasien, ICD 10, ICD 9) - FIXED
	if filter.Search != "" {
		// Cek apakah search adalah No RM (hanya angka)
		isNoRm := true
		for _, char := range filter.Search {
			if char < '0' || char > '9' {
				isNoRm = false
				break
			}
		}

		if isNoRm {
			// Jika search adalah No RM, gunakan pencarian exact match yang lebih cepat
			whereConditions = append(whereConditions, "p.no_rm = ?")
			args = append(args, filter.Search)
		} else {
			// Search yang diperbaiki untuk nama pasien, ICD 10, dan ICD 9
			searchCondition := `(
				LOWER(p.nama_pasien) ILIKE LOWER(?) OR
				EXISTS (
					SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
					WHERE d.no_registrasi = p.no_registrasi 
					AND (LOWER(d.kd_icd_10) ILIKE LOWER(?) OR LOWER(d.nama_icd_10) ILIKE LOWER(?))
				) OR
				EXISTS (
					SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
					WHERE t.no_registrasi = p.no_registrasi 
					AND (LOWER(t.kd_icd_9) ILIKE LOWER(?) OR LOWER(t.nama_icd_9) ILIKE LOWER(?))
				)
			)`

			whereConditions = append(whereConditions, searchCondition)
			args = append(args, "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%")
		}
	}

	// Tambahkan kondisi WHERE jika ada filter
	if len(whereConditions) > 0 {
		query += " AND " + strings.Join(whereConditions, " AND ")
		countQuery += " AND " + strings.Join(whereConditions, " AND ")
	}

	// Tambahkan ORDER BY - urutkan berdasarkan tanggal ASC (dari tanggal 1-31)
	if filter.Search != "" {
		// Jika ada search, urutkan berdasarkan tanggal ASC dulu, lalu relevansi search
		query += ` ORDER BY p.tanggal_registrasi ASC, p.no_rm ASC`
	} else {
		// Jika tidak ada search, urutkan berdasarkan tanggal ASC (dari tanggal 1-31)
		query += ` ORDER BY p.tanggal_registrasi ASC, p.no_rm ASC`
	}

	var totalData int64

	// Optimasi COUNT query untuk performa lebih cepat
	if filter.Search != "" {
		// Jika ada search, gunakan COUNT yang akurat
		err = s.db.Raw(countQuery, args...).Scan(&totalData).Error
		if err != nil {
			return nil, fmt.Errorf("error menghitung total data: %v", err)
		}
	} else {
		// Coba gunakan COUNT dengan sampling atau estimasi
		if strings.Contains(countQuery, "erm.pasien_rawat_jalan") {
			// Untuk rawat jalan, gunakan estimasi berdasarkan tanggal dengan filter yang sama
			estimatedQuery := `SELECT COUNT(*) as total FROM erm.pasien_rawat_jalan p 
				WHERE p.tanggal_registrasi IS NOT NULL`

			// Tambahkan filter tanggal yang sama seperti query utama
			if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
				estimatedQuery += fmt.Sprintf(" AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
					filter.TanggalAwal, filter.TanggalAkhir)
			}

			// Tambahkan filter lainnya yang sama seperti query utama
			if len(whereConditions) > 0 {
				estimatedQuery += " AND " + strings.Join(whereConditions, " AND ")
			}

			err = s.db.Raw(estimatedQuery, args...).Scan(&totalData).Error
			if err != nil {
				return nil, fmt.Errorf("error menghitung estimasi data: %v", err)
			}
		} else {
			// Gunakan COUNT normal untuk kasus lain
			err = s.db.Raw(countQuery, args...).Scan(&totalData).Error
			if err != nil {
				return nil, fmt.Errorf("error menghitung total data: %v", err)
			}
		}
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}

	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	offset := (filter.Page - 1) * filter.Limit
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", filter.Limit, offset)

	rows, err := s.db.Raw(query, args...).Rows()
	if err != nil {
		return nil, fmt.Errorf("error eksekusi query: %v", err)
	}
	defer rows.Close()

	// Inisialisasi dengan slice kosong untuk memastikan return [] bukan null
	laporanData := make([]LaporanIndeksPenyakit, 0)
	noUrut := (filter.Page-1)*filter.Limit + 1

	rowCount := 0

	for rows.Next() {
		rowCount++
		var (
			noRegistrasi, noRm, namaPasien, jenisKelamin                           *string
			tanggalLahir, caraBayar, namaInstalasi, smf, masuk, keluar, caraKeluar *string
			sebabMeninggal, source, umurCalculated                                 *string
			kdInstalasi                                                            *string
			lamaRawat                                                              int
			diagnosaPrimer, diagnosaSekunder, tindakanICD9                         *string
			kdUnitLayanan                                                          *int64
		)

		err = rows.Scan(
			&noRegistrasi, &noRm, &namaPasien, &jenisKelamin, &tanggalLahir,
			&caraBayar, &kdInstalasi, &namaInstalasi, &smf, &kdUnitLayanan, &masuk, &keluar,
			&caraKeluar, &sebabMeninggal, &source, &umurCalculated, &lamaRawat,
			&diagnosaPrimer, &diagnosaSekunder, &tindakanICD9,
		)
		if err != nil {
			return nil, fmt.Errorf("error scan row: %v", err)
		}

		getStringValue := func(s *string) string {
			if s != nil {
				return *s
			}
			return ""
		}

		noRmValue := getStringValue(noRm)
		namaPasienValue := getStringValue(namaPasien)
		jenisKelaminValue := getStringValue(jenisKelamin)
		smfValue := getStringValue(smf)
		namaInstalasiValue := getStringValue(namaInstalasi)
		masukValue := getStringValue(masuk)
		keluarValue := getStringValue(keluar)
		caraKeluarValue := getStringValue(caraKeluar)
		sebabMeninggalValue := getStringValue(sebabMeninggal)

		// Gunakan kode ICD langsung dari query
		diagnosaUtama := getStringValue(diagnosaPrimer)
		diagnosaSekunderArray := []string{}
		if getStringValue(diagnosaSekunder) != "" {
			diagnosaSekunderArray = strings.Split(getStringValue(diagnosaSekunder), ", ")
		}
		icd9CM := []string{}
		if getStringValue(tindakanICD9) != "" {
			icd9CM = strings.Split(getStringValue(tindakanICD9), ", ")
		}

		// Gunakan array diagnosa sekunder langsung
		diagnosaSekunderFinal := diagnosaSekunderArray

		jenisKelaminFormatted := "Lk"
		if strings.ToLower(jenisKelaminValue) == "perempuan" || strings.ToLower(jenisKelaminValue) == "pr" {
			jenisKelaminFormatted = "Pr"
		}

		masukFormatted := ""
		var masukTime, keluarTime time.Time
		var masukErr, keluarErr error

		if masukValue != "" {
			masukTime, masukErr = time.Parse("02-01-2006", masukValue)
			if masukErr != nil {
				masukTime, masukErr = time.Parse("2006-01-02", masukValue)
			}
			if masukErr == nil {
				masukFormatted = masukTime.Format("02-01-2006")
			} else {
				masukFormatted = masukValue
			}
		}

		keluarFormatted := ""
		if keluarValue != "" {
			keluarTime, keluarErr = time.Parse("02-01-2006", keluarValue)
			if keluarErr != nil {
				keluarTime, keluarErr = time.Parse("2006-01-02", keluarValue)
			}
			if keluarErr == nil {
				keluarFormatted = keluarTime.Format("02-01-2006")
			} else {
				keluarFormatted = keluarValue
			}
		}

		lamaRawatCalculated := 0
		if masukErr == nil && keluarErr == nil {
			duration := keluarTime.Sub(masukTime)
			lamaRawatCalculated = int(duration.Hours() / 24)

			// Jika tanggal masuk dan keluar sama, maka lama rawat = 1 hari
			if lamaRawatCalculated == 0 {
				lamaRawatCalculated = 1
			} else if lamaRawatCalculated < 0 {
				lamaRawatCalculated = 0
			}
		}

		umurCalculatedValue := "0 th"
		if tanggalLahir != nil && *tanggalLahir != "" {
			var tanggalLahirTime time.Time
			var tanggalLahirErr error

			tanggalLahirTime, tanggalLahirErr = time.Parse("02-01-2006", *tanggalLahir)
			if tanggalLahirErr != nil {
				tanggalLahirTime, tanggalLahirErr = time.Parse("2006-01-02", *tanggalLahir)
			}

			if tanggalLahirErr == nil && masukErr == nil {
				duration := masukTime.Sub(tanggalLahirTime)
				umurTahun := int(duration.Hours() / 24 / 365)
				umurCalculatedValue = fmt.Sprintf("%d th", umurTahun)
			}
		}

		// Handle kd_unit_layanan dan unit_layanan
		kdUnitLayananValue := int64(0)
		if kdUnitLayanan != nil {
			kdUnitLayananValue = *kdUnitLayanan
		}

		// unit_layanan sama dengan smf (unit_layanan as smf)
		unitLayananValue := smfValue

		laporan := LaporanIndeksPenyakit{
			NoUrut:             noUrut,
			NoRm:               noRmValue,
			NamaPasien:         namaPasienValue,
			Umur:               umurCalculatedValue,
			JenisKelamin:       jenisKelaminFormatted,
			Kodya:              s.getKodyaFromAPI(noRmValue),
			SMF:                smfValue,
			KdUnitLayanan:      kdUnitLayananValue,
			UnitLayanan:        unitLayananValue,
			NamaInstalasi:      namaInstalasiValue,
			Masuk:              masukFormatted,
			Keluar:             keluarFormatted,
			Lama:               lamaRawatCalculated,
			CaraKeluar:         caraKeluarValue,
			DiagnosaUtama:      diagnosaUtama,
			DiagnosaSekunder:   diagnosaSekunderFinal,
			DiagnosaKomplikasi: "",
			PenyebabLuarCedera: "", // Belum ada data
			ICD9CM:             icd9CM,
			SebabKematian:      sebabMeninggalValue,
		}

		laporanData = append(laporanData, laporan)
		noUrut++
	}

	totalPages := int(math.Ceil(float64(totalData) / float64(filter.Limit)))

	return &ResponseLaporan{
		Data:       laporanData,
		TotalData:  totalData,
		TotalPages: totalPages,
		Page:       filter.Page,
		Limit:      filter.Limit,
	}, nil
}

func (s *laporanIndeksPenyakitService) getDiagnosaUtama(noRegistrasi string) (string, error) {
	var diagnosa string

	// Coba ambil dari rekam medik dulu (prioritas)
	err := s.db.Raw(`
		SELECT kd_icd_10 
		FROM erm.diagnosa_sekunder_rekam_medik 
		WHERE no_registrasi = ? AND kategori = 'primer' 
		LIMIT 1
	`, noRegistrasi).Scan(&diagnosa).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return "", err
	}

	// Jika tidak ada data dari rekam medik, ambil dari CPPT
	if diagnosa == "" {
		err = s.db.Raw(`
			SELECT kd_icd_10 
			FROM erm.diagnosa_sekunder 
			WHERE noregistrasi = ? AND kategori = 'primer'
			LIMIT 1
		`, noRegistrasi).Scan(&diagnosa).Error

		if err != nil && err != gorm.ErrRecordNotFound {
			return "", err
		}
	}

	return diagnosa, nil
}

func (s *laporanIndeksPenyakitService) getDiagnosaSekunder(noRegistrasi string) ([]string, error) {
	var diagnosa []string

	fmt.Printf("Mencari diagnosa sekunder untuk no_registrasi: %s\n", noRegistrasi)

	// Coba ambil dari rekam medik dulu (prioritas)
	queryRekamMedik := `
		SELECT kd_icd_10 
		FROM erm.diagnosa_sekunder_rekam_medik 
		WHERE no_registrasi = ? AND kategori = 'sekunder'
		ORDER BY created_at
	`
	fmt.Printf("Query rekam medik: %s\n", queryRekamMedik)

	err := s.db.Raw(queryRekamMedik, noRegistrasi).Scan(&diagnosa).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		fmt.Printf("Error query rekam medik: %v\n", err)
		return nil, err
	}

	fmt.Printf("Hasil dari rekam medik: %v (jumlah: %d)\n", diagnosa, len(diagnosa))

	// Jika tidak ada data dari rekam medik, ambil dari CPPT
	if len(diagnosa) == 0 {
		queryCPPT := `
			SELECT kd_icd_10 
			FROM erm.diagnosa_sekunder 
			WHERE noregistrasi = ? AND kategori = 'sekunder'
			ORDER BY created_at
		`
		fmt.Printf("Query CPPT: %s\n", queryCPPT)

		err = s.db.Raw(queryCPPT, noRegistrasi).Scan(&diagnosa).Error

		if err != nil && err != gorm.ErrRecordNotFound {
			fmt.Printf("Error query CPPT: %v\n", err)
			return nil, err
		}

		fmt.Printf("Hasil dari CPPT: %v (jumlah: %d)\n", diagnosa, len(diagnosa))
	}

	fmt.Printf("Total diagnosa sekunder yang ditemukan: %v (jumlah: %d)\n", diagnosa, len(diagnosa))
	return diagnosa, nil
}

func (s *laporanIndeksPenyakitService) getTindakanICD9(noRegistrasi string) ([]string, error) {
	var tindakan []string
	err := s.db.Raw(`
		SELECT kd_icd_9 
		FROM erm.tindakan_cppt_dokter_rekam_medik 
		WHERE no_registrasi = ?
		ORDER BY created_at
	`, noRegistrasi).Scan(&tindakan).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	return tindakan, nil
}

type PasienAPIResponse struct {
	Data struct {
		NoRm            string `json:"no_rm"`
		NamaPasien      string `json:"nama_pasien"`
		KabKotIdentitas string `json:"kab_kot_identitas"`
	} `json:"data"`
}

var kodyaCache = make(map[string]string)

func (s *laporanIndeksPenyakitService) getKodyaFromAPI(noRm string) string {
	if kodya, exists := kodyaCache[noRm]; exists {
		return kodya
	}

	url := fmt.Sprintf("%s/v1.0/rmpasien/getbynorm/%s", s.config.SimrsBaseUrl, noRm)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		kodyaCache[noRm] = ""
		return ""
	}

	// Tambahkan header Authorization berdasarkan konfigurasi apig
	if s.config.Apig == "apisix" && s.config.Token != "" {
		req.Header.Set("Authorization", s.config.Token)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		kodyaCache[noRm] = ""
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		kodyaCache[noRm] = ""
		return ""
	}

	var apiResponse PasienAPIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		kodyaCache[noRm] = ""
		return ""
	}

	kodya := apiResponse.Data.KabKotIdentitas

	kodyaCache[noRm] = kodya

	return kodya
}

// buildDateFilterCondition membuat kondisi filter tanggal untuk query
func (s *laporanIndeksPenyakitService) buildDateFilterCondition(filter *FilterLaporan) string {
	if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
		return " AND tanggal_registrasi BETWEEN ? AND ?"
	}
	return ""
}

// convertDateFormat mengkonversi format tanggal dari DD-MM-YYYY ke format yang sesuai database
func (s *laporanIndeksPenyakitService) convertDateFormat(dateStr string) (string, error) {
	// Bersihkan string dari spasi
	dateStr = strings.TrimSpace(dateStr)

	// Coba parse berbagai format tanggal yang mungkin
	formats := []string{
		"02-01-2006", // DD-MM-YYYY
		"2006-01-02", // YYYY-MM-DD
		"02/01/2006", // DD/MM/YYYY
		"2006/01/02", // YYYY/MM/DD
		"02.01.2006", // DD.MM.YYYY
		"2006.01.02", // YYYY.MM.DD
	}

	var t time.Time
	var err error

	for _, format := range formats {
		t, err = time.Parse(format, dateStr)
		if err == nil {
			// Jika berhasil parse, return dalam format YYYY-MM-DD untuk PostgreSQL
			return t.Format("2006-01-02"), nil
		}
	}

	return "", fmt.Errorf("format tanggal tidak valid: %s (format yang didukung: DD-MM-YYYY, YYYY-MM-DD, DD/MM/YYYY, YYYY/MM/DD, DD.MM.YYYY, YYYY.MM.DD)", dateStr)
}

// GetAllLaporanIndeksPenyakit - sama dengan GetLaporanIndeksPenyakit tapi tanpa paging
func (s *laporanIndeksPenyakitService) GetAllLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporanAll, error) {
	var err error

	if filter == nil {
		filter = &FilterLaporan{}
	}

	filter.CaraBayar = strings.TrimSpace(filter.CaraBayar)
	filter.KdInstalasi = strings.TrimSpace(filter.KdInstalasi)
	filter.KdUnitLayanan = strings.TrimSpace(filter.KdUnitLayanan)
	filter.UnitLayanan = strings.TrimSpace(filter.UnitLayanan)
	filter.TanggalAwal = strings.TrimSpace(filter.TanggalAwal)
	filter.TanggalAkhir = strings.TrimSpace(filter.TanggalAkhir)
	filter.Search = strings.TrimSpace(filter.Search)

	// Tentukan query berdasarkan kd_instalasi
	var query string
	var countQuery string

	if filter.KdInstalasi == "2" {
		// Hanya pasien rawat inap - Optimized
		var dateConditionRawatInap string
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			// Validasi format tanggal
			_, err := s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}

			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateConditionRawatInap = fmt.Sprintf(" AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		// Optimized query untuk rawat inap dengan JOIN yang lebih efisien
		baseQuery := `
			FROM erm.pasien_rawat_inap p
			WHERE p.status_selesai_layanan = true
			AND p.tanggal_registrasi IS NOT NULL 
			AND p.tanggal_pulang IS NOT NULL
			AND EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
			)` + dateConditionRawatInap

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			p.tanggal_pulang as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_inap' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	} else if filter.KdInstalasi == "1" {
		// Hanya pasien rawat jalan
		dateFilterCondition := ""
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			_, err := s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}
			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateFilterCondition = fmt.Sprintf(" AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		baseQuery := `
			FROM erm.pasien_rawat_jalan p
			WHERE p.tanggal_registrasi IS NOT NULL
			AND (EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
				AND d.created_at >= CURRENT_DATE - INTERVAL '1 year'
			) OR EXISTS (
				SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
				WHERE t.no_registrasi = p.no_registrasi 
				AND t.kd_icd_9 IS NOT NULL AND t.kd_icd_9 != ''
				AND t.created_at >= CURRENT_DATE - INTERVAL '1 year'
			))` + dateFilterCondition

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			COALESCE(p.tanggal_pulang, p.tanggal_registrasi) as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_jalan' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '' AND created_at >= CURRENT_DATE - INTERVAL '1 year') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	} else {
		// Semua pasien selain rawat inap dan rawat jalan - Optimized dengan UNION yang lebih efisien
		dateFilterCondition := ""
		if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
			// Validasi format tanggal
			var err error
			_, err = s.convertDateFormat(filter.TanggalAwal)
			if err != nil {
				return nil, fmt.Errorf("format tanggal awal tidak valid: %v", err)
			}

			_, err = s.convertDateFormat(filter.TanggalAkhir)
			if err != nil {
				return nil, fmt.Errorf("format tanggal akhir tidak valid: %v", err)
			}

			// Validasi urutan tanggal - jika tanggal awal > tanggal akhir, tukar posisinya
			tanggalAwal := filter.TanggalAwal
			tanggalAkhir := filter.TanggalAkhir

			// Parse tanggal untuk membandingkan
			awalTime, _ := time.Parse("02-01-2006", filter.TanggalAwal)
			akhirTime, _ := time.Parse("02-01-2006", filter.TanggalAkhir)

			if awalTime.After(akhirTime) {
				// Jika tanggal awal > tanggal akhir, tukar posisinya
				tanggalAwal = filter.TanggalAkhir
				tanggalAkhir = filter.TanggalAwal
			}

			dateFilterCondition = fmt.Sprintf(" AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				tanggalAwal, tanggalAkhir)
		}

		// Optimized base query dengan EXISTS untuk performa lebih cepat
		baseQuery := `
			FROM (
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_igd
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_hemodialisa
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_kemoterapi
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_radioterapi
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, 'Rehabilitasi Medis' as nama_instalasi, unit_layanan, kd_unit_layanan,
					tanggal_registrasi, 
					COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
					status_pulang, sebab_meninggal
				FROM erm.pasien_rehabilitasi_medis
				WHERE tanggal_registrasi IS NOT NULL` + dateFilterCondition + `
			) p
			WHERE (EXISTS (
				SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
				WHERE d.no_registrasi = p.no_registrasi 
				AND d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != ''
			) OR EXISTS (
				SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
				WHERE t.no_registrasi = p.no_registrasi 
				AND t.kd_icd_9 IS NOT NULL AND t.kd_icd_9 != ''
			))`

		query = `SELECT 
			p.no_registrasi,
			p.no_rm,
			p.nama_pasien,
			p.jenis_kelamin,
			p.tanggal_lahir,
			p.cara_bayar,
			p.kd_instalasi,
			p.nama_instalasi,
			p.unit_layanan as smf,
			p.kd_unit_layanan,
			p.tanggal_registrasi as masuk,
			p.tanggal_pulang as keluar,
			p.status_pulang as cara_keluar,
			p.sebab_meninggal,
			'rawat_jalan' as source,
			'0 th' as umur_calculated,
			0 as lama_rawat,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_primer,
			(SELECT STRING_AGG(DISTINCT kd_icd_10, ', ') FROM erm.diagnosa_sekunder_rekam_medik WHERE no_registrasi = p.no_registrasi AND kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != '') as count_diagnosa_sekunder,
			(SELECT STRING_AGG(DISTINCT kd_icd_9, ', ') FROM erm.tindakan_cppt_dokter_rekam_medik WHERE no_registrasi = p.no_registrasi AND kd_icd_9 IS NOT NULL AND kd_icd_9 != '') as count_tindakan
		` + baseQuery

		countQuery = `SELECT COUNT(*) as total ` + baseQuery
	}

	var args []interface{}
	var whereConditions []string

	// Filter cara_bayar
	if filter.CaraBayar != "" {
		whereConditions = append(whereConditions, "LOWER(p.cara_bayar) = LOWER(?)")
		args = append(args, filter.CaraBayar)
	}

	// Filter kd_instalasi (hanya jika bukan filter khusus untuk rawat inap)
	if filter.KdInstalasi != "" && filter.KdInstalasi != "2" {
		whereConditions = append(whereConditions, "p.kd_instalasi = ?")
		args = append(args, filter.KdInstalasi)
	}

	// Filter kd_unit_layanan
	if filter.KdUnitLayanan != "" {
		whereConditions = append(whereConditions, "p.kd_unit_layanan = ?")
		args = append(args, filter.KdUnitLayanan)
	}

	// Filter unit_layanan
	if filter.UnitLayanan != "" {
		whereConditions = append(whereConditions, "LOWER(p.unit_layanan) ILIKE LOWER(?)")
		args = append(args, "%"+filter.UnitLayanan+"%")
	}

	// Filter Search (No RM, Nama Pasien, ICD 10, ICD 9) - FIXED
	if filter.Search != "" {
		// Cek apakah search adalah No RM (hanya angka)
		isNoRm := true
		for _, char := range filter.Search {
			if char < '0' || char > '9' {
				isNoRm = false
				break
			}
		}

		if isNoRm {
			// Jika search adalah No RM, gunakan pencarian exact match yang lebih cepat
			whereConditions = append(whereConditions, "p.no_rm = ?")
			args = append(args, filter.Search)
		} else {
			// Search yang diperbaiki untuk nama pasien, ICD 10, dan ICD 9
			searchCondition := `(
				LOWER(p.nama_pasien) ILIKE LOWER(?) OR
				EXISTS (
					SELECT 1 FROM erm.diagnosa_sekunder_rekam_medik d 
					WHERE d.no_registrasi = p.no_registrasi 
					AND (LOWER(d.kd_icd_10) ILIKE LOWER(?) OR LOWER(d.nama_icd_10) ILIKE LOWER(?))
				) OR
				EXISTS (
					SELECT 1 FROM erm.tindakan_cppt_dokter_rekam_medik t 
					WHERE t.no_registrasi = p.no_registrasi 
					AND (LOWER(t.kd_icd_9) ILIKE LOWER(?) OR LOWER(t.nama_icd_9) ILIKE LOWER(?))
				)
			)`

			whereConditions = append(whereConditions, searchCondition)
			args = append(args, "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%")
		}
	}

	// Tambahkan kondisi WHERE jika ada filter
	if len(whereConditions) > 0 {
		query += " AND " + strings.Join(whereConditions, " AND ")
		countQuery += " AND " + strings.Join(whereConditions, " AND ")
	}

	// Tambahkan ORDER BY - urutkan berdasarkan tanggal ASC (dari tanggal 1-31)
	if filter.Search != "" {
		// Jika ada search, urutkan berdasarkan tanggal ASC dulu, lalu relevansi search
		query += ` ORDER BY p.tanggal_registrasi ASC, p.no_rm ASC`
	} else {
		// Jika tidak ada search, urutkan berdasarkan tanggal ASC (dari tanggal 1-31)
		query += ` ORDER BY p.tanggal_registrasi ASC, p.no_rm ASC`
	}

	var totalData int64

	// Hitung total data
	err = s.db.Raw(countQuery, args...).Scan(&totalData).Error
	if err != nil {
		return nil, fmt.Errorf("error menghitung total data: %v", err)
	}

	// TIDAK ADA LIMIT DAN OFFSET - ambil semua data
	rows, err := s.db.Raw(query, args...).Rows()
	if err != nil {
		return nil, fmt.Errorf("error eksekusi query: %v", err)
	}
	defer rows.Close()

	// Inisialisasi dengan slice kosong untuk memastikan return [] bukan null
	laporanData := make([]LaporanIndeksPenyakit, 0)
	noUrut := 1

	rowCount := 0

	for rows.Next() {
		rowCount++
		var (
			noRegistrasi, noRm, namaPasien, jenisKelamin                           *string
			tanggalLahir, caraBayar, namaInstalasi, smf, masuk, keluar, caraKeluar *string
			sebabMeninggal, source, umurCalculated                                 *string
			kdInstalasi                                                            *string
			lamaRawat                                                              int
			diagnosaPrimer, diagnosaSekunder, tindakanICD9                         *string
			kdUnitLayanan                                                          *int64
		)

		err = rows.Scan(
			&noRegistrasi, &noRm, &namaPasien, &jenisKelamin, &tanggalLahir,
			&caraBayar, &kdInstalasi, &namaInstalasi, &smf, &kdUnitLayanan, &masuk, &keluar,
			&caraKeluar, &sebabMeninggal, &source, &umurCalculated, &lamaRawat,
			&diagnosaPrimer, &diagnosaSekunder, &tindakanICD9,
		)
		if err != nil {
			return nil, fmt.Errorf("error scan row: %v", err)
		}

		getStringValue := func(s *string) string {
			if s != nil {
				return *s
			}
			return ""
		}

		noRmValue := getStringValue(noRm)
		namaPasienValue := getStringValue(namaPasien)
		jenisKelaminValue := getStringValue(jenisKelamin)
		smfValue := getStringValue(smf)
		namaInstalasiValue := getStringValue(namaInstalasi)
		masukValue := getStringValue(masuk)
		keluarValue := getStringValue(keluar)
		caraKeluarValue := getStringValue(caraKeluar)
		sebabMeninggalValue := getStringValue(sebabMeninggal)

		// Gunakan kode ICD langsung dari query
		diagnosaUtama := getStringValue(diagnosaPrimer)
		diagnosaSekunderArray := []string{}
		if getStringValue(diagnosaSekunder) != "" {
			diagnosaSekunderArray = strings.Split(getStringValue(diagnosaSekunder), ", ")
		}
		icd9CM := []string{}
		if getStringValue(tindakanICD9) != "" {
			icd9CM = strings.Split(getStringValue(tindakanICD9), ", ")
		}

		// Gunakan array diagnosa sekunder langsung
		diagnosaSekunderFinal := diagnosaSekunderArray

		jenisKelaminFormatted := "Lk"
		if strings.ToLower(jenisKelaminValue) == "perempuan" || strings.ToLower(jenisKelaminValue) == "pr" {
			jenisKelaminFormatted = "Pr"
		}

		masukFormatted := ""
		var masukTime, keluarTime time.Time
		var masukErr, keluarErr error

		if masukValue != "" {
			masukTime, masukErr = time.Parse("02-01-2006", masukValue)
			if masukErr != nil {
				masukTime, masukErr = time.Parse("2006-01-02", masukValue)
			}
			if masukErr == nil {
				masukFormatted = masukTime.Format("02-01-2006")
			} else {
				masukFormatted = masukValue
			}
		}

		keluarFormatted := ""
		if keluarValue != "" {
			keluarTime, keluarErr = time.Parse("02-01-2006", keluarValue)
			if keluarErr != nil {
				keluarTime, keluarErr = time.Parse("2006-01-02", keluarValue)
			}
			if keluarErr == nil {
				keluarFormatted = keluarTime.Format("02-01-2006")
			} else {
				keluarFormatted = keluarValue
			}
		}

		lamaRawatCalculated := 0
		if masukErr == nil && keluarErr == nil {
			duration := keluarTime.Sub(masukTime)
			lamaRawatCalculated = int(duration.Hours() / 24)

			// Jika tanggal masuk dan keluar sama, maka lama rawat = 1 hari
			if lamaRawatCalculated == 0 {
				lamaRawatCalculated = 1
			} else if lamaRawatCalculated < 0 {
				lamaRawatCalculated = 0
			}
		}

		umurCalculatedValue := "0 th"
		if tanggalLahir != nil && *tanggalLahir != "" {
			var tanggalLahirTime time.Time
			var tanggalLahirErr error

			tanggalLahirTime, tanggalLahirErr = time.Parse("02-01-2006", *tanggalLahir)
			if tanggalLahirErr != nil {
				tanggalLahirTime, tanggalLahirErr = time.Parse("2006-01-02", *tanggalLahir)
			}

			if tanggalLahirErr == nil && masukErr == nil {
				duration := masukTime.Sub(tanggalLahirTime)
				umurTahun := int(duration.Hours() / 24 / 365)
				umurCalculatedValue = fmt.Sprintf("%d th", umurTahun)
			}
		}

		// Handle kd_unit_layanan dan unit_layanan
		kdUnitLayananValue := int64(0)
		if kdUnitLayanan != nil {
			kdUnitLayananValue = *kdUnitLayanan
		}

		// unit_layanan sama dengan smf (unit_layanan as smf)
		unitLayananValue := smfValue

		laporan := LaporanIndeksPenyakit{
			NoUrut:             noUrut,
			NoRm:               noRmValue,
			NamaPasien:         namaPasienValue,
			Umur:               umurCalculatedValue,
			JenisKelamin:       jenisKelaminFormatted,
			Kodya:              s.getKodyaFromAPI(noRmValue),
			SMF:                smfValue,
			KdUnitLayanan:      kdUnitLayananValue,
			UnitLayanan:        unitLayananValue,
			NamaInstalasi:      namaInstalasiValue,
			Masuk:              masukFormatted,
			Keluar:             keluarFormatted,
			Lama:               lamaRawatCalculated,
			CaraKeluar:         caraKeluarValue,
			DiagnosaUtama:      diagnosaUtama,
			DiagnosaSekunder:   diagnosaSekunderFinal,
			DiagnosaKomplikasi: "",
			PenyebabLuarCedera: "", // Belum ada data
			ICD9CM:             icd9CM,
			SebabKematian:      sebabMeninggalValue,
		}

		laporanData = append(laporanData, laporan)
		noUrut++
	}

	return &ResponseLaporanAll{
		Data:      laporanData,
		TotalData: totalData,
	}, nil
}
