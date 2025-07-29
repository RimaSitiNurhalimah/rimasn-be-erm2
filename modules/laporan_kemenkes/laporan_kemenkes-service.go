package laporankemenkes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/lib/pq"
)

type service struct {
	db *sql.DB
}

type Service interface {
	GetLaporanKemenkes(filter FilterLaporan) ([]LaporanKemenkes, error)
}

func NewService(db *sql.DB) Service {
	return &service{db: db}
}

func (s *service) GetLaporanKemenkes(filter FilterLaporan) ([]LaporanKemenkes, error) {
	if len(filter.KdICD10) == 0 {
		log.Print("error : GetLaporanKemenkes: array Kode ICD10 tidak boleh kosong")
		return nil, fmt.Errorf("kode ICD10 tidak boleh kosong")
	}

	log.Printf("[INFO] GetLaporanKemenkes: Memulai proses dengan parameter:")
	log.Printf("- Kode ICD10: %v", filter.KdICD10)
	log.Printf("- Periode Bulan-Tahun: %s", filter.Bulan)
	log.Printf("- Kode Instalasi: %d", filter.KdInstalasi)

	// Query yang lebih fleksibel untuk testing
	query := `
        WITH requested_icd10 AS (
            SELECT unnest($1::text[]) as kd_icd_10
        ),
        age_ranges AS (
            SELECT unnest(ARRAY[
                '0-7Hr', '8-28Hr', '<1Th', '1-4Th', '5-14Th', '15-19Th',
                '20-44Th', '45-54Th', '55-59Th', '60-69Th', '>70Th'
            ]) as kategori_umur
        ),
        pasien_data AS (
            -- Rawat Jalan
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                prj.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, prj.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, prj.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, prj.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, prj.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(prj.tanggal_registrasi, 4, 7) = $2 
            AND prj.kd_instalasi::text = $3::text
            AND prj.tanggal_lahir IS NOT NULL 
            AND prj.tanggal_lahir != ''
            AND prj.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- Rawat Inap
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                pri.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, pri.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, pri.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, pri.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, pri.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_rawat_inap pri ON d.no_registrasi = pri.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(pri.tanggal_registrasi, 4, 7) = $2 
            AND pri.kd_instalasi::text = $3::text
            AND pri.tanggal_lahir IS NOT NULL 
            AND pri.tanggal_lahir != ''
            AND pri.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- IGD
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                pig.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, pig.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, pig.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, pig.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, pig.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_igd pig ON d.no_registrasi = pig.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(pig.tanggal_registrasi, 4, 7) = $2 
            AND pig.kd_instalasi::text = $3::text
            AND pig.tanggal_lahir IS NOT NULL 
            AND pig.tanggal_lahir != ''
            AND pig.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- Rehabilitasi Medis
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                ppe.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, ppe.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, ppe.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, ppe.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, ppe.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_rehabilitasi_medis ppe ON d.no_registrasi = ppe.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(ppe.tanggal_registrasi, 4, 7) = $2 
            AND ppe.kd_instalasi::text = $3::text
            AND ppe.tanggal_lahir IS NOT NULL 
            AND ppe.tanggal_lahir != ''
            AND ppe.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- Hemodialisa
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                ph.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, ph.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, ph.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, ph.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, ph.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_hemodialisa ph ON d.no_registrasi = ph.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(ph.tanggal_registrasi, 4, 7) = $2 
            AND ph.kd_instalasi::text = $3::text
            AND ph.tanggal_lahir IS NOT NULL 
            AND ph.tanggal_lahir != ''
            AND ph.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- Radioterapi
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                pr.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, pr.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, pr.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, pr.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, pr.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_radioterapi pr ON d.no_registrasi = pr.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(pr.tanggal_registrasi, 4, 7) = $2 
            AND pr.kd_instalasi::text = $3::text
            AND pr.tanggal_lahir IS NOT NULL 
            AND pr.tanggal_lahir != ''
            AND pr.jenis_kelamin IS NOT NULL
            
            UNION ALL
            
            -- Kemoterapi
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                pk.jenis_kelamin,
                CASE 
                    WHEN age(now()::date, pk.tanggal_lahir::date) < interval '1 year' THEN
                        CASE 
                            WHEN age(now()::date, pk.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                            WHEN age(now()::date, pk.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN extract(year from age(now()::date, pk.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur
            FROM erm.diagnosa_sekunder_rekam_medik d
            INNER JOIN erm.pasien_kemoterapi pk ON d.no_registrasi = pk.no_registrasi 
            WHERE d.kd_icd_10 = ANY($1::text[])
            AND substring(pk.tanggal_registrasi, 4, 7) = $2 
            AND pk.kd_instalasi::text = $3::text
            AND pk.tanggal_lahir IS NOT NULL 
            AND pk.tanggal_lahir != ''
            AND pk.jenis_kelamin IS NOT NULL
        ),
        final_data AS (
            SELECT 
                ri.kd_icd_10,
                ar.kategori_umur,
                COUNT(DISTINCT CASE WHEN pd.jenis_kelamin = 'Laki-laki' THEN pd.no_registrasi END) as l_count,
                COUNT(DISTINCT CASE WHEN pd.jenis_kelamin = 'Perempuan' THEN pd.no_registrasi END) as p_count
            FROM requested_icd10 ri
            CROSS JOIN age_ranges ar
            LEFT JOIN pasien_data pd ON ri.kd_icd_10 = pd.kd_icd_10 
                AND pd.kategori_umur = ar.kategori_umur
            GROUP BY ri.kd_icd_10, ar.kategori_umur
        )
        SELECT 
            kd_icd_10,
            kd_icd_10 as nama_penyakit,
            json_object_agg(
                kategori_umur,
                json_build_object(
                    'L', l_count,
                    'P', p_count
                )
            ) as golongan_umur,
            SUM(COALESCE(l_count, 0)) as total_l,
            SUM(COALESCE(p_count, 0)) as total_p,
            SUM(COALESCE(l_count, 0) + COALESCE(p_count, 0)) as total
        FROM final_data
        GROUP BY kd_icd_10
        ORDER BY kd_icd_10
    `

	log.Printf("[INFO] GetLaporanKemenkes: Menjalankan query dengan parameter:")
	log.Printf("- Parameter 1 (KdICD10): %v", pq.Array(filter.KdICD10))
	log.Printf("- Parameter 2 (Bulan): %s", filter.Bulan)
	log.Printf("- Parameter 3 (KdInstalasi): %s", fmt.Sprintf("%d", filter.KdInstalasi))

	// Test query sederhana dulu untuk memastikan koneksi database
	testQuery := `SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE kd_icd_10 = ANY($1::text[])`
	var totalDiagnosa int
	err := s.db.QueryRow(testQuery, pq.Array(filter.KdICD10)).Scan(&totalDiagnosa)
	if err != nil {
		log.Printf("[ERROR] Test query error: %v", err)
	} else {
		log.Printf("[INFO] Total diagnosa sekunder untuk ICD10 yang diminta: %d", totalDiagnosa)
	}

	rows, err := s.db.Query(query,
		pq.Array(filter.KdICD10),
		filter.Bulan,
		fmt.Sprintf("%d", filter.KdInstalasi),
	)
	if err != nil {
		log.Printf("[ERROR] GetLaporanKemenkes: Gagal menjalankan query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var result []LaporanKemenkes
	rowCount := 0
	for rows.Next() {
		rowCount++
		var laporan LaporanKemenkes
		var golonganUmurJSON []byte

		err := rows.Scan(
			&laporan.KdICD10,
			&laporan.JenisPenyakit,
			&golonganUmurJSON,
			&laporan.TotalL,
			&laporan.TotalP,
			&laporan.Total,
		)
		if err != nil {
			log.Printf("[ERROR] GetLaporanKemenkes: Gagal membaca baris ke-%d: %v", rowCount, err)
			return nil, err
		}

		log.Printf("[DEBUG] GetLaporanKemenkes: Data pasien untuk ICD10 %s:", laporan.KdICD10)

		err = json.Unmarshal(golonganUmurJSON, &laporan.GolonganUmur)
		if err != nil {
			log.Printf("[ERROR] GetLaporanKemenkes: Gagal parsing JSON golongan umur pada baris ke-%d: %v", rowCount, err)
			return nil, err
		}

		log.Printf("[DEBUG] GetLaporanKemenkes: Berhasil memproses data ICD10: %s, Total: %d", laporan.KdICD10, laporan.Total)
		result = append(result, laporan)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[ERROR] GetLaporanKemenkes: Error setelah membaca semua baris: %v", err)
		return nil, err
	}

	log.Printf("[INFO] GetLaporanKemenkes: Berhasil mengambil data. Total hasil: %d baris", len(result))

	// Debug query untuk melihat data yang ada
	if err == nil {
		// Debug 1: Cek data diagnosa sekunder
		debugDiagnosaQuery := `
			SELECT 
				kd_icd_10,
				COUNT(DISTINCT no_registrasi) as total_pasien
			FROM erm.diagnosa_sekunder_rekam_medik
			WHERE kd_icd_10 = ANY($1::text[])
			GROUP BY kd_icd_10
			ORDER BY kd_icd_10
		`
		debugDiagnosaRows, err := s.db.Query(debugDiagnosaQuery, pq.Array(filter.KdICD10))
		if err != nil {
			log.Printf("[ERROR] Debug diagnosa query error: %v", err)
		} else {
			log.Printf("[DEBUG] ========= Data Diagnosa Sekunder =========")
			for debugDiagnosaRows.Next() {
				var icd10 string
				var totalPasien int
				if err := debugDiagnosaRows.Scan(&icd10, &totalPasien); err != nil {
					log.Printf("[ERROR] Debug diagnosa scan error: %v", err)
					continue
				}
				log.Printf("[DEBUG] ICD10: %s - Total Pasien: %d", icd10, totalPasien)
			}
			log.Printf("[DEBUG] ==========================================")
			debugDiagnosaRows.Close()
		}

		// Debug 2: Cek data pasien rawat jalan dengan filter
		debugPasienQuery := `
			SELECT 
				d.kd_icd_10,
				COUNT(DISTINCT d.no_registrasi) as total_pasien_valid
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
			WHERE d.kd_icd_10 = ANY($1::text[])
			AND substring(prj.tanggal_registrasi, 4, 7) = $2 
			AND prj.kd_instalasi::text = $3::text
			AND prj.tanggal_lahir IS NOT NULL 
			AND prj.tanggal_lahir != ''
			AND prj.jenis_kelamin IS NOT NULL
			GROUP BY d.kd_icd_10
			ORDER BY d.kd_icd_10
		`
		debugPasienRows, err := s.db.Query(debugPasienQuery, pq.Array(filter.KdICD10), filter.Bulan, fmt.Sprintf("%d", filter.KdInstalasi))
		if err != nil {
			log.Printf("[ERROR] Debug pasien query error: %v", err)
		} else {
			log.Printf("[DEBUG] ========= Data Pasien Rawat Jalan Valid =========")
			for debugPasienRows.Next() {
				var icd10 string
				var totalValid int
				if err := debugPasienRows.Scan(&icd10, &totalValid); err != nil {
					log.Printf("[ERROR] Debug pasien scan error: %v", err)
					continue
				}
				log.Printf("[DEBUG] ICD10: %s - Total Pasien Valid: %d", icd10, totalValid)
			}
			log.Printf("[DEBUG] ================================================")
			debugPasienRows.Close()
		}

		// Debug 3: Cek sample data pasien
		debugSampleQuery := `
			SELECT 
				d.kd_icd_10,
				d.no_registrasi,
				prj.tanggal_lahir,
				prj.jenis_kelamin,
				prj.tanggal_registrasi,
				prj.kd_instalasi
			FROM erm.diagnosa_sekunder_rekam_medik d
			INNER JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
			WHERE d.kd_icd_10 = ANY($1::text[])
			AND substring(prj.tanggal_registrasi, 4, 7) = $2 
			AND prj.kd_instalasi::text = $3::text
			LIMIT 5
		`
		debugSampleRows, err := s.db.Query(debugSampleQuery, pq.Array(filter.KdICD10), filter.Bulan, fmt.Sprintf("%d", filter.KdInstalasi))
		if err != nil {
			log.Printf("[ERROR] Debug sample query error: %v", err)
		} else {
			log.Printf("[DEBUG] ========= Sample Data Pasien =========")
			sampleCount := 0
			for debugSampleRows.Next() {
				sampleCount++
				var d struct {
					KdICD10           string
					NoRegistrasi      string
					TanggalLahir      sql.NullString
					JenisKelamin      sql.NullString
					TanggalRegistrasi sql.NullString
					KdInstalasi       sql.NullString
				}
				if err := debugSampleRows.Scan(&d.KdICD10, &d.NoRegistrasi, &d.TanggalLahir, &d.JenisKelamin, &d.TanggalRegistrasi, &d.KdInstalasi); err != nil {
					log.Printf("[ERROR] Debug sample scan error: %v", err)
					continue
				}
				log.Printf("[DEBUG] %d. ICD10: %s - No.Reg: %s", sampleCount, d.KdICD10, d.NoRegistrasi)
				log.Printf("  ├─ Tgl Lahir     : %s", getValue(d.TanggalLahir))
				log.Printf("  ├─ Jenis Kelamin : %s", getValue(d.JenisKelamin))
				log.Printf("  ├─ Tgl Registrasi: %s", getValue(d.TanggalRegistrasi))
				log.Printf("  └─ Kd Instalasi  : %s", getValue(d.KdInstalasi))
			}
			log.Printf("[DEBUG] ======================================")
			debugSampleRows.Close()
		}
	}

	return result, nil
}

func getValue(n sql.NullString) string {
	if n.Valid {
		return n.String
	}
	return "<kosong>"
}
