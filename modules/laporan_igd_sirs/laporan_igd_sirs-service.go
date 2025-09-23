package laporanigdsirs

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LaporanIgdSirsService struct {
	db *gorm.DB
}

func NewLaporanIgdSirsService(db *gorm.DB) *LaporanIgdSirsService {
	return &LaporanIgdSirsService{
		db: db,
	}
}

// GenerateLaporanRL33 menghasilkan laporan RL 3.3
func (s *LaporanIgdSirsService) GenerateLaporanRL33(filter RequestFilter) (*LaporanIgdSirsRL33Response, error) {
	// Ambil data pasien IGD berdasarkan bulan dan tahun
	pasienIgdData, err := s.getPasienIgdData(filter.Bulan, filter.Tahun)
	if err != nil {
		return nil, err
	}

	// Ambil data triase berdasarkan bulan dan tahun
	triaseData, err := s.getTriaseData(filter.Bulan, filter.Tahun)
	if err != nil {
		return nil, err
	}

	// Ambil data SPRI untuk pasien yang dirujuk
	spriData, err := s.getSpriData(filter.Bulan, filter.Tahun)
	if err != nil {
		return nil, err
	}

	// Buat map untuk data SPRI berdasarkan no_registrasi
	spriMap := make(map[string]bool)
	for _, spri := range spriData {
		spriMap[spri.NoRegistrasi] = true
	}

	// Buat map untuk data triase berdasarkan no_registrasi
	triaseMap := make(map[string]TriaseData)
	for _, triase := range triaseData {
		triaseMap[triase.NoRegistrasi] = triase
	}

	// Inisialisasi data laporan
	laporan := &LaporanIgdSirsRL33Response{
		BulanTahun: fmt.Sprintf("%d-%02d", filter.Tahun, filter.Bulan),
		Data:       s.initializeJenisPelayananData(),
	}

	for _, pasien := range pasienIgdData {
		// Hanya proses pasien dengan status_kedatangan = true
		if !pasien.StatusKedatangan {
			continue
		}

		triase, hasTriase := triaseMap[pasien.NoRegistrasi]
		usia := s.calculateAge(pasien.TanggalLahir)

		var jenisKelamin string
		if hasTriase {
			jenisKelamin = triase.JenisKelamin
		} else {
			jenisKelamin = pasien.JenisKelamin
		}

		var kategoriIndex int = 9

		if hasTriase {
			jenisPelayanan := strings.ToUpper(triase.JenisLayanan)
			anamnesa := strings.ToLower(triase.Anamnesa)
			diagnosa := strings.ToLower(triase.Diagnosa)

			if jenisPelayanan == "BEDAH" {
				// Cek kecelakaan lalu lintas
				if strings.Contains(anamnesa, "kecelakaan") || strings.Contains(diagnosa, "kecelakaan") ||
					strings.Contains(anamnesa, "accident") || strings.Contains(diagnosa, "accident") {
					if strings.Contains(anamnesa, "darat") || strings.Contains(anamnesa, "jalan") ||
						strings.Contains(diagnosa, "darat") || strings.Contains(diagnosa, "jalan") {
						kategoriIndex = 1 // Kecelakaan Darat (index 1)
					} else if strings.Contains(anamnesa, "perairan") || strings.Contains(anamnesa, "air") ||
						strings.Contains(diagnosa, "perairan") || strings.Contains(diagnosa, "air") {
						kategoriIndex = 2 // Kecelakaan Perairan (index 2)
					} else if strings.Contains(anamnesa, "udara") || strings.Contains(anamnesa, "air") ||
						strings.Contains(diagnosa, "udara") || strings.Contains(diagnosa, "air") {
						kategoriIndex = 3 // Kecelakaan Udara (index 3)
					} else {
						kategoriIndex = 4 // Bedah Lainnya (index 4)
					}
				} else {
					kategoriIndex = 4 // Bedah Lainnya (index 4)
				}
			} else if jenisPelayanan == "NON_BEDAH" {
				// Cek kekerasan
				if strings.Contains(anamnesa, "kekerasan") || strings.Contains(diagnosa, "kekerasan") ||
					strings.Contains(anamnesa, "violence") || strings.Contains(diagnosa, "violence") {
					if strings.Contains(anamnesa, "perempuan") || strings.Contains(anamnesa, "wanita") ||
						strings.Contains(diagnosa, "perempuan") || strings.Contains(diagnosa, "wanita") {
						kategoriIndex = 6 // Kekerasan Perempuan (index 6)
					} else if strings.Contains(anamnesa, "anak") || strings.Contains(anamnesa, "child") ||
						strings.Contains(diagnosa, "anak") || strings.Contains(diagnosa, "child") {
						kategoriIndex = 7 // Kekerasan Anak (index 7)
					} else {
						kategoriIndex = 8 // Kekerasan Lainnya (index 8)
					}
				} else if strings.Contains(anamnesa, "hamil") || strings.Contains(anamnesa, "melahirkan") ||
					strings.Contains(diagnosa, "hamil") || strings.Contains(diagnosa, "melahirkan") {
					kategoriIndex = 9 // Kebidanan (index 9)
				} else if strings.Contains(anamnesa, "psikiatri") || strings.Contains(anamnesa, "mental") ||
					strings.Contains(diagnosa, "psikiatri") || strings.Contains(diagnosa, "mental") {
					kategoriIndex = 10 // Psikiatrik (index 10)
				} else {
					kategoriIndex = 9 // Non Bedah Lainnya (index 9)
				}
			} else if jenisPelayanan == "ANAK" {
				if usia >= 0 && usia <= 0 {
					kategoriIndex = 12 // Bayi (index 12)
				} else if usia >= 1 && usia <= 17 {
					kategoriIndex = 13 // Anak (index 13)
				} else {
					kategoriIndex = 5 // Non Bedah (index 5)
				}
			} else {
				kategoriIndex = 5 // Non Bedah (index 5)
			}
		} else {
			// Jika tidak ada data triase, kategorisasi berdasarkan usia
			if usia >= 0 && usia <= 0 {
				kategoriIndex = 12 // Bayi (index 12)
			} else if usia >= 1 && usia <= 17 {
				kategoriIndex = 13 // Anak (index 13)
			} else if usia >= 60 {
				kategoriIndex = 14 // Geriatri (index 14)
			} else {
				kategoriIndex = 5 // Non Bedah (index 5)
			}
		}
		if kategoriIndex >= len(laporan.Data) {
			continue
		}

		laporan.Data[kategoriIndex].TotalPasien.Rujukan++
		laporan.Data[kategoriIndex].TotalPasien.Total++

		if pasien.TanggalMeninggal != "" {
			var isDOA bool
			if hasTriase {
				saatDatang := strings.ToLower(triase.SaatDatang)
				isDOA = strings.Contains(saatDatang, "doa") ||
					strings.Contains(saatDatang, "dead on arrival") ||
					strings.Contains(saatDatang, "meninggal dalam perjalanan") ||
					strings.Contains(saatDatang, "meninggal saat datang") ||
					strings.Contains(saatDatang, "meninggal di perjalanan") ||
					strings.Contains(saatDatang, "meninggal sebelum tiba") ||
					strings.Contains(saatDatang, "meninggal dalam transport") ||
					strings.Contains(saatDatang, "meninggal di ambulans") ||
					strings.Contains(saatDatang, "meninggal di kendaraan")
			} else {
				isDOA = pasien.StatusLayanan == "DOA" || pasien.SelesaiDengan == "DOA"
			}

			if isDOA {
				if jenisKelamin == "L" {
					laporan.Data[kategoriIndex].DOA.LakiLaki++
				} else {
					laporan.Data[kategoriIndex].DOA.Perempuan++
				}
				laporan.Data[kategoriIndex].DOA.Total++
			} else {
				if jenisKelamin == "L" {
					laporan.Data[kategoriIndex].MatiDiIgd.LakiLaki++
				} else {
					laporan.Data[kategoriIndex].MatiDiIgd.Perempuan++
				}
				laporan.Data[kategoriIndex].MatiDiIgd.Total++
			}

			laporan.Data[kategoriIndex].TindakLanjut.Total++
		} else {
			if spriMap[pasien.NoRegistrasi] {
				laporan.Data[kategoriIndex].TindakLanjut.Dirawat++
			} else {
				laporan.Data[kategoriIndex].TindakLanjut.Pulang++
			}
			laporan.Data[kategoriIndex].TindakLanjut.Total++
		}

		var keteranganLuka string
		if hasTriase {
			keteranganLuka = triase.Anamnesa + " " + triase.Diagnosa
		} else {
			keteranganLuka = pasien.Keterangan
		}

		if s.isLukaLuka(keteranganLuka) {
			if jenisKelamin == "L" {
				laporan.Data[kategoriIndex].LukaLuka.LakiLaki++
			} else {
				laporan.Data[kategoriIndex].LukaLuka.Perempuan++
			}
			laporan.Data[kategoriIndex].LukaLuka.Total++
		}

		var isFalseEmergency bool
		if hasTriase {
			isFalseEmergency = s.isFalseEmergencyFromTriase(triase)
		} else {
			isFalseEmergency = s.isFalseEmergency(pasien)
		}

		if isFalseEmergency && (kategoriIndex == 5 || kategoriIndex == 9) {
			laporan.Data[kategoriIndex].FalseEmergency++
		}
	}

	// Hitung total untuk baris TOTAL (no: 99)
	s.calculateTotal(laporan)

	return laporan, nil
}

