package billingsarana

import "time"

type BillingSarana struct {
	ID                string    `json:"id" gorm:"primaryKey;type:char(14)"`
	IDBilling         string    `json:"id_billing" gorm:"type:char(14)"`
	NamaPasien        string    `json:"nama_pasien"`
	NoRegistrasi      string    `json:"no_registrasi"`
	KdInstalasi       int64     `json:"kd_instalasi"`
	NamaInstalasi     string    `json:"nama_instalasi"`
	KodeTindakan      string    `json:"kode_tindakan"`
	DeskripsiTindakan string    `json:"deskripsi_tindakan"`
	Nominal           float64   `json:"nominal"`
	TanggalBilling    string    `json:"tanggal_billing"`
	JamLayanan        string    `json:"jam_layanan" gorm:"column:jam_layanan;type:varchar(30)"`
	CaraBayar         string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(30)"`
	CreatedAt         time.Time `json:"_"`
	UpdatedAt         time.Time `json:"_"`
}

type BillingSaranaCreate struct {
	IDBilling         string  `json:"id_billing"`
	KdInstalasi       int64   `json:"kd_instalasi"`
	NamaPasien        string  `json:"nama_pasien"`
	NoRegistrasi      string  `json:"no_registrasi"`
	NamaInstalasi     string  `json:"nama_instalasi"`
	KodeTindakan      string  `json:"kode_tindakan"`
	DeskripsiTindakan string  `json:"deskripsi_tindakan"`
	Nominal           float64 `json:"nominal"`
	TanggalBilling    string  `json:"tanggal_billing"`
	JamLayanan        string  `json:"jam_layanan"`
	CaraBayar         string  `json:"cara_bayar"`
}

type BillingSaranaEdit struct {
	ID                string  `json:"id"`
	IDBilling         string  `json:"id_billing"`
	KdInstalasi       int64   `json:"kd_instalasi"`
	NamaPasien        string  `json:"nama_pasien"`
	NoRegistrasi      string  `json:"no_registrasi"`
	NamaInstalasi     string  `json:"nama_instalasi"`
	KodeTindakan      string  `json:"kode_tindakan"`
	DeskripsiTindakan string  `json:"deskripsi_tindakan"`
	Nominal           float64 `json:"nominal"`
	TanggalBilling    string  `json:"tanggal_billing"`
	JamLayanan        string  `json:"jam_layanan"`
	CaraBayar         string  `json:"cara_bayar"`
}
