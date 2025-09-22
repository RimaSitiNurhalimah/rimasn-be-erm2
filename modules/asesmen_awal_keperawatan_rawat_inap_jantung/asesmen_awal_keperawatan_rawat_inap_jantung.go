package AsesmenAwalKeperawatanRawatInapJantung

import (
	"time"
)

type AsesmenAwalKeperawatanRawatInapJantung struct {
	ID                          string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                        string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                        string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis              int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                    string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin              int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Tanggal                     string    `json:"tanggal" gorm:"type:varchar(225)"`
	JamMasuk                    string    `json:"jam_masuk" gorm:"type:varchar(225)"`
	JamDilakukanAnamnesa        string    `json:"jam_dilakukan_anamnesa" gorm:"type:varchar(225)"`
	CaraAnamnesa                string    `json:"cara_anamnesa" gorm:"type:varchar(225)"`
	Keluhan                     string    `json:"keluhan" gorm:"type:varchar(225)"`
	Psikologis                  string    `json:"psikologis" gorm:"type:varchar(225)"`
	Pekerjaan                   string    `json:"pekerjaan" gorm:"type:text"`
	Ethnis                      string    `json:"ethnis" gorm:"type:text"`
	Agama                       string    `json:"agama" gorm:"type:text"`
	RiwayatPenyakitDahulu       string    `json:"riwayat_penyakit_dahulu" gorm:"type:varchar(225)"`
	RiwayatPenyakitKeluarga     string    `json:"riwayat_penyakit_keluarga" gorm:"type:varchar(225)"`
	RiwayatPenggunaanObat       string    `json:"riwayat_penggunaan_obat" gorm:"type:varchar(225)"`
	SkriningNyeri               string    `json:"skrining_nyeri" gorm:"type:varchar(225)"`
	SkalaNyeri                  string    `json:"skala_nyeri" gorm:"type:text"`
	SkriningResikoJatuh         string    `json:"skrining_resiko_jatuh" gorm:"type:varchar(255)"`
	SkriningKebutuhanFungsional string    `json:"skrining_kebutuhan_fungsional" gorm:"type:varchar(255)"`
	Tools                       string    `json:"tools" gorm:"type:varchar(255)"`
	SkriningNutrisional         string    `json:"skrining_nutrisional" gorm:"type:varchar(255)"`
	StrongKids                  string    `json:"strong_kids" gorm:"type:varchar(255)"`
	SimpleNutrition             string    `json:"simple_nutrition" gorm:"type:varchar(255)"`
	BB                          string    `json:"bb" gorm:"type:text"`
	PemeriksaanFisik            string    `json:"pemeriksaan_fisik" gorm:"type:varchar(255)"`
	MasalahKeperawatan          string    `json:"masalah_keperawatan" gorm:"type:varchar(255)"`
	PerancanganPulang           string    `json:"perancangan_pulang" gorm:"type:varchar(255)"`
	Sebutkan                    string    `json:"sebutkan" gorm:"type:text"`
	PemberianKomunikasi         string    `json:"pemberian_komunikasi" gorm:"type:varchar(255)"`
	OlehPetugasMengenai         string    `json:"oleh_petugas_mengenai" gorm:"type:text"`
	Jam                         string    `json:"jam" gorm:"type:varchar(255)"`
	CreatedAt                   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenAwalKeperawatanRawatInapJantungCreate struct {
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	TglLahir                    string `json:"tgl_lahir"`
	JenisKelamin                string `json:"jenis_kelamin"`
	KdJenisKelamin              int64  `json:"kd_jenis_kelamin"`
	Tanggal                     string `json:"tanggal"`
	JamMasuk                    string `json:"jam_masuk"`
	JamDilakukanAnamnesa        string `json:"jam_dilakukan_anamnesa"`
	CaraAnamnesa                string `json:"cara_anamnesa"`
	Keluhan                     string `json:"keluhan"`
	Psikologis                  string `json:"psikologis"`
	Pekerjaan                   string `json:"pekerjaan"`
	Etnis                       string `json:"etnis"`
	Agama                       string `json:"agama"`
	RiwayatPenyakitDahulu       string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga     string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat       string `json:"riwayat_penggunaan_obat"`
	SkriningNyeri               string `json:"skrining_nyeri"`
	SkalaNyeri                  string `json:"skala_nyeri"`
	SkriningResikoJatuh         string `json:"skrining_resiko_jatuh"`
	SkriningKebutuhanFungsional string `json:"skrining_kebutuhan_fungsional"`
	Tools                       string `json:"tools"`
	SkriningNutrisional         string `json:"skrining_nutrisional"`
	StrongKids                  string `json:"strong_kids"`
	SimpleNutrition             string `json:"simple_nutrition"`
	BB                          string `json:"bb"`
	PemeriksaanFisik            string `json:"pemeriksaan_fisik"`
	MasalahKeperawatan          string `json:"masalah_keperawatan"`
	PerancanganPulang           string `json:"perancangan_pulang"`
	Sebutkan                    string `json:"sebutkan"`
	PemberianKomunikasi         string `json:"pemberian_komunikasi"`
	OlehPetugasMengenai         string `json:"oleh_petugas_mengenai"`
	Jam                         string `json:"jam"`
}

type AsesmenAwalKeperawatanRawatInapJantungUpdate struct {
	ID                          string `json:"id" binding:"required"`
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	TglLahir                    string `json:"tgl_lahir"`
	JenisKelamin                string `json:"jenis_kelamin"`
	KdJenisKelamin              int64  `json:"kd_jenis_kelamin"`
	Tanggal                     string `json:"tanggal"`
	JamMasuk                    string `json:"jam_masuk"`
	JamDilakukanAnamnesa        string `json:"jam_dilakukan_anamnesa"`
	CaraAnamnesa                string `json:"cara_anamnesa"`
	Keluhan                     string `json:"keluhan"`
	Psikologis                  string `json:"psikologis"`
	Pekerjaan                   string `json:"pekerjaan"`
	Etnis                       string `json:"etnis"`
	Agama                       string `json:"agama"`
	RiwayatPenyakitDahulu       string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga     string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat       string `json:"riwayat_penggunaan_obat"`
	SkriningNyeri               string `json:"skrining_nyeri"`
	SkalaNyeri                  string `json:"skala_nyeri"`
	SkriningResikoJatuh         string `json:"skrining_resiko_jatuh"`
	SkriningKebutuhanFungsional string `json:"skrining_kebutuhan_fungsional"`
	Tools                       string `json:"tools"`
	SkriningNutrisional         string `json:"skrining_nutrisional"`
	StrongKids                  string `json:"strong_kids"`
	SimpleNutrition             string `json:"simple_nutrition"`
	BB                          string `json:"bb"`
	PemeriksaanFisik            string `json:"pemeriksaan_fisik"`
	MasalahKeperawatan          string `json:"masalah_keperawatan"`
	PerancanganPulang           string `json:"perancangan_pulang"`
	Sebutkan                    string `json:"sebutkan"`
	PemberianKomunikasi         string `json:"pemberian_komunikasi"`
	OlehPetugasMengenai         string `json:"oleh_petugas_mengenai"`
	Jam                         string `json:"jam"`
}
