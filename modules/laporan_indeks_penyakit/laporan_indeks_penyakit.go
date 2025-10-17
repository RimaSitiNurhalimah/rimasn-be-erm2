package laporanindekspenyakit

type LaporanIndeksPenyakit struct {
	NoUrut             int      `json:"no_urut"`
	NoRm               string   `json:"no_rm"`
	NamaPasien         string   `json:"nama_pasien"`
	Umur               string   `json:"umur"`
	JenisKelamin       string   `json:"jenis_kelamin"`
	Kodya              string   `json:"kodya"`
	SMF                string   `json:"smf"`
	KdUnitLayanan      int64    `json:"kd_unit_layanan"`
	UnitLayanan        string   `json:"unit_layanan"`
	NamaInstalasi      string   `json:"nama_instalasi"`
	Masuk              string   `json:"masuk"`
	Keluar             string   `json:"keluar"`
	Lama               int      `json:"lama"`
	CaraKeluar         string   `json:"cara_keluar"`
	DiagnosaUtama      string   `json:"diagnosa_utama"`
	DiagnosaSekunder   []string `json:"diagnosa_sekunder"`
	DiagnosaKomplikasi string   `json:"diagnosa_komplikasi"`
	PenyebabLuarCedera string   `json:"penyebab_luar_cedera"`
	ICD9CM             []string `json:"icd_9_cm"`
	SebabKematian      string   `json:"sebab_kematian"`
}

type FilterLaporan struct {
	CaraBayar     string `json:"cara_bayar"`
	KdInstalasi   string `json:"kd_instalasi"`
	KdUnitLayanan string `json:"kd_unit_layanan"`
	UnitLayanan   string `json:"unit_layanan"`
	TanggalAwal   string `json:"tanggal_awal"`
	TanggalAkhir  string `json:"tanggal_akhir"`
	Search        string `json:"search"`
	Page          int    `json:"page"`
	Limit         int    `json:"limit"`
}

type ResponseLaporan struct {
	Data       []LaporanIndeksPenyakit `json:"data"`
	TotalData  int64                   `json:"total_data"`
	TotalPages int                     `json:"total_pages"`
	Page       int                     `json:"page"`
	Limit      int                     `json:"limit"`
}

type ResponseLaporanAll struct {
	Data      []LaporanIndeksPenyakit `json:"data"`
	TotalData int64                   `json:"total_data"`
}

type DiagnosaData struct {
	KdICD10   string `json:"kd_icd_10"`
	NamaICD10 string `json:"nama_icd_10"`
	Kategori  string `json:"kategori"`
}

type TindakanData struct {
	KdICD9   string `json:"kd_icd_9"`
	NamaICD9 string `json:"nama_icd_9"`
	Kategori string `json:"kategori"`
}
