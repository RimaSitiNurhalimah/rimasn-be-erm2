package hasilpemeriksaanspirometrimcu

import "time"

type HasilPemeriksaanSpirometriMCU struct {
	ID                  string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRM                string    `json:"no_rm" gorm:"type:varchar(50)"`          
	IdItemMCU           string    `json:"id_item_mcu" gorm:"primaryKey;type:varchar(100)"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:varchar(50)"`  
	Nama                string    `json:"nama" gorm:"type:varchar(100)"`     
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin      int       `json:"kd_jenis_kelamin" gorm:"type:int"`     
	TanggalLahir        string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`  
	TinggiBadan         string    `json:"tinggi_badan" gorm:"type:varchar(20)"` 
	BeratBadan          string    `json:"berat_badan" gorm:"type:varchar(20)"`
	Keluhan             string    `json:"keluhan" gorm:"type:text"`
	RiwayatMerokok      string    `json:"riwayat_merokok" gorm:"type:varchar(255)"`
	ObstruksiNormal     string    `json:"obstruksi_normal" gorm:"type:varchar(20)"`
	ObstruksiRingan     string    `json:"obstruksi_ringan" gorm:"type:varchar(20)"`
	ObstruksiSedang     string    `json:"obstruksi_sedang" gorm:"type:varchar(20)"`
	ObstruksiBerat      string    `json:"obstruksi_berat" gorm:"type:varchar(20)"`
	RestriksiNormal     string    `json:"restriksi_normal" gorm:"type:varchar(20)"`
	RestriksiRingan     string    `json:"restriksi_ringan" gorm:"type:varchar(20)"`
	RestriksiSedang     string    `json:"restriksi_sedang" gorm:"type:varchar(20)"`
	RestriksiBerat      string    `json:"restriksi_berat" gorm:"type:varchar(20)"`
	Kesan               string    `json:"kesan" gorm:"type:text"`
	Saran               string    `json:"saran" gorm:"type:text"`
	TanggalDibuat       string    `json:"tanggal_dibuat" gorm:"type:varchar(20)"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis      int       `json:"kd_petugas_medis" gorm:"type:int"`
	HasilUmumMCU        string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
    CreatedAt   		time.Time `json:"created_at"`
	UpdatedAt   		time.Time `json:"updated_at"`
}
type HasilPemeriksaanSpirometriMCUCreate struct {
	NoRM                string    `json:"no_rm"`
	IdItemMCU           string    `json:"id_item_mcu"`
	NoRegistrasi        string    `json:"no_registrasi"`
	Nama                string    `json:"nama"`
	JenisKelamin        string    `json:"jenis_kelamin"`
	KdJenisKelamin    	int       `json:"kd_jenis_kelamin"`
	TanggalLahir        string    `json:"tanggal_lahir"`
	TinggiBadan         string    `json:"tinggi_badan"`
	BeratBadan          string    `json:"berat_badan"`
	Keluhan             string    `json:"keluhan"`
	RiwayatMerokok      string    `json:"riwayat_merokok"`
	ObstruksiNormal     string    `json:"obstruksi_normal"`
	ObstruksiRingan     string    `json:"obstruksi_ringan"`
	ObstruksiSedang     string    `json:"obstruksi_sedang"`
	ObstruksiBerat      string    `json:"obstruksi_berat"`
	RestriksiNormal     string    `json:"restriksi_normal"`
	RestriksiRingan     string    `json:"restriksi_ringan"`
	RestriksiSedang     string    `json:"restriksi_sedang"`
	RestriksiBerat      string    `json:"restriksi_berat"`
	Kesan               string    `json:"kesan"`
	Saran               string    `json:"saran"`
	TanggalDibuat       string    `json:"tanggal_dibuat"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis"`
	KdPetugasMedis      int       `json:"kd_petugas_medis"`
	HasilUmumMCU        string    `json:"hasil_umum_mcu"`
}
type HasilPemeriksaanSpirometriMCUUpdate struct {
	ID                  string    `json:"id"`
	NoRM                string    `json:"no_rm"`
	IdItemMCU           string    `json:"id_item_mcu"`
	NoRegistrasi        string    `json:"no_registrasi"`
	Nama                string    `json:"nama"`
	JenisKelamin        string    `json:"jenis_kelamin"`
	KdJenisKelamin    	int       `json:"kd_jenis_kelamin"`
	TanggalLahir        string    `json:"tanggal_lahir"`
	TinggiBadan         string    `json:"tinggi_badan"`
	BeratBadan          string    `json:"berat_badan"`
	Keluhan             string    `json:"keluhan"`
	RiwayatMerokok      string    `json:"riwayat_merokok"`
	ObstruksiNormal     string    `json:"obstruksi_normal"`
	ObstruksiRingan     string    `json:"obstruksi_ringan"`
	ObstruksiSedang     string    `json:"obstruksi_sedang"`
	ObstruksiBerat      string    `json:"obstruksi_berat"`
	RestriksiNormal     string    `json:"restriksi_normal"`
	RestriksiRingan     string    `json:"restriksi_ringan"`
	RestriksiSedang     string    `json:"restriksi_sedang"`
	RestriksiBerat      string    `json:"restriksi_berat"`
	Kesan               string    `json:"kesan"`
	Saran               string    `json:"saran"`
	TanggalDibuat       string    `json:"tanggal_dibuat"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis"`
	KdPetugasMedis      int       `json:"kd_petugas_medis"`
	HasilUmumMCU        string    `json:"hasil_umum_mcu"`
}

