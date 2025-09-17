package laporan_icd_10

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

type LaporanIcd10Service interface {
	GetLaporanIcd10(bulan, tahun string, kdInstalasi int64, page, limit int) (*LaporanIcd10ResponseExtended, error)
}

type laporanIcd10Service struct {
	db *gorm.DB
}

func NewLaporanIcd10Service(db *gorm.DB) LaporanIcd10Service {
	return &laporanIcd10Service{
		db: db,
	}
}

func (s *laporanIcd10Service) GetLaporanIcd10(bulan, tahun string, kdInstalasi int64, page, limit int) (*LaporanIcd10ResponseExtended, error) {
	var likeFilter string

	// Jika kedua parameter ada, gunakan filter bulan dan tahun
	if bulan != "" && tahun != "" {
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

		likeFilter = fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)
	} else if bulan != "" && tahun == "" {
		// Jika hanya bulan yang ada, cari semua tahun untuk bulan tersebut
		bulanMap := map[string]string{
			"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
			"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
			"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
		}

		bulanAngka, exists := bulanMap[bulan]
		if !exists {
			return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
		}

		likeFilter = fmt.Sprintf("%%-%s-%%", bulanAngka)
	} else if bulan == "" && tahun != "" {
		// Jika hanya tahun yang ada, cari semua bulan untuk tahun tersebut
		likeFilter = fmt.Sprintf("%%-%%-%s", tahun)
	}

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
			SELECT 
				d.kd_icd_10,
				d.nama_icd_10,
				COUNT(CASE WHEN p.jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
				COUNT(CASE WHEN p.jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
				COUNT(*) as total_hidup_mati,
				0 as laki_laki_mati,
				0 as perempuan_mati,
				0 as total_mati,
				(SELECT COUNT(DISTINCT d2.kd_icd_10) FROM erm.diagnosa_sekunder_rekam_medik d2 
				 INNER JOIN erm.pasien_rawat_jalan p2 ON d2.no_registrasi = p2.no_registrasi 
				 WHERE p2.tanggal_registrasi LIKE $1 AND p2.kd_instalasi = $2) as total_items,
				(SELECT COUNT(CASE WHEN p3.jenis_kelamin = 'Laki-laki' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d3 
				 INNER JOIN erm.pasien_rawat_jalan p3 ON d3.no_registrasi = p3.no_registrasi 
				 WHERE p3.tanggal_registrasi LIKE $1 AND p3.kd_instalasi = $2) as grand_total_laki_laki_hidup_mati,
				(SELECT COUNT(CASE WHEN p4.jenis_kelamin = 'Perempuan' THEN 1 END) FROM erm.diagnosa_sekunder_rekam_medik d4 
				 INNER JOIN erm.pasien_rawat_jalan p4 ON d4.no_registrasi = p4.no_registrasi 
				 WHERE p4.tanggal_registrasi LIKE $1 AND p4.kd_instalasi = $2) as grand_total_perempuan_hidup_mati,
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik d5 
				 INNER JOIN erm.pasien_rawat_jalan p5 ON d5.no_registrasi = p5.no_registrasi 
				 WHERE p5.tanggal_registrasi LIKE $1 AND p5.kd_instalasi = $2) as grand_total_hidup_mati,
				0 as grand_total_laki_laki_mati,
				0 as grand_total_perempuan_mati,
				0 as grand_total_mati
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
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
					-- Total pasien dengan penyakit ini (hanya yang hidup)
					COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' AND is_mati = 0 THEN 1 END) as laki_laki_hidup_mati,
					COUNT(CASE WHEN jenis_kelamin = 'Perempuan' AND is_mati = 0 THEN 1 END) as perempuan_hidup_mati,
					COUNT(CASE WHEN is_mati = 0 THEN 1 END) as total_hidup_mati,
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
	var grandTotalHidup, grandTotalMati JumlahPasienData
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
		item.JumlahPasienHidup = JumlahPasienData{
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
			grandTotalHidup = JumlahPasienData{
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

		// Ambil data kelompok umur hidup & mati untuk setiap kode ICD-10
		kelompokUmurHidupMatiData, err := s.GetKelompokUmurData(bulan, tahun, kdInstalasi, item.KodeIcd10)
		if err != nil {
			log.Printf("Gagal mendapatkan data kelompok umur hidup & mati untuk %s: %v", item.KodeIcd10, err)
			// Jika error, tetap berikan semua kelompok umur dengan data kosong
			item.KelompokUmurHidupMati = s.ensureAllAgeGroups([]KelompokUmurData{})
		} else {
			item.KelompokUmurHidupMati = kelompokUmurHidupMatiData
			log.Printf("Data kelompok umur hidup & mati untuk %s: %d item", item.KodeIcd10, len(kelompokUmurHidupMatiData))
		}

		data = append(data, item)
		no++
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows: %w", err)
	}

	if data == nil {
		data = []LaporanIcd10Data{}
	}

	// Hitung total row
	totalRow := totalItems

	// Ambil data kategori kematian - dinonaktifkan sementara karena ada error format tanggal
	// Data kategori kematian khusus untuk instalasi 2 (rawat inap)
	// kategoriKematianData, err := s.GetKategoriKematianData(bulan, tahun)
	// if err != nil {
	// 	log.Printf("Gagal mendapatkan data kategori kematian: %v", err)
	// 	kategoriKematianData = []KategoriKematianData{}
	// } else {
	// 	log.Printf("Data kategori kematian: %d item", len(kategoriKematianData))
	// }
	// kategoriKematianData := []KategoriKematianData{}

	response := &LaporanIcd10ResponseExtended{
		Data:     data,
		TotalRow: totalRow,
		Total: TotalData{
			TotalHidup:      grandTotalHidup,
			TotalKeluarMati: grandTotalMati,
		},
	}

	// Log hasil akhir
	log.Printf("✅ Data yang dikembalikan: %d item dari %d total",
		len(data), totalItems)
	log.Printf("📊 Total hidup: %d (L: %d, P: %d)",
		grandTotalHidup.Total, grandTotalHidup.LakiLaki, grandTotalHidup.Perempuan)
	log.Printf("📊 Total keluar mati: %d (L: %d, P: %d)",
		grandTotalMati.Total, grandTotalMati.LakiLaki, grandTotalMati.Perempuan)

	return response, nil
}

// GetKelompokUmurData mendapatkan data kelompok umur untuk kode ICD-10 tertentu
func (s *laporanIcd10Service) GetKelompokUmurData(bulan, tahun string, kdInstalasi int64, kodeIcd10 string) ([]KelompokUmurData, error) {
	var likeFilter string

	// Jika kedua parameter ada, gunakan filter bulan dan tahun
	if bulan != "" && tahun != "" {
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

		likeFilter = fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)
	} else if bulan != "" && tahun == "" {
		// Jika hanya bulan yang ada, cari semua tahun untuk bulan tersebut
		bulanMap := map[string]string{
			"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
			"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
			"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
		}

		bulanAngka, exists := bulanMap[bulan]
		if !exists {
			return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
		}

		likeFilter = fmt.Sprintf("%%-%s-%%", bulanAngka)
	} else if bulan == "" && tahun != "" {
		// Jika hanya tahun yang ada, cari semua bulan untuk tahun tersebut
		likeFilter = fmt.Sprintf("%%-%%-%s", tahun)
	}

	var query string
	if kdInstalasi == 2 {
		// Rawat inap
		query = `
			WITH umur_data AS (
				SELECT 
					p.jenis_kelamin,
					p.tanggal_lahir,
					p.tanggal_registrasi,
					CASE 
						WHEN p.status_pulang = '4' THEN 1 
						ELSE 0 
					END as is_mati,
					CASE 
						-- Kategori umur detail untuk bayi baru lahir (dalam hari)
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
						-- Kategori umur anak dan dewasa (dalam tahun)
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 1 AND 4 THEN '1-4 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 5 AND 9 THEN '5-9 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 10 AND 14 THEN '10-14 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 15 AND 19 THEN '15-19 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 20 AND 24 THEN '20-24 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 25 AND 29 THEN '25-29 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 30 AND 34 THEN '30-34 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 35 AND 39 THEN '35-39 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 40 AND 44 THEN '40-44 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 45 AND 49 THEN '45-49 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 50 AND 54 THEN '50-54 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 55 AND 59 THEN '55-59 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 60 AND 64 THEN '60-64 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 65 AND 69 THEN '65-69 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 70 AND 74 THEN '70-74 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) >= 75 THEN '75+ tahun'
						ELSE 'Tidak diketahui'
					END as kelompok_umur
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND d.kd_icd_10 = $3
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			)
			SELECT 
				kelompok_umur,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
				COUNT(*) as total_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' AND is_mati = 1 THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' AND is_mati = 1 THEN 1 END) as perempuan_mati,
				COUNT(CASE WHEN is_mati = 1 THEN 1 END) as total_mati
			FROM umur_data
			GROUP BY kelompok_umur
			ORDER BY 
				CASE kelompok_umur
					WHEN 'Umur < 1 Jam' THEN 1
					WHEN 'Umur 1 - 23 Jam' THEN 2
					WHEN 'Umur 1 - 7 Hari' THEN 3
					WHEN 'Umur 8 - 28 Hari' THEN 4
					WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
					WHEN 'Umur 3 - <6 Bulan' THEN 6
					WHEN 'Umur 6 - 11 Bulan' THEN 7
					WHEN '1-4 tahun' THEN 8
					WHEN '5-9 tahun' THEN 9
					WHEN '10-14 tahun' THEN 10
					WHEN '15-19 tahun' THEN 11
					WHEN '20-24 tahun' THEN 12
					WHEN '25-29 tahun' THEN 13
					WHEN '30-34 tahun' THEN 14
					WHEN '35-39 tahun' THEN 15
					WHEN '40-44 tahun' THEN 16
					WHEN '45-49 tahun' THEN 17
					WHEN '50-54 tahun' THEN 18
					WHEN '55-59 tahun' THEN 19
					WHEN '60-64 tahun' THEN 20
					WHEN '65-69 tahun' THEN 21
					WHEN '70-74 tahun' THEN 22
					WHEN '75+ tahun' THEN 23
					WHEN 'Tidak diketahui' THEN 24
					ELSE 25
				END
		`
	} else if kdInstalasi == 1 {
		// Rawat jalan - semua dianggap hidup
		query = `
			WITH umur_data AS (
				SELECT 
					p.jenis_kelamin,
					p.tanggal_lahir,
					p.tanggal_registrasi,
					0 as is_mati,  -- Rawat jalan tidak ada yang mati
					CASE 
						-- Kategori umur detail untuk bayi baru lahir (dalam hari)
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
						-- Kategori umur anak dan dewasa (dalam tahun)
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 1 AND 4 THEN '1-4 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 5 AND 9 THEN '5-9 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 10 AND 14 THEN '10-14 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 15 AND 19 THEN '15-19 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 20 AND 24 THEN '20-24 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 25 AND 29 THEN '25-29 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 30 AND 34 THEN '30-34 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 35 AND 39 THEN '35-39 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 40 AND 44 THEN '40-44 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 45 AND 49 THEN '45-49 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 50 AND 54 THEN '50-54 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 55 AND 59 THEN '55-59 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 60 AND 64 THEN '60-64 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 65 AND 69 THEN '65-69 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 70 AND 74 THEN '70-74 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) >= 75 THEN '75+ tahun'
						ELSE 'Tidak diketahui'
					END as kelompok_umur
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND d.kd_icd_10 = $3
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			)
			SELECT 
				kelompok_umur,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
				COUNT(*) as total_hidup_mati,
				0 as laki_laki_mati,
				0 as perempuan_mati,
				0 as total_mati
			FROM umur_data
			GROUP BY kelompok_umur
			ORDER BY 
				CASE kelompok_umur
					WHEN 'Umur < 1 Jam' THEN 1
					WHEN 'Umur 1 - 23 Jam' THEN 2
					WHEN 'Umur 1 - 7 Hari' THEN 3
					WHEN 'Umur 8 - 28 Hari' THEN 4
					WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
					WHEN 'Umur 3 - <6 Bulan' THEN 6
					WHEN 'Umur 6 - 11 Bulan' THEN 7
					WHEN '1-4 tahun' THEN 8
					WHEN '5-9 tahun' THEN 9
					WHEN '10-14 tahun' THEN 10
					WHEN '15-19 tahun' THEN 11
					WHEN '20-24 tahun' THEN 12
					WHEN '25-29 tahun' THEN 13
					WHEN '30-34 tahun' THEN 14
					WHEN '35-39 tahun' THEN 15
					WHEN '40-44 tahun' THEN 16
					WHEN '45-49 tahun' THEN 17
					WHEN '50-54 tahun' THEN 18
					WHEN '55-59 tahun' THEN 19
					WHEN '60-64 tahun' THEN 20
					WHEN '65-69 tahun' THEN 21
					WHEN '70-74 tahun' THEN 22
					WHEN '75+ tahun' THEN 23
					WHEN 'Tidak diketahui' THEN 24
					ELSE 25
				END
		`
	} else {
		// Instalasi lain (IGD, dll)
		query = `
			WITH umur_data AS (
				SELECT 
					p.jenis_kelamin,
					p.tanggal_lahir,
					p.tanggal_registrasi,
					CASE 
						WHEN p.status_pulang = '4' THEN 1 
						ELSE 0 
					END as is_mati,
					CASE 
						-- Kategori umur detail untuk bayi baru lahir (dalam hari)
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
						-- Kategori umur anak dan dewasa (dalam tahun)
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 1 AND 4 THEN '1-4 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 5 AND 9 THEN '5-9 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 10 AND 14 THEN '10-14 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 15 AND 19 THEN '15-19 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 20 AND 24 THEN '20-24 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 25 AND 29 THEN '25-29 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 30 AND 34 THEN '30-34 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 35 AND 39 THEN '35-39 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 40 AND 44 THEN '40-44 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 45 AND 49 THEN '45-49 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 50 AND 54 THEN '50-54 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 55 AND 59 THEN '55-59 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 60 AND 64 THEN '60-64 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 65 AND 69 THEN '65-69 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) BETWEEN 70 AND 74 THEN '70-74 tahun'
						WHEN EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) >= 75 THEN '75+ tahun'
						ELSE 'Tidak diketahui'
					END as kelompok_umur
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN (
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
				AND d.kd_icd_10 = $3
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			)
			SELECT 
				kelompok_umur,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_hidup_mati,
				COUNT(*) as total_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' AND is_mati = 1 THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' AND is_mati = 1 THEN 1 END) as perempuan_mati,
				COUNT(CASE WHEN is_mati = 1 THEN 1 END) as total_mati
			FROM umur_data
			GROUP BY kelompok_umur
			ORDER BY 
				CASE kelompok_umur
					WHEN 'Umur < 1 Jam' THEN 1
					WHEN 'Umur 1 - 23 Jam' THEN 2
					WHEN 'Umur 1 - 7 Hari' THEN 3
					WHEN 'Umur 8 - 28 Hari' THEN 4
					WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
					WHEN 'Umur 3 - <6 Bulan' THEN 6
					WHEN 'Umur 6 - 11 Bulan' THEN 7
					WHEN '1-4 tahun' THEN 8
					WHEN '5-9 tahun' THEN 9
					WHEN '10-14 tahun' THEN 10
					WHEN '15-19 tahun' THEN 11
					WHEN '20-24 tahun' THEN 12
					WHEN '25-29 tahun' THEN 13
					WHEN '30-34 tahun' THEN 14
					WHEN '35-39 tahun' THEN 15
					WHEN '40-44 tahun' THEN 16
					WHEN '45-49 tahun' THEN 17
					WHEN '50-54 tahun' THEN 18
					WHEN '55-59 tahun' THEN 19
					WHEN '60-64 tahun' THEN 20
					WHEN '65-69 tahun' THEN 21
					WHEN '70-74 tahun' THEN 22
					WHEN '75+ tahun' THEN 23
					WHEN 'Tidak diketahui' THEN 24
					ELSE 25
				END
		`
	}

	log.Printf("Query kelompok umur untuk kode ICD-10 %s: %s", kodeIcd10, query)
	log.Printf("Parameter: likeFilter=%s, kdInstalasi=%d, kodeIcd10=%s", likeFilter, kdInstalasi, kodeIcd10)

	// Debug: Cek apakah ada data pasien untuk kode ICD-10 ini
	debugQuery := `
		SELECT COUNT(*) as total_pasien
		FROM erm.diagnosa_sekunder_rekam_medik d
		INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
		WHERE p.tanggal_registrasi LIKE $1
		AND p.kd_instalasi = $2
		AND d.kd_icd_10 = $3
		AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
	`
	var totalPasien int
	err := s.db.Raw(debugQuery, likeFilter, kdInstalasi, kodeIcd10).Scan(&totalPasien).Error
	if err != nil {
		log.Printf("Error debug query: %v", err)
	} else {
		log.Printf("Debug: Total pasien untuk %s: %d", kodeIcd10, totalPasien)
	}

	// Debug: Cek format tanggal lahir dan perhitungan umur
	debugTanggalQuery := `
		SELECT 
			p.tanggal_lahir,
			p.tanggal_registrasi,
			p.jenis_kelamin,
			CASE 
				WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN 'DD-MM-YYYY'
				WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN 'YYYY-MM-DD'
				ELSE 'OTHER'
			END as format_tanggal_lahir,
			EXTRACT(YEAR FROM AGE(TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY'), CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END)) as umur_tahun
		FROM erm.diagnosa_sekunder_rekam_medik d
		INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
		WHERE p.tanggal_registrasi LIKE $1
		AND p.kd_instalasi = $2
		AND d.kd_icd_10 = $3
		AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		LIMIT 5
	`

	debugTanggalRows, err := s.db.Raw(debugTanggalQuery, likeFilter, kdInstalasi, kodeIcd10).Rows()
	if err != nil {
		log.Printf("Error debug tanggal query: %v", err)
	} else {
		log.Printf("Debug: Sample data tanggal untuk %s:", kodeIcd10)
		for debugTanggalRows.Next() {
			var tanggalLahir, tanggalRegistrasi, jenisKelamin, formatTanggal string
			var umurTahun int
			debugTanggalRows.Scan(&tanggalLahir, &tanggalRegistrasi, &jenisKelamin, &formatTanggal, &umurTahun)
			log.Printf("  Tgl Lahir: %s (%s), Tgl Registrasi: %s, JK: %s, Umur: %d tahun", tanggalLahir, formatTanggal, tanggalRegistrasi, jenisKelamin, umurTahun)
		}
		debugTanggalRows.Close()
	}

	rows, err := s.db.Raw(query, likeFilter, kdInstalasi, kodeIcd10).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query kelompok umur: %w", err)
	}
	defer rows.Close()

	var kelompokUmurData []KelompokUmurData
	var rowCount int

	// Debug: Cek apakah ada data dari query kelompok umur
	debugQueryUmur := `
		SELECT 
			kelompok_umur,
			SUM(laki_laki_hidup_mati) as laki_laki,
			SUM(perempuan_hidup_mati) as perempuan,
			SUM(total_hidup_mati) as total
		FROM (
			` + query + `
		) as subquery
		GROUP BY kelompok_umur
		ORDER BY 
			CASE 
				WHEN kelompok_umur = 'Umur < 1 Jam' THEN 1
				WHEN kelompok_umur = 'Umur 1 - 23 Jam' THEN 2
				WHEN kelompok_umur = 'Umur 1 - 7 Hari' THEN 3
				WHEN kelompok_umur = 'Umur 8 - 28 Hari' THEN 4
				WHEN kelompok_umur = 'Umur 29 Hari - <3 Bulan' THEN 5
				WHEN kelompok_umur = 'Umur 3 - <6 Bulan' THEN 6
				WHEN kelompok_umur = 'Umur 6 - 11 Bulan' THEN 7
				WHEN kelompok_umur = '1-4 tahun' THEN 8
				WHEN kelompok_umur = '5-9 tahun' THEN 9
				WHEN kelompok_umur = '10-14 tahun' THEN 10
				WHEN kelompok_umur = '15-19 tahun' THEN 11
				WHEN kelompok_umur = '20-24 tahun' THEN 12
				WHEN kelompok_umur = '25-29 tahun' THEN 13
				WHEN kelompok_umur = '30-34 tahun' THEN 14
				WHEN kelompok_umur = '35-39 tahun' THEN 15
				WHEN kelompok_umur = '40-44 tahun' THEN 16
				WHEN kelompok_umur = '45-49 tahun' THEN 17
				WHEN kelompok_umur = '50-54 tahun' THEN 18
				WHEN kelompok_umur = '55-59 tahun' THEN 19
				WHEN kelompok_umur = '60-64 tahun' THEN 20
				WHEN kelompok_umur = '65-69 tahun' THEN 21
				WHEN kelompok_umur = '70-74 tahun' THEN 22
				WHEN kelompok_umur = '75+ tahun' THEN 23
				WHEN kelompok_umur = 'Tidak diketahui' THEN 24
				ELSE 25
			END
	`

	debugRows, err := s.db.Raw(debugQueryUmur, likeFilter, kdInstalasi, kodeIcd10).Rows()
	if err != nil {
		log.Printf("Error debug query umur: %v", err)
	} else {
		log.Printf("Debug: Hasil query kelompok umur untuk %s:", kodeIcd10)
		for debugRows.Next() {
			var kelompokUmur string
			var lakiLaki, perempuan, total int
			debugRows.Scan(&kelompokUmur, &lakiLaki, &perempuan, &total)
			log.Printf("  %s: L=%d, P=%d, Total=%d", kelompokUmur, lakiLaki, perempuan, total)
		}
		debugRows.Close()
	}

	for rows.Next() {
		rowCount++
		var item KelompokUmurData
		var lakiLakiHidupMati, perempuanHidupMati, totalHidupMati int
		var lakiLakiMati, perempuanMati, totalMati int

		// Debug: Log data mentah yang dikembalikan
		log.Printf("Debug: Processing row %d for %s", rowCount, kodeIcd10)

		err := rows.Scan(
			&item.GolonganBerdasarkanUmur,
			&lakiLakiHidupMati,
			&perempuanHidupMati,
			&totalHidupMati,
			&lakiLakiMati,
			&perempuanMati,
			&totalMati,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data kelompok umur: %w", err)
		}

		// Debug: Log nilai yang di-scan
		log.Printf("Debug: Scanned values - Umur: %s, L_HidupMati: %d, P_HidupMati: %d, Total_HidupMati: %d, L_Mati: %d, P_Mati: %d, Total_Mati: %d",
			item.GolonganBerdasarkanUmur, lakiLakiHidupMati, perempuanHidupMati, totalHidupMati, lakiLakiMati, perempuanMati, totalMati)

		// Jumlahkan hidup + mati untuk total
		item.JumlahPasien = JumlahPasienData{
			LakiLaki:  lakiLakiHidupMati + lakiLakiMati,
			Perempuan: perempuanHidupMati + perempuanMati,
			Total:     totalHidupMati + totalMati,
		}

		kelompokUmurData = append(kelompokUmurData, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows kelompok umur: %w", err)
	}

	log.Printf("Data kelompok umur untuk %s dari database: %d baris", kodeIcd10, rowCount)

	// Pastikan semua kelompok umur muncul, bahkan yang tidak ada datanya
	kelompokUmurData = s.ensureAllAgeGroups(kelompokUmurData)

	log.Printf("Data kelompok umur untuk %s setelah ensureAllAgeGroups: %d item", kodeIcd10, len(kelompokUmurData))

	// Debug: Log data final yang akan dikembalikan
	log.Printf("Debug: Data final kelompok umur untuk %s:", kodeIcd10)
	for i, item := range kelompokUmurData {
		if item.JumlahPasien.LakiLaki > 0 || item.JumlahPasien.Perempuan > 0 || item.JumlahPasien.Total > 0 {
			log.Printf("  [%d] %s: L=%d, P=%d, Total=%d", i, item.GolonganBerdasarkanUmur, item.JumlahPasien.LakiLaki, item.JumlahPasien.Perempuan, item.JumlahPasien.Total)
		}
	}

	return kelompokUmurData, nil
}

// ensureAllAgeGroups memastikan semua kelompok umur muncul dalam response
func (s *laporanIcd10Service) ensureAllAgeGroups(data []KelompokUmurData) []KelompokUmurData {
	// Daftar semua kelompok umur yang harus ada
	allAgeGroups := []string{
		"Umur < 1 Jam",
		"Umur 1 - 23 Jam",
		"Umur 1 - 7 Hari",
		"Umur 8 - 28 Hari",
		"Umur 29 Hari - <3 Bulan",
		"Umur 3 - <6 Bulan",
		"Umur 6 - 11 Bulan",
		"1-4 tahun",
		"5-9 tahun",
		"10-14 tahun",
		"15-19 tahun",
		"20-24 tahun",
		"25-29 tahun",
		"30-34 tahun",
		"35-39 tahun",
		"40-44 tahun",
		"45-49 tahun",
		"50-54 tahun",
		"55-59 tahun",
		"60-64 tahun",
		"65-69 tahun",
		"70-74 tahun",
		"75+ tahun",
		"Tidak diketahui",
	}

	// Buat map untuk data yang ada
	existingData := make(map[string]KelompokUmurData)
	for _, item := range data {
		existingData[item.GolonganBerdasarkanUmur] = item
	}

	// Buat slice hasil dengan semua kelompok umur
	var result []KelompokUmurData
	for _, ageGroup := range allAgeGroups {
		if item, exists := existingData[ageGroup]; exists {
			result = append(result, item)
		} else {
			// Tambahkan kelompok umur dengan data kosong
			result = append(result, KelompokUmurData{
				GolonganBerdasarkanUmur: ageGroup,
				JumlahPasien: JumlahPasienData{
					LakiLaki:  0,
					Perempuan: 0,
					Total:     0,
				},
			})
		}
	}

	return result
}

// GetKategoriKematianData mendapatkan data kategori kematian berdasarkan kode instalasi
func (s *laporanIcd10Service) GetKategoriKematianData(bulan, tahun string) ([]KategoriKematianData, error) {
	var likeFilter string

	// Jika kedua parameter ada, gunakan filter bulan dan tahun
	if bulan != "" && tahun != "" {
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

		likeFilter = fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)
	} else if bulan != "" && tahun == "" {
		// Jika hanya bulan yang ada, cari semua tahun untuk bulan tersebut
		bulanMap := map[string]string{
			"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
			"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
			"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
		}

		bulanAngka, exists := bulanMap[bulan]
		if !exists {
			return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
		}

		likeFilter = fmt.Sprintf("%%-%s-%%", bulanAngka)
	} else if bulan == "" && tahun != "" {
		// Jika hanya tahun yang ada, cari semua bulan untuk tahun tersebut
		likeFilter = fmt.Sprintf("%%-%%-%s", tahun)
	}

	// Query untuk mendapatkan data kematian per kode instalasi
	query := `
		WITH kematian_data AS (
			-- Rawat inap (kd_instalasi = 2)
			SELECT 
				2 as kd_instalasi,
				'Rawat Inap' as nama_instalasi,
				p.jenis_kelamin,
				p.tanggal_lahir,
				p.tanggal_registrasi,
				CASE 
					-- Kategori umur detail untuk bayi baru lahir
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
					-- Kategori umur anak dan dewasa
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 1825 THEN '1-4 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 3285 THEN '5-9 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 5110 THEN '10-14 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 6935 THEN '15-19 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 8760 THEN '20-24 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 10585 THEN '25-29 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 12410 THEN '30-34 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 14235 THEN '35-39 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 16060 THEN '40-44 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 17885 THEN '45-49 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 19710 THEN '50-54 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 21535 THEN '55-59 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 23360 THEN '60-64 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 25185 THEN '65-69 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 27010 THEN '70-74 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) > 27010 THEN '75+ tahun'
					ELSE 'Tidak diketahui'
				END as kelompok_umur
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = 2
			AND p.status_pulang = '4'  -- Hanya yang mati
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			
			UNION ALL
			
			-- Rawat jalan (kd_instalasi = 1) - tidak ada yang mati, tapi tetap dihitung untuk konsistensi
			SELECT 
				1 as kd_instalasi,
				'Rawat Jalan' as nama_instalasi,
				p.jenis_kelamin,
				p.tanggal_lahir,
				p.tanggal_registrasi,
				CASE 
					-- Kategori umur detail untuk bayi baru lahir
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
					-- Kategori umur anak dan dewasa
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 1825 THEN '1-4 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 3285 THEN '5-9 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 5110 THEN '10-14 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 6935 THEN '15-19 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 8760 THEN '20-24 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 10585 THEN '25-29 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 12410 THEN '30-34 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 14235 THEN '35-39 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 16060 THEN '40-44 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 17885 THEN '45-49 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 19710 THEN '50-54 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 21535 THEN '55-59 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 23360 THEN '60-64 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 25185 THEN '65-69 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 27010 THEN '70-74 tahun'
					WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) > 27010 THEN '75+ tahun'
					ELSE 'Tidak diketahui'
				END as kelompok_umur
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan p ON d.no_registrasi = p.no_registrasi
			WHERE p.tanggal_registrasi LIKE $1
			AND p.kd_instalasi = 1
			AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		),
		grouped_data AS (
			SELECT 
				kd_instalasi,
				nama_instalasi,
				kelompok_umur,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_mati,
				COUNT(*) as total_mati
			FROM kematian_data
			GROUP BY kd_instalasi, nama_instalasi, kelompok_umur
		),
		instalasi_summary AS (
			SELECT 
				kd_instalasi,
				nama_instalasi,
				SUM(laki_laki_mati) as total_laki_laki_mati,
				SUM(perempuan_mati) as total_perempuan_mati,
				SUM(total_mati) as total_mati
			FROM grouped_data
			GROUP BY kd_instalasi, nama_instalasi
		)
		SELECT 
			inst.kd_instalasi,
			inst.nama_instalasi,
			inst.total_laki_laki_mati,
			inst.total_perempuan_mati,
			inst.total_mati,
			gd.kelompok_umur,
			gd.laki_laki_mati,
			gd.perempuan_mati,
			gd.total_mati as kelompok_total_mati
		FROM instalasi_summary inst
		LEFT JOIN grouped_data gd ON inst.kd_instalasi = gd.kd_instalasi
		ORDER BY inst.kd_instalasi, 
			CASE gd.kelompok_umur
				WHEN 'Umur < 1 Jam' THEN 1
				WHEN 'Umur 1 - 23 Jam' THEN 2
				WHEN 'Umur 1 - 7 Hari' THEN 3
				WHEN 'Umur 8 - 28 Hari' THEN 4
				WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
				WHEN 'Umur 3 - <6 Bulan' THEN 6
				WHEN 'Umur 6 - 11 Bulan' THEN 7
				WHEN '1-4 tahun' THEN 8
				WHEN '5-9 tahun' THEN 9
				WHEN '10-14 tahun' THEN 10
				WHEN '15-19 tahun' THEN 11
				WHEN '20-24 tahun' THEN 12
				WHEN '25-29 tahun' THEN 13
				WHEN '30-34 tahun' THEN 14
				WHEN '35-39 tahun' THEN 15
				WHEN '40-44 tahun' THEN 16
				WHEN '45-49 tahun' THEN 17
				WHEN '50-54 tahun' THEN 18
				WHEN '55-59 tahun' THEN 19
				WHEN '60-64 tahun' THEN 20
				WHEN '65-69 tahun' THEN 21
				WHEN '70-74 tahun' THEN 22
				WHEN '75+ tahun' THEN 23
				WHEN 'Tidak diketahui' THEN 24
				ELSE 25
			END
	`

	rows, err := s.db.Raw(query, likeFilter).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query kategori kematian: %w", err)
	}
	defer rows.Close()

	var kategoriKematianMap = make(map[int]KategoriKematianData)

	for rows.Next() {
		var kdInstalasi int
		var namaInstalasi string
		var totalLakiLakiMati, totalPerempuanMati, totalMati int
		var kelompokUmur string
		var lakiLakiMati, perempuanMati, kelompokTotalMati int

		err := rows.Scan(
			&kdInstalasi,
			&namaInstalasi,
			&totalLakiLakiMati,
			&totalPerempuanMati,
			&totalMati,
			&kelompokUmur,
			&lakiLakiMati,
			&perempuanMati,
			&kelompokTotalMati,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data kategori kematian: %w", err)
		}

		// Inisialisasi jika belum ada
		if _, exists := kategoriKematianMap[kdInstalasi]; !exists {
			kategoriKematianMap[kdInstalasi] = KategoriKematianData{
				KodeInstalasi: kdInstalasi,
				NamaInstalasi: namaInstalasi,
				JumlahPasienKeluarMati: JumlahPasienData{
					LakiLaki:  totalLakiLakiMati,
					Perempuan: totalPerempuanMati,
					Total:     totalMati,
				},
				KelompokUmurKematian: []KelompokUmurData{},
			}
		}

		// Tambahkan data kelompok umur jika ada
		if kelompokUmur != "" {
			kelompokUmurData := KelompokUmurData{
				GolonganBerdasarkanUmur: kelompokUmur,
				JumlahPasien: JumlahPasienData{
					LakiLaki:  lakiLakiMati,
					Perempuan: perempuanMati,
					Total:     kelompokTotalMati,
				},
			}

			kategori := kategoriKematianMap[kdInstalasi]
			kategori.KelompokUmurKematian = append(kategori.KelompokUmurKematian, kelompokUmurData)
			kategoriKematianMap[kdInstalasi] = kategori
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows kategori kematian: %w", err)
	}

	// Konversi map ke slice
	var kategoriKematianData []KategoriKematianData
	for _, kategori := range kategoriKematianMap {
		kategoriKematianData = append(kategoriKematianData, kategori)
	}

	return kategoriKematianData, nil
}