// getPasienIgdData mengambil data pasien IGD berdasarkan bulan dan tahun
func (s *LaporanIgdSirsService) getPasienIgdData(bulan, tahun int) ([]PasienIgdData, error) {
	var data []PasienIgdData

	// Gunakan tanggal_registrasi sebagai filter utama
	bulanStr := fmt.Sprintf("%02d", bulan)
	tahunStr := fmt.Sprintf("%04d", tahun)

	// Pattern untuk bulan dan tahun di berbagai posisi untuk tanggal_registrasi
	pattern1 := fmt.Sprintf("%s-%s-%s", "%", bulanStr, tahunStr) // DD-MM-YYYY
	pattern2 := fmt.Sprintf("%s/%s/%s", "%", bulanStr, tahunStr) // DD/MM/YYYY
	pattern3 := fmt.Sprintf("%s-%s%s", tahunStr, bulanStr, "%")  // YYYY-MM-DD
	pattern4 := fmt.Sprintf("%s/%s%s", tahunStr, bulanStr, "%")  // YYYY/MM/DD

	err := s.db.Table("erm.pasien_igd").
		Select("no_registrasi, jenis_kelamin, tanggal_lahir, status_kedatangan, status_pulang, tanggal_meninggal, nomor_surat_meninggal, tanggal_pulang, keterangan, status_layanan, selesai_dengan, created_at").
		Where("tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ? OR tanggal_registrasi LIKE ?",
			pattern1, pattern2, pattern3, pattern4).
		Find(&data).Error

	return data, err
}

