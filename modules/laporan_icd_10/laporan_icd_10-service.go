package laporan_icd_10

import (
	"fmt"
	"log"
	"math"

	"gorm.io/gorm"
)

type LaporanIcd10Service interface {
	GetLaporanIcd10(bulan, tahun string, kdInstalasi int64, page, limit int) (*LaporanIcd10Response, error)
}

type laporanIcd10Service struct {
	db *gorm.DB
}

func NewLaporanIcd10Service(db *gorm.DB) LaporanIcd10Service {
	return &laporanIcd10Service{
		db: db,
	}
}

func (s *laporanIcd10Service) GetLaporanIcd10(bulan, tahun string, kdInstalasi int64, page, limit int) (*LaporanIcd10Response, error) {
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

	// Validasi parameter pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	// Query untuk laporan ICD-10 morbiditas pasien rawat inap dengan detail per kelompok umur
	var query string
	if kdInstalasi == 2 {
		// Hanya rawat inap - Query sederhana tanpa CTE
		query = `
			SELECT 
				d.kd_icd_10,
				d.nama_icd_10,
				COUNT(CASE WHEN p.jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
				COUNT(CASE WHEN p.jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
				COUNT(*) as total_hidup_mati,
				COUNT(CASE WHEN p.jenis_kelamin = 'Laki-laki' AND p.status_pulang = '4' THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN p.jenis_kelamin = 'Perempuan' AND p.status_pulang = '4' THEN 1 END) as perempuan_mati,
				COUNT(CASE WHEN p.status_pulang = '4' THEN 1 END) as total_mati,
				(SELECT COUNT(DISTINCT d2.kd_icd_10) FROM erm.diagnosa_sekunder_rekam_medik d2 
				 INNER JOIN erm.pasien_rawat_inap p2 ON d2.no_registrasi = p2.no_registrasi 
				 WHERE p2.tanggal_registrasi LIKE $1 AND p2.kd_instalasi = $2) as total_items,
				(SELECT COUNT(CASE WHEN p3.jenis_kelamin = 'Laki-laki' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d3 
				 INNER JOIN erm.pasien_rawat_inap p3 ON d3.no_registrasi = p3.no_registrasi 
				 WHERE p3.tanggal_registrasi LIKE $1 AND p3.kd_instalasi = $2) as grand_total_laki_laki_hidup_mati,
				(SELECT COUNT(CASE WHEN p4.jenis_kelamin = 'Perempuan' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d4 
				 INNER JOIN erm.pasien_rawat_inap p4 ON d4.no_registrasi = p4.no_registrasi 
				 WHERE p4.tanggal_registrasi LIKE $1 AND p4.kd_instalasi = $2) as grand_total_perempuan_hidup_mati,
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik d5 
				 INNER JOIN erm.pasien_rawat_inap p5 ON d5.no_registrasi = p5.no_registrasi 
				 WHERE p5.tanggal_registrasi LIKE $1 AND p5.kd_instalasi = $2) as grand_total_hidup_mati,
				(SELECT COUNT(CASE WHEN p6.jenis_kelamin = 'Laki-laki' AND p6.status_pulang = '4' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d6 
				 INNER JOIN erm.pasien_rawat_inap p6 ON d6.no_registrasi = p6.no_registrasi 
				 WHERE p6.tanggal_registrasi LIKE $1 AND p6.kd_instalasi = $2) as grand_total_laki_laki_mati,
				(SELECT COUNT(CASE WHEN p7.jenis_kelamin = 'Perempuan' AND p7.status_pulang = '4' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d7 
				 INNER JOIN erm.pasien_rawat_inap p7 ON d7.no_registrasi = p7.no_registrasi 
				 WHERE p7.tanggal_registrasi LIKE $1 AND p7.kd_instalasi = $2) as grand_total_perempuan_mati,
				(SELECT COUNT(CASE WHEN p8.status_pulang = '4' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d8 
				 INNER JOIN erm.pasien_rawat_inap p8 ON d8.no_registrasi = p8.no_registrasi 
				 WHERE p8.tanggal_registrasi LIKE $1 AND p8.kd_instalasi = $2) as grand_total_mati
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = $2
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			AND d.kd_icd_10 IS NOT NULL 
			AND d.kd_icd_10 != ''
			AND LENGTH(d.kd_icd_10) >= 3
			GROUP BY d.kd_icd_10, d.nama_icd_10
			ORDER BY total_hidup_mati DESC, d.kd_icd_10
			LIMIT $3 OFFSET $4
		`
	} else if kdInstalasi == 1 {
		// Rawat jalan - Hanya dari tabel pasien_rawat_jalan, tidak ada status kematian, semua dianggap hidup
		query = `
			WITH morbiditas_data AS (
				SELECT 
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
			grouped_data AS (
				SELECT 
					kd_icd_10,
					nama_icd_10,
					-- Total pasien dengan penyakit ini (semua hidup untuk rawat jalan)
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
					COUNT(*) as total_hidup_mati,
					-- Rawat jalan tidak ada yang mati
					0 as laki_laki_mati,
					0 as perempuan_mati,
					0 as total_mati
				FROM morbiditas_data
				GROUP BY kd_icd_10, nama_icd_10
			),
			total_count AS (
				SELECT COUNT(*) as total_items FROM grouped_data
			),
			total_summary AS (
				SELECT 
					SUM(laki_laki_hidup_mati) as total_laki_laki_hidup_mati,
					SUM(perempuan_hidup_mati) as total_perempuan_hidup_mati,
					SUM(total_hidup_mati) as total_hidup_mati,
					0 as total_laki_laki_mati,
					0 as total_perempuan_mati,
					0 as total_mati
				FROM grouped_data
			)
			SELECT 
				gd.kd_icd_10,
				gd.nama_icd_10,
				gd.laki_laki_hidup_mati,
				gd.perempuan_hidup_mati,
				gd.total_hidup_mati,
				gd.laki_laki_mati,
				gd.perempuan_mati,
				gd.total_mati,
				tc.total_items,
				ts.total_laki_laki_hidup_mati,
				ts.total_perempuan_hidup_mati,
				ts.total_hidup_mati as grand_total_hidup_mati,
				ts.total_laki_laki_mati,
				ts.total_perempuan_mati,
				ts.total_mati as grand_total_mati
			FROM grouped_data gd
			CROSS JOIN total_count tc
			CROSS JOIN total_summary ts
			ORDER BY gd.total_hidup_mati DESC, gd.kd_icd_10
			LIMIT $3 OFFSET $4
		`
	} else {
		// Semua instalasi lain (IGD, dll) - Union semua tabel
		query = `
			WITH morbiditas_data AS (
				SELECT 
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
				AND d.kd_icd_10 IS NOT NULL 
				AND d.kd_icd_10 != ''
				AND LENGTH(d.kd_icd_10) >= 3
			),
			grouped_data AS (
				SELECT 
					kd_icd_10,
					nama_icd_10,
					-- Total pasien dengan penyakit ini (hidup + mati)
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
					COUNT(*) as total_hidup_mati,
					-- Pasien yang mati karena penyakit ini
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' AND is_mati = 1 THEN 1 END) as laki_laki_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' AND is_mati = 1 THEN 1 END) as perempuan_mati,
					COUNT(CASE WHEN is_mati = 1 THEN 1 END) as total_mati
				FROM morbiditas_data
				GROUP BY kd_icd_10, nama_icd_10
			),
			total_count AS (
				SELECT COUNT(*) as total_items FROM grouped_data
			),
			total_summary AS (
				SELECT 
					SUM(laki_laki_hidup_mati) as total_laki_laki_hidup_mati,
					SUM(perempuan_hidup_mati) as total_perempuan_hidup_mati,
					SUM(total_hidup_mati) as total_hidup_mati,
					SUM(laki_laki_mati) as total_laki_laki_mati,
					SUM(perempuan_mati) as total_perempuan_mati,
					SUM(total_mati) as total_mati
				FROM grouped_data
			)
			SELECT 
				gd.kd_icd_10,
				gd.nama_icd_10,
				gd.laki_laki_hidup_mati,
				gd.perempuan_hidup_mati,
				gd.total_hidup_mati,
				gd.laki_laki_mati,
				gd.perempuan_mati,
				gd.total_mati,
				tc.total_items,
				ts.total_laki_laki_hidup_mati,
				ts.total_perempuan_hidup_mati,
				ts.total_hidup_mati as grand_total_hidup_mati,
				ts.total_laki_laki_mati,
				ts.total_perempuan_mati,
				ts.total_mati as grand_total_mati
			FROM grouped_data gd
			CROSS JOIN total_count tc
			CROSS JOIN total_summary ts
			ORDER BY gd.total_hidup_mati DESC, gd.kd_icd_10
			LIMIT $3 OFFSET $4
		`
	}

	log.Printf("Query laporan ICD-10 morbiditas: %s", query)
	log.Printf("Parameter: likeFilter=%s, kdInstalasi=%d, page=%d, limit=%d", likeFilter, kdInstalasi, page, limit)

	rows, err := s.db.Raw(query, likeFilter, kdInstalasi, limit, offset).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query: %w", err)
	}
	defer rows.Close()

	var data []LaporanIcd10Data
	var totalItems int
	var grandTotalHidupMati, grandTotalMati JumlahPasienData
	no := offset + 1

	for rows.Next() {
		var item LaporanIcd10Data
		var lakiLakiHidupMati, perempuanHidupMati, totalHidupMati int
		var lakiLakiMati, perempuanMati, totalMati int
		var totalLakiLakiHidupMati, totalPerempuanHidupMati, grandTotalHidupMatiInt int
		var totalLakiLakiMati, totalPerempuanMati, grandTotalMatiInt int

		err := rows.Scan(
			&item.KodeIcd10,
			&item.DiagnosisPenyakit,
			&lakiLakiHidupMati,
			&perempuanHidupMati,
			&totalHidupMati,
			&lakiLakiMati,
			&perempuanMati,
			&totalMati,
			&totalItems,
			&totalLakiLakiHidupMati,
			&totalPerempuanHidupMati,
			&grandTotalHidupMatiInt,
			&totalLakiLakiMati,
			&totalPerempuanMati,
			&grandTotalMatiInt,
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

		// Set grand total (hanya sekali)
		if len(data) == 0 {
			grandTotalHidupMati = JumlahPasienData{
				LakiLaki:  totalLakiLakiHidupMati,
				Perempuan: totalPerempuanHidupMati,
				Total:     grandTotalHidupMatiInt,
			}
			grandTotalMati = JumlahPasienData{
				LakiLaki:  totalLakiLakiMati,
				Perempuan: totalPerempuanMati,
				Total:     grandTotalMatiInt,
			}
		}

		// TODO: Untuk saat ini, kelompok umur kosong karena query utama hanya mengembalikan summary per ICD
		// Di masa depan bisa ditambahkan query terpisah untuk mendapatkan detail per kelompok umur
		item.KelompokUmur = []KelompokUmurData{}

		data = append(data, item)
		no++
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows: %w", err)
	}

	if data == nil {
		data = []LaporanIcd10Data{}
	}

	// Hitung pagination
	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))
	hasNext := page < totalPages
	hasPrev := page > 1

	pagination := PaginationData{
		CurrentPage:  page,
		TotalPages:   totalPages,
		TotalItems:   totalItems,
		ItemsPerPage: limit,
		HasNext:      hasNext,
		HasPrev:      hasPrev,
	}

	response := &LaporanIcd10Response{
		Data:       data,
		Pagination: pagination,
		Total: TotalData{
			TotalHidupDanMati: grandTotalHidupMati,
			TotalKeluarMati:   grandTotalMati,
		},
	}

	// Log hasil akhir
	log.Printf("✅ Data yang dikembalikan: %d item dari %d total (halaman %d dari %d)",
		len(data), totalItems, page, totalPages)
	log.Printf("📊 Total hidup dan mati: %d (L: %d, P: %d)",
		grandTotalHidupMati.Total, grandTotalHidupMati.LakiLaki, grandTotalHidupMati.Perempuan)
	log.Printf("📊 Total keluar mati: %d (L: %d, P: %d)",
		grandTotalMati.Total, grandTotalMati.LakiLaki, grandTotalMati.Perempuan)

	return response, nil
}
