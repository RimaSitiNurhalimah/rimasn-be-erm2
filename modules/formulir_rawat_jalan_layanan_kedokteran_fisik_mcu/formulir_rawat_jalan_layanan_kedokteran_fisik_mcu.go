package FormulirRawatJalanLayananKedokteranFisikMcu

import (
	"time"
)

type FormulirRawatJalanLayananKedokteranFisikMcu struct {
	ID                        string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NamaPasien                string    `json:"nama_pasien" gorm:"type:text"`
	NoRm                      string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi              string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis            int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                  string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin              string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin            int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem                    string    `json:"id_item" gorm:"type:varchar(255)"`
	Telp                      string    `json:"telp" gorm:"type:varchar(50)"`
	Alamat                    string    `json:"alamat" gorm:"type:text"`
	HubunganDenganTertanggung string    `json:"hubungan_dengan_tertanggung" gorm:"type:varchar(225)"`
	TanggalPelayanan          string    `json:"tanggal_pelayanan" gorm:"type:varchar(225)"`
	Tanggal                   string    `json:"tanggal" gorm:"type:varchar(225)"`
	Anamnesa                  string    `json:"anamnesa" gorm:"type:text"`
	PemeriksaanFisik          string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	DiagnosisMedis            string    `json:"diagnosis_medis" gorm:"type:text"`
	DiagnosisFungsi           string    `json:"diagnosis_fungsi" gorm:"type:text"`
	PemeriksaanPenunjang      string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	TataLaksanaKfr            string    `json:"tata_laksana_kfr" gorm:"type:text"`
	Anjuran                   string    `json:"anjuran" gorm:"type:text"`
	Evaluasi                  string    `json:"evaluasi" gorm:"type:text"`
	SuspekPenyakitAkibatKerja string    `json:"suspek_penyakit_akibat_kerja" gorm:"type:varchar(225)"`
	HasilUmumMcu           string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt                 time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"-" gorm:"autoUpdateTime"`
}

type FormulirRawatJalanLayananKedokteranFisikMcuCreate struct {
	NamaPasien                string `json:"nama_pasien"`
	NoRm                      string `json:"no_rm"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	NoRegistrasi              string `json:"no_registrasi"`
	KdPetugasMedis            int64  `json:"kd_petugas_medis"`
	TglLahir                  string `json:"tgl_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
	IdItem                    string `json:"id_item"`
	Telp                      string `json:"telp"`
	Alamat                    string `json:"alamat"`
	HubunganDenganTertanggung string `json:"hubungan_dengan_tertanggung"`
	TanggalPelayanan          string `json:"tanggal_pelayanan"`
	Tanggal                   string `json:"tanggal"`
	Anamnesa                  string `json:"anamnesa"`
	PemeriksaanFisik          string `json:"pemeriksaan_fisik"`
	DiagnosisMedis            string `json:"diagnosis_medis"`
	DiagnosisFungsi           string `json:"diagnosis_fungsi"`
	PemeriksaanPenunjang      string `json:"pemeriksaan_penunjang"`
	TataLaksanaKfr            string `json:"tata_laksana_kfr"`
	Anjuran                   string `json:"anjuran"`
	Evaluasi                  string `json:"evaluasi"`
	SuspekPenyakitAkibatKerja string `json:"suspek_penyakit_akibat_kerja"`
	HasilUmumMcu           string    `json:"hasil_umum_mcu"`
}

type FormulirRawatJalanLayananKedokteranFisikMcuUpdate struct {
	ID                        string `json:"id" binding:"required"`
	NamaPasien                string `json:"nama_pasien"`
	NoRm                      string `json:"no_rm"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	NoRegistrasi              string `json:"no_registrasi"`
	KdPetugasMedis            int64  `json:"kd_petugas_medis"`
	TglLahir                  string `json:"tgl_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
	IdItem                    string `json:"id_item"`
	Telp                      string `json:"telp"`
	Alamat                    string `json:"alamat"`
	HubunganDenganTertanggung string `json:"hubungan_dengan_tertanggung"`
	TanggalPelayanan          string `json:"tanggal_pelayanan"`
	Tanggal                   string `json:"tanggal"`
	Anamnesa                  string `json:"anamnesa"`
	PemeriksaanFisik          string `json:"pemeriksaan_fisik"`
	DiagnosisMedis            string `json:"diagnosis_medis"`
	DiagnosisFungsi           string `json:"diagnosis_fungsi"`
	PemeriksaanPenunjang      string `json:"pemeriksaan_penunjang"`
	TataLaksanaKfr            string `json:"tata_laksana_kfr"`
	Anjuran                   string `json:"anjuran"`
	Evaluasi                  string `json:"evaluasi"`
	SuspekPenyakitAkibatKerja string `json:"suspek_penyakit_akibat_kerja"`
	HasilUmumMcu           string    `json:"hasil_umum_mcu"`
}
