package pemeriksaanbronkoskopi

import (
	"time"
)

type PemeriksaanBronkoskopi struct {
	ID                 string    `json:"id" gorm:"primaryKey;type:varchar(20)"`
	Nama               string    `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi       string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	NoRm               string    `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir           string    `json:"tgl_lahir" gorm:"type:varchar(10)"`
	JenisKelamin       string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	TglPemeriksaan     string    `json:"tgl_pemeriksaan" gorm:"type:varchar(10)"`
	JamPemeriksaan     string    `json:"jam_pemeriksaan" gorm:"type:varchar(8)"`
	Ruangan            string    `json:"ruangan" gorm:"type:varchar(50)"`
	KeluhanUtama       string    `json:"keluhan_utama" gorm:"type:text"`
	DiagnosaKlinis     string    `json:"diagnosa_klinis" gorm:"type:text"`
	Pengobatan         string    `json:"pengobatan" gorm:"type:text"`
	Radiologis         string    `json:"radiologis" gorm:"type:text"`
	PemeriksaanSputum  string    `json:"pemeriksaan_sputum" gorm:"type:text"`
	MasaPendarahan     string    `json:"masa_pendarahan" gorm:"type:varchar(50)"`
	MasaPembekuan      string    `json:"masa_pembekuan" gorm:"type:varchar(50)"`
	Premedikasi        string    `json:"premedikasi" gorm:"type:text"`
	Anestesi           string    `json:"anestesi" gorm:"type:text"`
	Operator           string    `json:"operator" gorm:"type:varchar(100)"`
	AsistenOperator    string    `json:"asisten_operator" gorm:"type:varchar(100)"`
	Indikasi           string    `json:"indikasi" gorm:"type:text"`
	Laring             string    `json:"laring" gorm:"type:text"`
	PitaSuara          string    `json:"pita_suara" gorm:"type:text"`
	Trachea            string    `json:"trachea" gorm:"type:text"`
	TemuanBronkoskopi  string    `json:"temuan_bronkoskopi" gorm:"type:text"`
	PenyulitKomplikasi string    `json:"penyulit_komplikasi" gorm:"type:text"`
	Pemeriksaan        string    `json:"pemeriksaan" gorm:"type:text"`
	Laboratorium       string    `json:"laboratorium" gorm:"type:text"`
	TanggalLaporan     string    `json:"tanggal_laporan" gorm:"type:varchar(10)"`
	KdPetugasMedis     int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis   string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis   string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	CreatedAt          time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type PemeriksaanBronkoskopiCreate struct {
	Nama               string `json:"nama" binding:"required"`
	NoRegistrasi       string `json:"no_registrasi" binding:"required"`
	NoRm               string `json:"no_rm" binding:"required"`
	TglLahir           string `json:"tgl_lahir"`
	JenisKelamin       string `json:"jenis_kelamin"`
	TglPemeriksaan     string `json:"tgl_pemeriksaan"`
	JamPemeriksaan     string `json:"jam_pemeriksaan"`
	Ruangan            string `json:"ruangan"`
	KeluhanUtama       string `json:"keluhan_utama"`
	DiagnosaKlinis     string `json:"diagnosa_klinis"`
	Pengobatan         string `json:"pengobatan"`
	Radiologis         string `json:"radiologis"`
	PemeriksaanSputum  string `json:"pemeriksaan_sputum"`
	MasaPendarahan     string `json:"masa_pendarahan"`
	MasaPembekuan      string `json:"masa_pembekuan"`
	Premedikasi        string `json:"premedikasi"`
	Anestesi           string `json:"anestesi"`
	Operator           string `json:"operator"`
	AsistenOperator    string `json:"asisten_operator"`
	Indikasi           string `json:"indikasi"`
	Laring             string `json:"laring"`
	PitaSuara          string `json:"pita_suara"`
	Trachea            string `json:"trachea"`
	TemuanBronkoskopi  string `json:"temuan_bronkoskopi"`
	PenyulitKomplikasi string `json:"penyulit_komplikasi"`
	Pemeriksaan        string `json:"pemeriksaan"`
	Laboratorium       string `json:"laboratorium"`
	TanggalLaporan     string `json:"tanggal_laporan"`
	KdPetugasMedis     int    `json:"kd_petugas_medis"`
	NamaPetugasMedis   string `json:"nama_petugas_medis"`
	TipePetugasMedis   string `json:"tipe_petugas_medis"`
}

type PemeriksaanBronkoskopiUpdate struct {
	ID                 string `json:"id" binding:"required"`
	Nama               string `json:"nama"`
	NoRegistrasi       string `json:"no_registrasi"`
	NoRm               string `json:"no_rm"`
	TglLahir           string `json:"tgl_lahir"`
	JenisKelamin       string `json:"jenis_kelamin"`
	TglPemeriksaan     string `json:"tgl_pemeriksaan"`
	JamPemeriksaan     string `json:"jam_pemeriksaan"`
	Ruangan            string `json:"ruangan"`
	KeluhanUtama       string `json:"keluhan_utama"`
	DiagnosaKlinis     string `json:"diagnosa_klinis"`
	Pengobatan         string `json:"pengobatan"`
	Radiologis         string `json:"radiologis"`
	PemeriksaanSputum  string `json:"pemeriksaan_sputum"`
	MasaPendarahan     string `json:"masa_pendarahan"`
	MasaPembekuan      string `json:"masa_pembekuan"`
	Premedikasi        string `json:"premedikasi"`
	Anestesi           string `json:"anestesi"`
	Operator           string `json:"operator"`
	AsistenOperator    string `json:"asisten_operator"`
	Indikasi           string `json:"indikasi"`
	Laring             string `json:"laring"`
	PitaSuara          string `json:"pita_suara"`
	Trachea            string `json:"trachea"`
	TemuanBronkoskopi  string `json:"temuan_bronkoskopi"`
	PenyulitKomplikasi string `json:"penyulit_komplikasi"`
	Pemeriksaan        string `json:"pemeriksaan"`
	Laboratorium       string `json:"laboratorium"`
	TanggalLaporan     string `json:"tanggal_laporan"`
	KdPetugasMedis     int    `json:"kd_petugas_medis"`
	NamaPetugasMedis   string `json:"nama_petugas_medis"`
	TipePetugasMedis   string `json:"tipe_petugas_medis"`
}
