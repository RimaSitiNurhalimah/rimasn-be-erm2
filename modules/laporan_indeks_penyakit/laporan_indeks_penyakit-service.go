package laporanindekspenyakit

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LaporanIndeksPenyakitService interface {
	GetLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporan, error)
}

type laporanIndeksPenyakitService struct {
	db *gorm.DB
}

func NewLaporanIndeksPenyakitService(db *gorm.DB) LaporanIndeksPenyakitService {
	return &laporanIndeksPenyakitService{
		db: db,
	}
}

func (s *laporanIndeksPenyakitService) GetLaporanIndeksPenyakit(filter *FilterLaporan) (*ResponseLaporan, error) {
	var err error

	if filter == nil {
		filter = &FilterLaporan{}
	}

	fmt.Printf("=== FILTER VALUES DEBUG ===\n")
	fmt.Printf("Original filter values:\n")
	fmt.Printf("- cara_bayar: '%s'\n", filter.CaraBayar)
	fmt.Printf("- kd_instalasi: '%s'\n", filter.KdInstalasi)
	fmt.Printf("- tanggal_awal: '%s'\n", filter.TanggalAwal)
	fmt.Printf("- tanggal_akhir: '%s'\n", filter.TanggalAkhir)
	fmt.Printf("- search: '%s'\n", filter.Search)
	fmt.Printf("- page: %d\n", filter.Page)
	fmt.Printf("- limit: %d\n", filter.Limit)
	fmt.Printf("=== END FILTER VALUES DEBUG ===\n")

	filter.CaraBayar = strings.TrimSpace(filter.CaraBayar)
	filter.KdInstalasi = strings.TrimSpace(filter.KdInstalasi)
	filter.TanggalAwal = strings.TrimSpace(filter.TanggalAwal)
	filter.TanggalAkhir = strings.TrimSpace(filter.TanggalAkhir)
	filter.Search = strings.TrimSpace(filter.Search)

	// Tentukan query berdasarkan kd_instalasi
	var query string
	var countQuery string
	var dateArgs []interface{}

	if filter.KdInstalasi == "2" {
		// Hanya pasien rawat inap
		// Siapkan filter tanggal untuk rawat inap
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

			dateConditionRawatInap = fmt.Sprintf(" AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				filter.TanggalAwal, filter.TanggalAkhir)
		}

		query = `
			SELECT 
				p.no_registrasi,
				p.no_rm,
				p.nama_pasien,
				p.jenis_kelamin,
				p.tanggal_lahir,
				p.cara_bayar,
				p.kd_instalasi,
				p.nama_instalasi,
				p.unit_layanan as smf,
				p.tanggal_registrasi as masuk,
				p.tanggal_pulang as keluar,
				p.status_pulang as cara_keluar,
				p.sebab_meninggal,
				'rawat_inap' as source,
				'0 th' as umur_calculated,
				0 as lama_rawat,
				COALESCE(d_primer.kode_diagnosa_primer, '') as count_diagnosa_primer,
				COALESCE(d_sekunder.kode_diagnosa_sekunder, '') as count_diagnosa_sekunder,
				COALESCE(t.kode_tindakan, '') as count_tindakan
			FROM erm.pasien_rawat_inap p
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_primer
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_primer ON p.no_registrasi = d_primer.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_sekunder
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_sekunder ON p.no_registrasi = d_sekunder.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_9, ', ') as kode_tindakan
				FROM erm.tindakan_cppt_dokter_rekam_medik 
				WHERE kd_icd_9 IS NOT NULL AND kd_icd_9 != ''
				GROUP BY no_registrasi
			) t ON p.no_registrasi = t.no_registrasi
			WHERE p.status_selesai_layanan = true
			AND p.tanggal_registrasi IS NOT NULL 
			AND p.tanggal_pulang IS NOT NULL
			AND (
				(d_primer.kode_diagnosa_primer IS NOT NULL AND d_primer.kode_diagnosa_primer != '')
				OR (d_sekunder.kode_diagnosa_sekunder IS NOT NULL AND d_sekunder.kode_diagnosa_sekunder != '')
				OR (t.kode_tindakan IS NOT NULL AND t.kode_tindakan != '')
			)` + dateConditionRawatInap + `
		`

		countQuery = `
			SELECT COUNT(*) as total FROM erm.pasien_rawat_inap p
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_primer
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_primer ON p.no_registrasi = d_primer.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_sekunder
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_sekunder ON p.no_registrasi = d_sekunder.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_9, ', ') as kode_tindakan
				FROM erm.tindakan_cppt_dokter_rekam_medik 
				WHERE kd_icd_9 IS NOT NULL AND kd_icd_9 != ''
				GROUP BY no_registrasi
			) t ON p.no_registrasi = t.no_registrasi
			WHERE p.status_selesai_layanan = true
			AND p.tanggal_registrasi IS NOT NULL 
			AND p.tanggal_pulang IS NOT NULL
			AND (
				(d_primer.kode_diagnosa_primer IS NOT NULL AND d_primer.kode_diagnosa_primer != '')
				OR (d_sekunder.kode_diagnosa_sekunder IS NOT NULL AND d_sekunder.kode_diagnosa_sekunder != '')
				OR (t.kode_tindakan IS NOT NULL AND t.kode_tindakan != '')
			)` + dateConditionRawatInap + `
		`
	} else {
		// Semua pasien selain rawat inap (kd_instalasi = 1 atau kosong)
		// Buat query dengan filter tanggal yang diterapkan di setiap subquery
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

			// Jika database menyimpan tanggal sebagai DD-MM-YYYY string, gunakan TO_DATE untuk parsing
			dateFilterCondition = fmt.Sprintf(" AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')",
				filter.TanggalAwal, filter.TanggalAkhir)
			// Jangan gunakan dateArgs untuk UNION queries karena menyebabkan parameter mismatch
			dateArgs = []interface{}{}
		} else {
			// Jika tidak ada filter tanggal, set dateFilterCondition ke string kosong
			dateFilterCondition = ""
		}

		fmt.Printf("=== DATE FILTER CONDITION ===\n")
		fmt.Printf("Date filter condition: '%s'\n", dateFilterCondition)
		fmt.Printf("Filter tanggal_awal: '%s'\n", filter.TanggalAwal)
		fmt.Printf("Filter tanggal_akhir: '%s'\n", filter.TanggalAkhir)
		fmt.Printf("Date args: %v\n", dateArgs)
		fmt.Printf("=== END DATE FILTER CONDITION ===\n")

		query = `
			SELECT 
				p.no_registrasi,
				p.no_rm,
				p.nama_pasien,
				p.jenis_kelamin,
				p.tanggal_lahir,
				p.cara_bayar,
				p.kd_instalasi,
				p.nama_instalasi,
				p.unit_layanan as smf,
				p.tanggal_registrasi as masuk,
				p.tanggal_pulang as keluar,
				p.status_pulang as cara_keluar,
				p.sebab_meninggal,
				'rawat_jalan' as source,
				'0 th' as umur_calculated,
				0 as lama_rawat,
				COALESCE(d_primer.kode_diagnosa_primer, '') as count_diagnosa_primer,
				COALESCE(d_sekunder.kode_diagnosa_sekunder, '') as count_diagnosa_sekunder,
				COALESCE(t.kode_tindakan, '') as count_tindakan
			FROM (
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_rawat_jalan
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_igd
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_hemodialisa
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_kemoterapi
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_radioterapi
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
					cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, 'Rehabilitasi Medis' as nama_instalasi, unit_layanan,
					tanggal_registrasi, tanggal_pulang, status_pulang, sebab_meninggal
				FROM erm.pasien_rehabilitasi_medis
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
			) p
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_primer
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_primer ON p.no_registrasi = d_primer.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_sekunder
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_sekunder ON p.no_registrasi = d_sekunder.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_9, ', ') as kode_tindakan
				FROM erm.tindakan_cppt_dokter_rekam_medik 
				WHERE kd_icd_9 IS NOT NULL AND kd_icd_9 != ''
				GROUP BY no_registrasi
			) t ON p.no_registrasi = t.no_registrasi
			WHERE (
				(d_primer.kode_diagnosa_primer IS NOT NULL AND d_primer.kode_diagnosa_primer != '')
				OR (d_sekunder.kode_diagnosa_sekunder IS NOT NULL AND d_sekunder.kode_diagnosa_sekunder != '')
				OR (t.kode_tindakan IS NOT NULL AND t.kode_tindakan != '')
			)
		`

		countQuery = `
			SELECT COUNT(*) as total FROM (
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_rawat_jalan
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_igd
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_hemodialisa
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_kemoterapi
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_radioterapi
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
				
				UNION ALL
				
				SELECT 
					no_registrasi, no_rm, cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, tanggal_registrasi
				FROM erm.pasien_rehabilitasi_medis
				WHERE status_selesai_layanan = true
				AND tanggal_registrasi IS NOT NULL 
				AND tanggal_pulang IS NOT NULL` + dateFilterCondition + `
			) p
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_primer
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'primer' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_primer ON p.no_registrasi = d_primer.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_10, ', ') as kode_diagnosa_sekunder
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE kategori = 'sekunder' AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				GROUP BY no_registrasi
			) d_sekunder ON p.no_registrasi = d_sekunder.no_registrasi
			LEFT JOIN (
				SELECT no_registrasi, STRING_AGG(DISTINCT kd_icd_9, ', ') as kode_tindakan
				FROM erm.tindakan_cppt_dokter_rekam_medik 
				WHERE kd_icd_9 IS NOT NULL AND kd_icd_9 != ''
				GROUP BY no_registrasi
			) t ON p.no_registrasi = t.no_registrasi
			WHERE (
				(d_primer.kode_diagnosa_primer IS NOT NULL AND d_primer.kode_diagnosa_primer != '')
				OR (d_sekunder.kode_diagnosa_sekunder IS NOT NULL AND d_sekunder.kode_diagnosa_sekunder != '')
				OR (t.kode_tindakan IS NOT NULL AND t.kode_tindakan != '')
			)
		`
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

	// Filter tanggal sudah ditangani di bagian atas, tidak perlu duplikasi

	// Filter Search (No RM, Nama Pasien, ICD 10, ICD 9) - Optimized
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
			fmt.Printf("No RM search: exact match for %s\n", filter.Search)
		} else {
			// Jika bukan No RM, cek apakah ini nama pasien atau ICD
			// Coba cari dulu berdasarkan nama pasien - Optimized
			// Cari berdasarkan kd_instalasi yang dipilih untuk mempercepat
			var namaPasienQuery string
			if filter.KdInstalasi == "2" {
				// Hanya rawat inap
				namaPasienQuery = `
					SELECT DISTINCT no_registrasi 
					FROM erm.pasien_rawat_inap
					WHERE status_selesai_layanan = true
					AND LOWER(nama_pasien) ILIKE LOWER(?)
					LIMIT 50
				`
			} else {
				// Rawat jalan dan lainnya
				namaPasienQuery = `
					SELECT DISTINCT no_registrasi 
					FROM (
						SELECT no_registrasi, nama_pasien FROM erm.pasien_rawat_jalan
						WHERE status_selesai_layanan = true
						UNION ALL
						SELECT no_registrasi, nama_pasien FROM erm.pasien_igd
						WHERE status_selesai_layanan = true
					) all_pasien
					WHERE LOWER(nama_pasien) ILIKE LOWER(?)
					LIMIT 50
				`
			}

			var namaPasienRegistrations []string
			err = s.db.Raw(namaPasienQuery, "%"+filter.Search+"%").Scan(&namaPasienRegistrations).Error
			if err != nil {
				fmt.Printf("Error searching nama pasien: %v\n", err)
			}
			fmt.Printf("Nama pasien search found %d registrations\n", len(namaPasienRegistrations))

			// Coba cari dulu di diagnosa ICD 10 dari rekam medik - Optimized
			icd10QueryRekamMedik := `
				SELECT DISTINCT no_registrasi 
				FROM erm.diagnosa_sekunder_rekam_medik 
				WHERE (kd_icd_10 ILIKE ? OR nama_icd_10 ILIKE ?)
				AND (kategori = 'primer' OR kategori = 'sekunder')
				AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				LIMIT 50
			`

			var icd10RegistrationsRekamMedik []string
			err = s.db.Raw(icd10QueryRekamMedik, "%"+filter.Search+"%", "%"+filter.Search+"%").Scan(&icd10RegistrationsRekamMedik).Error
			if err != nil {
				fmt.Printf("Error searching ICD 10 rekam medik: %v\n", err)
			}
			fmt.Printf("ICD 10 rekam medik search found %d registrations\n", len(icd10RegistrationsRekamMedik))

			// Cari juga di diagnosa ICD 10 dari CPPT - Optimized
			icd10QueryCPPT := `
				SELECT DISTINCT noregistrasi 
				FROM erm.diagnosa_sekunder 
				WHERE (kd_icd_10 ILIKE ? OR nama_icd_10 ILIKE ?)
				AND (kategori = 'primer' OR kategori = 'sekunder')
				AND kd_icd_10 IS NOT NULL AND kd_icd_10 != ''
				LIMIT 50
			`

			var icd10RegistrationsCPPT []string
			err = s.db.Raw(icd10QueryCPPT, "%"+filter.Search+"%", "%"+filter.Search+"%").Scan(&icd10RegistrationsCPPT).Error
			if err != nil {
				fmt.Printf("Error searching ICD 10 CPPT: %v\n", err)
			}
			fmt.Printf("ICD 10 CPPT search found %d registrations\n", len(icd10RegistrationsCPPT))

			// Cari di tindakan ICD 9 - Optimized
			icd9Query := `
				SELECT DISTINCT no_registrasi 
				FROM erm.tindakan_cppt_dokter_rekam_medik 
				WHERE (kd_icd_9 ILIKE ? OR nama_icd_9 ILIKE ?)
				AND kd_icd_9 IS NOT NULL AND kd_icd_9 != ''
				LIMIT 50
			`

			var icd9Registrations []string
			err = s.db.Raw(icd9Query, "%"+filter.Search+"%", "%"+filter.Search+"%").Scan(&icd9Registrations).Error
			if err != nil {
				fmt.Printf("Error searching ICD 9: %v\n", err)
			}
			fmt.Printf("ICD 9 search found %d registrations\n", len(icd9Registrations))

			// Gabungkan semua hasil - Optimized
			allRegistrations := make(map[string]bool)

			// Jika sudah ada hasil dari nama pasien, prioritaskan itu
			if len(namaPasienRegistrations) > 0 {
				for _, reg := range namaPasienRegistrations {
					allRegistrations[reg] = true
				}
				fmt.Printf("Using nama pasien results: %d registrations\n", len(namaPasienRegistrations))
			} else {
				// Jika tidak ada nama pasien, cari di ICD
				for _, reg := range icd10RegistrationsRekamMedik {
					allRegistrations[reg] = true
				}
				for _, reg := range icd10RegistrationsCPPT {
					allRegistrations[reg] = true
				}
				for _, reg := range icd9Registrations {
					allRegistrations[reg] = true
				}
			}

			var finalRegistrations []string
			for reg := range allRegistrations {
				finalRegistrations = append(finalRegistrations, reg)
			}

			fmt.Printf("Total unique registrations found: %d\n", len(finalRegistrations))

			if len(finalRegistrations) > 0 {
				// Batasi maksimal 50 hasil untuk performa
				if len(finalRegistrations) > 50 {
					finalRegistrations = finalRegistrations[:50]
					fmt.Printf("Limited to 50 registrations for performance\n")
				}

				// Gunakan IN untuk pencarian yang lebih cepat
				placeholders := make([]string, len(finalRegistrations))
				for i := range finalRegistrations {
					placeholders[i] = "?"
					args = append(args, finalRegistrations[i])
				}
				inCondition := fmt.Sprintf("p.no_registrasi IN (%s)", strings.Join(placeholders, ","))
				whereConditions = append(whereConditions, inCondition)
				fmt.Printf("Added IN condition for %d registrations\n", len(finalRegistrations))
			} else {
				// Jika tidak ada hasil, return empty result
				whereConditions = append(whereConditions, "1 = 0")
				fmt.Printf("No results found, adding 1=0 condition\n")
			}
		}
		fmt.Printf("Search filter: %s (isNoRm: %v)\n", filter.Search, isNoRm)
	}

	// Tambahkan kondisi WHERE jika ada filter (hanya untuk rawat inap)
	if len(whereConditions) > 0 && filter.KdInstalasi == "2" {
		// Cek apakah ada kondisi "1 = 0" yang berarti tidak ada hasil
		hasNoResults := false
		for _, condition := range whereConditions {
			if condition == "1 = 0" {
				hasNoResults = true
				break
			}
		}

		if hasNoResults {
			// Jika ada kondisi "1 = 0", ganti seluruh WHERE clause menggunakan regex
			wherePattern := regexp.MustCompile(`WHERE p\.status_selesai_layanan = true\s+AND p\.tanggal_registrasi IS NOT NULL\s+AND p\.tanggal_pulang IS NOT NULL\s+AND has_diagnosis\.no_registrasi IS NOT NULL`)
			query = wherePattern.ReplaceAllString(query, "WHERE 1 = 0")
			countQuery = wherePattern.ReplaceAllString(countQuery, "WHERE 1 = 0")
		} else {
			// Untuk rawat inap, query sudah memiliki WHERE clause, jadi tambahkan AND
			// Hapus kondisi "1 = 0" dari whereConditions jika ada
			var filteredConditions []string
			for _, condition := range whereConditions {
				if condition != "1 = 0" {
					filteredConditions = append(filteredConditions, condition)
				}
			}

			if len(filteredConditions) > 0 {
				query += " AND " + strings.Join(filteredConditions, " AND ")
				countQuery += " AND " + strings.Join(filteredConditions, " AND ")
			}
		}
	}

	// Tambahkan kondisi WHERE untuk query non-rawat inap jika ada filter
	if len(whereConditions) > 0 && filter.KdInstalasi != "2" {
		// Cek apakah ada kondisi "1 = 0" yang berarti tidak ada hasil
		hasNoResults := false
		for _, condition := range whereConditions {
			if condition == "1 = 0" {
				hasNoResults = true
				break
			}
		}

		if hasNoResults {
			// Jika ada kondisi "1 = 0", ganti WHERE clause yang ada
			wherePattern := regexp.MustCompile(`WHERE has_diagnosis\.no_registrasi IS NOT NULL`)
			query = wherePattern.ReplaceAllString(query, "WHERE 1 = 0")
			countQuery = wherePattern.ReplaceAllString(countQuery, "WHERE 1 = 0")
		} else {
			// Untuk query non-rawat inap, query sudah memiliki WHERE clause, jadi tambahkan AND
			// Hapus kondisi "1 = 0" dari whereConditions jika ada
			var filteredConditions []string
			for _, condition := range whereConditions {
				if condition != "1 = 0" {
					filteredConditions = append(filteredConditions, condition)
				}
			}

			if len(filteredConditions) > 0 {
				query += " AND " + strings.Join(filteredConditions, " AND ")
				countQuery += " AND " + strings.Join(filteredConditions, " AND ")
			}
		}
	}

	fmt.Printf("Final WHERE conditions: %v\n", whereConditions)
	fmt.Printf("Final args count: %d\n", len(args))
	for i, arg := range args {
		fmt.Printf("Arg %d: %v (type: %T)\n", i, arg, arg)
	}
	fmt.Printf("Filter values: cara_bayar='%s', kd_instalasi='%s', tanggal_awal='%s', tanggal_akhir='%s', search='%s'\n",
		filter.CaraBayar, filter.KdInstalasi, filter.TanggalAwal, filter.TanggalAkhir, filter.Search)
	fmt.Printf("KdInstalasi filter value: '%s'\n", filter.KdInstalasi)

	// Optimasi: Tambahkan LIMIT untuk mengurangi data yang diproses jika ada search
	if filter.Search != "" {
		query += ` ORDER BY p.tanggal_registrasi DESC`
	} else {
		query += ` ORDER BY 
			count_diagnosa_primer DESC,
			count_diagnosa_sekunder DESC,
			count_tindakan DESC,
			p.tanggal_registrasi DESC`
	}

	var totalData int64

	// Gunakan count query yang sebenarnya untuk mendapatkan total yang akurat
	fmt.Printf("Count Query: %s\n", countQuery)
	fmt.Printf("Count Args: %v\n", args)

	// Buat args untuk count query (tidak perlu dateArgs karena tanggal sudah di-embed dalam query)
	var countArgs []interface{}
	// Hanya tambahkan args untuk filter lainnya (cara_bayar, kd_instalasi, search)
	countArgs = append(countArgs, args...)

	fmt.Printf("Count Query: %s\n", countQuery)
	fmt.Printf("Count Args: %v\n", countArgs)

	err = s.db.Raw(countQuery, countArgs...).Scan(&totalData).Error
	if err != nil {
		fmt.Printf("Error in count query: %v\n", err)
		return nil, fmt.Errorf("error menghitung total data: %v", err)
	}
	fmt.Printf("Total data found: %d\n", totalData)

	// Jika tidak ada data ditemukan, berikan informasi lebih detail
	if totalData == 0 {
		fmt.Printf("=== NO DATA FOUND ===\n")
		fmt.Printf("Filter yang digunakan:\n")
		fmt.Printf("- kd_instalasi: '%s'\n", filter.KdInstalasi)
		fmt.Printf("- cara_bayar: '%s'\n", filter.CaraBayar)
		fmt.Printf("- tanggal_awal: '%s'\n", filter.TanggalAwal)
		fmt.Printf("- tanggal_akhir: '%s'\n", filter.TanggalAkhir)
		fmt.Printf("- search: '%s'\n", filter.Search)
		fmt.Printf("Kemungkinan penyebab:\n")
		fmt.Printf("1. Tidak ada data di rentang tanggal tersebut\n")
		fmt.Printf("2. Filter kd_instalasi tidak sesuai dengan data yang ada\n")
		fmt.Printf("3. Data belum selesai layanan (status_selesai_layanan = false)\n")
		fmt.Printf("=== END NO DATA INFO ===\n")
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}

	// Optimasi: Kurangi limit jika ada search untuk mempercepat
	if filter.Search != "" && filter.Limit > 50 {
		filter.Limit = 50
	} else if filter.Limit <= 0 {
		filter.Limit = 10
	}

	offset := (filter.Page - 1) * filter.Limit
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", filter.Limit, offset)

	// Buat args untuk query utama (tidak perlu dateArgs karena tanggal sudah di-embed dalam query)
	var mainArgs []interface{}
	// Hanya tambahkan args untuk filter lainnya (cara_bayar, kd_instalasi, search)
	mainArgs = append(mainArgs, args...)

	fmt.Printf("=== FINAL QUERY DEBUG ===\n")
	// Tampilkan hanya 500 karakter pertama untuk query yang panjang
	if len(query) > 500 {
		fmt.Printf("Final Query (first 500 chars): %s...\n", query[:500])
	} else {
		fmt.Printf("Final Query: %s\n", query)
	}
	fmt.Printf("Final Args count: %d\n", len(mainArgs))
	if len(mainArgs) <= 10 {
		fmt.Printf("Final Args: %v\n", mainArgs)
	} else {
		fmt.Printf("Final Args (first 10): %v\n", mainArgs[:10])
	}
	fmt.Printf("=== END FINAL QUERY DEBUG ===\n")

	// Debug: cek apakah ada data yang sesuai filter
	fmt.Printf("=== CHECKING AVAILABLE DATA ===\n")

	// Test query untuk melihat data yang ada di database (tanpa filter)
	testQuery := `
		SELECT tanggal_registrasi, no_registrasi, nama_pasien, kd_instalasi, status_selesai_layanan
		FROM erm.pasien_rawat_jalan 
		ORDER BY tanggal_registrasi DESC 
		LIMIT 10
	`
	var testResults []struct {
		TanggalRegistrasi    string `json:"tanggal_registrasi"`
		NoRegistrasi         string `json:"no_registrasi"`
		NamaPasien           string `json:"nama_pasien"`
		KdInstalasi          string `json:"kd_instalasi"`
		StatusSelesaiLayanan bool   `json:"status_selesai_layanan"`
	}
	s.db.Raw(testQuery).Scan(&testResults)
	fmt.Printf("Sample data from database (rawat jalan):\n")
	for _, result := range testResults {
		fmt.Printf("  - tanggal: '%s', no_reg: '%s', nama: '%s', kd_instalasi: '%s', status_selesai: %t\n",
			result.TanggalRegistrasi, result.NoRegistrasi, result.NamaPasien, result.KdInstalasi, result.StatusSelesaiLayanan)
	}

	// Debug: cek format tanggal di database
	if len(testResults) > 0 {
		fmt.Printf("Format tanggal di database: '%s' (contoh dari data pertama)\n", testResults[0].TanggalRegistrasi)
	}

	// Cek apakah ada data 2025 sama sekali
	check2025Query := `
		SELECT COUNT(*) as count_all, 
		       COUNT(CASE WHEN status_selesai_layanan = true THEN 1 END) as count_selesai,
		       MIN(tanggal_registrasi) as min_date, 
		       MAX(tanggal_registrasi) as max_date
		FROM erm.pasien_rawat_jalan 
		WHERE TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('01-01-2025', 'DD-MM-YYYY')
	`
	var check2025Result struct {
		CountAll     int    `json:"count_all"`
		CountSelesai int    `json:"count_selesai"`
		MinDate      string `json:"min_date"`
		MaxDate      string `json:"max_date"`
	}
	s.db.Raw(check2025Query).Scan(&check2025Result)
	fmt.Printf("Data 2025: total=%d, selesai_layanan=%d, range='%s' to '%s'\n",
		check2025Result.CountAll, check2025Result.CountSelesai, check2025Result.MinDate, check2025Result.MaxDate)

	// Cek juga data IGD
	testQueryIGD := `
		SELECT tanggal_registrasi, no_registrasi, nama_pasien, kd_instalasi
		FROM erm.pasien_igd 
		WHERE status_selesai_layanan = true 
		ORDER BY tanggal_registrasi DESC 
		LIMIT 5
	`
	var testResultsIGD []struct {
		TanggalRegistrasi string `json:"tanggal_registrasi"`
		NoRegistrasi      string `json:"no_registrasi"`
		NamaPasien        string `json:"nama_pasien"`
		KdInstalasi       string `json:"kd_instalasi"`
	}
	s.db.Raw(testQueryIGD).Scan(&testResultsIGD)
	fmt.Printf("Sample data from database (IGD):\n")
	for _, result := range testResultsIGD {
		fmt.Printf("  - tanggal: '%s', no_reg: '%s', nama: '%s', kd_instalasi: '%s'\n",
			result.TanggalRegistrasi, result.NoRegistrasi, result.NamaPasien, result.KdInstalasi)
	}

	if filter.TanggalAwal != "" && filter.TanggalAkhir != "" {
		fmt.Printf("Filter tanggal: '%s' sampai '%s'\n", filter.TanggalAwal, filter.TanggalAkhir)
		fmt.Printf("Using direct DD-MM-YYYY format for filter: '%s' sampai '%s'\n", filter.TanggalAwal, filter.TanggalAkhir)

		// Test query dengan filter tanggal untuk melihat apakah ada data yang match
		testQueryWithDate := fmt.Sprintf(`
			SELECT COUNT(*) as count, MIN(tanggal_registrasi) as min_date, MAX(tanggal_registrasi) as max_date
			FROM erm.pasien_rawat_jalan 
			WHERE status_selesai_layanan = true 
			AND tanggal_registrasi IS NOT NULL 
			AND tanggal_pulang IS NOT NULL
			AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') 
			AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')
		`, filter.TanggalAwal, filter.TanggalAkhir)

		// Test query tanpa status_selesai_layanan untuk perbandingan
		testQueryWithoutStatus := fmt.Sprintf(`
			SELECT COUNT(*) as count, MIN(tanggal_registrasi) as min_date, MAX(tanggal_registrasi) as max_date
			FROM erm.pasien_rawat_jalan 
			WHERE tanggal_registrasi IS NOT NULL 
			AND tanggal_pulang IS NOT NULL
			AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') >= TO_DATE('%s', 'DD-MM-YYYY') 
			AND TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') <= TO_DATE('%s', 'DD-MM-YYYY')
		`, filter.TanggalAwal, filter.TanggalAkhir)

		var dateTestResult struct {
			Count   int    `json:"count"`
			MinDate string `json:"min_date"`
			MaxDate string `json:"max_date"`
		}
		s.db.Raw(testQueryWithDate).Scan(&dateTestResult)
		fmt.Printf("Data dengan filter tanggal (status=true): count=%d, min_date='%s', max_date='%s'\n",
			dateTestResult.Count, dateTestResult.MinDate, dateTestResult.MaxDate)

		var dateTestResultWithoutStatus struct {
			Count   int    `json:"count"`
			MinDate string `json:"min_date"`
			MaxDate string `json:"max_date"`
		}
		s.db.Raw(testQueryWithoutStatus).Scan(&dateTestResultWithoutStatus)
		fmt.Printf("Data dengan filter tanggal (tanpa status): count=%d, min_date='%s', max_date='%s'\n",
			dateTestResultWithoutStatus.Count, dateTestResultWithoutStatus.MinDate, dateTestResultWithoutStatus.MaxDate)
	}

	fmt.Printf("=== END CHECKING DATA ===\n")

	rows, err := s.db.Raw(query, mainArgs...).Rows()
	if err != nil {
		return nil, fmt.Errorf("error eksekusi query: %v", err)
	}
	defer rows.Close()

	// Inisialisasi dengan slice kosong untuk memastikan return [] bukan null
	laporanData := make([]LaporanIndeksPenyakit, 0)
	noUrut := (filter.Page-1)*filter.Limit + 1

	fmt.Printf("Starting to scan rows...\n")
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
		)

		err = rows.Scan(
			&noRegistrasi, &noRm, &namaPasien, &jenisKelamin, &tanggalLahir,
			&caraBayar, &kdInstalasi, &namaInstalasi, &smf, &masuk, &keluar,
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

		noRegistrasiValue := getStringValue(noRegistrasi)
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

		// Debug: log diagnosa sekunder yang ditemukan
		fmt.Printf("Diagnosa sekunder untuk no_registrasi %s: %v (jumlah: %d)\n",
			noRegistrasiValue, diagnosaSekunderArray, len(diagnosaSekunderArray))

		// Gunakan array diagnosa sekunder langsung
		diagnosaSekunderFinal := diagnosaSekunderArray

		// Gunakan icd9CM yang sudah diambil dari query
		// icd9CM sudah diambil dari query sebelumnya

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

			fmt.Printf("Lama rawat untuk %s: masuk=%s, keluar=%s, lama=%d hari\n",
				noRegistrasiValue, masukFormatted, keluarFormatted, lamaRawatCalculated)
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

		laporan := LaporanIndeksPenyakit{
			NoUrut:             noUrut,
			NoRm:               noRmValue,
			NamaPasien:         namaPasienValue,
			Umur:               umurCalculatedValue,
			JenisKelamin:       jenisKelaminFormatted,
			Kodya:              s.getKodyaFromAPI(noRmValue),
			SMF:                smfValue,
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

	fmt.Printf("Successfully scanned %d rows, created %d laporan data\n", rowCount, len(laporanData))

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

func (s *laporanIndeksPenyakitService) getDiagnosaKomplikasi(noRegistrasi string) ([]string, error) {
	var diagnosa []string

	// Coba ambil dari rekam medik dulu (prioritas)
	err := s.db.Raw(`
		SELECT kd_icd_10 
		FROM erm.diagnosa_sekunder_rekam_medik 
		WHERE no_registrasi = ? AND kategori = 'komplikasi'
		ORDER BY created_at
	`, noRegistrasi).Scan(&diagnosa).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Jika tidak ada data dari rekam medik, ambil dari CPPT
	if len(diagnosa) == 0 {
		err = s.db.Raw(`
			SELECT kd_icd_10 
			FROM erm.diagnosa_sekunder 
			WHERE noregistrasi = ? AND kategori = 'komplikasi'
			ORDER BY created_at
		`, noRegistrasi).Scan(&diagnosa).Error

		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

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

	url := fmt.Sprintf("https://simrs-rsudam.com/api/v1.0/rmpasien/getbynorm/%s", noRm)

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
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
