package laporantindakankhusus

import (
	"fmt"

	"gorm.io/gorm"
)

type LaporanTindakanKhususService struct {
	db *gorm.DB
}

func NewLaporanTindakanKhususService(db *gorm.DB) *LaporanTindakanKhususService {
	return &LaporanTindakanKhususService{
		db: db,
	}
}

func (s *LaporanTindakanKhususService) GenerateLaporanTindakanKhusus(filter RequestFilter) (*LaporanTindakanKhususResponse, error) {
	// Ambil data dari database
	data, err := s.getTindakanKhususData(filter.Bulan, filter.Tahun)
	if err != nil {
		return nil, err
	}

	// Pastikan semua jenis kegiatan ada (jika tidak ada data, set 0)
	allJenisKegiatan := s.getAllJenisKegiatan()
	dataMap := make(map[string]int)
	for _, item := range data {
		dataMap[item.JenisKegiatan] = item.Jumlah
	}

	// Buat data lengkap dengan semua jenis kegiatan
	var allData []JenisKegiatanData
	for i, jenis := range allJenisKegiatan {
		jumlah := 0
		if val, exists := dataMap[jenis]; exists {
			jumlah = val
		}
		no := i + 1
		// Skip nomor 99 untuk TOTAL, akan ditambahkan di akhir
		if no == 99 {
			continue
		}
		allData = append(allData, JenisKegiatanData{
			No:            no,
			JenisKegiatan: jenis,
			Jumlah:        jumlah,
		})
	}

	// Hitung total jumlah
	totalJumlah := 0
	for _, item := range allData {
		totalJumlah += item.Jumlah
	}

	// Tambahkan baris TOTAL di akhir
	allData = append(allData, JenisKegiatanData{
		No:            99,
		JenisKegiatan: "TOTAL",
		Jumlah:        totalJumlah,
	})

	// Hitung total row
	totalRow := len(allData)

	laporan := &LaporanTindakanKhususResponse{
		BulanTahun: fmt.Sprintf("%d-%02d", filter.Tahun, filter.Bulan),
		Data:       allData,
		TotalRow:   totalRow,
	}

	return laporan, nil
}

