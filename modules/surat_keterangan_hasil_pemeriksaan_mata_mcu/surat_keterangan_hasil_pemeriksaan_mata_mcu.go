package suratketeranganhasilpemeriksaanmatamcu

import (
	"time"
)

type SuratKeteranganHasilPemeriksaanMataMCU struct {
	ID                       string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	IdItem                   string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRm                     string    `json:"no_rm" gorm:"type:varchar(255)"`
	Nama                     string    `json:"nama" gorm:"type:varchar(255)"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Umur                     string    `json:"umur" gorm:"type:varchar(50)"`
	Alamat                   string    `json:"alamat" gorm:"type:text"`
	UntukKeperluan           string    `json:"untuk_keperluan" gorm:"type:varchar(255)"`
	VisusOD                  string    `json:"visus_od" gorm:"type:varchar(255)"`
	VisusOS                  string    `json:"visus_os" gorm:"type:varchar(255)"`
	PenglihatanWarna         string    `json:"penglihatan_warna" gorm:"type:varchar(255)"`
	Catatan                  string    `json:"catatan" gorm:"type:text"`
	Kesimpulan               string    `json:"kesimpulan" gorm:"type:varchar(255)"`
	TempatTandaTangan        string    `json:"tempat_tanda_tangan" gorm:"type:varchar(255)"`
	TanggalPemeriksaan       string    `json:"tanggal_pemeriksaan" gorm:"type:varchar(255)"`
	TtdDokterSpesialisMata   string    `json:"ttd_dokter_spesialis_mata" gorm:"type:varchar(255)"`
	KdDokterSpesialisMata    int64     `json:"kd_dokter_spesialis_mata" gorm:"type:int"`
	KdPetugasMedis           int64     `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	HasilUmumMCU             string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}

type SuratKeteranganHasilPemeriksaanMataMCUCreate struct {
	NoRegistrasi           string    `json:"no_registrasi"`
	IdItem                 string    `json:"id_item"`
	NoRm                   string    `json:"no_rm"`
	Nama                   string    `json:"nama"`
	JenisKelamin           string    `json:"jenis_kelamin"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin"`
	Umur                   string    `json:"umur"`
	Alamat                 string    `json:"alamat"`
	UntukKeperluan         string    `json:"untuk_keperluan"`
	VisusOD                string    `json:"visus_od"`
	VisusOS                string    `json:"visus_os"`
	PenglihatanWarna       string    `json:"penglihatan_warna"`
	Catatan                string    `json:"catatan"`
	Kesimpulan             string    `json:"kesimpulan"`
	TempatTandaTangan      string    `json:"tempat_tanda_tangan"`
	TanggalPemeriksaan     string    `json:"tanggal_pemeriksaan"`
	TtdDokterSpesialisMata string    `json:"ttd_dokter_spesialis_mata"`
	KdDokterSpesialisMata  int64     `json:"kd_dokter_spesialis_mata"`
	KdPetugasMedis         int64     `json:"kd_petugas_medis"`
	HasilUmumMCU           string    `json:"hasil_umum_mcu"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis"`
}

type SuratKeteranganHasilPemeriksaanMataMCUUpdate struct {
	ID                     string    `json:"id"`
	NoRegistrasi           string    `json:"no_registrasi"`
	IdItem                 string    `json:"id_item"`
	NoRm                   string    `json:"no_rm"`
	Nama                   string    `json:"nama"`
	JenisKelamin           string    `json:"jenis_kelamin"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin"`
	Umur                   string    `json:"umur"`
	Alamat                 string    `json:"alamat"`
	UntukKeperluan         string    `json:"untuk_keperluan"`
	VisusOD                string    `json:"visus_od"`
	VisusOS                string    `json:"visus_os"`
	PenglihatanWarna       string    `json:"penglihatan_warna"`
	Catatan                string    `json:"catatan"`
	Kesimpulan             string    `json:"kesimpulan"`
	TempatTandaTangan      string    `json:"tempat_tanda_tangan"`
	TanggalPemeriksaan     string    `json:"tanggal_pemeriksaan"`
	TtdDokterSpesialisMata string    `json:"ttd_dokter_spesialis_mata"`
	KdDokterSpesialisMata  int64     `json:"kd_dokter_spesialis_mata"`
	KdPetugasMedis         int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis"`
	HasilUmumMCU           string    `json:"hasil_umum_mcu"`
}


