package laporanrl36

import (
	"fmt"
)

type laporanRL36Service struct{}

func NewLaporanRL36Service() LaporanRL36Service {
	return &laporanRL36Service{}
}

// inisialisasi baris-baris kegiatan sesuai header RL 3.6 (minimal skeleton)
func (s *laporanRL36Service) initializeRows() []JenisKegiatanData {
	jenis := []string{
		"Pemberian Buku KIA pada Ibu Hamil",
		"Pelayanan Antenatal",
		"Persalinan: Pervaginam tanpa penyulit (normal)",
		"Persalinan: Pervaginam spontan dengan penyulit",
		"Persalinan: Pervaginam dengan bantuan",
		"Persalinan: Sectio caesaria",
		"Komplikasi obstetri: Perdarahan sebelum persalinan",
		"Komplikasi obstetri: Perdarahan setelah persalinan",
		"Komplikasi obstetri: Pre eklamsia",
		"Komplikasi obstetri: Eklamsia",
		"Komplikasi obstetri: Infeksi",
		"Komplikasi obstetri: Abortus",
		"Komplikasi obstetri: Lainnya",
		"Aborsi atas indikasi kedaruratan medis",
		"Aborsi atas indikasi kehamilan akibat perkosaan",
		"Skrining Status Imunisasi Tetanus",
		"Komplikasi non obstetri: HIV",
		"Komplikasi non obstetri: Hepatitis B",
		"Komplikasi non obstetri: Sifilis",
		"Komplikasi non obstetri: Tuberkulosis",
		"Komplikasi non obstetri: Penyakit jantung",
		"Komplikasi non obstetri: Anemia",
		"Komplikasi non obstetri: Diabetes Melitus",
		"Komplikasi non obstetri: Terkonfirmasi COVID-19",
		"Komplikasi non obstetri: Lainnya",
		"Ibu hamil berisiko mempunyai bayi prematur - diberikan antenatal kortikosteroid",
		"Ibu hamil berisiko mempunyai bayi prematur - tidak diberikan antenatal kortikosteroid",
		"Pelayanan Nifas",
		"Ibu Nifas mendapat vitamin A",
	}

	rows := make([]JenisKegiatanData, 0, len(jenis))
	for i, j := range jenis {
		rows = append(rows, JenisKegiatanData{
			No:              i + 1,
			JenisKegiatan:   j,
			RujukanMedis:    KolomRujukanMedis{},
			RujukanNonMedis: KolomRingkas{},
			NonRujukan:      KolomRingkas{},
			Dirujuk:         0,
		})
	}
	return rows
}

func (s *laporanRL36Service) GenerateLaporanRL36(filter RequestFilter) (*LaporanRL36Response, error) {
	if filter.Bulan < 1 || filter.Bulan > 12 {
		return nil, fmt.Errorf("bulan tidak valid")
	}
	if filter.Tahun < 2000 || filter.Tahun > 2100 {
		return nil, fmt.Errorf("tahun tidak valid")
	}

	data := s.initializeRows()
	// Semua nilai default 0; hitung total kolom turunan
	for i := range data {
		// total rujukan medis = hidup + mati + rujukan sumber (RS/Bidan/Puskesmas/FaskesLain) — namun untuk skeleton biarkan 0
		data[i].RujukanMedis.Total = data[i].RujukanMedis.JumlahHidup + data[i].RujukanMedis.JumlahMati
		data[i].RujukanNonMedis.Total = data[i].RujukanNonMedis.JumlahHidup + data[i].RujukanNonMedis.JumlahMati
		data[i].NonRujukan.Total = data[i].NonRujukan.JumlahHidup + data[i].NonRujukan.JumlahMati
	}

	resp := &LaporanRL36Response{
		BulanTahun: fmt.Sprintf("%04d-%02d", filter.Tahun, filter.Bulan),
		Data:       data,
		TotalRow:   len(data),
	}
	return resp, nil
}
