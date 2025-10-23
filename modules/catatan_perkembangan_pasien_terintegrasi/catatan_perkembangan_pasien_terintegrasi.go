package CatatanPerkembanganPasienTerintegrasi

import (
	"time"
)

type CatatanPerkembanganPasienTerintegrasi struct {
	ID                                  string    `json:"id" gorm:"type:varchar(50);primaryKey"`
	Nama                                string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                                string    `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir                            string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                        string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                      int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	NamaPetugasMedis                    string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis                    string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                        string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                      int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TanggalJam                          string    `json:"tanggal_jam" gorm:"type:varchar(255)"`
	Profesi                             string    `json:"profesi" gorm:"type:varchar(255)"`
	HasilPemeriksaanDenganTargetTerukur string    `json:"hasil_pemeriksaan_dengan_target_terukur" gorm:"type:varchar(255)"`
	IntruksiTenagaKesehatan             string    `json:"intruksi_tenaga_kesehatan" gorm:"type:varchar(255)"`
	VerifikasiDpjp                      string    `json:"verifikasi_dpjp" gorm:"type:varchar(255)"`
	CreatedAt                           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                           time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CatatanPerkembanganPasienTerintegrasiCreate struct {
	Nama                                string `json:"nama"`
	NoRm                                string `json:"no_rm"`
	TglLahir                            string `json:"tgl_lahir"`
	JenisKelamin                        string `json:"jenis_kelamin"`
	KdJenisKelamin                      int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis                    string `json:"nama_petugas_medis"`
	TipePetugasMedis                    string `json:"tipe_petugas_medis"`
	NoRegistrasi                        string `json:"no_registrasi"`
	KdPetugasMedis                      int64  `json:"kd_petugas_medis"`
	TanggalJam                          string `json:"tanggal_jam"`
	Profesi                             string `json:"profesi"`
	HasilPemeriksaanDenganTargetTerukur string `json:"hasil_pemeriksaan_dengan_target_terukur"`
	IntruksiTenagaKesehatan             string `json:"intruksi_tenaga_kesehatan"`
	VerifikasiDpjp                      string `json:"verifikasi_dpjp"`
}

type CatatanPerkembanganPasienTerintegrasiUpdate struct {
	ID                                  string `json:"id" binding:"required"`
	Nama                                string `json:"nama"`
	NoRm                                string `json:"no_rm"`
	TglLahir                            string `json:"tgl_lahir"`
	JenisKelamin                        string `json:"jenis_kelamin"`
	KdJenisKelamin                      int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis                    string `json:"nama_petugas_medis"`
	TipePetugasMedis                    string `json:"tipe_petugas_medis"`
	NoRegistrasi                        string `json:"no_registrasi"`
	KdPetugasMedis                      int64  `json:"kd_petugas_medis"`
	TanggalJam                          string `json:"tanggal_jam"`
	Profesi                             string `json:"profesi"`
	HasilPemeriksaanDenganTargetTerukur string `json:"hasil_pemeriksaan_dengan_target_terukur"`
	IntruksiTenagaKesehatan             string `json:"intruksi_tenaga_kesehatan"`
	VerifikasiDpjp                      string `json:"verifikasi_dpjp"`
}
