package laporankemenkes

import (
	"database/sql"
	"encoding/json"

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
	query := `
        WITH pasien_combined AS (
            SELECT 
                CAST(ds.kd_icd_10 AS VARCHAR) as kd_icd_10,
                COALESCE(prj.tanggal_lahir, pri.tanggal_lahir, pig.tanggal_lahir, 
                         ppe.tanggal_lahir, ph.tanggal_lahir, pr.tanggal_lahir, pk.tanggal_lahir) as tanggal_lahir,
                COALESCE(prj.jenis_kelamin, pri.jenis_kelamin, pig.jenis_kelamin,
                         ppe.jenis_kelamin, ph.jenis_kelamin, pr.jenis_kelamin, pk.jenis_kelamin) as jenis_kelamin,
                COALESCE(prj.kd_instalasi, pri.kd_instalasi, pig.kd_instalasi,
                         ppe.kd_instalasi, ph.kd_instalasi, pr.kd_instalasi, pk.kd_instalasi) as kd_instalasi
            FROM erm.diagnosa_sekunder_rekam_medik ds
            LEFT JOIN erm.pasien_rawat_jalan prj ON ds.no_registrasi = prj.no_registrasi 
                AND EXTRACT(MONTH FROM prj.tanggal_registrasi::timestamp) = $2 AND prj.kd_instalasi = $3
            LEFT JOIN erm.pasien_rawat_inap pri ON ds.no_registrasi = pri.no_registrasi 
                AND EXTRACT(MONTH FROM pri.tanggal_registrasi::timestamp) = $2 AND pri.kd_instalasi = $3
            LEFT JOIN erm.pasien_igd pig ON ds.no_registrasi = pig.no_registrasi 
                AND EXTRACT(MONTH FROM pig.tanggal_registrasi::timestamp) = $2 AND pig.kd_instalasi = $3
            LEFT JOIN erm.pasien_poli_eksekutif ppe ON ds.no_registrasi = ppe.no_registrasi 
                AND EXTRACT(MONTH FROM ppe.tanggal_registrasi::timestamp) = $2 AND ppe.kd_instalasi = $3
            LEFT JOIN erm.pasien_hemodialisa ph ON ds.no_registrasi = ph.no_registrasi 
                AND EXTRACT(MONTH FROM ph.tanggal_registrasi::timestamp) = $2 AND ph.kd_instalasi = $3
            LEFT JOIN erm.pasien_radioterapi pr ON ds.no_registrasi = pr.no_registrasi 
                AND EXTRACT(MONTH FROM pr.tanggal_registrasi::timestamp) = $2 AND pr.kd_instalasi = $3
            LEFT JOIN erm.pasien_kemoterapi pk ON ds.no_registrasi = pk.no_registrasi 
                AND EXTRACT(MONTH FROM pk.tanggal_registrasi::timestamp) = $2 AND pk.kd_instalasi = $3
            WHERE ds.kd_icd_10 = ANY($1)
        ),
        age_categories AS (
            SELECT 
                kd_icd_10,
                CASE 
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) < 1 THEN
                        CASE 
                            WHEN EXTRACT(DAY FROM AGE(tanggal_lahir)) <= 7 THEN '0-7Hr'
                            WHEN EXTRACT(DAY FROM AGE(tanggal_lahir)) <= 28 THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN EXTRACT(YEAR FROM AGE(tanggal_lahir)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur,
                jenis_kelamin,
                COUNT(*) as jumlah
            FROM pasien_combined
            WHERE tanggal_lahir IS NOT NULL AND jenis_kelamin IS NOT NULL
            GROUP BY kd_icd_10, kategori_umur, jenis_kelamin
        )
        SELECT 
            ac.kd_icd_10,
            icd.nama_penyakit,
            json_object_agg(
                ac.kategori_umur,
                json_build_object(
                    'L', SUM(CASE WHEN ac.jenis_kelamin = 'L' THEN ac.jumlah ELSE 0 END),
                    'P', SUM(CASE WHEN ac.jenis_kelamin = 'P' THEN ac.jumlah ELSE 0 END)
                )
            ) as golongan_umur,
            SUM(ac.jumlah) as total
        FROM age_categories ac
        LEFT JOIN icd10 icd ON ac.kd_icd_10 = icd.kode
        GROUP BY ac.kd_icd_10, icd.nama_penyakit
        ORDER BY ac.kd_icd_10
    `

	rows, err := s.db.Query(query,
		pq.Array(filter.KdICD10),
		filter.Bulan,
		filter.KdInstalasi,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []LaporanKemenkes
	for rows.Next() {
		var laporan LaporanKemenkes
		var golonganUmurJSON []byte

		err := rows.Scan(
			&laporan.KdICD10,
			&laporan.JenisPenyakit,
			&golonganUmurJSON,
			&laporan.Total,
		)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(golonganUmurJSON, &laporan.GolonganUmur)
		if err != nil {
			return nil, err
		}

		result = append(result, laporan)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