// getTriaseData mengambil data triase berdasarkan bulan dan tahun
func (s *LaporanIgdSirsService) getTriaseData(bulan, tahun int) ([]TriaseData, error) {
	var data []TriaseData

	// Gunakan EXTRACT untuk menangani format tanggal yang berbeda
	// Triase menggunakan created_at karena tidak ada tanggal_registrasi
	err := s.db.Table("erm.triase").
		Select("no_registrasi, jenis_kelamin, kategori_triase, jenis_kasus, jenis_layanan, anamnesa, diagnosa, saat_datang, created_at").
		Where("EXTRACT(YEAR FROM created_at) = ? AND EXTRACT(MONTH FROM created_at) = ?", tahun, bulan).
		Find(&data).Error

	return data, err
}

// getSpriData mengambil data SPRI berdasarkan bulan dan tahun
func (s *LaporanIgdSirsService) getSpriData(bulan, tahun int) ([]SpriData, error) {
	var data []SpriData

	// Karena tgl_spri adalah string, gunakan LIKE untuk pattern matching
	// Format: DD-MM-YYYY atau DD/MM/YYYY
	bulanStr := fmt.Sprintf("%02d", bulan)
	tahunStr := fmt.Sprintf("%04d", tahun)

	// Pattern untuk bulan dan tahun di berbagai posisi
	pattern1 := fmt.Sprintf("%s-%s-%s", "%", bulanStr, tahunStr) // DD-MM-YYYY
	pattern2 := fmt.Sprintf("%s/%s/%s", "%", bulanStr, tahunStr) // DD/MM/YYYY
	pattern3 := fmt.Sprintf("%s-%s-%s", tahunStr, bulanStr, "%") // YYYY-MM-DD
	pattern4 := fmt.Sprintf("%s/%s/%s", tahunStr, bulanStr, "%") // YYYY/MM/DD

	err := s.db.Table("erm.spri").
		Select("no_registrasi, no_spri, tgl_spri").
		Where("tgl_spri LIKE ? OR tgl_spri LIKE ? OR tgl_spri LIKE ? OR tgl_spri LIKE ?",
			pattern1, pattern2, pattern3, pattern4).
		Find(&data).Error

	return data, err
}

