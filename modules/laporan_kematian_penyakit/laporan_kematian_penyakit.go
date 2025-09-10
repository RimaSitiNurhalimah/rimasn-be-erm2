package laporan_kematian_penyakit

// Struktur untuk response laporan 10 besar kematian penyakit
type LaporanKematianPenyakitResponse struct {
	Data []LaporanKematianPenyakitData `json:"data"`
}

type LaporanKematianPenyakitData struct {
	No                       int              `json:"no"`
	KelompokIcd10            string           `json:"kelompok_icd_10"`
	DiagnosaPenyakit         string           `json:"diagnosa_penyakit"`
	JumlahPasienHidupDanMati JumlahPasienData `json:"jumlah_pasien_hidup_dan_mati"`
	JumlahPasienKeluarMati   JumlahPasienData `json:"jumlah_pasien_keluar_mati"`
}

type JumlahPasienData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}
