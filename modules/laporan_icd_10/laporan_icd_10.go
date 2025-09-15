package laporan_icd_10

// Struktur untuk response laporan ICD-10 morbiditas pasien rawat inap per kelompok umur
type LaporanIcd10Response struct {
	Data     []LaporanIcd10Data `json:"data"`
	TotalRow int                `json:"total_row"`
	Total    TotalData          `json:"total"`
}

type LaporanIcd10Data struct {
	No                     int                `json:"no"`
	KodeIcd10              string             `json:"kode_icd_10"`
	DiagnosisPenyakit      string             `json:"diagnosis_penyakit"`
	KelompokUmurHidupMati  []KelompokUmurData `json:"kelompok_umur_hidup_mati"`
	JumlahPasienHidup      JumlahPasienData   `json:"jumlah_pasien_hidup"`
	JumlahPasienKeluarMati JumlahPasienData   `json:"jumlah_pasien_keluar_mati"`
}

type KelompokUmurData struct {
	GolonganBerdasarkanUmur string           `json:"golongan_berdasarkan_umur"`
	JumlahPasien            JumlahPasienData `json:"jumlah_pasien"`
}

type KelompokUmurMatiData struct {
	GolonganBerdasarkanUmur string           `json:"golongan_berdasarkan_umur"`
	JumlahPasienKeluarMati  JumlahPasienData `json:"jumlah_pasien_keluar_mati"`
}

type JumlahPasienData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}

type TotalData struct {
	TotalHidup      JumlahPasienData `json:"total_hidup"`
	TotalKeluarMati JumlahPasienData `json:"total_keluar_mati"`
}

type KategoriKematianData struct {
	KodeInstalasi          int                `json:"kode_instalasi"`
	NamaInstalasi          string             `json:"nama_instalasi"`
	JumlahPasienKeluarMati JumlahPasienData   `json:"jumlah_pasien_keluar_mati"`
	KelompokUmurKematian   []KelompokUmurData `json:"kelompok_umur_kematian"`
}

type LaporanIcd10ResponseExtended struct {
	Data     []LaporanIcd10Data `json:"data"`
	TotalRow int                `json:"total_row"`
	Total    TotalData          `json:"total"`
}
