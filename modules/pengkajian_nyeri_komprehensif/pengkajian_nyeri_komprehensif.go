package pengkajiannyerikomprehensif

import "time"

type PengkajianNyeriKomprehensif struct {
	ID                     string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama                   string    `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:varchar(100)"`
	NoRM                   string    `json:"no_rm" gorm:"type:varchar(50)"`
	TanggalLahir           string    `json:"tanggal_lahir" gorm:"type:date"`
	JenisKelamin           string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	OnsetKapanMulai        string    `json:"onset_kapan_mulai" gorm:"type:text"`
	OnsetBerapaLama        string    `json:"onset_berapa_lama" gorm:"type:text"`
	OnsetFrekuensi         string    `json:"onset_frekuensi" gorm:"type:text"`
	ProvocatingPenyebab    string    `json:"provocating_penyebab" gorm:"type:text"`
	ProvocatingPereda      string    `json:"provocating_pereda" gorm:"type:text"`
	QualityDeskripsi       string    `json:"quality_deskripsi" gorm:"type:text"`
	RegionMenyebar         string    `json:"region_menyebar" gorm:"type:text"`
	RegionLokasi           string    `json:"region_lokasi" gorm:"type:text"`
	SeveritySkala          string    `json:"severity_skala" gorm:"type:varchar(50)"`
	TreatmentPengobatan    string    `json:"treatment_pengobatan" gorm:"type:text"`
	UnderstandingPenyebab  string    `json:"understanding_penyebab" gorm:"type:text"`
	UnderstandingPengaruh  string    `json:"understanding_pengaruh" gorm:"type:text"`
	ValuesHarapan          string    `json:"values_harapan" gorm:"type:text"`
	ValuesKenyamanan       string    `json:"values_kenyamanan" gorm:"type:text"`
	ValuesPandangan        string    `json:"values_pandangan" gorm:"type:text"`
	ValuesPenting          string    `json:"values_penting" gorm:"type:text"`
	TanggalPengkajian      string    `json:"tanggal_pengkajian" gorm:"type:date"`
	PerawatYangMengkaji    string    `json:"perawat_yang_mengkaji" gorm:"type:varchar(255)"`
	KdPerawat              int       `json:"kd_perawat" gorm:"type:int"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis" gorm:"type:varchar(20)"`
	KdPetugasMedis         int       `json:"kd_petugas_medis" gorm:"type:int"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianNyeriKomprehensifCreate struct {
	Nama                   string `json:"nama"`
	NoRegistrasi           string `json:"no_registrasi"`
	NoRM                   string `json:"no_rm"`
	TanggalLahir           string `json:"tanggal_lahir"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int    `json:"kd_jenis_kelamin"`
	OnsetKapanMulai        string `json:"onset_kapan_mulai"`
	OnsetBerapaLama        string `json:"onset_berapa_lama"`
	OnsetFrekuensi         string `json:"onset_frekuensi"`
	ProvocatingPenyebab    string `json:"provocating_penyebab"`
	ProvocatingPereda      string `json:"provocating_pereda"`
	QualityDeskripsi       string `json:"quality_deskripsi"`
	RegionMenyebar         string `json:"region_menyebar"`
	RegionLokasi           string `json:"region_lokasi"`
	SeveritySkala          string `json:"severity_skala"`
	TreatmentPengobatan    string `json:"treatment_pengobatan"`
	UnderstandingPenyebab  string `json:"understanding_penyebab"`
	UnderstandingPengaruh  string `json:"understanding_pengaruh"`
	ValuesHarapan          string `json:"values_harapan"`
	ValuesKenyamanan       string `json:"values_kenyamanan"`
	ValuesPandangan        string `json:"values_pandangan"`
	ValuesPenting          string `json:"values_penting"`
	TanggalPengkajian      string `json:"tanggal_pengkajian"`
	PerawatYangMengkaji    string `json:"perawat_yang_mengkaji"`
	KdPerawat              int    `json:"kd_perawat"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugasMedis       string `json:"tipe_petugas_medis"`
	KdPetugasMedis         int    `json:"kd_petugas_medis"`
}

type PengkajianNyeriKomprehensifUpdate struct {
	ID                     string `json:"id" binding:"required"`
	Nama                   string `json:"nama"`
	NoRegistrasi           string `json:"no_registrasi"`
	NoRM                   string `json:"no_rm"`
	TanggalLahir           string `json:"tanggal_lahir"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int    `json:"kd_jenis_kelamin"`
	OnsetKapanMulai        string `json:"onset_kapan_mulai"`
	OnsetBerapaLama        string `json:"onset_berapa_lama"`
	OnsetFrekuensi         string `json:"onset_frekuensi"`
	ProvocatingPenyebab    string `json:"provocating_penyebab"`
	ProvocatingPereda      string `json:"provocating_pereda"`
	QualityDeskripsi       string `json:"quality_deskripsi"`
	RegionMenyebar         string `json:"region_menyebar"`
	RegionLokasi           string `json:"region_lokasi"`
	SeveritySkala          string `json:"severity_skala"`
	TreatmentPengobatan    string `json:"treatment_pengobatan"`
	UnderstandingPenyebab  string `json:"understanding_penyebab"`
	UnderstandingPengaruh  string `json:"understanding_pengaruh"`
	ValuesHarapan          string `json:"values_harapan"`
	ValuesKenyamanan       string `json:"values_kenyamanan"`
	ValuesPandangan        string `json:"values_pandangan"`
	ValuesPenting          string `json:"values_penting"`
	TanggalPengkajian      string `json:"tanggal_pengkajian"`
	PerawatYangMengkaji    string `json:"perawat_yang_mengkaji"`
	KdPerawat              int    `json:"kd_perawat"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugasMedis       string `json:"tipe_petugas_medis"`
	KdPetugasMedis         int    `json:"kd_petugas_medis"`
}