// GetKelompokUmurMatiData mendapatkan data kelompok umur yang mati saja untuk kode ICD-10 tertentu
func (s *laporanIcd10Service) GetKelompokUmurMatiData(bulan, tahun string, kdInstalasi int64, kodeIcd10 string) ([]KelompokUmurMatiData, error) {
	var likeFilter string

	// Jika kedua parameter ada, gunakan filter bulan dan tahun
	if bulan != "" && tahun != "" {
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

		likeFilter = fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)
	} else if bulan != "" && tahun == "" {
		// Jika hanya bulan yang ada, cari semua tahun untuk bulan tersebut
		bulanMap := map[string]string{
			"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
			"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
			"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
		}

		bulanAngka, exists := bulanMap[bulan]
		if !exists {
			return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
		}

		likeFilter = fmt.Sprintf("%%-%s-%%", bulanAngka)
	} else if bulan == "" && tahun != "" {
		// Jika hanya tahun yang ada, cari semua bulan untuk tahun tersebut
		likeFilter = fmt.Sprintf("%%-%%-%s", tahun)
	}

	var query string
	if kdInstalasi == 2 {
		// Rawat inap - hanya yang mati
		query = `
			WITH umur_data AS (
				SELECT 
					p.jenis_kelamin,
					p.tanggal_lahir,
					p.tanggal_registrasi,
					CASE 
						-- Kategori umur detail untuk bayi baru lahir
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
						-- Kategori umur anak dan dewasa
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 1825 THEN '1-4 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 3285 THEN '5-9 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 5110 THEN '10-14 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 6935 THEN '15-19 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 8760 THEN '20-24 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 10585 THEN '25-29 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 12410 THEN '30-34 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 14235 THEN '35-39 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 16060 THEN '40-44 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 17885 THEN '45-49 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 19710 THEN '50-54 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 21535 THEN '55-59 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 23360 THEN '60-64 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 25185 THEN '65-69 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 27010 THEN '70-74 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) > 27010 THEN '75+ tahun'
						ELSE 'Tidak diketahui'
					END as kelompok_umur
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN erm.pasien_rawat_inap p ON d.no_registrasi = p.no_registrasi
				WHERE p.tanggal_registrasi LIKE $1
				AND p.kd_instalasi = $2
				AND d.kd_icd_10 = $3
				AND p.status_pulang = '4'  -- Hanya yang mati
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			)
			SELECT 
				kelompok_umur,
				0 as laki_laki_hidup_mati,
				0 as perempuan_hidup_mati,
				0 as total_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_mati,
				COUNT(*) as total_mati
			FROM umur_data
			GROUP BY kelompok_umur
			ORDER BY 
				CASE kelompok_umur
					WHEN 'Umur < 1 Jam' THEN 1
					WHEN 'Umur 1 - 23 Jam' THEN 2
					WHEN 'Umur 1 - 7 Hari' THEN 3
					WHEN 'Umur 8 - 28 Hari' THEN 4
					WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
					WHEN 'Umur 3 - <6 Bulan' THEN 6
					WHEN 'Umur 6 - 11 Bulan' THEN 7
					WHEN '1-4 tahun' THEN 8
					WHEN '5-9 tahun' THEN 9
					WHEN '10-14 tahun' THEN 10
					WHEN '15-19 tahun' THEN 11
					WHEN '20-24 tahun' THEN 12
					WHEN '25-29 tahun' THEN 13
					WHEN '30-34 tahun' THEN 14
					WHEN '35-39 tahun' THEN 15
					WHEN '40-44 tahun' THEN 16
					WHEN '45-49 tahun' THEN 17
					WHEN '50-54 tahun' THEN 18
					WHEN '55-59 tahun' THEN 19
					WHEN '60-64 tahun' THEN 20
					WHEN '65-69 tahun' THEN 21
					WHEN '70-74 tahun' THEN 22
					WHEN '75+ tahun' THEN 23
					WHEN 'Tidak diketahui' THEN 24
					ELSE 25
				END
		`
	} else if kdInstalasi == 1 {
		// Rawat jalan - tidak ada yang mati
		query = `
			SELECT 
				'0-28 hari' as kelompok_umur,
				0 as laki_laki_hidup_mati,
				0 as perempuan_hidup_mati,
				0 as total_hidup_mati,
				0 as laki_laki_mati,
				0 as perempuan_mati,
				0 as total_mati
			WHERE 1=0  -- Tidak ada data untuk rawat jalan
		`
	} else {
		// Instalasi lain (IGD, dll) - hanya yang mati
		query = `
			WITH umur_data AS (
				SELECT 
					p.jenis_kelamin,
					p.tanggal_lahir,
					p.tanggal_registrasi,
					CASE 
						-- Kategori umur detail untuk bayi baru lahir
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 1 THEN 'Umur < 1 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) < 2 THEN 'Umur 1 - 23 Jam'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 7 THEN 'Umur 1 - 7 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 28 THEN 'Umur 8 - 28 Hari'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 90 THEN 'Umur 29 Hari - <3 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 180 THEN 'Umur 3 - <6 Bulan'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 365 THEN 'Umur 6 - 11 Bulan'
						-- Kategori umur anak dan dewasa
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 1825 THEN '1-4 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 3285 THEN '5-9 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 5110 THEN '10-14 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 6935 THEN '15-19 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 8760 THEN '20-24 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 10585 THEN '25-29 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 12410 THEN '30-34 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 14235 THEN '35-39 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 16060 THEN '40-44 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 17885 THEN '45-49 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 19710 THEN '50-54 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 21535 THEN '55-59 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 23360 THEN '60-64 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 25185 THEN '65-69 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) <= 27010 THEN '70-74 tahun'
						WHEN (TO_DATE(p.tanggal_registrasi, 'DD-MM-YYYY') - CASE 
	WHEN p.tanggal_lahir ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN TO_DATE(p.tanggal_lahir, 'YYYY-MM-DD')
	WHEN p.tanggal_lahir ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN TO_DATE(p.tanggal_lahir, 'DD-MM-YYYY')
	ELSE NULL
END) > 27010 THEN '75+ tahun'
						ELSE 'Tidak diketahui'
					END as kelompok_umur
				FROM erm.diagnosa_sekunder_rekam_medik d
				INNER JOIN (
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
				AND d.kd_icd_10 = $3
				AND p.status_pulang = '4'  -- Hanya yang mati
				AND p.jenis_kelamin IN ('Laki-laki', 'Perempuan')
			)
			SELECT 
				kelompok_umur,
				0 as laki_laki_hidup_mati,
				0 as perempuan_hidup_mati,
				0 as total_hidup_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Laki-laki' THEN 1 END) as laki_laki_mati,
				COUNT(CASE WHEN jenis_kelamin = 'Perempuan' THEN 1 END) as perempuan_mati,
				COUNT(*) as total_mati
			FROM umur_data
			GROUP BY kelompok_umur
			ORDER BY 
				CASE kelompok_umur
					WHEN 'Umur < 1 Jam' THEN 1
					WHEN 'Umur 1 - 23 Jam' THEN 2
					WHEN 'Umur 1 - 7 Hari' THEN 3
					WHEN 'Umur 8 - 28 Hari' THEN 4
					WHEN 'Umur 29 Hari - <3 Bulan' THEN 5
					WHEN 'Umur 3 - <6 Bulan' THEN 6
					WHEN 'Umur 6 - 11 Bulan' THEN 7
					WHEN '1-4 tahun' THEN 8
					WHEN '5-9 tahun' THEN 9
					WHEN '10-14 tahun' THEN 10
					WHEN '15-19 tahun' THEN 11
					WHEN '20-24 tahun' THEN 12
					WHEN '25-29 tahun' THEN 13
					WHEN '30-34 tahun' THEN 14
					WHEN '35-39 tahun' THEN 15
					WHEN '40-44 tahun' THEN 16
					WHEN '45-49 tahun' THEN 17
					WHEN '50-54 tahun' THEN 18
					WHEN '55-59 tahun' THEN 19
					WHEN '60-64 tahun' THEN 20
					WHEN '65-69 tahun' THEN 21
					WHEN '70-74 tahun' THEN 22
					WHEN '75+ tahun' THEN 23
					WHEN 'Tidak diketahui' THEN 24
					ELSE 25
				END
		`
	}

	log.Printf("Query kelompok umur mati untuk kode ICD-10 %s: %s", kodeIcd10, query)
	log.Printf("Parameter mati: likeFilter=%s, kdInstalasi=%d, kodeIcd10=%s", likeFilter, kdInstalasi, kodeIcd10)

	rows, err := s.db.Raw(query, likeFilter, kdInstalasi, kodeIcd10).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query kelompok umur mati: %w", err)
	}
	defer rows.Close()

	var kelompokUmurData []KelompokUmurMatiData

	for rows.Next() {
		var item KelompokUmurMatiData
		var lakiLakiHidupMati, perempuanHidupMati, totalHidupMati int
		var lakiLakiMati, perempuanMati, totalMati int

		err := rows.Scan(
			&item.GolonganBerdasarkanUmur,
			&lakiLakiHidupMati,
			&perempuanHidupMati,
			&totalHidupMati,
			&lakiLakiMati,
			&perempuanMati,
			&totalMati,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data kelompok umur mati: %w", err)
		}

		item.JumlahPasienKeluarMati = JumlahPasienData{
			LakiLaki:  lakiLakiMati,
			Perempuan: perempuanMati,
			Total:     totalMati,
		}

		kelompokUmurData = append(kelompokUmurData, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows kelompok umur mati: %w", err)
	}

	return kelompokUmurData, nil
}
