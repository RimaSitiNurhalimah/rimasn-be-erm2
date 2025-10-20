package hasilpemeriksaanekgmcu

import "time"

type HasilPemeriksaanEKGMCU struct {
    ID                    string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
    IdItem                string    `json:"id_item" gorm:"type:varchar(255)"`
    NoRM          	      string    `json:"no_rm" gorm:"type:varchar(20)"`
    NoRegistrasi 	      string    `json:"no_registrasi" gorm:"type:varchar(20)"`
    Nama         	      string    `json:"nama" gorm:"type:varchar(200)"`
	Umur         	      string    `json:"umur" gorm:"type:varchar(200)"`
    Alamat       	      string    `json:"alamat" gorm:"type:varchar(255)"`
    NamaPetugasMedis      string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis	      int       `json:"kd_petugas_medis" gorm:"type:int"`
	Kesimpulan            string    `json:"kesimpulan" gorm:"type:text"`
    TanggalDibuat      	  string    `json:"tanggal_dibuat" gorm:"type:varchar(200)"`
	DokterSpesialisJantung string   `json:"dokter_spesialis_jantung" gorm:"type:varchar(255)"` 
	KdDokter              int       `json:"kd_dokter" gorm:"type:int"`
    HasilUmumMCU           string   `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
    CreatedAt    	      time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt             time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanEKGMCUCreate struct {
    IdItem                string    `json:"id_item"`
    NoRM          	      string    `json:"no_rm"`
    NoRegistrasi 	      string    `json:"no_registrasi"`
    Nama         	      string    `json:"nama"`
	Umur         	      string    `json:"umur"`
    Alamat       	      string    `json:"alamat"`
    NamaPetugasMedis      string    `json:"nama_petugas_medis"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis"`
	KdPetugasMedis	      int       `json:"kd_petugas_medis"`
	Kesimpulan            string    `json:"kesimpulan"`
    TanggalDibuat      	  string    `json:"tanggal_dibuat"`
	DokterSpesialisJantung string   `json:"dokter_spesialis_jantung"`
	KdDokter              int       `json:"kd_dokter"`
    HasilUmumMCU          string    `json:"hasil_umum_mcu"`
}

type HasilPemeriksaanEKGMCUUpdate struct {
    ID                    string    `json:"id"`
    IdItem                string    `json:"id_item"`
    NoRM          	      string    `json:"no_rm"`
    NoRegistrasi 	      string    `json:"no_registrasi"`
    Nama         	      string    `json:"nama"`
	Umur         	      string    `json:"umur"`
    Alamat       	      string    `json:"alamat"`
    NamaPetugasMedis      string    `json:"nama_petugas_medis"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis"`
	KdPetugasMedis	      int       `json:"kd_petugas_medis"`
	Kesimpulan            string    `json:"kesimpulan"`
    TanggalDibuat      	  string    `json:"tanggal_dibuat"`
	DokterSpesialisJantung string   `json:"dokter_spesialis_jantung"`
	KdDokter              int       `json:"kd_dokter"`
    HasilUmumMCU          string    `json:"hasil_umum_mcu"`
}