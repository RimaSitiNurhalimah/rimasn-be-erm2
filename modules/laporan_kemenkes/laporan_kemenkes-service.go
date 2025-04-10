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

	query := `
        WITH age_ranges AS (
            SELECT unnest(ARRAY[
                '0-7Hr', '8-28Hr', '<1Th', '1-4Th', '5-14Th', '15-19Th',
                '20-44Th', '45-54Th', '55-59Th', '60-69Th', '>70Th'
            ]) as kategori_umur
        ),
    diagnosa_base AS (
        SELECT DISTINCT 
            no_registrasi,
            kd_icd_10
        FROM erm.diagnosa_sekunder_rekam_medik
        WHERE kd_icd_10 = ANY($1::text[])
    ),
        pasien_diagnosa AS (
            SELECT 
                d.kd_icd_10,
                d.no_registrasi,
                CASE 
                    WHEN prj.no_registrasi IS NOT NULL THEN 'Rawat Jalan'
                    WHEN pri.no_registrasi IS NOT NULL THEN 'Rawat Inap'
                    WHEN pig.no_registrasi IS NOT NULL THEN 'IGD'
                    WHEN ppe.no_registrasi IS NOT NULL THEN 'Rehabilitasi Medis'
                    WHEN ph.no_registrasi IS NOT NULL THEN 'Hemodialisa'
                    WHEN pr.no_registrasi IS NOT NULL THEN 'Radioterapi'
                    WHEN pk.no_registrasi IS NOT NULL THEN 'Kemoterapi'
                END as sumber_data,
                NULLIF(COALESCE(
                    prj.tanggal_lahir,
                    pri.tanggal_lahir,
                    pig.tanggal_lahir,
                    ppe.tanggal_lahir,
                    ph.tanggal_lahir,
                    pr.tanggal_lahir,
                    pk.tanggal_lahir
                ), '') as tanggal_lahir,
                COALESCE(prj.jenis_kelamin, pri.jenis_kelamin, pig.jenis_kelamin,
                         ppe.jenis_kelamin, ph.jenis_kelamin, pr.jenis_kelamin, pk.jenis_kelamin) as jenis_kelamin,
                COALESCE(
                    substring(prj.tanggal_registrasi, 4, 7),
                    substring(pri.tanggal_registrasi, 4, 7),
                    substring(pig.tanggal_registrasi, 4, 7),
                    substring(ppe.tanggal_registrasi, 4, 7),
                    substring(ph.tanggal_registrasi, 4, 7),
                    substring(pr.tanggal_registrasi, 4, 7),
                    substring(pk.tanggal_registrasi, 4, 7)
                ) as periode
            FROM diagnosa_base d
            LEFT JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
                AND substring(prj.tanggal_registrasi, 4, 7) = $2 AND prj.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_rawat_inap pri ON d.no_registrasi = pri.no_registrasi 
                AND substring(pri.tanggal_registrasi, 4, 7) = $2 AND pri.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_igd pig ON d.no_registrasi = pig.no_registrasi 
                AND substring(pig.tanggal_registrasi, 4, 7) = $2 AND pig.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_rehabilitasi_medis ppe ON d.no_registrasi = ppe.no_registrasi 
                AND substring(ppe.tanggal_registrasi, 4, 7) = $2 AND ppe.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_hemodialisa ph ON d.no_registrasi = ph.no_registrasi 
                AND substring(ph.tanggal_registrasi, 4, 7) = $2 AND ph.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_radioterapi pr ON d.no_registrasi = pr.no_registrasi 
                AND substring(pr.tanggal_registrasi, 4, 7) = $2 AND pr.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_kemoterapi pk ON d.no_registrasi = pk.no_registrasi 
                AND substring(pk.tanggal_registrasi, 4, 7) = $2 AND pk.kd_instalasi::text = $3::text
            WHERE 
                COALESCE(prj.no_registrasi, pri.no_registrasi, pig.no_registrasi,
                        ppe.no_registrasi, ph.no_registrasi, pr.no_registrasi, pk.no_registrasi) IS NOT NULL
                AND COALESCE(prj.tanggal_lahir, pri.tanggal_lahir, pig.tanggal_lahir,
                            ppe.tanggal_lahir, ph.tanggal_lahir, pr.tanggal_lahir, pk.tanggal_lahir) IS NOT NULL
                AND COALESCE(prj.jenis_kelamin, pri.jenis_kelamin, pig.jenis_kelamin,
                            ppe.jenis_kelamin, ph.jenis_kelamin, pr.jenis_kelamin, pk.jenis_kelamin) IS NOT NULL
        ),
        age_categories AS (
            SELECT 
                d.kd_icd_10,
                ar.kategori_umur,
                COUNT(DISTINCT CASE WHEN pd.jenis_kelamin = 'Laki-laki' THEN pd.no_registrasi END) as l_count,
                COUNT(DISTINCT CASE WHEN pd.jenis_kelamin = 'Perempuan' THEN pd.no_registrasi END) as p_count
            FROM diagnosa_base d
            CROSS JOIN age_ranges ar
            LEFT JOIN pasien_diagnosa pd ON d.kd_icd_10 = pd.kd_icd_10 
                AND pd.tanggal_lahir IS NOT NULL
                AND ar.kategori_umur = (
                    CASE 
                        WHEN age(now()::date, pd.tanggal_lahir::date) < interval '1 year' THEN
                            CASE 
                                WHEN age(now()::date, pd.tanggal_lahir::date) <= interval '7 days' THEN '0-7Hr'
                                WHEN age(now()::date, pd.tanggal_lahir::date) <= interval '28 days' THEN '8-28Hr'
                                ELSE '<1Th'
                            END
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 1 AND 4 THEN '1-4Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 5 AND 14 THEN '5-14Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 15 AND 19 THEN '15-19Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 20 AND 44 THEN '20-44Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 45 AND 54 THEN '45-54Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 55 AND 59 THEN '55-59Th'
                        WHEN extract(year from age(now()::date, pd.tanggal_lahir::date)) BETWEEN 60 AND 69 THEN '60-69Th'
                        ELSE '>70Th'
                    END
                )
            GROUP BY d.kd_icd_10, ar.kategori_umur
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
        FROM age_categories
        GROUP BY kd_icd_10
        ORDER BY kd_icd_10
    `

	log.Printf("[INFO] GetLaporanKemenkes: Menjalankan query dengan parameter:")
	log.Printf("- Parameter 1 (KdICD10): %v", pq.Array(filter.KdICD10))
	log.Printf("- Parameter 2 (Bulan): %s", filter.Bulan)
	log.Printf("- Parameter 3 (KdInstalasi): %s", fmt.Sprintf("%d", filter.KdInstalasi))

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

	if err == nil {
		debugQuery := `
			WITH diagnosa_base AS (
				SELECT DISTINCT 
					no_registrasi,
					kd_icd_10
				FROM erm.diagnosa_sekunder_rekam_medik
				WHERE kd_icd_10 = ANY($1::text[])
			),
			pasien_diagnosa AS (
				SELECT 
					d.kd_icd_10,
					d.no_registrasi,
					CASE 
						WHEN prj.no_registrasi IS NOT NULL THEN 'Rawat Jalan'
						WHEN pri.no_registrasi IS NOT NULL THEN 'Rawat Inap'
						WHEN pig.no_registrasi IS NOT NULL THEN 'IGD'
						WHEN ppe.no_registrasi IS NOT NULL THEN 'Rehabilitasi Medis'
						WHEN ph.no_registrasi IS NOT NULL THEN 'Hemodialisa'
						WHEN pr.no_registrasi IS NOT NULL THEN 'Radioterapi'
						WHEN pk.no_registrasi IS NOT NULL THEN 'Kemoterapi'
					END as sumber_data,
					COALESCE(prj.tanggal_lahir, pri.tanggal_lahir, pig.tanggal_lahir,
							 ppe.tanggal_lahir, ph.tanggal_lahir, pr.tanggal_lahir, pk.tanggal_lahir) as tanggal_lahir,
					COALESCE(prj.jenis_kelamin, pri.jenis_kelamin, pig.jenis_kelamin,
							 ppe.jenis_kelamin, ph.jenis_kelamin, pr.jenis_kelamin, pk.jenis_kelamin) as jenis_kelamin,
					COALESCE(
						substring(prj.tanggal_registrasi, 4, 7),
						substring(pri.tanggal_registrasi, 4, 7),
						substring(pig.tanggal_registrasi, 4, 7),
						substring(ppe.tanggal_registrasi, 4, 7),
						substring(ph.tanggal_registrasi, 4, 7),
						substring(pr.tanggal_registrasi, 4, 7),
						substring(pk.tanggal_registrasi, 4, 7)
					) as periode
				FROM diagnosa_base d
				LEFT JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
					AND substring(prj.tanggal_registrasi, 4, 7) = $2 AND prj.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_rawat_inap pri ON d.no_registrasi = pri.no_registrasi 
					AND substring(pri.tanggal_registrasi, 4, 7) = $2 AND pri.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_igd pig ON d.no_registrasi = pig.no_registrasi 
					AND substring(pig.tanggal_registrasi, 4, 7) = $2 AND pig.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_rehabilitasi_medis ppe ON d.no_registrasi = ppe.no_registrasi 
					AND substring(ppe.tanggal_registrasi, 4, 7) = $2 AND ppe.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_hemodialisa ph ON d.no_registrasi = ph.no_registrasi 
					AND substring(ph.tanggal_registrasi, 4, 7) = $2 AND ph.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_radioterapi pr ON d.no_registrasi = pr.no_registrasi 
					AND substring(pr.tanggal_registrasi, 4, 7) = $2 AND pr.kd_instalasi::text = $3::text
				LEFT JOIN erm.pasien_kemoterapi pk ON d.no_registrasi = pk.no_registrasi 
					AND substring(pk.tanggal_registrasi, 4, 7) = $2 AND pk.kd_instalasi::text = $3::text
			)
			SELECT * FROM pasien_diagnosa
		`
		debugRows, err := s.db.Query(debugQuery, pq.Array(filter.KdICD10), filter.Bulan, fmt.Sprintf("%d", filter.KdInstalasi))
		if err != nil {
			log.Printf("[ERROR] Debug query error: %v", err)
		} else {
			log.Printf("[DEBUG] ========= Data Diagnosa Pasien =========")
			for debugRows.Next() {
				var d struct {
					KdICD10      string
					NoRegistrasi string
					SumberData   sql.NullString
					TanggalLahir sql.NullString
					JenisKelamin sql.NullString
					Periode      sql.NullString
				}
				if err := debugRows.Scan(&d.KdICD10, &d.NoRegistrasi, &d.SumberData, &d.TanggalLahir, &d.JenisKelamin, &d.Periode); err != nil {
					log.Printf("[ERROR] Debug scan error: %v", err)
					continue
				}
				log.Printf("[DEBUG] ICD10: %s - No.Reg: %s", d.KdICD10, d.NoRegistrasi)
				log.Printf("  ├─ Sumber Data   : %s", getValue(d.SumberData))
				log.Printf("  ├─ Tgl Lahir     : %s", getValue(d.TanggalLahir))
				log.Printf("  ├─ Jenis Kelamin : %s", getValue(d.JenisKelamin))
				log.Printf("  └─ Periode       : %s", getValue(d.Periode))
				log.Printf("  ")
			}
			log.Printf("[DEBUG] ======================================")
			debugRows.Close()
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
