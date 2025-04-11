package laporankemenkes

type LaporanKemenkes struct {
	KdICD10       string                      `json:"kd_icd_10"`
	JenisPenyakit string                      `json:"jenis_penyakit"`
	GolonganUmur  map[string]GolonganUmurData `json:"golongan_umur"`
	Total         int                         `json:"total"`
	TotalL        int                         `json:"total_l"`
	TotalP        int                         `json:"total_p"`
}

type GolonganUmurData struct {
	Laki      int `json:"L"`
	Perempuan int `json:"P"`
}

type FilterLaporan struct {
    KdICD10     []string `json:"kd_icd_10"`
    Bulan       string   `json:"bulan"`      
    KdInstalasi int      `json:"kd_instalasi"` 
}