// initializeJenisPelayananData inisialisasi data jenis pelayanan
func (s *LaporanIgdSirsService) initializeJenisPelayananData() []JenisPelayananData {
	return []JenisPelayananData{
		{No: 1, JenisPelayanan: "Bedah di Instalasi Gawat Darurat"},
		{No: 11, JenisPelayanan: "1.1 Kecelakaan lalu lintas darat"},
		{No: 12, JenisPelayanan: "1.2 Kecelakaan lalu lintas perairan"},
		{No: 13, JenisPelayanan: "1.3 Kecelakaan lalu lintas udara"},
		{No: 14, JenisPelayanan: "1.4 Bedah lainnya (non kecelakaan)"},
		{No: 2, JenisPelayanan: "Non Bedah"},
		{No: 21, JenisPelayanan: "2.1 Kekerasan terhadap Perempuan (≥18 tahun)"},
		{No: 22, JenisPelayanan: "2.2 Kekerasan terhadap Anak (<18 tahun)"},
		{No: 23, JenisPelayanan: "2.3 Kekerasan lainnya"},
		{No: 24, JenisPelayanan: "2.4 Non bedah lainnya"},
		{No: 3, JenisPelayanan: "Kebidanan"},
		{No: 4, JenisPelayanan: "Psikiatrik"},
		{No: 5, JenisPelayanan: "Bayi"},
		{No: 6, JenisPelayanan: "Anak"},
		{No: 7, JenisPelayanan: "Geriatri"},
		{No: 99, JenisPelayanan: "TOTAL"},
	}
}

// calculateAge menghitung usia berdasarkan tanggal lahir
func (s *LaporanIgdSirsService) calculateAge(tanggalLahir string) int {
	if tanggalLahir == "" {
		return 0
	}

	// Coba berbagai format tanggal lahir
	formats := []string{
		"2006-01-02", // YYYY-MM-DD
		"02-01-2006", // DD-MM-YYYY
		"02/01/2006", // DD/MM/YYYY
		"2006/01/02", // YYYY/MM/DD
		"01-02-2006", // MM-DD-YYYY
		"01/02/2006", // MM/DD/YYYY
		"2-1-2006",   // D-M-YYYY
		"2/1/2006",   // D/M/YYYY
		"2006-1-2",   // YYYY-M-D
		"2006/1/2",   // YYYY/M/D
	}

	var t time.Time
	var err error

	for _, format := range formats {
		t, err = time.Parse(format, tanggalLahir)
		if err == nil {
			break
		}
	}

	if err != nil {
		// Jika semua format gagal, coba parse dengan layout yang lebih fleksibel
		t, err = time.Parse("2006-01-02T15:04:05Z", tanggalLahir)
		if err != nil {
			return 0
		}
	}

	// Hitung usia
	now := time.Now()
	usia := now.Year() - t.Year()

	// Adjust jika belum ulang tahun
	if now.YearDay() < t.YearDay() {
		usia--
	}

	return usia
}

// isLukaLuka mengecek apakah pasien memiliki luka-luka
func (s *LaporanIgdSirsService) isLukaLuka(keterangan string) bool {
	keterangan = strings.ToLower(keterangan)
	lukaKeywords := []string{"luka", "cedera", "trauma", "patah", "memar", "lecet", "robek"}

	for _, keyword := range lukaKeywords {
		if strings.Contains(keterangan, keyword) {
			return true
		}
	}

	return false
}

