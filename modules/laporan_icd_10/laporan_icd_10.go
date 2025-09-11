package laporan_icd_10

// Struktur untuk response laporan ICD-10 morbiditas pasien rawat inap per kelompok umur
type LaporanIcd10Response struct {
	Data       []LaporanIcd10Data `json:"data"`
	Pagination PaginationData     `json:"pagination"`
	Total      TotalData          `json:"total"`
}

type LaporanIcd10Data struct {
	No                       int                `json:"no"`
	KodeIcd10                string             `json:"kode_icd_10"`
	DiagnosisPenyakit        string             `json:"diagnosis_penyakit"`
	KelompokUmur             []KelompokUmurData `json:"kelompok_umur"`
	JumlahPasienHidupDanMati JumlahPasienData   `json:"jumlah_pasien_hidup_dan_mati"`
	JumlahPasienKeluarMati   JumlahPasienData   `json:"jumlah_pasien_keluar_mati"`
}

type KelompokUmurData struct {
	GolonganBerdasarkanUmur  string           `json:"golongan_berdasarkan_umur"`
	JumlahPasienHidupDanMati JumlahPasienData `json:"jumlah_pasien_hidup_dan_mati"`
	JumlahPasienKeluarMati   JumlahPasienData `json:"jumlah_pasien_keluar_mati"`
}

type JumlahPasienData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}

type PaginationData struct {
	CurrentPage  int  `json:"current_page"`
	TotalPages   int  `json:"total_pages"`
	TotalItems   int  `json:"total_items"`
	ItemsPerPage int  `json:"items_per_page"`
	HasNext      bool `json:"has_next"`
	HasPrev      bool `json:"has_prev"`
}

type TotalData struct {
	TotalHidupDanMati JumlahPasienData `json:"total_hidup_dan_mati"`
	TotalKeluarMati   JumlahPasienData `json:"total_keluar_mati"`
}
