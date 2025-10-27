package PermintaanPemeriksaanRadiologiJantung

import (
	"time"
)

type PermintaanPemeriksaanRadiologiJantung struct {
	ID                                     string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                                   string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                                   string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis                       string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis                       string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                           string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                         int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                               string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                           string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                         int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan                                string    `json:"ruangan" gorm:"type:text"`
	NoHp                                   string    `json:"no_hp" gorm:"type:text"`
	Dokter                                 string    `json:"dokter" gorm:"type:text"`
	Klinis                                 string    `json:"klinis" gorm:"type:text"`
	Tanggal                                string    `json:"tanggal" gorm:"type:varchar(225)"`
	RontgenPolos                           string    `json:"rontgen_polos" gorm:"type:varchar(225)"`
	RontgenPolosLainnya                    string    `json:"rontgen_polos_lainnya" gorm:"type:text"`
	RontgenBahanKontras                    string    `json:"rontgen_bahan_kontras" gorm:"type:varchar(225)"`
	RontgenBahanKontrasLainnya             string    `json:"rontgen_bahan_kontras_lainnya" gorm:"type:text"`
	Usg                                    string    `json:"usg" gorm:"type:varchar(225)"`
	UsgLainnya                             string    `json:"usg_lainnya" gorm:"type:text"`
	CtScanKontras                          string    `json:"ct_scan_kontras" gorm:"type:varchar(225)"`
	CtScanKontrasLainnya                   string    `json:"ct_scan_kontras_lainnya" gorm:"type:text"`
	MagneticResonanceImagingKontras        string    `json:"magnetic_resonance_imaging_kontras" gorm:"type:varchar(225)"`
	MagneticResonanceImagingKontrasLainnya string    `json:"magnetic_resonance_imaging_kontras_lainnya" gorm:"type:text"`
	MultiSliceComputer                     string    `json:"multi_slice_computer" gorm:"type:varchar(225)"`
	MsctLainnya                            string    `json:"msct_lainnya" gorm:"type:text"`
	LainLain                               string    `json:"lain_lain" gorm:"type:text"`
	Urium                                  string    `json:"urium" gorm:"type:text"`
	CreatedAt                              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PermintaanPemeriksaanRadiologiJantungCreate struct {
	Nama                                   string `json:"nama"`
	NoRm                                   string `json:"no_rm"`
	NamaPetugasMedis                       string `json:"nama_petugas_medis"`
	TipePetugasMedis                       string `json:"tipe_petugas_medis"`
	NoRegistrasi                           string `json:"no_registrasi"`
	KdPetugasMedis                         int64  `json:"kd_petugas_medis"`
	TglLahir                               string `json:"tgl_lahir"`
	JenisKelamin                           string `json:"jenis_kelamin"`
	KdJenisKelamin                         int64  `json:"kd_jenis_kelamin"`
	Ruangan                                string `json:"ruangan"`
	NoHp                                   string `json:"no_hp"`
	Dokter                                 string `json:"dokter"`
	Klinis                                 string `json:"klinis"`
	Tanggal                                string `json:"tanggal"`
	RontgenPolos                           string `json:"rontgen_polos"`
	RontgenPolosLainnya                    string `json:"rontgen_polos_lainnya"`
	RontgenBahanKontras                    string `json:"rontgen_bahan_kontras"`
	RontgenBahanKontrasLainnya             string `json:"rontgen_bahan_kontras_lainnya"`
	Usg                                    string `json:"usg"`
	UsgLainnya                             string `json:"usg_lainnya"`
	CtScanKontras                          string `json:"ct_scan_kontras"`
	CtScanKontrasLainnya                   string `json:"ct_scan_kontras_lainnya"`
	MagneticResonanceImagingKontras        string `json:"magnetic_resonance_imaging_kontras"`
	MagneticResonanceImagingKontrasLainnya string `json:"magnetic_resonance_imaging_kontras_lainnya"`
	MultiSliceComputer                     string `json:"multi_slice_computer"`
	MsctLainnya                            string `json:"msct_lainnya"`
	LainLain                               string `json:"lain_lain"`
	Urium                                  string `json:"urium"`
}

type PermintaanPemeriksaanRadiologiJantungUpdate struct {
	ID                                     string `json:"id" binding:"required"`
	Nama                                   string `json:"nama"`
	NoRm                                   string `json:"no_rm"`
	NamaPetugasMedis                       string `json:"nama_petugas_medis"`
	TipePetugasMedis                       string `json:"tipe_petugas_medis"`
	NoRegistrasi                           string `json:"no_registrasi"`
	KdPetugasMedis                         int64  `json:"kd_petugas_medis"`
	TglLahir                               string `json:"tgl_lahir"`
	JenisKelamin                           string `json:"jenis_kelamin"`
	KdJenisKelamin                         int64  `json:"kd_jenis_kelamin"`
	Ruangan                                string `json:"ruangan"`
	NoHp                                   string `json:"no_hp"`
	Dokter                                 string `json:"dokter"`
	Klinis                                 string `json:"klinis"`
	Tanggal                                string `json:"tanggal"`
	RontgenPolos                           string `json:"rontgen_polos"`
	RontgenPolosLainnya                    string `json:"rontgen_polos_lainnya"`
	RontgenBahanKontras                    string `json:"rontgen_bahan_kontras"`
	RontgenBahanKontrasLainnya             string `json:"rontgen_bahan_kontras_lainnya"`
	Usg                                    string `json:"usg"`
	UsgLainnya                             string `json:"usg_lainnya"`
	CtScanKontras                          string `json:"ct_scan_kontras"`
	CtScanKontrasLainnya                   string `json:"ct_scan_kontras_lainnya"`
	MagneticResonanceImagingKontras        string `json:"magnetic_resonance_imaging_kontras"`
	MagneticResonanceImagingKontrasLainnya string `json:"magnetic_resonance_imaging_kontras_lainnya"`
	MultiSliceComputer                     string `json:"multi_slice_computer"`
	MsctLainnya                            string `json:"msct_lainnya"`
	LainLain                               string `json:"lain_lain"`
	Urium                                  string `json:"urium"`
}
