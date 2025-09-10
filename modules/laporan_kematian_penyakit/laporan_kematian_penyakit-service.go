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
		// Hanya rawat jalan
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
				INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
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

	// Query utama yang sama untuk semua instalasi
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
		ORDER BY total_mati DESC, kelompok_icd_10
		LIMIT 10  -- Tampilkan 10 penyakit dengan kematian terbanyak
	`

	log.Printf("Query laporan kematian penyakit: %s", query)
	log.Printf("Parameter: likeFilter=%s, kdInstalasi=%d", likeFilter, kdInstalasi)
	log.Printf("🔍 Memfilter data untuk instalasi: %d, periode: %s", kdInstalasi, likeFilter)
	if kdInstalasi == 2 {
		log.Printf("📊 Menghitung SEMUA penyakit (hidup + mati) dari tabel RAWAT INAP, menampilkan 10 penyakit dengan kematian terbanyak")
	} else if kdInstalasi == 1 {
		log.Printf("📊 Menghitung SEMUA penyakit (hidup + mati) dari tabel RAWAT JALAN, menampilkan 10 penyakit dengan kematian terbanyak")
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
		// Debug untuk rawat jalan
		debugQuery = `
			SELECT 
				COUNT(*) as total_diagnosa,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				COUNT(CASE WHEN p.status_pulang IS NOT NULL AND p.status_pulang != '4' THEN 1 END) as total_hidup,
				COUNT(CASE WHEN p.status_pulang IS NULL THEN 1 END) as total_tanpa_status
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
	} else {
		// Debug untuk instalasi lain
		debugQuery = `
			SELECT 
				COUNT(*) as total_diagnosa,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				COUNT(CASE WHEN p.status_pulang IS NOT NULL AND p.status_pulang != '4' THEN 1 END) as total_hidup,
				COUNT(CASE WHEN p.status_pulang IS NULL THEN 1 END) as total_tanpa_status
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN (
				SELECT no_registrasi, status_pulang, jenis_kelamin, tanggal_registrasi, kd_instalasi
				FROM erm.pasien_igd WHERE kd_instalasi = $2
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
		rawatJalanDebugQuery := `
			SELECT 
				COUNT(*) as total_pasien_rawat_jalan,
				COUNT(CASE WHEN status_pulang = '4' THEN 1 END) as mati_rawat_jalan,
				COUNT(CASE WHEN status_pulang IS NOT NULL AND status_pulang != '4' THEN 1 END) as hidup_rawat_jalan,
				COUNT(CASE WHEN status_pulang IS NULL THEN 1 END) as tanpa_status_rawat_jalan
			FROM erm.pasien_rawat_jalan
			WHERE tanggal_registrasi LIKE $1
			AND kd_instalasi = $2
			AND jenis_kelamin IN ('Laki-laki', 'Perempuan')
		`
		var rawatJalanResult struct {
			TotalPasienRawatJalan int
			MatiRawatJalan        int
			HidupRawatJalan       int
			TanpaStatusRawatJalan int
		}
		s.db.Raw(rawatJalanDebugQuery, likeFilter, kdInstalasi).Scan(&rawatJalanResult)
		log.Printf("🔍 Debug Rawat Jalan - Total Pasien: %d, Mati: %d, Hidup: %d, Tanpa Status: %d",
			rawatJalanResult.TotalPasienRawatJalan, rawatJalanResult.MatiRawatJalan,
			rawatJalanResult.HidupRawatJalan, rawatJalanResult.TanpaStatusRawatJalan)
	}

	// Debug query untuk melihat detail per ICD
	detailQuery := `
		SELECT 
			SUBSTRING(d.kd_icd_10, 1, 3) as kelompok_icd_10,
			COUNT(*) as total_pasien,
			COUNT(CASE WHEN pri.status_pulang = '4' THEN 1 END) as total_mati,
			COUNT(CASE WHEN pri.status_pulang IS NOT NULL AND pri.status_pulang != '4' THEN 1 END) as total_hidup
		FROM erm.diagnosa_sekunder_rekam_medik d
		INNER JOIN erm.all_pasien ap ON d.no_registrasi = ap.no_registrasi
		LEFT JOIN erm.pasien_rawat_inap pri ON d.no_registrasi = pri.no_registrasi
		WHERE ap.tanggal_registrasi LIKE $1
		AND ap.kd_instalasi = $2
		AND ap.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		GROUP BY SUBSTRING(d.kd_icd_10, 1, 3)
		HAVING COUNT(CASE WHEN pri.status_pulang = '4' THEN 1 END) > 0
		ORDER BY COUNT(CASE WHEN pri.status_pulang = '4' THEN 1 END) DESC
	`
	var detailResults []struct {
		KelompokIcd10 string
		TotalPasien   int
		TotalMati     int
		TotalHidup    int
	}
	s.db.Raw(detailQuery, likeFilter, kdInstalasi).Scan(&detailResults)
	log.Printf("Detail per ICD (hanya yang ada kematian): %+v", detailResults)
	log.Printf("Total ICD dengan kematian: %d", len(detailResults))

	// Cek apakah ada data kematian
	checkQuery := `
		SELECT COUNT(*) as total_mati
		FROM erm.pasien_rawat_inap pri
		INNER JOIN erm.all_pasien ap ON pri.no_registrasi = ap.no_registrasi
		WHERE ap.tanggal_registrasi LIKE $1
		AND ap.kd_instalasi = $2
		AND pri.status_pulang = '4'
	`
	var totalMati int
	s.db.Raw(checkQuery, likeFilter, kdInstalasi).Scan(&totalMati)
	log.Printf("Total data kematian: %d", totalMati)

	if totalMati == 0 {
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
		log.Printf("ℹ️  Hanya ada %d kelompok ICD dengan data kematian untuk periode ini", len(data))
		log.Printf("ℹ️  Query menggunakan LIMIT 10, tapi hanya %d data yang memenuhi kriteria", len(data))
	}

	return response, nil
}
