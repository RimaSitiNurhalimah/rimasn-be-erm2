package berkasdigital

import "time"

type BerkasDigital struct {
	ID               string    `json:"id"`
	Judul            string    `json:"judul"`
	Keterangan       string    `json:"keterangan"`
	File             string    `json:"file"`
	UrlFile          string    `json:"url_file"`
	NoRm             string    `json:"no_rm"`
	NoRegistrasi     string    `json:"no_registrasi"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis string    `json:"nama_petugas_nedis"`
	TipePetugasMedis string    `json:"tipe_petugas_medis"`
	KdUnitLayanan    int64     `json:"kd_unit_layanan"`
	NamaUnitLayanan  string    `json:"nama_unit_layanan"`
	KdInstalasi      int64     `json:"kd_instalasi"`
	NamaInstalasi    string    `json:"nama_instalasi"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type BerkasDigitalCreate struct {
	Judul            string `json:"judul"`
	Keterangan       string `json:"keterangan"`
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdUnitLayanan    int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan  string `json:"nama_unit_layanan"`
	KdInstalasi      int64  `json:"kd_instalasi"`
	NamaInstalasi    string `json:"nama_instalasi"`
}

type BerkasDigitalUpdate struct {
	ID               string `json:"id"`
	Judul            string `json:"judul"`
	Keterangan       string `json:"keterangan"`
	NoRm             string `json:"no_rm"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdUnitLayanan    int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan  string `json:"nama_unit_layanan"`
	KdInstalasi      int64  `json:"kd_instalasi"`
	NamaInstalasi    string `json:"nama_instalasi"`
}