// isFalseEmergency mengecek apakah pasien false emergency
func (s *LaporanIgdSirsService) isFalseEmergency(pasien PasienIgdData) bool {
	// False emergency jika status layanan menunjukkan non-urgent
	statusLayanan := strings.ToLower(pasien.StatusLayanan)
	selesaiDengan := strings.ToLower(pasien.SelesaiDengan)

	falseEmergencyKeywords := []string{"non-urgent", "tidak urgent", "false emergency", "tidak gawat"}

	for _, keyword := range falseEmergencyKeywords {
		if strings.Contains(statusLayanan, keyword) || strings.Contains(selesaiDengan, keyword) {
			return true
		}
	}

	return false
}

// isFalseEmergencyFromTriase mengecek apakah pasien false emergency berdasarkan data triase
func (s *LaporanIgdSirsService) isFalseEmergencyFromTriase(triase TriaseData) bool {
	// False emergency jika kategori triase menunjukkan non-urgent
	kategoriTriase := strings.ToLower(triase.KategoriTriase)
	jenisLayanan := strings.ToLower(triase.JenisLayanan)
	jenisKasus := strings.ToLower(triase.JenisKasus)

	falseEmergencyKeywords := []string{"non-urgent", "tidak urgent", "false emergency", "tidak gawat", "hijau", "kuning"}

	for _, keyword := range falseEmergencyKeywords {
		if strings.Contains(kategoriTriase, keyword) ||
			strings.Contains(jenisLayanan, keyword) ||
			strings.Contains(jenisKasus, keyword) {
			return true
		}
	}

	return false
}

// calculateTotal menghitung total untuk baris TOTAL (no: 99)
func (s *LaporanIgdSirsService) calculateTotal(laporan *LaporanIgdSirsRL33Response) {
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
	laporan.Data[totalIndex].TotalPasien = TotalPasienData{Rujukan: 0, NonRujukan: 0, Total: 0}
	laporan.Data[totalIndex].TindakLanjut = TindakLanjutData{Dirawat: 0, Dirujuk: 0, Pulang: 0, Total: 0}
	laporan.Data[totalIndex].MatiDiIgd = MatiDiIgdData{LakiLaki: 0, Perempuan: 0, Total: 0}
	laporan.Data[totalIndex].DOA = DOAData{LakiLaki: 0, Perempuan: 0, Total: 0}
	laporan.Data[totalIndex].LukaLuka = LukaLukaData{LakiLaki: 0, Perempuan: 0, Total: 0}
	laporan.Data[totalIndex].FalseEmergency = 0

	// Hitung total dari semua baris kecuali TOTAL
	for _, data := range laporan.Data {
		if data.No == 99 {
			continue // Skip baris TOTAL
		}

		// Total Pasien
		laporan.Data[totalIndex].TotalPasien.Rujukan += data.TotalPasien.Rujukan
		laporan.Data[totalIndex].TotalPasien.NonRujukan += data.TotalPasien.NonRujukan
		laporan.Data[totalIndex].TotalPasien.Total += data.TotalPasien.Total

		// Tindak Lanjut
		laporan.Data[totalIndex].TindakLanjut.Dirawat += data.TindakLanjut.Dirawat
		laporan.Data[totalIndex].TindakLanjut.Dirujuk += data.TindakLanjut.Dirujuk
		laporan.Data[totalIndex].TindakLanjut.Pulang += data.TindakLanjut.Pulang
		laporan.Data[totalIndex].TindakLanjut.Total += data.TindakLanjut.Total

		// Mati di IGD
		laporan.Data[totalIndex].MatiDiIgd.LakiLaki += data.MatiDiIgd.LakiLaki
		laporan.Data[totalIndex].MatiDiIgd.Perempuan += data.MatiDiIgd.Perempuan
		laporan.Data[totalIndex].MatiDiIgd.Total += data.MatiDiIgd.Total

		// DOA
		laporan.Data[totalIndex].DOA.LakiLaki += data.DOA.LakiLaki
		laporan.Data[totalIndex].DOA.Perempuan += data.DOA.Perempuan
		laporan.Data[totalIndex].DOA.Total += data.DOA.Total

		// Luka-luka
		laporan.Data[totalIndex].LukaLuka.LakiLaki += data.LukaLuka.LakiLaki
		laporan.Data[totalIndex].LukaLuka.Perempuan += data.LukaLuka.Perempuan
		laporan.Data[totalIndex].LukaLuka.Total += data.LukaLuka.Total

		// False Emergency
		laporan.Data[totalIndex].FalseEmergency += data.FalseEmergency
	}
}
