package laporanranapsirs

import (
	"fmt"
	"strconv"
	"strings"
	"time"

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

// GenerateLaporanRL32 menghasilkan laporan RL 3.2
func (s *LaporanRanapSirsService) GenerateLaporanRL32(filter RequestFilter, page, limit int) (*LaporanRanapSirsRL32Response, error) {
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

	query := `
		SELECT
			prj.unit_layanan,
			COUNT(*) AS pasien_masuk,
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
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS jumlah_lama_dirawat,
			SUM(
				CASE 
					WHEN (upper(prj.kamar) like '%VVIP%')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_vvip,
			SUM(
				CASE 
					WHEN (upper(prj.kamar) like 'VIP')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_vip,
			SUM(
				CASE 
					WHEN (prj.kamar like 'I' or prj.kamar like 'kelas 1' or prj.kamar like 'bad 1')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_1,
			SUM(
				CASE 
					WHEN (prj.kamar like 'II' or prj.kamar like 'kelas 2' or prj.kamar like 'II A')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_2,
			SUM(
				CASE 
					WHEN (prj.kamar like 'III' or prj.kamar like 'Kelas 3')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_3,
			SUM(
				CASE 
					WHEN (prj.kamar like 'Khusus')
					THEN (
						CASE 
							WHEN prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
							THEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
							ELSE (CURRENT_DATE - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY') + 1)
						END
					)
					ELSE 0
				END
			) AS kelas_khusus
		FROM erm.pasien_rawat_inap prj
		WHERE prj.status_layanan <> 'batal'
		AND prj.status_kedatangan = true
		AND prj.tanggal_registrasi like ?
		GROUP BY prj.unit_layanan
		ORDER BY prj.unit_layanan
	`

	rows, err := s.db.Raw(query, likeFilter).Rows()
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

	// Format untuk query bulan saat ini (untuk mencari yang belum pulang)
	bulanSaatIniStr := fmt.Sprintf("%02d", bulan)
	tahunSaatIniStr := fmt.Sprintf("%04d", tahun)

	query := `
		SELECT 
			prj.unit_layanan,
			COUNT(*) as pasien_awal_bulan
		FROM erm.pasien_rawat_inap prj
		WHERE prj.status_layanan <> 'batal'
		AND prj.status_kedatangan = true
		AND prj.tanggal_registrasi LIKE ?
		AND (
			-- Pasien yang registrasi di bulan sebelumnya dan belum pulang sampai akhir bulan
			(prj.tanggal_pulang IS NULL OR prj.tanggal_pulang = '' OR 
			 TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') > TO_DATE(?, 'YYYY-MM-DD'))
			OR
			-- Pasien yang registrasi di bulan sebelumnya dan pulang di bulan saat ini
			(prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> '' AND
			 prj.tanggal_pulang LIKE ?)
		)
		GROUP BY prj.unit_layanan
		ORDER BY prj.unit_layanan
	`

	// Pattern untuk bulan sebelumnya
	likeFilterSebelumnya := fmt.Sprintf("%s-%s-%s", "%", bulanSebelumnyaStr, tahunSebelumnyaStr)

	// Tanggal akhir bulan sebelumnya
	tanggalAkhirBulanSebelumnya := fmt.Sprintf("%s-%s-31", tahunSebelumnyaStr, bulanSebelumnyaStr)
	if bulanSebelumnya == 2 {
		// Februari - cek tahun kabisat
		if tahunSebelumnya%4 == 0 && (tahunSebelumnya%100 != 0 || tahunSebelumnya%400 == 0) {
			tanggalAkhirBulanSebelumnya = fmt.Sprintf("%s-02-29", tahunSebelumnyaStr)
		} else {
			tanggalAkhirBulanSebelumnya = fmt.Sprintf("%s-02-28", tahunSebelumnyaStr)
		}
	} else if bulanSebelumnya == 4 || bulanSebelumnya == 6 || bulanSebelumnya == 9 || bulanSebelumnya == 11 {
		tanggalAkhirBulanSebelumnya = fmt.Sprintf("%s-%s-30", tahunSebelumnyaStr, bulanSebelumnyaStr)
	}

	// Pattern untuk bulan saat ini (untuk yang pulang di bulan saat ini)
	likeFilterSaatIni := fmt.Sprintf("%s-%s-%s", "%", bulanSaatIniStr, tahunSaatIniStr)

	rows, err := s.db.Raw(query, likeFilterSebelumnya, tanggalAkhirBulanSebelumnya, likeFilterSaatIni).Rows()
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
			JumlahHariPerawatan: totalHariPerawatan,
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

// calculateLamaDirawat menghitung lama dirawat dalam hari
func (s *LaporanRanapSirsService) calculateLamaDirawat(tanggalRegistrasi, tanggalPulang, tanggalMeninggal string) int {
	tanggalAwal := s.parseDate(tanggalRegistrasi)
	if tanggalAwal.IsZero() {
		return 0
	}

	var tanggalAkhir time.Time
	if tanggalMeninggal != "" {
		tanggalAkhir = s.parseDate(tanggalMeninggal)
	} else if tanggalPulang != "" {
		tanggalAkhir = s.parseDate(tanggalPulang)
	} else {
		// Jika belum pulang, gunakan tanggal sekarang
		tanggalAkhir = time.Now()
	}

	if tanggalAkhir.IsZero() {
		return 0
	}

	// Hitung selisih hari
	duration := tanggalAkhir.Sub(tanggalAwal)
	days := int(duration.Hours() / 24)

	if days < 0 {
		return 0
	}

	// Minimum 1 hari jika pasien dirawat
	if days == 0 && !tanggalAkhir.Equal(tanggalAwal) {
		days = 1
	}

	return days
}

// calculateHariPerawatan menghitung hari perawatan per kelas
func (s *LaporanRanapSirsService) calculateHariPerawatan(tanggalRegistrasi, tanggalPulang, tanggalMeninggal, kelas, kategoriKamar string) RincianHariPerawatanData {
	lamaDirawat := s.calculateLamaDirawat(tanggalRegistrasi, tanggalPulang, tanggalMeninggal)

	// Tentukan kelas berdasarkan data
	kelas = strings.ToLower(kelas)
	kategoriKamar = strings.ToLower(kategoriKamar)

	var result RincianHariPerawatanData

	// Cek VVIP terlebih dahulu
	if strings.Contains(kelas, "vvip") || strings.Contains(kategoriKamar, "vvip") {
		result.VVIP = lamaDirawat
	} else if strings.Contains(kelas, "vip") || strings.Contains(kategoriKamar, "vip") {
		result.VIP = lamaDirawat
	} else if strings.Contains(kelas, "kelas 1") || strings.Contains(kategoriKamar, "kelas 1") ||
		strings.Contains(kelas, "1") || strings.Contains(kategoriKamar, "1") {
		result.KelasI = lamaDirawat
	} else if strings.Contains(kelas, "kelas 2") || strings.Contains(kategoriKamar, "kelas 2") ||
		strings.Contains(kelas, "2") || strings.Contains(kategoriKamar, "2") {
		result.KelasII = lamaDirawat
	} else if strings.Contains(kelas, "kelas 3") || strings.Contains(kategoriKamar, "kelas 3") ||
		strings.Contains(kelas, "3") || strings.Contains(kategoriKamar, "3") {
		result.KelasIII = lamaDirawat
	} else {
		// Kelas khusus untuk yang tidak termasuk kategori di atas
		result.KelasKhusus = lamaDirawat
	}

	result.Total = lamaDirawat
	return result
}

// parseDate parsing tanggal dari berbagai format
func (s *LaporanRanapSirsService) parseDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}

	formats := []string{
		"2006-01-02",           // YYYY-MM-DD
		"02-01-2006",           // DD-MM-YYYY
		"02/01/2006",           // DD/MM/YYYY
		"2006/01/02",           // YYYY/MM/DD
		"01-02-2006",           // MM-DD-YYYY
		"01/02/2006",           // MM/DD/YYYY
		"2-1-2006",             // D-M-YYYY
		"2/1/2006",             // D/M/YYYY
		"2006-1-2",             // YYYY-M-D
		"2006/1/2",             // YYYY/M/D
		"2006-01-02T15:04:05Z", // ISO format
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t
		}
	}

	return time.Time{}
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
