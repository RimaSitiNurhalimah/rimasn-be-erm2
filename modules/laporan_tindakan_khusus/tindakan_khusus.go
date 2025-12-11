package laporantindakankhusus

// LaporanTindakanKhususResponse struktur untuk laporan tindakan khusus
type LaporanTindakanKhususResponse struct {
	BulanTahun string              `json:"bulan_tahun"`
	Data       []JenisKegiatanData `json:"data"`
	TotalRow   int                 `json:"total_row"`
}

// JenisKegiatanData data untuk setiap jenis kegiatan
type JenisKegiatanData struct {
	No            int    `json:"no"`
	JenisKegiatan string `json:"jenis_kegiatan"`
	Jumlah        int    `json:"jumlah"`
}

// RequestFilter filter untuk laporan
type RequestFilter struct {
	Bulan int `json:"bulan" form:"bulan" binding:"required"`
	Tahun int `json:"tahun" form:"tahun" binding:"required"`
}
