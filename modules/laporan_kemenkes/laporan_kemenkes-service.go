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
	// Validasi input
	if len(filter.KdICD10) == 0 {
		log.Print("Error: array Kode ICD10 tidak boleh kosong")
		return nil, fmt.Errorf("kode ICD10 tidak boleh kosong")
	}

	log.Printf("Parameter Filter - Kode ICD10: %v, Bulan: %s, Kode Instalasi: %d",
		filter.KdICD10, filter.Bulan, filter.KdInstalasi)

	query := `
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
                COALESCE(prj.tanggal_lahir::timestamp, pri.tanggal_lahir::timestamp, pig.tanggal_lahir::timestamp, 
                         ppe.tanggal_lahir::timestamp, ph.tanggal_lahir::timestamp, pr.tanggal_lahir::timestamp, 
                         pk.tanggal_lahir::timestamp) as tanggal_lahir,
                COALESCE(prj.jenis_kelamin, pri.jenis_kelamin, pig.jenis_kelamin,
                         ppe.jenis_kelamin, ph.jenis_kelamin, pr.jenis_kelamin, pk.jenis_kelamin) as jenis_kelamin
            FROM diagnosa_base d
            LEFT JOIN erm.pasien_rawat_jalan prj ON d.no_registrasi = prj.no_registrasi 
                AND EXTRACT(MONTH FROM prj.tanggal_registrasi::timestamp)::text = $2 AND prj.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_rawat_inap pri ON d.no_registrasi = pri.no_registrasi 
                AND EXTRACT(MONTH FROM pri.tanggal_registrasi::timestamp)::text = $2 AND pri.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_igd pig ON d.no_registrasi = pig.no_registrasi 
                AND EXTRACT(MONTH FROM pig.tanggal_registrasi::timestamp)::text = $2 AND pig.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_poli_eksekutif ppe ON d.no_registrasi = ppe.no_registrasi 
                AND EXTRACT(MONTH FROM ppe.tanggal_registrasi::timestamp)::text = $2 AND ppe.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_hemodialisa ph ON d.no_registrasi = ph.no_registrasi 
                AND EXTRACT(MONTH FROM ph.tanggal_registrasi::timestamp)::text = $2 AND ph.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_radioterapi pr ON d.no_registrasi = pr.no_registrasi 
                AND EXTRACT(MONTH FROM pr.tanggal_registrasi::timestamp)::text = $2 AND pr.kd_instalasi::text = $3::text
            LEFT JOIN erm.pasien_kemoterapi pk ON d.no_registrasi = pk.no_registrasi 
                AND EXTRACT(MONTH FROM pk.tanggal_registrasi::timestamp)::text = $2 AND pk.kd_instalasi::text = $3::text
        ),
        age_categories AS (
            SELECT 
                kd_icd_10,
                CASE 
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) < 1 THEN
                        CASE 
                            WHEN EXTRACT(DAY FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) <= 7 THEN '0-7Hr'
                            WHEN EXTRACT(DAY FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) <= 28 THEN '8-28Hr'
                            ELSE '<1Th'
                        END
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 1 AND 4 THEN '1-4Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 5 AND 14 THEN '5-14Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 15 AND 19 THEN '15-19Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 20 AND 44 THEN '20-44Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 45 AND 54 THEN '45-54Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 55 AND 59 THEN '55-59Th'
                    WHEN EXTRACT(YEAR FROM AGE(CURRENT_TIMESTAMP, tanggal_lahir)) BETWEEN 60 AND 69 THEN '60-69Th'
                    ELSE '>70Th'
                END as kategori_umur,
                jenis_kelamin,
                COUNT(*) as jumlah
            FROM pasien_diagnosa
            WHERE tanggal_lahir IS NOT NULL 
            AND jenis_kelamin IS NOT NULL
            AND kd_icd_10 IS NOT NULL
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

	log.Printf("Menjalankan query dengan parameter: %v, %s, %d",
		pq.Array(filter.KdICD10), filter.Bulan, filter.KdInstalasi)

	rows, err := s.db.Query(query,
		pq.Array(filter.KdICD10),
		filter.Bulan,
		filter.KdInstalasi,
	)
	if err != nil {
		log.Printf("Terjadi kesalahan saat menjalankan query: %v", err)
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
			log.Printf("Terjadi kesalahan saat membaca baris data: %v", err)
			return nil, err
		}

		err = json.Unmarshal(golonganUmurJSON, &laporan.GolonganUmur)
		if err != nil {
			log.Printf("Terjadi kesalahan saat mengurai data JSON golongan umur: %v", err)
			return nil, err
		}

		result = append(result, laporan)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Terjadi kesalahan setelah membaca semua baris: %v", err)
		return nil, err
	}

	log.Printf("Query mengembalikan %d hasil", len(result))

	return result, nil
}
