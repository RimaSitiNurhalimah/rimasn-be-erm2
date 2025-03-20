package peresepan_hemodialisa

import "time"

type PeresepanHemodialisa struct {
	ID                  string    `json:"id" gorm:"primaryKey;type:char(14)"`
	TanggalLahir        string    `json:"tanggal_lahir" gorm:"type:text"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:text"`
	NoRm                string    `json:"no_rm" gorm:"type:text"`
	Nama                string    `json:"nama" gorm:"type:text"`
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:text"`
	BbKering            string    `json:"bb_kering" gorm:"type:text"`
	FrekuensiHd         string    `json:"frekuensi_hd" gorm:"type:text"`
	LamaHd              string    `json:"lama_hd" gorm:"type:text"`
	DialiserLuas        string    `json:"dialiser_luas" gorm:"type:text"`
	DialisisFlow        string    `json:"dialisis_flow" gorm:"type:text"`
	KecepatanAliran     string    `json:"kecepatan_aliran" gorm:"type:text"`
	JenisAksesVaskuler  string    `json:"jenis_akses_vaskuler" gorm:"type:text"`
	UkuranJarumFistula  string    `json:"ukuran_jarum_fistula" gorm:"type:text"`
	HeparinAwal         string    `json:"heparin_awal" gorm:"type:text"`
	HeparinPemeliharaan string    `json:"heparin_pemeliharaan" gorm:"type:text"`
	KDDokter            int64     `json:"kd_dokter" gorm:"type:int"`
	NamaDokter          string    `json:"nama_dokter" gorm:"type:text"`
	TanggalPeresepan    string    `json:"tanggal_peresepan" gorm:"type:text"`
	WaktuPeresepan      string    `json:"waktu_peresepan" gorm:"type:text"`
	CreatedAt           time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type PeresepanHemodialisaCreate struct {
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	NoRm         string `json:"no_rm" gorm:"type:text"`
	Nama         string `json:"nama" gorm:"type:text"`
	JenisKelamin string `json:"jenis_kelamin" gorm:"type:text"`
	TanggalLahir string `json:"tanggal_lahir" gorm:"type:text"`

	// Tanggal 1
	BbKering            string `json:"bb_kering" gorm:"type:text"`
	FrekuensiHd         string `json:"frekuensi_hd" gorm:"type:text"`
	LamaHd              string `json:"lama_hd" gorm:"type:text"`
	DialiserLuas        string `json:"dialiser_luas" gorm:"type:text"`
	DialisisFlow        string `json:"dialisis_flow" gorm:"type:text"`
	KecepatanAliran     string `json:"kecepatan_aliran" gorm:"type:text"`
	JenisAksesVaskuler  string `json:"jenis_akses_vaskuler" gorm:"type:text"`
	UkuranJarumFistula  string `json:"ukuran_jarum_fistula" gorm:"type:text"`
	HeparinAwal         string `json:"heparin_awal" gorm:"type:text"`
	HeparinPemeliharaan string `json:"heparin_pemeliharaan" gorm:"type:text"`
	KDDokter            int64  `json:"kd_dokter" gorm:"type:int"`
	NamaDokter          string `json:"nama_dokter" gorm:"type:text"`
	TanggalPeresepan    string `json:"tanggal_peresepan" gorm:"type:text"`
	WaktuPeresepan      string `json:"waktu_peresepan" gorm:"type:text"`
}

type PeresepanHemodialisaUpdate struct {
	ID           string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	NoRm         string `json:"no_rm" gorm:"type:text"`
	Nama         string `json:"nama" gorm:"type:text"`
	JenisKelamin string `json:"jenis_kelamin" gorm:"type:text"`

	// Tanggal 1
	BbKering            string `json:"bb_kering" gorm:"type:text"`
	FrekuensiHd         string `json:"frekuensi_hd" gorm:"type:text"`
	LamaHd              string `json:"lama_hd" gorm:"type:text"`
	DialiserLuas        string `json:"dialiser_luas" gorm:"type:text"`
	DialisisFlow        string `json:"dialisis_flow" gorm:"type:text"`
	KecepatanAliran     string `json:"kecepatan_aliran" gorm:"type:text"`
	JenisAksesVaskuler  string `json:"jenis_akses_vaskuler" gorm:"type:text"`
	UkuranJarumFistula  string `json:"ukuran_jarum_fistula" gorm:"type:text"`
	HeparinAwal         string `json:"heparin_awal" gorm:"type:text"`
	HeparinPemeliharaan string `json:"heparin_pemeliharaan" gorm:"type:text"`
	KDDokter            int64  `json:"kd_dokter" gorm:"type:int"`
	NamaDokter          string `json:"nama_dokter" gorm:"type:text"`
	TanggalPeresepan    string `json:"tanggal_peresepan" gorm:"type:text"`
	WaktuPeresepan      string `json:"waktu_peresepan" gorm:"type:text"`
}
