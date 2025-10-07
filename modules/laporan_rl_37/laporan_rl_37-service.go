package laporanrl37

import (
	"fmt"
)

type laporanRL37Service struct{}

func NewLaporanRL37Service() LaporanRL37Service { return &laporanRL37Service{} }

// Inisialisasi baris-baris utama RL 3.7 (skeleton)
func (s *laporanRL37Service) initializeRows() []JenisKegiatanData {
	// Kelompok A: Neonatal (contoh sebagian, sisanya tetap 0)
	jenis := []struct{ judul string }{
		{"Bayi Lahir Hidup"},
		{"Lahir Prematur (< 37 minggu) - 1500-<2500 gram (BBLR)"},
		{"Lahir Prematur (< 37 minggu) - 1000-<1500 gram (BBLSR)"},
		{"Lahir Prematur (< 37 minggu) - <1000 gram (BBLER)"},
		{"Lahir Non Prematur (≥ 37 - 41 minggu) - 1500-<2500 gram (BBLR)"},
		{"Lahir Non Prematur (≥ 37 - 41 minggu) - 2500-<4000 gram (BBLN)"},
		{"Lahir Non Prematur (≥ 37 - 41 minggu) - ≥4000 gram (BBLL)"},
		{"Lahir Lebih dari 41 minggu - 1500-<2500 gram (BBLR)"},
		{"Lahir Lebih dari 41 minggu - 2500-<4000 gram (BBLN)"},
		{"Lahir Lebih dari 41 minggu - ≥4000 gram (BBLL)"},
		{"Lahir Mati Antepaturm"},
		{"Lahir Mati Intrapartum"},
		{"Kematian Neonatal Dini (0 - 7 hari)"},
		{"Kematian Neonatal Lanjut Perinatal (8 - 28 hari)"},
		{"Komplikasi Neonatal - Asfiksia"},
		{"Komplikasi Neonatal - Trauma Kelahiran"},
		{"Komplikasi Neonatal - BBLR"},
		{"Komplikasi Neonatal - Tetanus Neonatorum"},
		{"Komplikasi Neonatal - Kelainan Bawaan"},
		{"Komplikasi Neonatal - Covid-19"},
		{"Komplikasi Neonatal - Infeksi / Sepsis"},
		{"Komplikasi Neonatal - Lainnya"},
		{"Bayi BBLR dengan perawatan metode kanguru"},
		{"Bayi baru lahir IMD"},
		{"Bayi baru lahir skrining Hipertiroid Kongenital"},
		{"Bayi Baru Lahir (0 – 28 hari)"},
		{"Bayi (29 hari – 11 bulan)"},
		{"Anak Balita (12 - 59 bulan)"},
		{"Balita Gizi Buruk"},
		{"Balita Gizi Buruk usia 0-5 bulan"},
		{"Balita Gizi Buruk usia 6-59 bulan"},
		{"Balita menggunakan Buku KIA"},
		{"Balita skrining pertumbuhan dan perkembangan"},
		{"Bayi dari Ibu HIV+ (EID, ARV, kotrimoksazol)"},
		{"Bayi dari Ibu Sifilis+ (Titer RPR, Benzatin)"},
		{"Bayi dari Ibu Hepatitis+ (serologi HBsAg, HB 0, HB Ig)"},
		{"Anak Balita (12 – 59 bulan) mendapat imunisasi/vitamin/profilaksis - Campak-Rubela"},
		{"Anak Balita - Vitamin A 200.000 SI (2x setahun)"},
		{"Anak balita pencegahan kecacingan 1x"},
		{"Balita (0-59 bln) TBC/kontak erat TPT"},
		{"Balita (0-59 bln) TBC mendapat OAT"},
		{"Pemberian KIE"},
		{"Balita Gizi Buruk mendapat perawatan rawat inap 0-5 bln"},
		{"Balita Gizi Buruk mendapat perawatan rawat inap 6-59 bln"},
		{"Balita Gizi Buruk 6-59 bln pulang/rawat jalan"},
	}

	rows := make([]JenisKegiatanData, 0, len(jenis))
	for i, j := range jenis {
		rows = append(rows, JenisKegiatanData{
			No:              i + 1,
			JenisKegiatan:   j.judul,
			RujukanMedis:    KolomRujukanMedis{},
			RujukanNonMedis: KolomRingkas{},
			NonRujukan:      KolomRingkas{},
			Dirujuk:         0,
		})
	}
	return rows
}

func (s *laporanRL37Service) GenerateLaporanRL37(filter RequestFilter) (*LaporanRL37Response, error) {
	if filter.Bulan < 1 || filter.Bulan > 12 {
		return nil, fmt.Errorf("bulan tidak valid")
	}
	if filter.Tahun < 2000 || filter.Tahun > 2100 {
		return nil, fmt.Errorf("tahun tidak valid")
	}

	data := s.initializeRows()
	for i := range data {
		data[i].RujukanMedis.Total = data[i].RujukanMedis.JumlahHidup + data[i].RujukanMedis.JumlahMati
		data[i].RujukanNonMedis.Total = data[i].RujukanNonMedis.JumlahHidup + data[i].RujukanNonMedis.JumlahMati
		data[i].NonRujukan.Total = data[i].NonRujukan.JumlahHidup + data[i].NonRujukan.JumlahMati
	}

	resp := &LaporanRL37Response{
		BulanTahun: fmt.Sprintf("%04d-%02d", filter.Tahun, filter.Bulan),
		Data:       data,
		TotalRow:   len(data),
	}
	return resp, nil
}
