package laporankemenkes

type LaporanKemenkes struct {
	KdICD10       string                      `json:"kd_icd_10"`
	JenisPenyakit string                      `json:"jenis_penyakit"`
	GolonganUmur  map[string]GolonganUmurData `json:"golongan_umur"`
	Total         int                         `json:"total"`
}

type GolonganUmurData struct {
	Laki      int `json:"L"`
	Perempuan int `json:"P"`
}

type FilterLaporan struct {
	KdICD10     []string `json:"kd_icd_10"`
	Bulan       int      `json:"bulan"`
	KdInstalasi string   `json:"kd_instalasi"`
}
