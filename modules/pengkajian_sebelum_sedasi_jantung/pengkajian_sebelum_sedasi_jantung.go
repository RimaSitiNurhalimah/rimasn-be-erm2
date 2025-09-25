package PengkajianSebelumSedasiJantung

import (
	"time"
)

type PengkajianSebelumSedasiJantung struct {
	ID                             string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                           string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                           string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis               string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis               string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                   string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                 int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                       string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                   string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                 int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruang                          string    `json:"ruang" gorm:"type:varchar(255)"`
	Jam                            string    `json:"jam" gorm:"type:varchar(255)"`
	RencanaProsedur                string    `json:"rencana_prosedur" gorm:"type:varchar(225)"`
	DiagnosisPraProsedur           string    `json:"diagnosis_pra_prosedur" gorm:"type:varchar(225)"`
	JenisProsedur                  string    `json:"jenis_prosedur" gorm:"type:varchar(225)"`
	BB                             string    `json:"bb" gorm:"type:varchar(225)"`
	Kg                             string    `json:"kg" gorm:"type:text"`
	Cm                             string    `json:"cm" gorm:"type:text"`
	RiwayatPenyakitLain            string    `json:"riwayat_penyakit_lain" gorm:"type:varchar(225)"`
	RiwayatMerokok                 string    `json:"riwayat_merokok" gorm:"type:varchar(225)"`
	RiwayatAlkohol                 string    `json:"riwayat_alkohol" gorm:"type:varchar(225)"`
	RiwayatNarkoba                 string    `json:"riwayat_narkoba" gorm:"type:varchar(225)"`
	RiwayatPemakaianObatLain       string    `json:"riwayat_pemakaian_obat_lain" gorm:"type:varchar(225)"`
	RiwayatEfekSampingDenganSedasi string    `json:"riwayat_efek_samping_dengan_sedasi" gorm:"type:varchar(225)"`
	PenilaianSystem                string    `json:"penilaian_system" gorm:"type:varchar(225)"`
	PemeriksaanFisik               string    `json:"pemeriksaan_fisik" gorm:"type:varchar(225)"`
	PemeriksaanFisikLainnya        string    `json:"pemeriksaan_fisik_lainnya" gorm:"type:varchar(225)"`
	CatatanTambahan                string    `json:"catatan_tambahan" gorm:"type:varchar(225)"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                      time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianSebelumSedasiJantungCreate struct {
	Nama                           string `json:"nama"`
	NoRm                           string `json:"no_rm"`
	NamaPetugasMedis               string `json:"nama_petugas_medis"`
	TipePetugasMedis               string `json:"tipe_petugas_medis"`
	NoRegistrasi                   string `json:"no_registrasi"`
	KdPetugasMedis                 int64  `json:"kd_petugas_medis"`
	TglLahir                       string `json:"tgl_lahir"`
	JenisKelamin                   string `json:"jenis_kelamin"`
	KdJenisKelamin                 int64  `json:"kd_jenis_kelamin"`
	Ruang                          string `json:"ruang"`
	Jam                            string `json:"jam"`
	RencanaProsedur                string `json:"rencana_prosedur"`
	DiagnosisPraProsedur           string `json:"diagnosis_pra_prosedur"`
	JenisProsedur                  string `json:"jenis_prosedur"`
	BB                             string `json:"bb"`
	Kg                             string `json:"kg"`
	Cm                             string `json:"cm"`
	RiwayatPenyakitLain            string `json:"riwayat_penyakit_lain"`
	RiwayatMerokok                 string `json:"riwayat_merokok"`
	RiwayatAlkohol                 string `json:"riwayat_alkohol"`
	RiwayatNarkoba                 string `json:"riwayat_narkoba"`
	RiwayatPemakaianObatLain       string `json:"riwayat_pemakaian_obat_lain"`
	RiwayatEfekSampingDenganSedasi string `json:"riwayat_efek_samping_dengan_sedasi"`
	PenilaianSystem                string `json:"penilaian_system"`
	PemeriksaanFisik               string `json:"pemeriksaan_fisik"`
	PemeriksaanFisikLainnya        string `json:"pemeriksaan_fisik_lainnya"`
	CatatanTambahan                string `json:"catatan_tambahan"`
}

type PengkajianSebelumSedasiJantungUpdate struct {
	ID                             string `json:"id" binding:"required"`
	Nama                           string `json:"nama"`
	NoRm                           string `json:"no_rm"`
	NamaPetugasMedis               string `json:"nama_petugas_medis"`
	TipePetugasMedis               string `json:"tipe_petugas_medis"`
	NoRegistrasi                   string `json:"no_registrasi"`
	KdPetugasMedis                 int64  `json:"kd_petugas_medis"`
	TglLahir                       string `json:"tgl_lahir"`
	JenisKelamin                   string `json:"jenis_kelamin"`
	KdJenisKelamin                 int64  `json:"kd_jenis_kelamin"`
	Ruang                          string `json:"ruang"`
	Jam                            string `json:"jam"`
	RencanaProsedur                string `json:"rencana_prosedur"`
	DiagnosisPraProsedur           string `json:"diagnosis_pra_prosedur"`
	JenisProsedur                  string `json:"jenis_prosedur"`
	BB                             string `json:"bb"`
	Kg                             string `json:"kg"`
	Cm                             string `json:"cm"`
	RiwayatPenyakitLain            string `json:"riwayat_penyakit_lain"`
	RiwayatMerokok                 string `json:"riwayat_merokok"`
	RiwayatAlkohol                 string `json:"riwayat_alkohol"`
	RiwayatNarkoba                 string `json:"riwayat_narkoba"`
	RiwayatPemakaianObatLain       string `json:"riwayat_pemakaian_obat_lain"`
	RiwayatEfekSampingDenganSedasi string `json:"riwayat_efek_samping_dengan_sedasi"`
	PenilaianSystem                string `json:"penilaian_system"`
	PemeriksaanFisik               string `json:"pemeriksaan_fisik"`
	PemeriksaanFisikLainnya        string `json:"pemeriksaan_fisik_lainnya"`
	CatatanTambahan                string `json:"catatan_tambahan"`
}
