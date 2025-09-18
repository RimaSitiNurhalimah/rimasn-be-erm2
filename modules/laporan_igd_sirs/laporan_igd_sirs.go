package laporanigdsirs

import (
	"time"
)

// LaporanIgdSirsRL33Response struktur untuk laporan RL 3.3
type LaporanIgdSirsRL33Response struct {
	BulanTahun string               `json:"bulan_tahun"`
	Data       []JenisPelayananData `json:"data"`
}

// JenisPelayananData data untuk setiap jenis pelayanan
type JenisPelayananData struct {
	No             int              `json:"no"`
	JenisPelayanan string           `json:"jenis_pelayanan"`
	TotalPasien    TotalPasienData  `json:"total_pasien"`
	TindakLanjut   TindakLanjutData `json:"tindak_lanjut_pelayanan"`
	MatiDiIgd      MatiDiIgdData    `json:"mati_di_igd"`
	DOA            DOAData          `json:"doa"`
	LukaLuka       LukaLukaData     `json:"luka_luka"`
	FalseEmergency int              `json:"false_emergency"`
}

// TotalPasienData data total pasien
type TotalPasienData struct {
	Rujukan    int `json:"rujukan"`
	NonRujukan int `json:"non_rujukan"`
	Total      int `json:"total"`
}

// TindakLanjutData data tindak lanjut pelayanan
type TindakLanjutData struct {
	Dirawat int `json:"dirawat"`
	Dirujuk int `json:"dirujuk"`
	Pulang  int `json:"pulang"`
	Total   int `json:"total"`
}

// MatiDiIgdData data pasien yang mati di IGD
type MatiDiIgdData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}

// DOAData data pasien DOA (Dead on Arrival)
type DOAData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}

// LukaLukaData data pasien dengan luka-luka
type LukaLukaData struct {
	LakiLaki  int `json:"laki_laki"`
	Perempuan int `json:"perempuan"`
	Total     int `json:"total"`
}

// TotalData data total keseluruhan
type TotalData struct {
	TotalPasien    TotalPasienData  `json:"total_pasien"`
	TindakLanjut   TindakLanjutData `json:"tindak_lanjut_pelayanan"`
	MatiDiIgd      MatiDiIgdData    `json:"mati_di_igd"`
	DOA            DOAData          `json:"doa"`
	LukaLuka       LukaLukaData     `json:"luka_luka"`
	FalseEmergency int              `json:"false_emergency"`
}

// RequestFilter filter untuk laporan
type RequestFilter struct {
	Bulan int `json:"bulan" form:"bulan" binding:"required"`
	Tahun int `json:"tahun" form:"tahun" binding:"required"`
}

// PasienIgdData data pasien IGD untuk laporan
type PasienIgdData struct {
	NoRegistrasi        string    `json:"no_registrasi"`
	JenisKelamin        string    `json:"jenis_kelamin"`
	TanggalLahir        string    `json:"tanggal_lahir"`
	StatusKedatangan    bool      `json:"status_kedatangan"`
	StatusPulang        string    `json:"status_pulang"`
	TanggalMeninggal    string    `json:"tanggal_meninggal"`
	NomorSuratMeninggal string    `json:"nomor_surat_meninggal"`
	TanggalPulang       string    `json:"tanggal_pulang"`
	Keterangan          string    `json:"keterangan"`
	StatusLayanan       string    `json:"status_layanan"`
	SelesaiDengan       string    `json:"selesai_dengan"`
	CreatedAt           time.Time `json:"created_at"`
}

// TriaseData data triase untuk laporan
type TriaseData struct {
	NoRegistrasi   string    `json:"no_registrasi"`
	JenisKelamin   string    `json:"jenis_kelamin"`
	KategoriTriase string    `json:"kategori_triase"`
	JenisKasus     string    `json:"jenis_kasus"`
	JenisLayanan   string    `json:"jenis_layanan"`
	Anamnesa       string    `json:"anamnesa"`
	Diagnosa       string    `json:"diagnosa"`
	SaatDatang     string    `json:"saat_datang"`
	CreatedAt      time.Time `json:"created_at"`
}

// SpriData data SPRI untuk laporan
type SpriData struct {
	NoRegistrasi string `json:"no_registrasi"`
	NoSpri       string `json:"no_spri"`
	TglSpri      string `json:"tgl_spri"`
}
