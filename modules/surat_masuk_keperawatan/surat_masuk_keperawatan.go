package suratmasukkeperawatan

import "time"

type SuratMasukKeperawatan struct {
	ID                string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi      string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPasien        string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	JenisKelamin      string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin    int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Umur              int       `json:"umur" gorm:"type:int"`
	Alamat            string    `json:"alamat" gorm:"type:text"`
	Ruangan           string    `json:"ruangan" gorm:"type:varchar(100)"`
	Diagnosa          string    `json:"diagnosa" gorm:"type:text"`
	AlasanDirawat     string    `json:"alasan_dirawat" gorm:"type:text"`
	RencanaTindakan   string    `json:"rencana_tindakan" gorm:"type:text"`
	DikirimOleh       string    `json:"dikirim_oleh" gorm:"type:varchar(255)"`
	DPJP              string    `json:"dpjp" gorm:"type:varchar(255)"`
	NamaDokter        string    `json:"nama_dokter" gorm:"type:varchar(100)"`
	KdDokter          int       `json:"kd_dokter" gorm:"type:int"`
	NipDokter         string    `json:"nip_dokter" gorm:"type:varchar(50)"`
	TanggalKirim      string    `json:"tanggal_kirim" gorm:"type:varchar(50)"`
	NamaPetugasMedis  string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis  string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis    int       `json:"kd_petugas_medis" gorm:"type:int"`
	FollowUp          string    `json:"follow_up" gorm:"type:varchar(50)"`
	PetugasMengantar  string    `json:"petugas_mengantar" gorm:"type:varchar(100)"`
	PetugasMenerima   string    `json:"petugas_menerima" gorm:"type:varchar(100)"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"-" gorm:"autoUpdateTime"`
}

type SuratMasukKeperawatanCreate struct {
	NoRegistrasi     string    `json:"no_registrasi"`
	NoRm             string    `json:"no_rm"`
	NamaPasien       string    `json:"nama_pasien"`
	JenisKelamin     string    `json:"jenis_kelamin"`
	KdJenisKelamin   int       `json:"kd_jenis_kelamin"`
	Umur             int       `json:"umur"`
	Alamat           string    `json:"alamat"`
	Ruangan          string    `json:"ruangan"`
	Diagnosa         string    `json:"diagnosa"`
	AlasanDirawat    string    `json:"alasan_dirawat"`
	RencanaTindakan  string    `json:"rencana_tindakan"`
	DikirimOleh      string    `json:"dikirim_oleh"`
	DPJP             string    `json:"dpjp"`
	NamaDokter       string    `json:"nama_dokter"`
	KdDokter         int       `json:"kd_dokter"`
	NipDokter        string    `json:"nip_dokter"`
	TanggalKirim     string    `json:"tanggal_kirim"`
	NamaPetugasMedis string    `json:"nama_petugas_medis"`
	TipePetugasMedis string    `json:"tipe_petugas_medis"`
	KdPetugasMedis   int       `json:"kd_petugas_medis"`
	FollowUp         string    `json:"follow_up"`
	PetugasMengantar string    `json:"petugas_mengantar"`
	PetugasMenerima  string    `json:"petugas_menerima"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type SuratMasukKeperawatanUpdate struct {
	ID               string    `json:"id"`
	NoRegistrasi     string    `json:"no_registrasi"`
	NoRm             string    `json:"no_rm"`
	NamaPasien       string    `json:"nama_pasien"`
	JenisKelamin     string    `json:"jenis_kelamin"`
	KdJenisKelamin   int       `json:"kd_jenis_kelamin"`
	Umur             int       `json:"umur"`
	Alamat           string    `json:"alamat"`
	Ruangan          string    `json:"ruangan"`
	Diagnosa         string    `json:"diagnosa"`
	AlasanDirawat    string    `json:"alasan_dirawat"`
	RencanaTindakan  string    `json:"rencana_tindakan"`
	DikirimOleh      string    `json:"dikirim_oleh"`
	DPJP             string    `json:"dpjp"`
	NamaDokter       string    `json:"nama_dokter"`
	KdDokter         int       `json:"kd_dokter"`
	NipDokter        string    `json:"nip_dokter"`
	TanggalKirim     string    `json:"tanggal_kirim"`
	NamaPetugasMedis string    `json:"nama_petugas_medis"`
	TipePetugasMedis string    `json:"tipe_petugas_medis"`
	KdPetugasMedis   int       `json:"kd_petugas_medis"`
	FollowUp         string    `json:"follow_up"`
	PetugasMengantar string    `json:"petugas_mengantar"`
	PetugasMenerima  string    `json:"petugas_menerima"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

