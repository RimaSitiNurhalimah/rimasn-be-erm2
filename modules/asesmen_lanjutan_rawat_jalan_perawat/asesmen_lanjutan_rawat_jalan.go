package asesmenlanjutanrawatjalanperawat

import "time"

type AsesmenLanjutanRawatJalanPerawat struct {
	ID                      string    `json:"id" gorm:"primaryKey;type:char(14)"`
	IDAsesmenLanjutanDokter string    `json:"id_asesmen_lanjutan_dokter" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text"`
	NoRM                    string    `json:"no_rm" gorm:"type:text"`
	Tanggal                 string    `json:"tanggal" gorm:"type:text"`
	Jam                     string    `json:"jam" gorm:"type:text"`
	PemeriksaanFisik        string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	Keterangan              string    `json:"keterangan" gorm:"type:text"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

// AsesmenLanjutanRawatJalanPerawatCreate adalah struktur untuk membuat asesmen baru
type AsesmenLanjutanRawatJalanPerawatCreate struct {
	IDAsesmenLanjutanDokter string    `json:"id_asesmen_lanjutan_dokter" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text"`
	NoRM                    string    `json:"no_rm" gorm:"type:text"`
	Tanggal                 string    `json:"tanggal" gorm:"type:text"`
	Jam                     string    `json:"jam" gorm:"type:text"`
	PemeriksaanFisik        string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	Keterangan              string    `json:"keterangan" gorm:"type:text"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
}

// AsesmenLanjutanRawatJalanPerawatUpdate adalah struktur untuk update asesmen
type AsesmenLanjutanRawatJalanPerawatUpdate struct {
	ID                      string `json:"id" binding:"required"`
	IDAsesmenLanjutanDokter string `json:"id_asesmen_lanjutan_dokter" gorm:"type:text"`
	NoRegistrasi            string `json:"no_registrasi" gorm:"type:text"`
	NoRM                    string `json:"no_rm" gorm:"type:text"`
	Tanggal                 string `json:"tanggal" gorm:"type:text"`
	Jam                     string `json:"jam" gorm:"type:text"`
	PemeriksaanFisik        string `json:"pemeriksaan_fisik" gorm:"type:text"`
	Keterangan              string `json:"keterangan" gorm:"type:text"`
}

// TableName mengembalikan nama tabel untuk GORM
func (AsesmenLanjutanRawatJalanPerawat) TableName() string {
	return "erm.asesmen_lanjutan_rawat_jalan_perawat"
}

/*
Contoh JSON untuk Create Asesmen Lanjutan Rawat Jalan Perawat:

{
  "id_asesmen_lanjutan_dokter": "20240115083000",
  "no_registrasi": "REG001",
  "no_rm": "123456789",
  "tanggal": "2024-01-15",
  "jam": "08:30",
  "pemeriksaan_fisik": "Keadaan umum baik, kesadaran compos mentis, tekanan darah 120/80 mmHg",
  "keterangan": "Pasien dalam kondisi stabil, dapat melanjutkan terapi"
}
*/
