package CheklistPlanningBrakhiterapi

import (
	"time"
)

type CheklistPlanningBrakhiterapi struct {
	ID                           string    `json:"id" gorm:"type:varchar(50);primaryKey"`
	Nama                         string    `json:"nama" gorm:"type:varchar(20)"`
	NoRm                         string    `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir                     string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                 string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin               int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	NamaPetugasMedis             string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis             string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                 string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis               int64     `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPasien                   string    `json:"nama_pasien" gorm:"type:varchar(225)"`
	Umur                         string    `json:"umur" gorm:"type:varchar(225)"`
	Diagnosis                    string    `json:"diagnosis" gorm:"type:varchar(255)"`
	Teknik                       string    `json:"teknik" gorm:"type:text"`
	JenisTindakan                string    `json:"jenis_tindakan" gorm:"type:varchar(255)"`
	TanggalQA                    string    `json:"tanggal_qa" gorm:"type:text"`
	Tanggal                      string    `json:"tanggal" gorm:"type:varchar(255)"`
	Dokter                       string    `json:"dokter" gorm:"type:varchar(225)"`
	Catatan                      string    `json:"catatan" gorm:"type:text"`
	Pesawat                      string    `json:"pesawat" gorm:"type:varchar(255)"`
	Energi                       string    `json:"energi" gorm:"type:varchar(225)"`
	TeknikPenyinaran             string    `json:"teknik_penyinaran" gorm:"type:varchar(225)"`
	TotalDosis                   string    `json:"total_dosis" gorm:"type:varchar(225)"`
	TotalDosisLainnya            string    `json:"total_dosis_lainnya" gorm:"type:varchar(225)"`
	DosisFraksi                  string    `json:"dosis_fraksi" gorm:"type:varchar(225)"`
	DosisFraksiLainnya           string    `json:"dosis_fraksi_lainnya" gorm:"type:varchar(225)"`
	Separasi                     string    `json:"separasi" gorm:"type:varchar(50)"`
	JumlahLapangan               string    `json:"jumlah_lapangan" gorm:"type:varchar(50)"`
	LuasLapangan                 string    `json:"luas_lapangan" gorm:"type:varchar(225)"`
	SudutGantry                  string    `json:"sudut_gantry" gorm:"type:text"`
	Wedge                        string    `json:"wedge" gorm:"type:varchar(225)"`
	Blok                         string    `json:"blok" gorm:"type:varchar(225)"`
	SudutCollimator              string    `json:"sudut_collimator" gorm:"type:varchar(225)"`
	LokasiLapangan               string    `json:"lokasi_lapangan" gorm:"type:text"`
	Lokalisasi                   string    `json:"lokalisasi" gorm:"type:varchar(225)"`
	TPS                          string    `json:"tps" gorm:"type:varchar(225)"`
	Time                         string    `json:"time" gorm:"type:varchar(225)"`
	TransferData                 string    `json:"transfer_data" gorm:"type:varchar(225)"`
	Verifikasi                   string    `json:"verifikasi" gorm:"type:varchar(225)"`
	TandaTanganDokter            string    `json:"tanda_tangan_dokter" gorm:"type:text"`
	FisikiawanMedisPelaksanaQAQC string    `json:"fisikiawan_medis_pelaksana_qaqc" gorm:"type:text"`
	CreatedAt                    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                    time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CheklistPlanningBrakhiterapiCreate struct {
	Nama                         string `json:"nama"`
	NoRm                         string `json:"no_rm"`
	TglLahir                     string `json:"tgl_lahir"`
	JenisKelamin                 string `json:"jenis_kelamin"`
	KdJenisKelamin               int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis             string `json:"nama_petugas_medis"`
	TipePetugasMedis             string `json:"tipe_petugas_medis"`
	NoRegistrasi                 string `json:"no_registrasi"`
	KdPetugasMedis               int64  `json:"kd_petugas_medis"`
	NamaPasien                   string `json:"nama_pasien"`
	Umur                         string `json:"umur"`
	Diagnosis                    string `json:"diagnosis"`
	Teknik                       string `json:"teknik"`
	JenisTindakan                string `json:"jenis_tindakan"`
	TanggalQA                    string `json:"tanggal_qa"`
	Tanggal                      string `json:"tanggal"`
	Dokter                       string `json:"dokter"`
	Catatan                      string `json:"catatan"`
	Pesawat                      string `json:"pesawat"`
	Energi                       string `json:"energi"`
	TeknikPenyinaran             string `json:"teknik_penyinaran"`
	TotalDosis                   string `json:"total_dosis"`
	TotalDosisLainnya            string `json:"total_dosis_lainnya"`
	DosisFraksi                  string `json:"dosis_fraksi"`
	DosisFraksiLainnya           string `json:"dosis_fraksi_lainnya"`
	Separasi                     string `json:"separasi"`
	JumlahLapangan               string `json:"jumlah_lapangan"`
	LuasLapangan                 string `json:"luas_lapangan"`
	SudutGantry                  string `json:"sudut_gantry"`
	Wedge                        string `json:"wedge"`
	Blok                         string `json:"blok"`
	SudutCollimator              string `json:"sudut_collimator"`
	LokasiLapangan               string `json:"lokasi_lapangan"`
	Lokalisasi                   string `json:"lokalisasi"`
	TPS                          string `json:"tps"`
	Time                         string `json:"time"`
	TransferData                 string `json:"transfer_data"`
	Verifikasi                   string `json:"verifikasi"`
	TandaTanganDokter            string `json:"tanda_tangan_dokter"`
	FisikiawanMedisPelaksanaQAQC string `json:"fisikiawan_medis_pelaksana_qaqc"`
}

type CheklistPlanningBrakhiterapiUpdate struct {
	ID                           string `json:"id" binding:"required"`
	Nama                         string `json:"nama"`
	NoRm                         string `json:"no_rm"`
	TglLahir                     string `json:"tgl_lahir"`
	JenisKelamin                 string `json:"jenis_kelamin"`
	KdJenisKelamin               int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis             string `json:"nama_petugas_medis"`
	TipePetugasMedis             string `json:"tipe_petugas_medis"`
	NoRegistrasi                 string `json:"no_registrasi"`
	KdPetugasMedis               int64  `json:"kd_petugas_medis"`
	NamaPasien                   string `json:"nama_pasien"`
	Umur                         string `json:"umur"`
	Diagnosis                    string `json:"diagnosis"`
	Teknik                       string `json:"teknik"`
	JenisTindakan                string `json:"jenis_tindakan"`
	TanggalQA                    string `json:"tanggal_qa"`
	Tanggal                      string `json:"tanggal"`
	Dokter                       string `json:"dokter"`
	Catatan                      string `json:"catatan"`
	Pesawat                      string `json:"pesawat"`
	Energi                       string `json:"energi"`
	TeknikPenyinaran             string `json:"teknik_penyinaran"`
	TotalDosis                   string `json:"total_dosis"`
	TotalDosisLainnya            string `json:"total_dosis_lainnya"`
	DosisFraksi                  string `json:"dosis_fraksi"`
	DosisFraksiLainnya           string `json:"dosis_fraksi_lainnya"`
	Separasi                     string `json:"separasi"`
	JumlahLapangan               string `json:"jumlah_lapangan"`
	LuasLapangan                 string `json:"luas_lapangan"`
	SudutGantry                  string `json:"sudut_gantry"`
	Wedge                        string `json:"wedge"`
	Blok                         string `json:"blok"`
	SudutCollimator              string `json:"sudut_collimator"`
	LokasiLapangan               string `json:"lokasi_lapangan"`
	Lokalisasi                   string `json:"lokalisasi"`
	TPS                          string `json:"tps"`
	Time                         string `json:"time"`
	TransferData                 string `json:"transfer_data"`
	Verifikasi                   string `json:"verifikasi"`
	TandaTanganDokter            string `json:"tanda_tangan_dokter"`
	FisikiawanMedisPelaksanaQAQC string `json:"fisikiawan_medis_pelaksana_qaqc"`
}
