package pengkajian_non_bedah

import "time"

type PengkajianNonBedah struct {
	ID                        string    `json:"id" gorm:"primaryKey type:char(14)"`
	NoRegistrasi              string    `json:"no_registrasi" gorm:"type:text"`
	NoRm                      string    `json:"no_rm" gorm:"type:text"`
	KeluhanUtama              string    `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitSekarang   string    `json:"riwayat_penyakit_sekarang" gorm:"type:text"`
	RiwayatPenyakitSebelumnya string    `json:"riwayat_penyakit_sebelumnya" gorm:"type:text"`
	RiwayatPengobatan         string    `json:"riwayat_pengobatan" gorm:"type:text"`
	PemeriksaanFisik          string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	Laboratorium              string    `json:"laboratorium" gorm:"type:text"`
	Darah                     string    `json:"darah" gorm:"type:text"`
	Hb                        string    `json:"hb" gorm:"type:text"`
	Htc                       string    `json:"htc" gorm:"type:text"`
	Urine                     string    `json:"urine" gorm:"type:text"`
	Leuku                     string    `json:"leuku" gorm:"type:text"`
	Astrub                    string    `json:"astrub" gorm:"type:text"`
	PemeriksaanLain           string    `json:"pemeriksaan_lain" gorm:"type:text"`
	Radiologi                 string    `json:"radiologi" gorm:"type:text"`
	Ekspertise                string    `json:"ekspertise" gorm:"type:text"`
	Diagnosa                  string    `json:"diagnosa" gorm:"type:text"`
	Terapi                    string    `json:"terapi" gorm:"type:text"`
	Konsultasi                string    `json:"konsultasi" gorm:"type:text"`
	TindakLanjut              string    `json:"tindak_lanjut" gorm:"type:text"`
	LainLain                  string    `json:"lain_lain" gorm:"type:text"`
	KeadaanSaatPulang         string    `json:"keadaan_saat_pulang" gorm:"type:text"`
	KDDokter                  int       `json:"kd_dokter" gorm:"type:int"`
	NamaDokter                string    `json:"nama_dokter" gorm:"type:text"`
	FotoKepalaLeher           string    `json:"foto_kepala_leher" gorm:"type:text"`
	FotoKepalaLeherURL        string    `json:"foto_kepala_leher_url" gorm:"type:text"`
	FotoThorax                string    `json:"foto_thorax" gorm:"type:text"`
	FotoThoraxURL             string    `json:"foto_thorax_url" gorm:"type:text"`
	FotoAbdomen               string    `json:"foto_abdomen" gorm:"type:text"`
	FotoAbdomenURL            string    `json:"foto_abdomen_url" gorm:"type:text"`
	FotoEkstremitas           string    `json:"foto_ekstremitas" gorm:"type:text"`
	FotoEkstremitasURL        string    `json:"foto_ekstremitas_url" gorm:"type:text"`
	FotoRefleksKiri           string    `json:"foto_refleks_kiri" gorm:"type:text"`
	FotoRefleksKiriURL        string    `json:"foto_refleks_kiri_url" gorm:"type:text"`
	FotoRefleksKanan          string    `json:"foto_refleks_kanan" gorm:"type:text"`
	FotoRefleksKananURL       string    `json:"foto_refleks_kanan_url" gorm:"type:text"`
	FotoGenitalis             string    `json:"foto_genitalis" gorm:"type:text"`
	FotoGenitalisURL          string    `json:"foto_genitalis_url" gorm:"type:text"`
	CreatedAt                 time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CreatePengkajianNonBedah struct {
	NoRegistrasi              string `json:"no_registrasi"`
	NoRm                      string `json:"no_rm"`
	KeluhanUtama              string `json:"keluhan_utama"`
	RiwayatPenyakitSekarang   string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitSebelumnya string `json:"riwayat_penyakit_sebelumnya"`
	RiwayatPengobatan         string `json:"riwayat_pengobatan"`
	PemeriksaanFisik          string `json:"pemeriksaan_fisik"`
	Hb                        string `json:"hb"`
	Htc                       string `json:"htc"`
	Urine                     string `json:"urine"`
	Leuku                     string `json:"leuku"`
	Astrub                    string `json:"astrub"`
	PemeriksaanLain           string `json:"pemeriksaan_lain"`
	Radiologi                 string `json:"radiologi"`
	Ekspertise                string `json:"ekspertise"`
	Diagnosa                  string `json:"diagnosa"`
	Terapi                    string `json:"terapi"`
	Konsultasi                string `json:"konsultasi"`
	TindakLanjut              string `json:"tindak_lanjut"`
	LainLain                  string `json:"lain_lain"`
	KeadaanSaatPulang         string `json:"keadaan_saat_pulang"`
	KDDokter                  int    `json:"kd_dokter"`
	NamaDokter                string `json:"nama_dokter"`
	FotoKepalaLeher           string `json:"foto_kepala_leher"`
	FotoKepalaLeherURL        string `json:"foto_kepala_leher_url"`
	FotoThorax                string `json:"foto_thorax"`
	FotoThoraxURL             string `json:"foto_thorax_url"`
	FotoAbdomen               string `json:"foto_abdomen"`
	FotoAbdomenURL            string `json:"foto_abdomen_url"`
	FotoEkstremitas           string `json:"foto_ekstremitas"`
	FotoEkstremitasURL        string `json:"foto_ekstremitas_url"`
	FotoRefleksKiri           string `json:"foto_refleks_kiri"`
	FotoRefleksKiriURL        string `json:"foto_refleks_kiri_url"`
	FotoRefleksKanan          string `json:"foto_refleks_kanan"`
	FotoRefleksKananURL       string `json:"foto_refleks_kanan_url"`
	FotoGenitalis             string `json:"foto_genitalis"`
	FotoGenitalisURL          string `json:"foto_genitalis_url"`
}

type PengkajianNonBedahUpdate struct {
	ID                        string `json:"id" gorm:"primaryKey type:char(14)"`
	KeluhanUtama              string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitSekarang   string `json:"riwayat_penyakit_sekarang" gorm:"type:text"`
	RiwayatPenyakitSebelumnya string `json:"riwayat_penyakit_sebelumnya" gorm:"type:text"`
	RiwayatPengobatan         string `json:"riwayat_pengobatan" gorm:"type:text"`
	PemeriksaanFisik          string `json:"pemeriksaan_fisik" gorm:"type:text"`
	Laboratorium              string `json:"laboratorium" gorm:"type:text"`
	Darah                     string `json:"darah" gorm:"type:text"`
	Hb                        string `json:"hb" gorm:"type:text"`
	Htc                       string `json:"htc" gorm:"type:text"`
	Urine                     string `json:"urine" gorm:"type:text"`
	Leuku                     string `json:"leuku" gorm:"type:text"`
	Astrub                    string `json:"astrub" gorm:"type:text"`
	PemeriksaanLain           string `json:"pemeriksaan_lain" gorm:"type:text"`
	Radiologi                 string `json:"radiologi" gorm:"type:text"`
	Ekspertise                string `json:"ekspertise" gorm:"type:text"`
	Diagnosa                  string `json:"diagnosa" gorm:"type:text"`
	Terapi                    string `json:"terapi" gorm:"type:text"`
	Konsultasi                string `json:"konsultasi" gorm:"type:text"`
	TindakLanjut              string `json:"tindak_lanjut" gorm:"type:text"`
	LainLain                  string `json:"lain_lain" gorm:"type:text"`
	KeadaanSaatPulang         string `json:"keadaan_saat_pulang" gorm:"type:text"`
	KDDokter                  int    `json:"kd_dokter" gorm:"type:int"`
	NamaDokter                string `json:"nama_dokter" gorm:"type:text"`
	FotoKepalaLeher           string `json:"foto_kepala_leher" gorm:"type:text"`
	FotoKepalaLeherURL        string `json:"foto_kepala_leher_url" gorm:"type:text"`
	FotoThorax                string `json:"foto_thorax" gorm:"type:text"`
	FotoThoraxURL             string `json:"foto_thorax_url" gorm:"type:text"`
	FotoAbdomen               string `json:"foto_abdomen" gorm:"type:text"`
	FotoAbdomenURL            string `json:"foto_abdomen_url" gorm:"type:text"`
	FotoEkstremitas           string `json:"foto_ekstremitas" gorm:"type:text"`
	FotoEkstremitasURL        string `json:"foto_ekstremitas_url" gorm:"type:text"`
	FotoRefleksKiri           string `json:"foto_refleks_kiri" gorm:"type:text"`
	FotoRefleksKiriURL        string `json:"foto_refleks_kiri_url" gorm:"type:text"`
	FotoRefleksKanan          string `json:"foto_refleks_kanan" gorm:"type:text"`
	FotoRefleksKananURL       string `json:"foto_refleks_kanan_url" gorm:"type:text"`
	FotoGenitalis             string `json:"foto_genitalis" gorm:"type:text"`
	FotoGenitalisURL          string `json:"foto_genitalis_url" gorm:"type:text"`
}
