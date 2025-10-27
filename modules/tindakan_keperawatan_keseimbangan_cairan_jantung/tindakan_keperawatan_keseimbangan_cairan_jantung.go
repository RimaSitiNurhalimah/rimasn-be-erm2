package TindakanKeperawatanKeseimbanganCairanJantung

import (
	"time"
)

type TindakanKeperawatanKeseimbanganCairanJantung struct {
	ID               string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama             string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir         string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan          string    `json:"ruangan" gorm:"type:varchar(225)"`
	Diagnosis        string    `json:"diagnosis" gorm:"type:varchar(225)"`
	Jam              string    `json:"jam" gorm:"type:varchar(225)"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(225)"`
	Kesadaran        string    `json:"kesadaran" gorm:"type:varchar(225)"`
	Perifer          string    `json:"perifer" gorm:"type:varchar(225)"`
	Pemasukan        string    `json:"pemasukan" gorm:"type:varchar(225)"`
	Oral             string    `json:"oral" gorm:"type:varchar(225)"`
	Parenteral       string    `json:"parenteral" gorm:"type:varchar(255)"`
	Pengeluaran      string    `json:"pengeluaran" gorm:"type:varchar(255)"`
	Muntah           string    `json:"muntah" gorm:"type:varchar(255)"`
	Ngt              string    `json:"ngt" gorm:"type:varchar(255)"`
	Bak              string    `json:"bak" gorm:"type:varchar(255)"`
	Bab              string    `json:"bab" gorm:"type:varchar(255)"`
	Paraf            string    `json:"paraf" gorm:"type:varchar(255)"`
	Jumlah           string    `json:"jumlah" gorm:"type:varchar(255)"`
	Iwl              string    `json:"iwl" gorm:"type:varchar(255)"`
	Total            string    `json:"total" gorm:"type:varchar(255)"`
	Balans           string    `json:"balans" gorm:"type:varchar(255)"`
	TTangan          string    `json:"t_tangan" gorm:"type:varchar(255)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanKeperawatanKeseimbanganCairanJantungCreate struct {
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	Ruangan          string `json:"ruangan"`
	Diagnosis        string `json:"diagnosis"`
	Jam              string `json:"jam"`
	Tanggal          string `json:"tanggal"`
	Kesadaran        string `json:"kesadaran"`
	Perifer          string `json:"perifer"`
	Pemasukan        string `json:"pemasukan"`
	Oral             string `json:"oral"`
	Parenteral       string `json:"parenteral"`
	Pengeluaran      string `json:"pengeluaran"`
	Muntah           string `json:"muntah"`
	Ngt              string `json:"ngt"`
	Bak              string `json:"bak"`
	Bab              string `json:"bab"`
	Paraf            string `json:"paraf"`
	Jumlah           string `json:"jumlah"`
	Iwl              string `json:"iwl"`
	Total            string `json:"total"`
	Balans           string `json:"balans"`
	TTangan          string `json:"t_tangan"`
}

type TindakanKeperawatanKeseimbanganCairanJantungUpdate struct {
	ID                   string `json:"id" binding:"required"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	Ruangan          string `json:"ruangan"`
	Diagnosis        string `json:"diagnosis"`
	Jam              string `json:"jam"`
	Tanggal          string `json:"tanggal"`
	Kesadaran        string `json:"kesadaran"`
	Perifer          string `json:"perifer"`
	Pemasukan        string `json:"pemasukan"`
	Oral             string `json:"oral"`
	Parenteral       string `json:"parenteral"`
	Pengeluaran      string `json:"pengeluaran"`
	Muntah           string `json:"muntah"`
	Ngt              string `json:"ngt"`
	Bak              string `json:"bak"`
	Bab              string `json:"bab"`
	Paraf            string `json:"paraf"`
	Jumlah           string `json:"jumlah"`
	Iwl              string `json:"iwl"`
	Total            string `json:"total"`
	Balans           string `json:"balans"`
	TTangan          string `json:"t_tangan"`
}
