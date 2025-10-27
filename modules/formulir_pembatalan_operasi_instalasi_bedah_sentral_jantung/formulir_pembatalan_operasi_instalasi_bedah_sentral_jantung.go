package FormulirPembatalanOperasiInstalasiBedahSentralJantung

import (
	"time"
)

type FormulirPembatalanOperasiInstalasiBedahSentralJantung struct {
	ID                      string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                    string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                    string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis          int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin          int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Hari                    string    `json:"hari" gorm:"type:varchar(255)"`
	Ruangan                 string    `json:"ruangan" gorm:"type:varchar(255)"`
	Operator                string    `json:"operator" gorm:"type:varchar(225)"`
	DokterAnasteshi         string    `json:"dokter_anasteshi" gorm:"type:varchar(225)"`
	KdDokterAnasteshi       int64     `json:"kd_dokter_anasteshi" gorm:"type:int"`
	Tanggal                 string    `json:"tanggal" gorm:"type:varchar(225)"`
	AlasanMerujuk           string    `json:"alasan_merujuk" gorm:"type:varchar(225)"`
	Diagnosis               string    `json:"diagnosis" gorm:"type:varchar(225)"`
	Tindakan                string    `json:"tindakan" gorm:"type:varchar(225)"`
	TanggalOperasi          string    `json:"tanggal_operasi" gorm:"type:varchar(225)"`
	AlasanPembatalan        string    `json:"alasan_pembatalan" gorm:"type:varchar(225)"`
	AlasanPembatalanLainnya string    `json:"alasan_pembatalan_lainnya" gorm:"type:text"`
	Anestesi                string    `json:"anestesi" gorm:"type:varchar(225)"`
	Fasilitas               string    `json:"fasilitas" gorm:"type:varchar(225)"`
	AcMati                  string    `json:"ac_mati" gorm:"type:text"`
	ListrikMati             string    `json:"listrik_mati" gorm:"type:text"`
	O2Habis                 string    `json:"o2_habis" gorm:"column:o2_habis;type:text"`
	LainLain                string    `json:"lain_lain" gorm:"type:text"`
	BandarLampung           string    `json:"bandar_lampung" gorm:"type:text"`
	KepalaRuanganIbs        string    `json:"kepala_ruangan_ibs" gorm:"type:text"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type FormulirPembatalanOperasiInstalasiBedahSentralJantungCreate struct {
	Nama                    string `json:"nama"`
	NoRm                    string `json:"no_rm"`
	NamaPetugasMedis        string `json:"nama_petugas_medis"`
	TipePetugasMedis        string `json:"tipe_petugas_medis"`
	NoRegistrasi            string `json:"no_registrasi"`
	KdPetugasMedis          int64  `json:"kd_petugas_medis"`
	TglLahir                string `json:"tgl_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	KdJenisKelamin          int64  `json:"kd_jenis_kelamin"`
	Hari                    string `json:"hari"`
	Ruangan                 string `json:"ruangan"`
	Operator                string `json:"operator"`
	DokterAnasteshi         string `json:"dokter_anasteshi"`
	KdDokterAnasteshi       int64  `json:"kd_dokter_anasteshi"`
	Tanggal                 string `json:"tanggal"`
	AlasanMerujuk           string `json:"alasan_merujuk"`
	Diagnosis               string `json:"diagnosis"`
	Tindakan                string `json:"tindakan"`
	TanggalOperasi          string `json:"tanggal_operasi"`
	AlasanPembatalan        string `json:"alasan_pembatalan"`
	AlasanPembatalanLainnya string `json:"alasan_pembatalan_lainnya"`
	Anestesi                string `json:"anestesi"`
	Fasilitas               string `json:"fasilitas"`
	AcMati                  string `json:"ac_mati"`
	ListrikMati             string `json:"listrik_mati"`
	O2Habis                 string `json:"o2_habis"`
	LainLain                string `json:"lain_lain"`
	BandarLampung           string `json:"bandar_lampung"`
	KepalaRuanganIbs        string `json:"kepala_ruangan_ibs"`
}

type FormulirPembatalanOperasiInstalasiBedahSentralJantungUpdate struct {
	ID                      string `json:"id" binding:"required"`
	Nama                    string `json:"nama"`
	NoRm                    string `json:"no_rm"`
	NamaPetugasMedis        string `json:"nama_petugas_medis"`
	TipePetugasMedis        string `json:"tipe_petugas_medis"`
	NoRegistrasi            string `json:"no_registrasi"`
	KdPetugasMedis          int64  `json:"kd_petugas_medis"`
	TglLahir                string `json:"tgl_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	KdJenisKelamin          int64  `json:"kd_jenis_kelamin"`
	Hari                    string `json:"hari"`
	Ruangan                 string `json:"ruangan"`
	Operator                string `json:"operator"`
	DokterAnasteshi         string `json:"dokter_anasteshi"`
	KdDokterAnasteshi       int64  `json:"kd_dokter_anasteshi"`
	Tanggal                 string `json:"tanggal"`
	AlasanMerujuk           string `json:"alasan_merujuk"`
	Diagnosis               string `json:"diagnosis"`
	Tindakan                string `json:"tindakan"`
	TanggalOperasi          string `json:"tanggal_operasi"`
	AlasanPembatalan        string `json:"alasan_pembatalan"`
	AlasanPembatalanLainnya string `json:"alasan_pembatalan_lainnya"`
	Anestesi                string `json:"anestesi"`
	Fasilitas               string `json:"fasilitas"`
	AcMati                  string `json:"ac_mati"`
	ListrikMati             string `json:"listrik_mati"`
	O2Habis                 string `json:"o2_habis"`
	LainLain                string `json:"lain_lain"`
	BandarLampung           string `json:"bandar_lampung"`
	KepalaRuanganIbs        string `json:"kepala_ruangan_ibs"`
}
