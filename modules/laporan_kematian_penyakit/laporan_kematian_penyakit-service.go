package laporan_kematian_penyakit

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

type LaporanKematianPenyakitService interface {
	GetLaporanKematianPenyakit(bulan, tahun string, kdInstalasi int64) (*LaporanKematianPenyakitResponse, error)
}

type laporanKematianPenyakitService struct {
	db *gorm.DB
}

func NewLaporanKematianPenyakitService(db *gorm.DB) LaporanKematianPenyakitService {
	return &laporanKematianPenyakitService{
		db: db,
	}
}

func (s *laporanKematianPenyakitService) GetLaporanKematianPenyakit(bulan, tahun string, kdInstalasi int64) (*LaporanKematianPenyakitResponse, error) {
	// Konversi nama bulan ke angka
	bulanMap := map[string]string{
		"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
		"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
		"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
	}

	bulanAngka, exists := bulanMap[bulan]
	if !exists {
		return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
	}

	likeFilter := fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)

	// Query untuk laporan kematian penyakit - data hidup dan mati yang lebih akurat
	var query string
	if kdInstalasi == 2 {
		// Hanya rawat inap
		query = `
			WITH kematian_data AS (
				SELECT 
					SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
					d.kd_icd_10,
					d.nama_icd_10,
					p.jenis_kelamin,
					CASE 
						WHEN p.status_pulang = '4' THEN 1 
						ELSE 0 
					END as is_mati
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			),
		`
	} else if kdInstalasi == 1 {
		// Rawat jalan - Hanya dari tabel pasien_rawat_jalan, tidak ada status kematian, semua dianggap hidup
		query = `
			WITH kematian_data AS (
				SELECT 
					SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
					d.kd_icd_10,
					d.nama_icd_10,
					p.jenis_kelamin,
					0 as is_mati  -- Rawat jalan tidak ada yang mati
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
				AND d.kd_icd_10 IS NOT NULL 
				AND d.kd_icd_10 != ''
				AND LENGTH(d.kd_icd_10) >= 3
			),
		`
	} else {
		// Semua instalasi lain (IGD, dll) - Union semua tabel
		query = `
			WITH kematian_data AS (
				SELECT 
					SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
					d.kd_icd_10,
					d.nama_icd_10,
					p.jenis_kelamin,
					CASE 
						WHEN p.status_pulang = '4' THEN 1 
						ELSE 0 
					END as is_mati
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN (
					-- Union semua tabel pasien berdasarkan kd_instalasi
					SELECT 
						no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
						cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
						tanggal_registrasi, 
						COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
						status_pulang, sebab_meninggal
					FROM erm.pasien_igd
					WHERE tanggal_registrasi IS NOT NULL
					AND kd_instalasi = $2
					
					UNION ALL
					
					SELECT 
						no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
						cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
						tanggal_registrasi, 
						COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
						status_pulang, sebab_meninggal
					FROM erm.pasien_hemodialisa
					WHERE tanggal_registrasi IS NOT NULL
					AND kd_instalasi = $2
					
					UNION ALL
					
					SELECT 
						no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
						cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
						tanggal_registrasi, 
						COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
						status_pulang, sebab_meninggal
					FROM erm.pasien_kemoterapi
					WHERE tanggal_registrasi IS NOT NULL
					AND kd_instalasi = $2
					
					UNION ALL
					
					SELECT 
						no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
						cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, nama_instalasi, unit_layanan,
						tanggal_registrasi, 
						COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
						status_pulang, sebab_meninggal
					FROM erm.pasien_radioterapi
					WHERE tanggal_registrasi IS NOT NULL
					AND kd_instalasi = $2
					
					UNION ALL
					
					SELECT 
						no_registrasi, no_rm, nama_pasien, jenis_kelamin, tanggal_lahir,
						cara_bayar, CAST(kd_instalasi AS TEXT) as kd_instalasi, 'Rehabilitasi Medis' as nama_instalasi, unit_layanan,
						tanggal_registrasi, 
						COALESCE(tanggal_pulang, tanggal_registrasi) as tanggal_pulang, 
						status_pulang, sebab_meninggal
					FROM erm.pasien_rehabilitasi_medis
					WHERE tanggal_registrasi IS NOT NULL
					AND kd_instalasi = $2
				) p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			),
		`
	}

	// Query utama yang berbeda untuk rawat jalan vs instalasi lain
	if kdInstalasi == 1 {
		// Rawat jalan - tampilkan 10 penyakit dengan jumlah pasien terbanyak (semua hidup)
		query += `
			grouped_data AS (
				SELECT 
					kelompok_icd_10,
					MAX(nama_icd_10) as nama_penyakit,
					-- Total pasien dengan penyakit ini (semua hidup untuk rawat jalan)
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
					COUNT(*) as total_hidup_mati,
					-- Rawat jalan tidak ada yang mati
					0 as laki_laki_mati,
					0 as perempuan_mati,
					0 as total_mati
				FROM kematian_data
				GROUP BY kelompok_icd_10
			)
			SELECT 
				kelompok_icd_10,
				nama_penyakit,
				laki_laki_hidup_mati,
				perempuan_hidup_mati,
				total_hidup_mati,
				laki_laki_mati,
				perempuan_mati,
				total_mati
			FROM grouped_data
			ORDER BY total_hidup_mati DESC, kelompok_icd_10  -- Urutkan berdasarkan jumlah pasien terbanyak
			LIMIT 10  -- Tampilkan 10 penyakit dengan pasien terbanyak
		`
	} else {
		// Instalasi lain - tampilkan 10 penyakit dengan kematian terbanyak
		query += `
			grouped_data AS (
				SELECT 
					kelompok_icd_10,
					MAX(nama_icd_10) as nama_penyakit,
					-- Total pasien dengan penyakit ini (hidup + mati)
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
					COUNT(*) as total_hidup_mati,
					-- Pasien yang mati karena penyakit ini
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' AND is_mati = 1 THEN 1 END) as laki_laki_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' AND is_mati = 1 THEN 1 END) as perempuan_mati,
					COUNT(CASE WHEN is_mati = 1 THEN 1 END) as total_mati
				FROM kematian_data
				GROUP BY kelompok_icd_10
			)
			SELECT 
				kelompok_icd_10,
				nama_penyakit,
				laki_laki_hidup_mati,
				perempuan_hidup_mati,
				total_hidup_mati,
				laki_laki_mati,
				perempuan_mati,
				total_mati
			FROM grouped_data
			WHERE total_mati > 0  -- Hanya tampilkan yang ada kematian
			ORDER BY total_mati DESC, kelompok_icd_10
			LIMIT 10  -- Tampilkan 10 penyakit dengan kematian terbanyak
		`
	}

	log.Printf("Query laporan kematian penyakit: %s", query)
	log.Printf("Parameter: likeFilter=%s, kdInstalasi=%d", likeFilter, kdInstalasi)
	log.Printf("🔍 Memfilter data untuk instalasi: %d, periode: %s", kdInstalasi, likeFilter)
	if kdInstalasi == 2 {
		log.Printf("📊 Menghitung SEMUA penyakit (hidup + mati) dari tabel RAWAT INAP, menampilkan 10 penyakit dengan kematian terbanyak")
	} else if kdInstalasi == 1 {
		log.Printf("📊 Menghitung SEMUA penyakit dari tabel RAWAT JALAN (semua dianggap hidup), menampilkan 10 penyakit dengan JUMLAH PASIEN TERBANYAK")
	} else {
		log.Printf("📊 Menghitung SEMUA penyakit (hidup + mati) dari 5 tabel pasien (IGD, dll), menampilkan 10 penyakit dengan kematian terbanyak")
	}

	// Debug query untuk memverifikasi data berdasarkan instalasi
	var debugQuery string
	if kdInstalasi == 2 {
		// Debug untuk rawat inap
		debugQuery = `
			SELECT 
				COUNT(*) as total_diagnosa,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				COUNT(CASE WHEN p.status_pulang IS NOT NULL AND p.status_pulang != '4' THEN 1 END) as total_hidup,
				COUNT(CASE WHEN p.status_pulang IS NULL THEN 1 END) as total_tanpa_status
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
	} else if kdInstalasi == 1 {
		// Debug untuk rawat jalan - tidak cek status pulang
		debugQuery = `
			SELECT 
				COUNT(*) as total_diagnosa,
				0 as total_mati,  -- Rawat jalan tidak ada yang mati
				COUNT(*) as total_hidup,  -- Semua dianggap hidup
				0 as total_tanpa_status
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN (
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rawat_jalan WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_hemodialisa WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_kemoterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_radioterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rehabilitasi_medis WHERE kd_instalasi = $2
			) p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
	} else {
		// Debug untuk instalasi lain - cek status pulang
		debugQuery = `
			SELECT 
				COUNT(*) as total_diagnosa,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				COUNT(CASE WHEN p.status_pulang IS NOT NULL AND p.status_pulang != '4' THEN 1 END) as total_hidup,
				COUNT(CASE WHEN p.status_pulang IS NULL THEN 1 END) as total_tanpa_status
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN (
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_hemodialisa WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_hemodialisa WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_kemoterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_radioterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rehabilitasi_medis WHERE kd_instalasi = $2
			) p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
	}
	var debugResult struct {
		TotalDiagnosa    int
		TotalMati        int
		TotalHidup       int
		TotalTanpaStatus int
	}
	s.db.Raw(debugQuery, likeFilter, kdInstalasi).Scan(&debugResult)
	log.Printf("Debug data - Total Diagnosa: %d, Mati: %d, Hidup: %d, Tanpa Status: %d",
		debugResult.TotalDiagnosa, debugResult.TotalMati, debugResult.TotalHidup, debugResult.TotalTanpaStatus)

	// Debug khusus untuk rawat jalan - cek data mentah
	if kdInstalasi == 1 {
		// Debug total pasien rawat jalan
		totalPasienQuery := `
			SELECT 
				COUNT(*) as total_pasien_rawat_jalan
			FROM erm.pasien_rawat_jalan p
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
		var totalPasien int
		s.db.Raw(totalPasienQuery, likeFilter, kdInstalasi).Scan(&totalPasien)
		log.Printf("🔍 Total pasien rawat jalan: %d", totalPasien)

		// Debug total diagnosa
		totalDiagnosaQuery := `
			SELECT 
				COUNT(*) as total_diagnosa
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			AND d.kd_icd_10 IS NOT NULL 
			AND d.kd_icd_10 != ''
			AND LENGTH(d.kd_icd_10) >= 3
		`
		var totalDiagnosa int
		s.db.Raw(totalDiagnosaQuery, likeFilter, kdInstalasi).Scan(&totalDiagnosa)
		log.Printf("🔍 Total diagnosa dengan ICD-10 valid: %d", totalDiagnosa)

		// Debug total diagnosa tanpa filter
		totalDiagnosaAllQuery := `
			SELECT 
				COUNT(*) as total_diagnosa_all
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
		var totalDiagnosaAll int
		s.db.Raw(totalDiagnosaAllQuery, likeFilter, kdInstalasi).Scan(&totalDiagnosaAll)
		log.Printf("🔍 Total diagnosa tanpa filter: %d", totalDiagnosaAll)

		// Debug kelompok ICD yang unik
		kelompokIcdQuery := `
			SELECT 
				COUNT(DISTINCT SUBSTRING(d.kd_icd_10, 1, 3)) as total_kelompok_icd
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			AND d.kd_icd_10 IS NOT NULL 
			AND d.kd_icd_10 != ''
			AND LENGTH(d.kd_icd_10) >= 3
		`
		var totalKelompokIcd int
		s.db.Raw(kelompokIcdQuery, likeFilter, kdInstalasi).Scan(&totalKelompokIcd)
		log.Printf("🔍 Total kelompok ICD unik: %d", totalKelompokIcd)

		// Debug per tabel untuk rawat jalan
		rawatJalanDebugQuery := `
			SELECT 
				'rawat_jalan' as tabel,
				COUNT(*) as total_pasien,
				COUNT(CASE WHEN d.kd_icd_10 IS NOT NULL AND d.kd_icd_10 != '' THEN 1 END) as total_diagnosa
			FROM erm.pasien_rawat_jalan p
			LEFT JOIN erm.diagnosa_sekunder_rekam_medik d ON p.no_registrasi = d.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
		var rawatJalanResults []struct {
			Tabel         string
			TotalPasien   int
			TotalDiagnosa int
		}
		s.db.Raw(rawatJalanDebugQuery, likeFilter, kdInstalasi).Scan(&rawatJalanResults)

		log.Printf("🔍 Debug Rawat Jalan per Tabel:")
		for _, result := range rawatJalanResults {
			log.Printf("  - %s: %d pasien, %d diagnosa", result.Tabel, result.TotalPasien, result.TotalDiagnosa)
		}

		// Debug sample data
		sampleQuery := `
			SELECT 
				SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
				d.nama_icd_10,
				p.jenis_kelamin,
				p.tanggal_registrasi,
				d.kd_icd_10 as kd_icd_lengkap
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			AND d.kd_icd_10 IS NOT NULL 
			AND d.kd_icd_10 != ''
			AND LENGTH(d.kd_icd_10) >= 3
			LIMIT 10
		`
		var sampleResults []struct {
			KelompokICD10     string
			NamaICD10         string
			JenisKelamin      string
			TanggalRegistrasi string
		}
		s.db.Raw(sampleQuery, likeFilter, kdInstalasi).Scan(&sampleResults)

		log.Printf("🔍 Sample Data Rawat Jalan:")
		for _, result := range sampleResults {
			log.Printf("  - ICD: %s, Nama: %s, JK: %s, Tanggal: %s",
				result.KelompokICD10, result.NamaICD10, result.JenisKelamin, result.TanggalRegistrasi)
		}
	}

	// Debug query untuk melihat detail per ICD berdasarkan instalasi
	var detailQuery string
	if kdInstalasi == 1 {
		// Debug untuk rawat jalan - tidak cek status pulang
		detailQuery = `
			SELECT 
				SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
				COUNT(*) as total_pasien,
				0 as total_mati,  -- Rawat jalan tidak ada yang mati
				COUNT(*) as total_hidup  -- Semua dianggap hidup
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN (
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rawat_jalan WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_hemodialisa WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_kemoterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_radioterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rehabilitasi_medis WHERE kd_instalasi = $2
			) p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			GROUP BY SUBSTRING(d.kd_icd_10, 1, 3)
			ORDER BY COUNT(*) DESC
		`
	} else {
		// Debug untuk instalasi lain - cek status pulang
		detailQuery = `
			SELECT 
				SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
				COUNT(*) as total_pasien,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				COUNT(CASE WHEN p.status_pulang IS NOT NULL AND p.status_pulang != '4' THEN 1 END) as total_hidup
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN (
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_hemodialisa WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_kemoterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_radioterapi WHERE kd_instalasi = $2
				UNION ALL
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_rehabilitasi_medis WHERE kd_instalasi = $2
			) p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			GROUP BY SUBSTRING(d.kd_icd_10, 1, 3)
			HAVING COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) > 0
			ORDER BY COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) DESC
		`
	}
	var detailResults []struct {
		KelompokIcd10 string
		TotalPasien   int
		TotalMati     int
		TotalHidup    int
	}
	s.db.Raw(detailQuery, likeFilter, kdInstalasi).Scan(&detailResults)
	log.Printf("Detail per ICD (hanya yang ada kematian): %+v", detailResults)
	log.Printf("Total ICD dengan kematian: %d", len(detailResults))

	// Cek apakah ada data kematian berdasarkan instalasi
	var checkQuery string
	if kdInstalasi == 1 {
		// Rawat jalan tidak ada data kematian
		checkQuery = `
			SELECT 0 as total_mati
		`
		log.Printf("Total data kematian: 0 (rawat jalan tidak ada yang mati)")
	} else {
		// Instalasi lain cek data kematian
		checkQuery = `
			SELECT COUNT(*) as total_mati
			FROM erm.pasien_rawat_inap pri
			INNER JOIN erm.all_pasien ap ON pri.no_registrasi = ap.no_registrasi
			WHERE ap.tanggal_registrasi LIKE $1
			AND ap.kd_instalasi = $2
			AND pri.status_pulang = '4'
		`
	}
	var totalMati int
	s.db.Raw(checkQuery, likeFilter, kdInstalasi).Scan(&totalMati)
	log.Printf("Total data kematian: %d", totalMati)

	if totalMati == 0 && kdInstalasi != 1 {
		log.Printf("⚠️  TIDAK ADA DATA KEMATIAN (status_pulang = '4') untuk periode %s!", likeFilter)

		// Cek status pulang yang ada
		statusQuery := `
			SELECT DISTINCT pri.status_pulang, COUNT(*) as jumlah
			FROM erm.pasien_rawat_inap pri
			INNER JOIN erm.all_pasien ap ON pri.no_registrasi = ap.no_registrasi
			WHERE ap.tanggal_registrasi LIKE $1
			AND ap.kd_instalasi = $2
			AND pri.status_pulang IS NOT NULL
			GROUP BY pri.status_pulang
			ORDER BY COUNT(*) DESC
		`
		var statusResults []struct {
			StatusPulang string
			Jumlah       int
		}
		s.db.Raw(statusQuery, likeFilter, kdInstalasi).Scan(&statusResults)
		log.Printf("Status pulang yang tersedia: %+v", statusResults)

		// Return empty data
		response := &LaporanKematianPenyakitResponse{
			Data: []LaporanKematianPenyakitData{},
		}
		return response, nil
	}

	rows, err := s.db.Raw(query, likeFilter, kdInstalasi).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query: %w", err)
	}
	defer rows.Close()

	var data []LaporanKematianPenyakitData
	no := 1

	for rows.Next() {
		var item LaporanKematianPenyakitData
		var lakiLakiHidupMati, perempuanHidupMati, totalHidupMati int
		var lakiLakiMati, perempuanMati, totalMati int

		err := rows.Scan(
			&item.KelompokIcd10,
			&item.DiagnosaPenyakit,
			&lakiLakiHidupMati,
			&perempuanHidupMati,
			&totalHidupMati,
			&lakiLakiMati,
			&perempuanMati,
			&totalMati,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data: %w", err)
		}

		item.No = no
		item.JumlahPasienHidupDanMati = JumlahPasienData{
			LakiLaki:  lakiLakiHidupMati,
			Perempuan: perempuanHidupMati,
			Total:     totalHidupMati,
		}
		item.JumlahPasienKeluarMati = JumlahPasienData{
			LakiLaki:  lakiLakiMati,
			Perempuan: perempuanMati,
			Total:     totalMati,
		}

		data = append(data, item)
		no++
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows: %w", err)
	}

	if data == nil {
		data = []LaporanKematianPenyakitData{}
	}

	response := &LaporanKematianPenyakitResponse{
		Data: data,
	}

	// Log hasil akhir
	log.Printf("✅ Data yang dikembalikan: %d item (dari maksimal 10)", len(data))
	log.Printf("📊 Ringkasan data:")
	for i, item := range data {
		log.Printf("  %d. ICD %s (%s)",
			i+1, item.KelompokIcd10, item.DiagnosaPenyakit)
		log.Printf("     Total Pasien: %d (L: %d, P: %d)",
			item.JumlahPasienHidupDanMati.Total,
			item.JumlahPasienHidupDanMati.LakiLaki,
			item.JumlahPasienHidupDanMati.Perempuan)
		log.Printf("     Total Mati: %d (L: %d, P: %d)",
			item.JumlahPasienKeluarMati.Total,
			item.JumlahPasienKeluarMati.LakiLaki,
			item.JumlahPasienKeluarMati.Perempuan)
	}

	if len(data) < 10 {
		if kdInstalasi == 1 {
			log.Printf("ℹ️  Hanya ada %d kelompok ICD dengan data untuk periode ini (rawat jalan)", len(data))
			log.Printf("ℹ️  Query menggunakan LIMIT 10, tapi hanya %d data yang tersedia", len(data))
		} else {
			log.Printf("ℹ️  Hanya ada %d kelompok ICD dengan data kematian untuk periode ini", len(data))
			log.Printf("ℹ️  Query menggunakan LIMIT 10, tapi hanya %d data yang memenuhi kriteria", len(data))
		}
	}

	return response, nil
}
