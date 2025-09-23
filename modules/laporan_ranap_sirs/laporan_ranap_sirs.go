package laporanranapsirs

import (
	"time"
)

// LaporanRanapSirsRL32Response struktur untuk laporan RL 3.2
type LaporanRanapSirsRL32Response struct {
	BulanTahun string                    `json:"bulan_tahun"`
	Data       []JenisPelayananRanapData `json:"data"`
	TotalRow   int                       `json:"total_row"`
}

// PaginationData struktur untuk pagination
type PaginationData struct {
	TotalRow int `json:"total_row"`
	Page     int `json:"page"`
	Limit    int `json:"limit"`
}

// JenisPelayananRanapData data untuk setiap jenis pelayanan rawat inap
type JenisPelayananRanapData struct {
	No                        int                      `json:"no"`
	JenisPelayanan            string                   `json:"jenis_pelayanan"`
	PasienAwalBulan           int                      `json:"pasien_awal_bulan"`
	PasienMasuk               int                      `json:"pasien_masuk"`
	PasienPindahan            int                      `json:"pasien_pindahan"`
	Dipindahkan               int                      `json:"dipindahkan"`
	PasienKeluarHidup         int                      `json:"pasien_keluar_hidup"`
	PasienLakiLakiKeluarMati  PasienKeluarMatiData     `json:"pasien_laki_laki_keluar_mati"`
	PasienPerempuanKeluarMati PasienKeluarMatiData     `json:"pasien_perempuan_keluar_mati"`
	JumlahLamaDirawat         int                      `json:"jumlah_lama_dirawat"`
	PasienAkhirBulan          int                      `json:"pasien_akhir_bulan"`
	JumlahHariPerawatan       int                      `json:"jumlah_hari_perawatan"`
	RincianHariPerawatan      RincianHariPerawatanData `json:"rincian_hari_perawatan_per_kelas"`
	JumlahAlokasiTempatTidur  int                      `json:"jumlah_alokasi_tempat_tidur_awal_bulan"`
}

// PasienKeluarMatiData data pasien yang keluar mati
type PasienKeluarMatiData struct {
	Kurang48Jam int `json:"kurang_48_jam"`
	Lebih48Jam  int `json:"lebih_48_jam"`
	Total       int `json:"total"`
}

// RincianHariPerawatanData data rincian hari perawatan per kelas
type RincianHariPerawatanData struct {
	VVIP        int `json:"vvip"`
	VIP         int `json:"vip"`
	KelasI      int `json:"kelas_i"`
	KelasII     int `json:"kelas_ii"`
	KelasIII    int `json:"kelas_iii"`
	KelasKhusus int `json:"kelas_khusus"`
	Total       int `json:"total"`
}

// RequestFilter filter untuk laporan
type RequestFilter struct {
	Bulan int `json:"bulan" form:"bulan" binding:"required"`
	Tahun int `json:"tahun" form:"tahun" binding:"required"`
}

// PasienRawatInapData data pasien rawat inap untuk laporan
type PasienRawatInapData struct {
	NoRegistrasi      string    `json:"no_registrasi"`
	JenisKelamin      string    `json:"jenis_kelamin"`
	TanggalRegistrasi string    `json:"tanggal_registrasi"`
	TanggalPulang     string    `json:"tanggal_pulang"`
	TanggalMeninggal  string    `json:"tanggal_meninggal"`
	StatusPulang      string    `json:"status_pulang"`
	StatusLayanan     string    `json:"status_layanan"`
	SelesaiDengan     string    `json:"selesai_dengan"`
	UnitLayanan       string    `json:"unit_layanan"`
	NamaInstalasi     string    `json:"nama_instalasi"`
	Kelas             string    `json:"kelas"`
	KategoriKamar     string    `json:"kategori_kamar"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
