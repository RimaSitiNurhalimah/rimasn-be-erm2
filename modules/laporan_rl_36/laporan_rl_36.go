package laporanrl36

import (
	"github.com/gin-gonic/gin"
)

// RequestFilter untuk parameter laporan RL 3.6
type RequestFilter struct {
	Bulan int `json:"bulan"`
	Tahun int `json:"tahun"`
}

// Struktur kolom sesuai tabel RL 3.6
type KolomRujukanMedis struct {
	RumahSakit  int `json:"rumah_sakit"`
	Bidan       int `json:"bidan"`
	Puskesmas   int `json:"puskesmas"`
	FaskesLain  int `json:"faskes_lainnya"`
	JumlahHidup int `json:"jumlah_hidup"`
	JumlahMati  int `json:"jumlah_mati"`
	Total       int `json:"total_rujukan_medis"`
}

type KolomRingkas struct {
	JumlahHidup int `json:"jumlah_hidup"`
	JumlahMati  int `json:"jumlah_mati"`
	Total       int `json:"total"`
}

// Satu baris data RL 3.6
type JenisKegiatanData struct {
	No              int               `json:"no"`
	JenisKegiatan   string            `json:"jenis_kegiatan"`
	RujukanMedis    KolomRujukanMedis `json:"rujukan_medis"`
	RujukanNonMedis KolomRingkas      `json:"rujukan_non_medis"`
	NonRujukan      KolomRingkas      `json:"non_rujukan"`
	Dirujuk         int               `json:"dirujuk"`
}

// Response RL 3.6
type LaporanRL36Response struct {
	BulanTahun string              `json:"bulan_tahun"`
	Data       []JenisKegiatanData `json:"data"`
	TotalRow   int                 `json:"total_row"`
}

// Service
type LaporanRL36Service interface {
	GenerateLaporanRL36(filter RequestFilter) (*LaporanRL36Response, error)
}

// Controller
type LaporanRL36Controller interface {
	GetLaporanRL36(ctx *gin.Context)
}

// Server
type LaporanRL36Server interface {
	Init()
}
