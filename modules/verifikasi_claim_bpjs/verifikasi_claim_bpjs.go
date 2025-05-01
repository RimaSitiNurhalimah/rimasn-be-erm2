package verifikasiclaimbpjs

import "time"

type VerifikasiClaimBPJS struct {
	ID                       string    `json:"id" gorm:"primaryKey"`
	NamaPasien               string    `json:"nama_pasien" gorm:"type:text"`
	NoSep                    string    `json:"no_sep" gorm:"type:text"`
	NoRm                     string    `json:"no_rm" gorm:"type:text"`
	TglPelayanan             string    `json:"tgl_pelayanan" gorm:"type:text"`
	HalKonfirmasi            string    `json:"hal_konfirmasi" gorm:"type:text"`
	HasilKonfirmasi          string    `json:"hasil_konfirmasi" gorm:"type:text"`
	KdPetugasVerifikator     int64     `json:"kd_petugas_verifikator" gorm:"type:int"`
	NamaPetugasVerifikator   string    `json:"nama_petugas_verifikator" gorm:"type:text"`
	TanggalInput             string    `json:"tanggal_input" gorm:"type:text"`
	KDMemberikanKonfirmasi   int64     `json:"kd_memberikan_konfirmasi" gorm:"type:int"`
	NamaMemberikanKonfirmasi string    `json:"nama_memberikan_konfirmasi" gorm:"type:text"`
	CreatedAt                time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt                time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type VerifikasiClaimBPJSCreate struct {
	NamaPasien               string    `json:"nama_pasien"`
	NoSep                    string    `json:"no_sep"`
	NoRm                     string    `json:"no_rm"`
	TglPelayanan             string    `json:"tgl_pelayanan"`
	HalKonfirmasi            string    `json:"hal_konfirmasi"`
	HasilKonfirmasi          string    `json:"hasil_konfirmasi"`
	KdPetugasVerifikator     int64     `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator   string    `json:"nama_petugas_verifikator"`
	TanggalInput             string    `json:"tanggal_input"`
	KDMemberikanKonfirmasi   int64     `json:"kd_memberikan_konfirmasi"`
	NamaMemberikanKonfirmasi string    `json:"nama_memberikan_konfirmasi"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type VerifikasiClaimBPJSUpdate struct {
	ID                       string `json:"id"`
	NamaPasien               string `json:"nama_pasien"`
	NoSep                    string `json:"no_sep"`
	NoRm                     string `json:"no_rm"`
	TglPelayanan             string `json:"tgl_pelayanan"`
	HalKonfirmasi            string `json:"hal_konfirmasi"`
	HasilKonfirmasi          string `json:"hasil_konfirmasi"`
	KdPetugasVerifikator     int64  `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator   string `json:"nama_petugas_verifikator"`
	TanggalInput             string `json:"tanggal_input"`
	KDMemberikanKonfirmasi   int64  `json:"kd_memberikan_konfirmasi"`
	NamaMemberikanKonfirmasi string `json:"nama_memberikan_konfirmasi"`
}