// getTindakanKhususData mengambil data tindakan khusus dari database
func (s *LaporanTindakanKhususService) getTindakanKhususData(bulan, tahun int) ([]JenisKegiatanData, error) {
	// Format bulan dan tahun untuk query

	query := `
		WITH t AS (
			SELECT
				CASE
					-- Prioritas: yang lebih spesifik dulu
					WHEN upper(deskripsi_tindakan) LIKE '%AKUPUNKTUR MEDIK%' OR (upper(deskripsi_tindakan) LIKE '%AKUPUNKTUR%' AND upper(deskripsi_tindakan) LIKE '%MEDIK%') THEN 'Akupunktur Medik'
					WHEN upper(deskripsi_tindakan) LIKE '%AKUPUNKTUR TRADISIONAL%' OR (upper(deskripsi_tindakan) LIKE '%AKUPUNKTUR%' AND upper(deskripsi_tindakan) LIKE '%TRADISIONAL%') THEN 'Akupunktur Tradisional'
					WHEN upper(deskripsi_tindakan) LIKE '%KUNJUNGAN RUMAH%' OR upper(deskripsi_tindakan) LIKE '%HOMECARE%' OR upper(deskripsi_tindakan) LIKE '%HOME CARE%' THEN 'Kunjungan Rumah (Homecare)'
					WHEN upper(deskripsi_tindakan) LIKE '%LESI PRA KANKER%' OR upper(deskripsi_tindakan) LIKE '%PRA KANKER LEHER RAHIM%' OR upper(deskripsi_tindakan) LIKE '%PRE KANKER%' OR upper(deskripsi_tindakan) LIKE '%PRAKANKER%' THEN 'Tidak lanjut lesi pra Kanker Leher Rahim'
					WHEN upper(deskripsi_tindakan) LIKE '%PIJAT BADUTA%' OR upper(deskripsi_tindakan) LIKE '%PIJAT BAYI%' THEN 'Pijat Baduta'
					WHEN upper(deskripsi_tindakan) LIKE '%TES KULIT%' OR upper(deskripsi_tindakan) LIKE '%ALERGI%' OR upper(deskripsi_tindakan) LIKE '%HISTAMIN%' THEN 'Tes Kulit/Alergi/Histamin'
					WHEN upper(deskripsi_tindakan) LIKE '%ECHOCARDIOGRA%' OR upper(deskripsi_tindakan) LIKE '%ECHO CARDIO%' THEN 'Echo Cardiographi (ECG)'
					WHEN upper(deskripsi_tindakan) LIKE '%DENSOMETRI%' OR upper(deskripsi_tindakan) LIKE '%BONE DENSITOMETRY%' OR upper(deskripsi_tindakan) LIKE '%BONE DENSITY%' THEN 'Densometri Tulang'
					-- Yang lebih general
					WHEN upper(deskripsi_tindakan) LIKE '%EKG%' OR upper(deskripsi_tindakan) LIKE '%ELEKTROKARDIO%' THEN 'Elektro Kardiographi (EKG)'
					WHEN upper(deskripsi_tindakan) LIKE '%EMG%' OR upper(deskripsi_tindakan) LIKE '%ELEKTROMYO%' THEN 'Elektro Myographi (EMG)'
					WHEN upper(deskripsi_tindakan) LIKE '%ENDOS%' THEN 'Endoskopi (semua bentuk)'
					WHEN upper(deskripsi_tindakan) LIKE '%HEMODIALISA%' OR upper(deskripsi_tindakan) LIKE '%HEMODIALYSIS%' THEN 'Hemodialisa'
					WHEN upper(deskripsi_tindakan) LIKE '%PUNGSI%' OR upper(deskripsi_tindakan) LIKE '%PUNCTURE%' THEN 'Pungsi'
					WHEN upper(deskripsi_tindakan) LIKE '%SPIROMETRI%' OR upper(deskripsi_tindakan) LIKE '%SPIROMETRY%' THEN 'Spirometri'
					WHEN upper(deskripsi_tindakan) LIKE '%TOPOMETRI%' OR upper(deskripsi_tindakan) LIKE '%TOPOMETRY%' THEN 'Topometri'
					WHEN upper(deskripsi_tindakan) LIKE '%AKUPRESSURE%' OR upper(deskripsi_tindakan) LIKE '%AKUPRESUR%' THEN 'Akupressur'
					WHEN upper(deskripsi_tindakan) LIKE '%HERBAL%' OR upper(deskripsi_tindakan) LIKE '%JAMU%' THEN 'Herbal/Jamu'
					ELSE NULL
				END AS jenis_kegiatan
			FROM erm.tindakan
			WHERE tanggal_tindakan IS NOT NULL
			AND tanggal_tindakan != ''
			AND (
				-- Format YYYY-MM-DD atau YYYY-M-D
				(tanggal_tindakan ~ '^[0-9]{4}-[0-9]{1,2}-[0-9]{1,2}$' AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '-', 1) AS INTEGER) = ? AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '-', 2) AS INTEGER) = ?)
				OR
				-- Format DD-MM-YYYY atau DD-M-YYYY
				(tanggal_tindakan ~ '^[0-9]{1,2}-[0-9]{1,2}-[0-9]{4}$' AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '-', 3) AS INTEGER) = ? AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '-', 2) AS INTEGER) = ?)
				OR
				-- Format DD/MM/YYYY atau DD/M/YYYY
				(tanggal_tindakan ~ '^[0-9]{1,2}/[0-9]{1,2}/[0-9]{4}$' AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '/', 3) AS INTEGER) = ? AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '/', 2) AS INTEGER) = ?)
				OR
				-- Format YYYY/MM/DD atau YYYY/M/D
				(tanggal_tindakan ~ '^[0-9]{4}/[0-9]{1,2}/[0-9]{1,2}$' AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '/', 1) AS INTEGER) = ? AND 
				 CAST(SPLIT_PART(tanggal_tindakan, '/', 2) AS INTEGER) = ?)
			)
		)
		SELECT
			jenis_kegiatan,
			COUNT(*) AS jumlah
		FROM t
		WHERE jenis_kegiatan IS NOT NULL
		GROUP BY jenis_kegiatan
		ORDER BY jenis_kegiatan
	`

	rows, err := s.db.Raw(query,
		tahun, bulan,
		tahun, bulan,
		tahun, bulan,
		tahun, bulan).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []JenisKegiatanData
	for rows.Next() {
		var jenisKegiatan string
		var jumlah int

		err := rows.Scan(&jenisKegiatan, &jumlah)
		if err != nil {
			return nil, err
		}

		results = append(results, JenisKegiatanData{
			JenisKegiatan: jenisKegiatan,
			Jumlah:        jumlah,
		})
	}

	return results, nil
}

// getAllJenisKegiatan mengembalikan daftar semua jenis kegiatan yang harus ada
// Sesuai dengan gambar yang diberikan (No 1-18, kemudian 99 untuk TOTAL)
func (s *LaporanTindakanKhususService) getAllJenisKegiatan() []string {
	return []string{
		"Elektro Kardiographi (EKG)",               // No 1
		"Elektro Myographi (EMG)",                  // No 2
		"Echo Cardiographi (ECG)",                  // No 3
		"Endoskopi (semua bentuk)",                 // No 4
		"Hemodialisa",                              // No 5
		"Densometri Tulang",                        // No 6
		"Pungsi",                                   // No 7
		"Spirometri",                               // No 8
		"Tes Kulit/Alergi/Histamin",                // No 9
		"Topometri",                                // No 10
		"Akupunktur Medik",                         // No 11
		"Akupunktur Tradisional",                   // No 12
		"Akupressur",                               // No 13
		"Herbal/Jamu",                              // No 14
		"Pijat Baduta",                             // No 15
		"Kunjungan Rumah (Homecare)",               // No 16
		"Tidak lanjut lesi pra Kanker Leher Rahim", // No 17
		"Lain-Lain",                                // No 18
		"TOTAL",                                    // No 99
	}
}
