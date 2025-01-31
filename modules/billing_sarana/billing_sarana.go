package billingsarana

import "time"

type BillingSarana struct {
	ID                string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NamaPasien        string    `json:"nama_pasien"`
	NoRegistrasi      string    `json:"no_registrasi"`
	KdInstalasi       int64     `json:"kd_instalasi"`
	NamaInstalasi     string    `json:"nama_instalasi"`
	KodeTindakan      string    `json:"kode_tindakan"`
	DeskripsiTindakan string    `json:"deskripsi_tindakan"`
	Nominal           float64   `json:"nominal"`
	TanggalBilling    string    `json:"tanggal_billing"`
	JamLayanan        string    `json:"jam_layanan" gorm:"column:jam_layanan;type:varchar(30)"`
	CreatedAt         time.Time `json:"_"`
	UpdatedAt         time.Time `json:"_"`
}

type BillingSaranaCreate struct {
	KdInstalasi       int64   `json:"kd_instalasi"`
	NamaPasien        string  `json:"nama_pasien"`
	NoRegistrasi      string  `json:"no_registrasi"`
	NamaInstalasi     string  `json:"nama_instalasi"`
	KodeTindakan      string  `json:"kode_tindakan"`
	DeskripsiTindakan string  `json:"deskripsi_tindakan"`
	Nominal           float64 `json:"nominal"`
	TanggalBilling    string  `json:"tanggal_billing"`
	JamLayanan        string  `json:"jam_layanan"`
}

type BillingSaranaEdit struct {
	ID                string  `json:"id"`
	KdInstalasi       int64   `json:"kd_instalasi" binding:"required"`
	NamaPasien        string  `json:"nama_pasien" binding:"required"`
	NoRegistrasi      string  `json:"no_registrasi" binding:"required"`
	NamaInstalasi     string  `json:"nama_instalasi" binding:"required"`
	KodeTindakan      string  `json:"kode_tindakan" binding:"required"`
	DeskripsiTindakan string  `json:"deskripsi_tindakan" binding:"required"`
	Nominal           float64 `json:"nominal" binding:"required"`
	TanggalBilling    string  `json:"tanggal_billing" binding:"required"`
	JamLayanan        string  `json:"jam_layanan"`
}

