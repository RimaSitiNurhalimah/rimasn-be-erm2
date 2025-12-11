package laporanranapsirs

import (
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type LaporanRanapSirsService struct {
	db *gorm.DB
}

func NewLaporanRanapSirsService(db *gorm.DB) *LaporanRanapSirsService {
	return &LaporanRanapSirsService{
		db: db,
	}
}

func (s *LaporanRanapSirsService) GenerateLaporanRL32(filter RequestFilter, page, limit int) (*LaporanRanapSirsRL32Response, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Hitung pasien awal bulan (sisa dari bulan sebelumnya)
	pasienAwalBulanData, err := s.getPasienAwalBulanData(filter.Bulan, filter.Tahun)
	if err != nil {
		fmt.Printf("Warning: Gagal mendapatkan data pasien awal bulan: %v\n", err)
		pasienAwalBulanData = make(map[string]int)
	}

	// Ambil data laporan ranap SIRS menggunakan query yang diberikan
	sirsData, err := s.getLaporanRanapSirsData(filter.Bulan, filter.Tahun)
	if err != nil {
		return nil, err
	}

	// Konversi data SIRS ke format response yang diharapkan
	allData := s.convertSirsDataToJenisPelayananRanapData(sirsData, pasienAwalBulanData)

	// Hitung total row
	totalRow := len(allData)

	// Hitung offset untuk pagination
	offset := (page - 1) * limit

	// Ambil data sesuai pagination
	var paginatedData []JenisPelayananRanapData
	if offset < len(allData) {
		end := offset + limit
		if end > len(allData) {
			end = len(allData)
		}
		paginatedData = allData[offset:end]
	} else {
		paginatedData = []JenisPelayananRanapData{}
	}

	// Update nomor urut untuk data yang dipaginasi
	for i := range paginatedData {
		paginatedData[i].No = offset + i + 1
	}

	laporan := &LaporanRanapSirsRL32Response{
		BulanTahun: fmt.Sprintf("%d-%02d", filter.Tahun, filter.Bulan),
		Data:       paginatedData,
		TotalRow:   totalRow,
	}

	// Hitung pasien akhir bulan untuk setiap jenis pelayanan
	s.calculatePasienAkhirBulan(laporan)

	// Validasi aturan 14 dan 15
	if err := s.validateLaporanRules(laporan); err != nil {
		return nil, fmt.Errorf("validasi laporan gagal: %v", err)
	}

	return laporan, nil
}

// getPasienRawatInapData mengambil data pasien rawat inap berdasarkan bulan dan tahun
func (s *LaporanRanapSirsService) getPasienRawatInapData(bulan, tahun int) ([]PasienRawatInapData, error) {
	var data []PasienRawatInapData

	// Gunakan tanggal_registrasi sebagai filter utama
	bulanStr := fmt.Sprintf("%02d", bulan)
	tahunStr := fmt.Sprintf("%04d", tahun)

	// Pattern untuk bulan dan tahun di berbagai posisi untuk tanggal_registrasi
	pattern1 := fmt.Sprintf("%s-%s-%s", "%", bulanStr, tahunStr) // DD-MM-YYYY
	pattern2 := fmt.Sprintf("%s/%s/%s", "%", bulanStr, tahunStr) // DD/MM/YYYY
	pattern3 := fmt.Sprintf("%s-%s%s", tahunStr, bulanStr, "%")  // YYYY-MM-DD
	pattern4 := fmt.Sprintf("%s/%s%s", tahunStr, bulanStr, "%")  // YYYY/MM/DD

	err := s.db.Table("erm.pasien_rawat_inap").
		Select("no_registrasi, jenis_kelamin, tanggal_registrasi, tanggal_pulang, tanggal_meninggal, status_pulang, status_layanan, selesai_dengan, unit_layanan, nama_instalasi, kelas, kategori_kamar, created_at, updated_at").
		Where("(tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ?) AND status_kedatangan = true",
			pattern1, pattern2, pattern3, pattern4).
		Find(&data).Error

	return data, err
}

// getLaporanRanapSirsData mengambil data laporan ranap SIRS berdasarkan query yang diberikan
func (s *LaporanRanapSirsService) getLaporanRanapSirsData(bulan, tahun int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	// Format bulan dan tahun untuk query
	bulanStr := fmt.Sprintf("%02d", bulan)
	tahunStr := fmt.Sprintf("%04d", tahun)
	likeFilter := fmt.Sprintf("%s-%s-%s", "%", bulanStr, tahunStr)

	// Hitung tanggal awal dan akhir bulan periode
	tanggalAwalBulan := fmt.Sprintf("%s-%s-01", tahunStr, bulanStr)
	tanggalAkhirBulan := fmt.Sprintf("%s-%s-31", tahunStr, bulanStr)
	if bulan == 2 {
		if tahun%4 == 0 && (tahun%100 != 0 || tahun%400 == 0) {
			tanggalAkhirBulan = fmt.Sprintf("%s-02-29", tahunStr)
		} else {
			tanggalAkhirBulan = fmt.Sprintf("%s-02-28", tahunStr)
		}
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		tanggalAkhirBulan = fmt.Sprintf("%s-%s-30", tahunStr, bulanStr)
	}

	// Hitung bulan sebelumnya untuk mengambil pasien yang masih dirawat
	bulanSebelumnya := bulan - 1
	tahunSebelumnya := tahun
	if bulanSebelumnya == 0 {
		bulanSebelumnya = 12
		tahunSebelumnya = tahun - 1
	}
	bulanSebelumnyaStr := fmt.Sprintf("%02d", bulanSebelumnya)
	tahunSebelumnyaStr := fmt.Sprintf("%04d", tahunSebelumnya)
	likeFilterSebelumnya := fmt.Sprintf("%s-%s-%s", "%", bulanSebelumnyaStr, tahunSebelumnyaStr)

	query := `
		SELECT
			prj.unit_layanan,
			SUM(
				CASE 
					WHEN prj.tanggal_registrasi like ?
					THEN 1 
					ELSE 0
				END
			) AS pasien_masuk,
			SUM(
				CASE 
					WHEN prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND (prj.tanggal_meninggal IS NULL OR prj.tanggal_meninggal = '') 
					THEN 1 ELSE 0
				END
			) AS pasien_keluar_hidup,
			SUM(
				CASE 
					WHEN upper(prj.jenis_kelamin) LIKE '%LAKI%'
						 AND prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND prj.tanggal_meninggal IS NOT NULL 
						 AND prj.tanggal_meninggal <> '' 
						 AND (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) < 2
					THEN 1 ELSE 0
				END
			) AS pasien_laki_laki_keluar_mati_kurang_dari_2_hari,
			SUM(
				CASE 
					WHEN upper(prj.jenis_kelamin) LIKE '%LAKI%'
						 AND prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND prj.tanggal_meninggal IS NOT NULL 
						 AND prj.tanggal_meninggal <> '' 
						 AND (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) >= 2
					THEN 1 ELSE 0
				END
			) AS pasien_laki_laki_keluar_mati_kurang_lebih_dari_2_hari,
			SUM(
				CASE 
					WHEN upper(prj.jenis_kelamin) LIKE '%PUAN%'
						 AND prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND prj.tanggal_meninggal IS NOT NULL 
						 AND prj.tanggal_meninggal <> '' 
						 AND (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) < 2
					THEN 1 ELSE 0
				END
			) AS pasien_perempuan_keluar_mati_kurang_dari_2_hari,
			SUM(
				CASE 
					WHEN upper(prj.jenis_kelamin) LIKE '%PUAN%'
						 AND prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND prj.tanggal_meninggal IS NOT NULL 
						 AND prj.tanggal_meninggal <> '' 
						 AND (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) >= 2
					THEN 1 ELSE 0
				END
			) AS pasien_perempuan_keluar_mati_kurang_lebih_dari_2_hari,
			SUM(
				CASE 
					WHEN (prj.jenis_kelamin IS NULL OR prj.jenis_kelamin = '')
						 AND prj.tanggal_pulang IS NOT NULL 
						 AND prj.tanggal_pulang <> '' 
						 AND prj.tanggal_meninggal IS NOT NULL 
						 AND prj.tanggal_meninggal <> '' 
						 AND (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) >= 2
					THEN 1 ELSE 0
				END
			) AS pasien_tanpa_kelamin_keluar_mati_kurang_lebih_dari_2_hari,
			SUM(
				CASE 
					WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar not in (0,77,103,108,81,76,66,67)
						 AND prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
					THEN GREATEST(0, 
						LEAST(
							TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS jumlah_lama_dirawat,
			SUM(
				CASE 
					WHEN (upper(prj.kamar) like '%VVIP%')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_vvip,
			SUM(
				CASE 
					WHEN (upper(prj.kamar) like 'VIP')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_vip,
			SUM(
				CASE 
					WHEN (prj.kamar like 'I' or prj.kamar like 'kelas 1' or prj.kamar like 'bad 1')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_1,
			SUM(
				CASE 
					WHEN (prj.kamar like 'II' or prj.kamar like 'kelas 2' or prj.kamar like 'II A')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_2,
			SUM(
				CASE 
					WHEN (prj.kamar like 'III' or prj.kamar like 'Kelas 3')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_3,
			SUM(
				CASE 
					WHEN (prj.kamar like 'Khusus')
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS kelas_khusus,
			SUM(
				CASE 
					WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar not in (0,77,103,108,81,76,66,67)
					THEN GREATEST(0, 
						LEAST(
							COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE(?, 'YYYY-MM-DD')),
							TO_DATE(?, 'YYYY-MM-DD')
						) - 
						GREATEST(
							TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
							TO_DATE(?, 'YYYY-MM-DD')
						) + 1
					)
					ELSE 0
				END
			) AS jumlah_hari_perawatan_total
		FROM erm.pasien_rawat_inap prj
		WHERE prj.status_layanan <> 'batal'
		AND prj.status_kedatangan = true
		AND (
			-- Pasien yang registrasi di bulan periode
			prj.tanggal_registrasi like ?
			OR
			-- Pasien yang registrasi di bulan sebelumnya dan:
			-- 1. Belum pulang (masih dirawat), ATAU
			-- 2. Pulang di bulan periode - BUKAN yang sudah pulang di bulan sebelumnya
			(prj.tanggal_registrasi like ? 
			 AND (
				 -- Belum pulang sama sekali
				 (prj.tanggal_pulang IS NULL OR prj.tanggal_pulang = '')
				 OR
				 -- Sudah pulang tapi di bulan periode - bukan di bulan sebelumnya
				 (prj.tanggal_pulang IS NOT NULL 
				  AND prj.tanggal_pulang <> ''
				  AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') >= TO_DATE(?, 'YYYY-MM-DD')
				  AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') <= TO_DATE(?, 'YYYY-MM-DD'))
			 ))
		)
		GROUP BY prj.unit_layanan
		ORDER BY prj.unit_layanan
	`

	rows, err := s.db.Raw(query,
		// Parameter untuk pasien_masuk
		likeFilter,
		// Parameter untuk jumlah_lama_dirawat (tanggal_akhir_bulan, tanggal_awal_bulan)
		tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_vvip
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_vip
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_1
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_2
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_3
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk kelas_khusus
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk jumlah_hari_perawatan_total
		tanggalAkhirBulan, tanggalAkhirBulan, tanggalAwalBulan,
		// Parameter untuk WHERE clause (likeFilter, likeFilterSebelumnya, tanggalAwalBulan, tanggalAkhirBulan)
		likeFilter, likeFilterSebelumnya, tanggalAwalBulan, tanggalAkhirBulan).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Ambil nama kolom
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// Scan setiap baris
	for rows.Next() {
		// Buat slice untuk nilai
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		// Scan baris
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		// Buat map untuk baris ini
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	return results, nil
}

// getPasienAwalBulanData menghitung pasien awal bulan (sisa dari bulan sebelumnya)
func (s *LaporanRanapSirsService) getPasienAwalBulanData(bulan, tahun int) (map[string]int, error) {
	// Hitung bulan dan tahun sebelumnya
	bulanSebelumnya := bulan - 1
	tahunSebelumnya := tahun

	if bulanSebelumnya == 0 {
		bulanSebelumnya = 12
		tahunSebelumnya = tahun - 1
	}

	// Format untuk query bulan sebelumnya
	bulanSebelumnyaStr := fmt.Sprintf("%02d", bulanSebelumnya)
	tahunSebelumnyaStr := fmt.Sprintf("%04d", tahunSebelumnya)

	// Format untuk query bulan saat ini
	bulanSaatIniStr := fmt.Sprintf("%02d", bulan)
	tahunSaatIniStr := fmt.Sprintf("%04d", tahun)

	// Hitung tanggal awal dan akhir bulan periode
	tanggalAwalBulan := fmt.Sprintf("%s-%s-01", tahunSaatIniStr, bulanSaatIniStr)
	tanggalAkhirBulan := fmt.Sprintf("%s-%s-31", tahunSaatIniStr, bulanSaatIniStr)
	if bulan == 2 {
		if tahun%4 == 0 && (tahun%100 != 0 || tahun%400 == 0) {
			tanggalAkhirBulan = fmt.Sprintf("%s-02-29", tahunSaatIniStr)
		} else {
			tanggalAkhirBulan = fmt.Sprintf("%s-02-28", tahunSaatIniStr)
		}
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		tanggalAkhirBulan = fmt.Sprintf("%s-%s-30", tahunSaatIniStr, bulanSaatIniStr)
	}

	query := `
		SELECT 
			prj.unit_layanan,
			COUNT(*) as pasien_awal_bulan
		FROM erm.pasien_rawat_inap prj
		WHERE prj.status_layanan <> 'batal'
		AND prj.status_kedatangan = true
		AND prj.tanggal_registrasi LIKE ?
		AND (
			-- Pasien yang registrasi di bulan sebelumnya dan belum pulang sama sekali
			(prj.tanggal_pulang IS NULL OR prj.tanggal_pulang = '')
			OR
			-- Pasien yang registrasi di bulan sebelumnya dan pulang di bulan periode (bukan di bulan sebelumnya)
			(prj.tanggal_pulang IS NOT NULL 
			 AND prj.tanggal_pulang <> ''
			 AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') >= TO_DATE(?, 'YYYY-MM-DD')
			 AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') <= TO_DATE(?, 'YYYY-MM-DD'))
		)
		GROUP BY prj.unit_layanan
		ORDER BY prj.unit_layanan
	`

	// Pattern untuk bulan sebelumnya
	likeFilterSebelumnya := fmt.Sprintf("%s-%s-%s", "%", bulanSebelumnyaStr, tahunSebelumnyaStr)

	rows, err := s.db.Raw(query, likeFilterSebelumnya, tanggalAwalBulan, tanggalAkhirBulan).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pasienAwalBulanMap := make(map[string]int)

	for rows.Next() {
		var unitLayanan string
		var pasienAwalBulan int

		err := rows.Scan(&unitLayanan, &pasienAwalBulan)
		if err != nil {
			return nil, err
		}

		pasienAwalBulanMap[unitLayanan] = pasienAwalBulan
	}

	return pasienAwalBulanMap, nil
}

// convertToInt helper function untuk konversi interface{} ke int
func convertToInt(value interface{}) int {
	switch v := value.(type) {
	case int64:
		return int(v)
	case int:
		return v
	case float64:
		return int(v)
	case float32:
		return int(v)
	case string:
		// Coba konversi string ke int
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
		return 0
	default:
		fmt.Printf("Debug: Unknown type %T for value %v\n", v, v)
		return 0
	}
}

// convertSirsDataToJenisPelayananRanapData mengkonversi data SIRS ke format JenisPelayananRanapData
func (s *LaporanRanapSirsService) convertSirsDataToJenisPelayananRanapData(sirsData []map[string]interface{}, pasienAwalBulanData map[string]int) []JenisPelayananRanapData {
	var data []JenisPelayananRanapData

	for i, item := range sirsData {
		// Debug: Log data mentah
		fmt.Printf("Debug: Item %d: %+v\n", i, item)

		// Konversi data dari map ke struct
		jenisPelayanan := ""
		if val, ok := item["unit_layanan"].(string); ok {
			jenisPelayanan = val
		}

		pasienMasuk := convertToInt(item["pasien_masuk"])
		pasienKeluarHidup := convertToInt(item["pasien_keluar_hidup"])
		pasienLakiLakiKurang2Hari := convertToInt(item["pasien_laki_laki_keluar_mati_kurang_dari_2_hari"])
		pasienLakiLakiLebih2Hari := convertToInt(item["pasien_laki_laki_keluar_mati_kurang_lebih_dari_2_hari"])
		pasienPerempuanKurang2Hari := convertToInt(item["pasien_perempuan_keluar_mati_kurang_dari_2_hari"])
		pasienPerempuanLebih2Hari := convertToInt(item["pasien_perempuan_keluar_mati_kurang_lebih_dari_2_hari"])
		jumlahLamaDirawat := convertToInt(item["jumlah_lama_dirawat"])
		jumlahHariPerawatanTotal := convertToInt(item["jumlah_hari_perawatan_total"])
		kelasVvip := convertToInt(item["kelas_vvip"])
		kelasVip := convertToInt(item["kelas_vip"])
		kelas1 := convertToInt(item["kelas_1"])
		kelas2 := convertToInt(item["kelas_2"])
		kelas3 := convertToInt(item["kelas_3"])
		kelasKhusus := convertToInt(item["kelas_khusus"])

		// Ambil data pasien awal bulan untuk unit layanan ini
		pasienAwalBulan := 0
		if val, exists := pasienAwalBulanData[jenisPelayanan]; exists {
			pasienAwalBulan = val
		}

		// Hitung total hari perawatan dari rincian kelas
		totalHariPerawatan := kelasVvip + kelasVip + kelas1 + kelas2 + kelas3 + kelasKhusus

		// Buat data JenisPelayananRanapData
		jenisPelayananData := JenisPelayananRanapData{
			No:                i + 1, // Mulai dari 1
			JenisPelayanan:    jenisPelayanan,
			PasienAwalBulan:   pasienAwalBulan,
			PasienMasuk:       pasienMasuk,
			PasienKeluarHidup: pasienKeluarHidup,
			PasienLakiLakiKeluarMati: PasienKeluarMatiData{
				Kurang48Jam: pasienLakiLakiKurang2Hari,
				Lebih48Jam:  pasienLakiLakiLebih2Hari,
				Total:       pasienLakiLakiKurang2Hari + pasienLakiLakiLebih2Hari,
			},
			PasienPerempuanKeluarMati: PasienKeluarMatiData{
				Kurang48Jam: pasienPerempuanKurang2Hari,
				Lebih48Jam:  pasienPerempuanLebih2Hari,
				Total:       pasienPerempuanKurang2Hari + pasienPerempuanLebih2Hari,
			},
			JumlahLamaDirawat:   jumlahLamaDirawat,
			JumlahHariPerawatan: jumlahHariPerawatanTotal, // Gunakan total dari query, bukan dari rincian
			RincianHariPerawatan: RincianHariPerawatanData{
				VVIP:        kelasVvip,
				VIP:         kelasVip,
				KelasI:      kelas1,
				KelasII:     kelas2,
				KelasIII:    kelas3,
				KelasKhusus: kelasKhusus,
				Total:       totalHariPerawatan,
			},
		}

		data = append(data, jenisPelayananData)
	}

	// Tambahkan baris TOTAL di akhir
	totalData := JenisPelayananRanapData{
		No:             99,
		JenisPelayanan: "TOTAL",
	}

	// Hitung total untuk semua data
	for _, item := range data {
		totalData.PasienMasuk += item.PasienMasuk
		totalData.PasienKeluarHidup += item.PasienKeluarHidup
		totalData.PasienLakiLakiKeluarMati.Kurang48Jam += item.PasienLakiLakiKeluarMati.Kurang48Jam
		totalData.PasienLakiLakiKeluarMati.Lebih48Jam += item.PasienLakiLakiKeluarMati.Lebih48Jam
		totalData.PasienLakiLakiKeluarMati.Total += item.PasienLakiLakiKeluarMati.Total
		totalData.PasienPerempuanKeluarMati.Kurang48Jam += item.PasienPerempuanKeluarMati.Kurang48Jam
		totalData.PasienPerempuanKeluarMati.Lebih48Jam += item.PasienPerempuanKeluarMati.Lebih48Jam
		totalData.PasienPerempuanKeluarMati.Total += item.PasienPerempuanKeluarMati.Total
		totalData.JumlahLamaDirawat += item.JumlahLamaDirawat
		totalData.RincianHariPerawatan.VVIP += item.RincianHariPerawatan.VVIP
		totalData.RincianHariPerawatan.VIP += item.RincianHariPerawatan.VIP
		totalData.RincianHariPerawatan.KelasI += item.RincianHariPerawatan.KelasI
		totalData.RincianHariPerawatan.KelasII += item.RincianHariPerawatan.KelasII
		totalData.RincianHariPerawatan.KelasIII += item.RincianHariPerawatan.KelasIII
		totalData.RincianHariPerawatan.KelasKhusus += item.RincianHariPerawatan.KelasKhusus
		totalData.RincianHariPerawatan.Total += item.RincianHariPerawatan.Total
	}

	data = append(data, totalData)

	return data
}

// getUnitLayananData mengambil data unit layanan yang unik berdasarkan bulan dan tahun
func (s *LaporanRanapSirsService) getUnitLayananData(bulan, tahun int) ([]string, error) {
	var unitLayanan []string

	// Gunakan tanggal_registrasi sebagai filter utama
	bulanStr := fmt.Sprintf("%02d", bulan)
	tahunStr := fmt.Sprintf("%04d", tahun)

	// Pattern untuk bulan dan tahun di berbagai posisi untuk tanggal_registrasi
	pattern1 := fmt.Sprintf("%s-%s-%s", "%", bulanStr, tahunStr) // DD-MM-YYYY
	pattern2 := fmt.Sprintf("%s/%s/%s", "%", bulanStr, tahunStr) // DD/MM/YYYY
	pattern3 := fmt.Sprintf("%s-%s%s", tahunStr, bulanStr, "%")  // YYYY-MM-DD
	pattern4 := fmt.Sprintf("%s/%s%s", tahunStr, bulanStr, "%")  // YYYY/MM/DD

	err := s.db.Table("erm.pasien_rawat_inap").
		Select("DISTINCT unit_layanan").
		Where("(tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ?) AND unit_layanan IS NOT NULL AND unit_layanan != '' AND status_kedatangan = true",
			pattern1, pattern2, pattern3, pattern4).
		Pluck("unit_layanan", &unitLayanan).Error

	return unitLayanan, err
}

// initializeJenisPelayananRanapDataFromUnitLayanan inisialisasi data berdasarkan unit layanan yang ada
func (s *LaporanRanapSirsService) initializeJenisPelayananRanapDataFromUnitLayanan(unitLayananData []string) []JenisPelayananRanapData {
	var data []JenisPelayananRanapData

	// Tambahkan data untuk setiap unit layanan
	for i, unitLayanan := range unitLayananData {
		data = append(data, JenisPelayananRanapData{
			No:             21 + i, // Mulai dari 21
			JenisPelayanan: unitLayanan,
		})
	}

	// Tambahkan baris TOTAL di akhir
	data = append(data, JenisPelayananRanapData{
		No:             99,
		JenisPelayanan: "TOTAL",
	})

	return data
}

// getUnitLayananIndex mendapatkan index unit layanan dalam data laporan
func (s *LaporanRanapSirsService) getUnitLayananIndex(data []JenisPelayananRanapData, unitLayanan string) int {
	for i, item := range data {
		if item.JenisPelayanan == unitLayanan {
			return i
		}
	}
	return -1
}

// updateLaporanData update data laporan berdasarkan pasien
func (s *LaporanRanapSirsService) updateLaporanData(laporan *LaporanRanapSirsRL32Response, index int, pasien PasienRawatInapData, lamaDirawat int, hariPerawatan RincianHariPerawatanData) {
	if index < 0 || index >= len(laporan.Data) {
		return
	}

	// Pasien masuk - hanya hitung jika pasien baru masuk di bulan ini
	laporan.Data[index].PasienMasuk++

	// Jumlah lama dirawat - hanya untuk pasien yang masuk di bulan ini
	laporan.Data[index].JumlahLamaDirawat += lamaDirawat

	// Jumlah hari perawatan - hanya untuk pasien yang masuk di bulan ini
	laporan.Data[index].JumlahHariPerawatan += hariPerawatan.Total

	// Rincian hari perawatan per kelas - hanya untuk pasien yang masuk di bulan ini
	laporan.Data[index].RincianHariPerawatan.VVIP += hariPerawatan.VVIP
	laporan.Data[index].RincianHariPerawatan.VIP += hariPerawatan.VIP
	laporan.Data[index].RincianHariPerawatan.KelasI += hariPerawatan.KelasI
	laporan.Data[index].RincianHariPerawatan.KelasII += hariPerawatan.KelasII
	laporan.Data[index].RincianHariPerawatan.KelasIII += hariPerawatan.KelasIII
	laporan.Data[index].RincianHariPerawatan.KelasKhusus += hariPerawatan.KelasKhusus
	laporan.Data[index].RincianHariPerawatan.Total += hariPerawatan.Total

	// Status pulang - hanya hitung jika pasien sudah pulang
	if pasien.TanggalPulang != "" || pasien.TanggalMeninggal != "" {
		// Cek apakah pasien meninggal
		if pasien.TanggalMeninggal != "" {
			// Cek lama dirawat sebelum meninggal
			if lamaDirawat < 2 { // Kurang dari 48 jam
				if pasien.JenisKelamin == "L" {
					laporan.Data[index].PasienLakiLakiKeluarMati.Kurang48Jam++
				} else {
					laporan.Data[index].PasienPerempuanKeluarMati.Kurang48Jam++
				}
			} else { // 48 jam atau lebih
				if pasien.JenisKelamin == "L" {
					laporan.Data[index].PasienLakiLakiKeluarMati.Lebih48Jam++
				} else {
					laporan.Data[index].PasienPerempuanKeluarMati.Lebih48Jam++
				}
			}
		} else {
			// Pasien keluar hidup
			laporan.Data[index].PasienKeluarHidup++
		}
	}
}

// calculatePasienAkhirBulan menghitung pasien akhir bulan
func (s *LaporanRanapSirsService) calculatePasienAkhirBulan(laporan *LaporanRanapSirsRL32Response) {
	for i := range laporan.Data {
		if laporan.Data[i].No == 99 {
			continue // Skip baris TOTAL
		}

		// Formula sesuai Poin 13: {Pasien awal bulan + pasien masuk + pasien pindahan} - {pasien keluar hidup + pasien keluar mati (<48 jam + ≥ 48 jam) + pasien dipindahkan}
		totalKeluarMati := laporan.Data[i].PasienLakiLakiKeluarMati.Total + laporan.Data[i].PasienPerempuanKeluarMati.Total
		laporan.Data[i].PasienAkhirBulan = laporan.Data[i].PasienAwalBulan + laporan.Data[i].PasienMasuk + laporan.Data[i].PasienPindahan -
			laporan.Data[i].PasienKeluarHidup - totalKeluarMati - laporan.Data[i].Dipindahkan

		// Update total untuk pasien keluar mati
		laporan.Data[i].PasienLakiLakiKeluarMati.Total = laporan.Data[i].PasienLakiLakiKeluarMati.Kurang48Jam + laporan.Data[i].PasienLakiLakiKeluarMati.Lebih48Jam
		laporan.Data[i].PasienPerempuanKeluarMati.Total = laporan.Data[i].PasienPerempuanKeluarMati.Kurang48Jam + laporan.Data[i].PasienPerempuanKeluarMati.Lebih48Jam
	}
}

// calculateTotal menghitung total untuk baris TOTAL (no: 99)
func (s *LaporanRanapSirsService) calculateTotal(laporan *LaporanRanapSirsRL32Response) {
	// Cari index baris TOTAL (no: 99)
	totalIndex := -1
	for i, data := range laporan.Data {
		if data.No == 99 {
			totalIndex = i
			break
		}
	}

	if totalIndex == -1 {
		return // Baris TOTAL tidak ditemukan
	}

	// Reset total
	laporan.Data[totalIndex] = JenisPelayananRanapData{
		No:             99,
		JenisPelayanan: "TOTAL",
	}

	// Hitung total dari semua baris kecuali TOTAL
	for _, data := range laporan.Data {
		if data.No == 99 {
			continue // Skip baris TOTAL
		}

		laporan.Data[totalIndex].PasienAwalBulan += data.PasienAwalBulan
		laporan.Data[totalIndex].PasienMasuk += data.PasienMasuk
		laporan.Data[totalIndex].PasienKeluarHidup += data.PasienKeluarHidup
		laporan.Data[totalIndex].PasienLakiLakiKeluarMati.Kurang48Jam += data.PasienLakiLakiKeluarMati.Kurang48Jam
		laporan.Data[totalIndex].PasienLakiLakiKeluarMati.Lebih48Jam += data.PasienLakiLakiKeluarMati.Lebih48Jam
		laporan.Data[totalIndex].PasienPerempuanKeluarMati.Kurang48Jam += data.PasienPerempuanKeluarMati.Kurang48Jam
		laporan.Data[totalIndex].PasienPerempuanKeluarMati.Lebih48Jam += data.PasienPerempuanKeluarMati.Lebih48Jam
		laporan.Data[totalIndex].JumlahLamaDirawat += data.JumlahLamaDirawat
		laporan.Data[totalIndex].PasienAkhirBulan += data.PasienAkhirBulan
		laporan.Data[totalIndex].JumlahHariPerawatan += data.JumlahHariPerawatan
		laporan.Data[totalIndex].RincianHariPerawatan.VVIP += data.RincianHariPerawatan.VVIP
		laporan.Data[totalIndex].RincianHariPerawatan.VIP += data.RincianHariPerawatan.VIP
		laporan.Data[totalIndex].RincianHariPerawatan.KelasI += data.RincianHariPerawatan.KelasI
		laporan.Data[totalIndex].RincianHariPerawatan.KelasII += data.RincianHariPerawatan.KelasII
		laporan.Data[totalIndex].RincianHariPerawatan.KelasIII += data.RincianHariPerawatan.KelasIII
		laporan.Data[totalIndex].RincianHariPerawatan.KelasKhusus += data.RincianHariPerawatan.KelasKhusus
		laporan.Data[totalIndex].RincianHariPerawatan.Total += data.RincianHariPerawatan.Total
	}

	// Hitung total untuk pasien keluar mati
	laporan.Data[totalIndex].PasienLakiLakiKeluarMati.Total = laporan.Data[totalIndex].PasienLakiLakiKeluarMati.Kurang48Jam + laporan.Data[totalIndex].PasienLakiLakiKeluarMati.Lebih48Jam
	laporan.Data[totalIndex].PasienPerempuanKeluarMati.Total = laporan.Data[totalIndex].PasienPerempuanKeluarMati.Kurang48Jam + laporan.Data[totalIndex].PasienPerempuanKeluarMati.Lebih48Jam
}

// validateLaporanRules memvalidasi aturan 14 dan 15 untuk laporan
func (s *LaporanRanapSirsService) validateLaporanRules(laporan *LaporanRanapSirsRL32Response) error {
	var errors []string

	for _, data := range laporan.Data {
		if data.No == 99 { // Skip baris TOTAL
			continue
		}

		// Aturan 14: Jumlah lama dirawat >= jumlah pasien yang sudah keluar (hidup + mati)
		// JumlahLamaDirawat hanya menghitung pasien yang sudah pulang dengan kd_kamar valid
		// Jadi kita bandingkan dengan pasien yang sudah keluar
		totalPasienKeluar := data.PasienKeluarHidup + data.PasienLakiLakiKeluarMati.Total + data.PasienPerempuanKeluarMati.Total
		if totalPasienKeluar > 0 && data.JumlahLamaDirawat < totalPasienKeluar {
			errors = append(errors, fmt.Sprintf("Aturan 14: %s - Jumlah lama dirawat (%d) kurang dari total pasien yang keluar (%d)",
				data.JenisPelayanan, data.JumlahLamaDirawat, totalPasienKeluar))
		}

		// Aturan 15: Jumlah hari perawatan = (VVIP + VIP + I + II + III + Kelas Khusus) dan >= jumlah lama dirawat
		totalHariPerawatan := data.RincianHariPerawatan.VVIP + data.RincianHariPerawatan.VIP +
			data.RincianHariPerawatan.KelasI + data.RincianHariPerawatan.KelasII +
			data.RincianHariPerawatan.KelasIII + data.RincianHariPerawatan.KelasKhusus

		// Cek apakah jumlah hari perawatan sama dengan total rincian
		if data.JumlahHariPerawatan != totalHariPerawatan {
			errors = append(errors, fmt.Sprintf("Aturan 15a: %s - Jumlah hari perawatan (%d) tidak sama dengan total rincian (%d)",
				data.JenisPelayanan, data.JumlahHariPerawatan, totalHariPerawatan))
		}

		// Cek apakah jumlah hari perawatan >= jumlah lama dirawat
		if data.JumlahHariPerawatan < data.JumlahLamaDirawat {
			errors = append(errors, fmt.Sprintf("Aturan 15b: %s - Jumlah hari perawatan (%d) kurang dari jumlah lama dirawat (%d)",
				data.JenisPelayanan, data.JumlahHariPerawatan, data.JumlahLamaDirawat))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("validasi gagal:\n%s", strings.Join(errors, "\n"))
	}

	return nil
}
