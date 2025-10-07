package laporanrl37

import (
	"fmt"
)

type laporanRL37Service struct{}

func NewLaporanRL37Service() LaporanRL37Service { return &laporanRL37Service{} }

// Inisialisasi baris-baris utama RL 3.7 (skeleton)
func (s *laporanRL37Service) initializeRows() []JenisKegiatanData {
	// Daftar lengkap jenis kegiatan RL 3.7
	jenis := []string{
		// A. Neonatal
		"Bayi Lahir Hidup",
		"Lahir Prematur (< 37 minggu)",
		"1500 - <2500 gram (BBLR)",
		"1000 - <1500 gram (BBLSR)",
		"<1000 gram (BBLER)",
		"Lahir Non Prematur (≥ 37 - 41 minggu)",
		"1500 - <2500 gram (BBLR)",
		"2500 - <4000 gram (BBLN)",
		"≥4000 gram (BBLL)",
		"Lahir Lebih dari 41 minggu",
		"1500 - <2500 gram (BBLR)",
		"2500 - <4000 gram (BBLN)",
		"≥4000 gram (BBLL)",
		"Lahir Mati",
		"Lahir Mati Antepaturm",
		"Lahir Mati Intrapartum",
		"Kematian Neonatal dan Perinatal",
		"Kematian Neonatal Dini (0 - 7 hari)",
		"Kematian Neonatal Lanjut Perinatal (8 - 28 hari)",
		"Komplikasi Neonatal:",
		"Asfiksia",
		"Trauma Kelahiran",
		"BBLR",
		"Tetanus Neonatorum",
		"Kelainan Bawaan",
		"Covid-19",
		"Infeksi / Sepsis",
		"Komplikasi lainnya",
		"Bayi BBLR yang dilakukan perawatan metode kanguru",
		"Bayi baru lahir yang dilakukan IMD",
		"Bayi baru lahir yang dilakukan Skrining Hipertiroid Kongenital",
		// B. Bayi dan Anak Balita
		"Bayi dan Anak Balita",
		"Bayi Baru Lahir (0 – 28 hari)",
		"Bayi (29 hari – 11 bulan)",
		"Anak Balita (12 - 59 bulan)",
		"Balita Gizi Buruk",
		"Balita Gizi Buruk usia 0-5 bulan",
		"Balita Gizi Buruk usia 6-59 bulan",
		"Balita menggunakan Buku KIA",
		"Balita dilakukan skrining pertumbuhan dan perkembangan",
		"Skrining Pertumbuhan sesuai umur",
		"Skrining perkembangan sesuai umur",
		"Skrining keterlambatan bicara dan bahasa",
		"Assessment kelainan motoric",
		"Skrining Kelainan Perilaku",
		"Skrining Gangguan Pendengaran",
		"Skrining Gangguan Penglihatan",
		// 12. Bayi mendapat imunisasi, vitamin, profilaksis
		"Bayi mendapatkan imunisasi, Vitamin, dan Pengobatan Profilaksis:",
		"Hb 0",
		"BCG",
		"Polio 1,2,3",
		"DPT-HB-HiB 1,2,3,4",
		"IPV",
		"Campak-Rubela",
		"Vitamin A 100.000 SI (1 kali dalam setahun)",
		"Pemberian Komunikasi, Informasi dan Edukasi (KIE)",
		// 13. Bayi dari ibu HIV+
		"Bayi yang lahir dari Ibu HIV +",
		"Pemeriksaan Early Infant Diagnosis (EID)",
		"Pengobatan ARV bagi balita HIV+",
		"Pengobatan profilaksis kotrimoksazol",
		// 14. Bayi dari ibu Sifilis+
		"Bayi yang lahir dari Ibu Sifilis +",
		"Pemeriksaan Titer RPR",
		"Pengobatan dosis tunggal Benzatin Penicillin G",
		// 15. Bayi dari ibu Hepatitis+
		"Bayi yang lahir dari Ibu Hepatitis +",
		"Pemeriksaan serologis HBs Ag",
		"Pemberian Hb 0",
		"Pemberian Hb Ig",
		// 16. Anak balita 12-59 bulan mendapat imunisasi, vitamin, profilaksis
		"Anak Balita (12 – 59 bulan) mendapatkan Imunisasi, Vitamin, dan Pengobatan profilaksis:",
		"Campak-Rubela",
		"Vitamin A 200.000 SI (2kali dalam setahun)",
		"Anak balita mendapat obat pencegahan kecacingan 1 kali setahun",
		"Balita (0-59 bulan) terduga TBC/ kontak erat mendapat TPT",
		"Balita (0-59 bulan) TBC mendapat OAT",
		"Pemberian Komunikasi, Informasi dan Edukasi (KIE)",
		// 17. Balita gizi buruk perawatan
		"Balita Gizi Buruk mendapat perawatan",
		"Balita Gizi Buruk usia 0-5 bulan yang mendapat rawat inap",
		"Balita Gizi Buruk usia 6-59 bulan yang mendapat rawat inap",
		"Balita Gizi Buruk usia 6-59 bulan yang mendapat rawat jalan",
	}

	rows := make([]JenisKegiatanData, 0, len(jenis))
	for i, judul := range jenis {
		rows = append(rows, JenisKegiatanData{
			No:              i + 1,
			JenisKegiatan:   judul,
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
