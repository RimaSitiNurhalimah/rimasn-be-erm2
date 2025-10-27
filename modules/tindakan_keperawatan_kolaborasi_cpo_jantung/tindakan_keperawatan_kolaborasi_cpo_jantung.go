package TindakanKeperawatanKolaborasiCPOJantung

import (
	"time"
)

type TindakanKeperawatanKolaborasiCPOJantung struct {
	ID                  string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NamaPasien          string    `json:"nama_pasien" gorm:"type:varchar(225)"`
	NoRm                string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis      int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir            string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin      int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan             string    `json:"ruangan" gorm:"type:varchar(225)"`
	BB                  string    `json:"bb" gorm:"type:varchar(225)"`
	AlergiObat          string    `json:"alergi_obat" gorm:"type:varchar(225)"`
	CaraPembayaran      string    `json:"cara_pembayaran" gorm:"type:varchar(225)"`
	Diagnosa            string    `json:"diagnosa" gorm:"type:varchar(225)"`
	NamaObat            string    `json:"nama_obat" gorm:"type:varchar(225)"`
	AturanPakai         string    `json:"aturan_pakai" gorm:"type:varchar(225)"`
	Tanggal             string    `json:"tanggal" gorm:"type:varchar(225)"`
	JamPemberian        string    `json:"jam_pemberian" gorm:"type:varchar(255)"`
	Pg                  string    `json:"pg" gorm:"type:varchar(255)"`
	Prf                 string    `json:"prf" gorm:"type:varchar(255)"`
	Si                  string    `json:"si" gorm:"type:varchar(255)"`
	Sr                  string    `json:"sr" gorm:"type:varchar(255)"`
	Ml                  string    `json:"ml" gorm:"type:varchar(255)"`
	Checklist           string    `json:"checklist" gorm:"type:varchar(255)"`
	ParafDanNama        string    `json:"paraf_dan_nama" gorm:"type:varchar(255)"`
	ROTD                string    `json:"rotd" gorm:"type:varchar(255)"`
	TandaTanganDPJP     string    `json:"tanda_tangan_dpjp" gorm:"type:varchar(255)"`
	TandaTanganApoteker string    `json:"tanda_tangan_apoteker" gorm:"type:varchar(255)"`
	TandaTanganPerawat  string    `json:"tanda_tangan_perawat" gorm:"type:varchar(255)"`
	CreatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanKeperawatanKolaborasiCPOJantungCreate struct {
	NamaPasien          string `json:"nama_pasien"`
	NoRm                string `json:"no_rm"`
	NamaPetugasMedis    string `json:"nama_petugas_medis"`
	TipePetugasMedis    string `json:"tipe_petugas_medis"`
	NoRegistrasi        string `json:"no_registrasi"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis"`
	TglLahir            string `json:"tgl_lahir"`
	JenisKelamin        string `json:"jenis_kelamin"`
	KdJenisKelamin      int64  `json:"kd_jenis_kelamin"`
	Ruangan             string `json:"ruangan"`
	BB                  string `json:"bb"`
	AlergiObat          string `json:"alergi_obat"`
	CaraPembayaran      string `json:"cara_pembayaran"`
	Diagnosa            string `json:"diagnosa"`
	NamaObat            string `json:"nama_obat"`
	AturanPakai         string `json:"aturan_pakai"`
	Tanggal             string `json:"tanggal"`
	JamPemberian        string `json:"jam_pemberian"`
	Pg                  string `json:"pg"`
	Prf                 string `json:"prf"`
	Si                  string `json:"si"`
	Sr                  string `json:"sr"`
	Ml                  string `json:"ml"`
	Checklist           string `json:"checklist"`
	ParafDanNama        string `json:"paraf_dan_nama"`
	ROTD                string `json:"rotd"`
	TandaTanganDPJP     string `json:"tanda_tangan_dpjp"`
	TandaTanganApoteker string `json:"tanda_tangan_apoteker"`
	TandaTanganPerawat  string `json:"tanda_tangan_perawat"`
}

type TindakanKeperawatanKolaborasiCPOJantungUpdate struct {
	ID                  string `json:"id" binding:"required"`
	NamaPasien          string `json:"nama_pasien"`
	NoRm                string `json:"no_rm"`
	NamaPetugasMedis    string `json:"nama_petugas_medis"`
	TipePetugasMedis    string `json:"tipe_petugas_medis"`
	NoRegistrasi        string `json:"no_registrasi"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis"`
	TglLahir            string `json:"tgl_lahir"`
	JenisKelamin        string `json:"jenis_kelamin"`
	KdJenisKelamin      int64  `json:"kd_jenis_kelamin"`
	Ruangan             string `json:"ruangan"`
	BB                  string `json:"bb"`
	AlergiObat          string `json:"alergi_obat"`
	CaraPembayaran      string `json:"cara_pembayaran"`
	Diagnosa            string `json:"diagnosa"`
	NamaObat            string `json:"nama_obat"`
	AturanPakai         string `json:"aturan_pakai"`
	Tanggal             string `json:"tanggal"`
	JamPemberian        string `json:"jam_pemberian"`
	Pg                  string `json:"pg"`
	Prf                 string `json:"prf"`
	Si                  string `json:"si"`
	Sr                  string `json:"sr"`
	Ml                  string `json:"ml"`
	Checklist           string `json:"checklist"`
	ParafDanNama        string `json:"paraf_dan_nama"`
	ROTD                string `json:"rotd"`
	TandaTanganDPJP     string `json:"tanda_tangan_dpjp"`
	TandaTanganApoteker string `json:"tanda_tangan_apoteker"`
	TandaTanganPerawat  string `json:"tanda_tangan_perawat"`
}
