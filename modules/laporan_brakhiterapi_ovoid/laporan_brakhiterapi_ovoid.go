package laporanbrakhiterapiovoid

import "time"

type LaporanBrakhiterapiOvoid struct {
	ID                         string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	NamaPasien                 string    `json:"nama_pasien" gorm:"type:varchar(255)"`
	NoRm                       string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TanggalLahir               string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin             int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Diagnosis                  string    `json:"diagnosis" gorm:"type:varchar(255)"`
	TanggalPelaksanaan         string    `json:"tanggal_pelaksanaan" gorm:"type:varchar(50)"`
	JenisBrakhiterapi          string    `json:"jenis_brakhiterapi" gorm:"type:varchar(255)"`
	TindakanKe                 string    `json:"tindakan_ke" gorm:"type:varchar(255)"`
	DokterPelaksana            string    `json:"dokter_pelaksana" gorm:"type:varchar(100)"`
	KdDokterPelaksana          int64     `json:"kd_dokter_pelaksana" gorm:"type:int"`
	Asisten                    string    `json:"asisten" gorm:"type:varchar(100)"`
	KdAsisten                  int       `json:"kd_asisten" gorm:"type:int"`
	DokterAnestesi             string    `json:"dokter_anestesi" gorm:"type:varchar(100)"`
	KdDokterAnestesi           int64     `json:"kd_dokter_anestesi" gorm:"type:int"`
	FisikaMedis                string    `json:"fisika_medis" gorm:"type:varchar(100)"`
	KdFisikaMedis              int       `json:"kd_fisika_medis" gorm:"type:int"`
	Radiografer                string    `json:"radiografer" gorm:"type:varchar(100)"`
	KdRadiografer              int       `json:"kd_radiografer" gorm:"type:int"`
	PasienPosisiLitotomi       string    `json:"pasien_posisi_litotomi" gorm:"type:text"`
	TindakanAsepsisAntisepsis  string    `json:"tindakan_asepsis_antisepsis" gorm:"type:text"`
	PasangKateterBuli          string    `json:"pasang_kateter_buli"  gorm:"type:varchar(100)"`
	BalonKateterDiisiKontras   string    `json:"balon_kateter_diisi_kontras" gorm:"type:varchar(100)"`
	Udara					   string    `json:"udara" gorm:"type:varchar(100)"`
	PemeriksaanFisikGinekologi string    `json:"pemeriksaan_fisik_ginekologi" gorm:"type:text"`
	Inspeksi                   string    `json:"inspeksi" gorm:"type:text"`
	Inspekulo                  string    `json:"inspekulo" gorm:"type:text"`
	VT                         string    `json:"vt" gorm:"type:text"`
	PemasanganAplikator        string    `json:"pemasangan_aplikator" gorm:"type:varchar(255)"`
	PasangTamponVagina         string    `json:"pasang_tampon_vagina" gorm:"type:varchar(255)"`
	PasangKateterRectum        string    `json:"pasang_kateter_rectum" gorm:"type:varchar(255)"`
	PasangMarkerRectum         string    `json:"pasang_marker_rectum" gorm:"type:varchar(255)"`
	DilakukanFiksasiAplikator  string    `json:"dilakukan_fiksasi_aplikator" gorm:"type:varchar(255)"`
	SimulasiDenganCArm         string    `json:"simulasi_dengan_c_arm" gorm:"type:varchar(255)"`
	PlanningTPS                string    `json:"planning_tps" gorm:"type:varchar(255)"`
	DilakukanRadiasi           string    `json:"dilakukan_radiasi" gorm:"type:varchar(255)"`
	GyPadaTitikAcuan           string    `json:"gy_pada_titik_acuan" gorm:"type:varchar(255)"`
	HdrKe                      string    `json:"hdr_ke" gorm:"type:varchar(255)"`
	LepasAplikator             string    `json:"lepas_aplikator" gorm:"type:varchar(255)"`
	TindakanSelesai            string    `json:"tindakan_selesai" gorm:"type:varchar(255)"`
	JumlahPerdarahan           string    `json:"jumlah_perdarahan" gorm:"type:varchar(255)"`
	InstruksiPascaTindakan1    string    `json:"instruksi_pasca_tindakan_1" gorm:"type:text"`
	InstruksiPascaTindakan2    string    `json:"instruksi_pasca_tindakan_2" gorm:"type:text"`
	InstruksiPascaTindakan3    string    `json:"instruksi_pasca_tindakan_3" gorm:"type:text"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LaporanBrakhiterapiOvoidCreate struct {
	NamaPasien                 string `json:"nama_pasien"`
	NoRm                       string `json:"no_rm"`
	NoRegistrasi               string `json:"no_registrasi"`
	TanggalLahir               string `json:"tanggal_lahir"`
	JenisKelamin               string `json:"jenis_kelamin"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	Diagnosis                  string `json:"diagnosis"`
	TanggalPelaksanaan         string `json:"tanggal_pelaksanaan"`
	JenisBrakhiterapi          string `json:"jenis_brakhiterapi"`
	TindakanKe                 string `json:"tindakan_ke"`
	DokterPelaksana            string `json:"dokter_pelaksana"`
	KdDokterPelaksana          int64  `json:"kd_dokter_pelaksana"`
	Asisten                    string `json:"asisten"`
	KdAsisten                  int    `json:"kd_asisten"`
	DokterAnestesi             string `json:"dokter_anestesi"`
	KdDokterAnestesi           int64  `json:"kd_dokter_anestesi"`
	FisikaMedis                string `json:"fisika_medis"`
	KdFisikaMedis              int    `json:"kd_fisika_medis"`
	Radiografer                string `json:"radiografer"`
	KdRadiografer              int    `json:"kd_radiografer"`
	PasienPosisiLitotomi       string `json:"pasien_posisi_litotomi"`
	TindakanAsepsisAntisepsis  string `json:"tindakan_asepsis_antisepsis"`
	PasangKateterBuli          string `json:"pasang_kateter_buli"`
	BalonKateterDiisiKontras   string `json:"balon_kateter_diisi_kontras"`
	Udara					   string `json:"udara"`
	PemeriksaanFisikGinekologi string `json:"pemeriksaan_fisik_ginekologi"`
	Inspeksi                   string `json:"inspeksi"`
	Inspekulo                  string `json:"inspekulo"`
	VT                         string `json:"vt"`
	PemasanganAplikator        string `json:"pemasangan_aplikator"`
	PasangTamponVagina         string `json:"pasang_tampon_vagina"`
	PasangKateterRectum        string `json:"pasang_kateter_rectum"`
	PasangMarkerRectum         string `json:"pasang_marker_rectum"`
	DilakukanFiksasiAplikator  string `json:"dilakukan_fiksasi_aplikator"`
	SimulasiDenganCArm         string `json:"simulasi_dengan_c_arm"`
	PlanningTPS                string `json:"planning_tps"`
	DilakukanRadiasi           string `json:"dilakukan_radiasi"`
	GyPadaTitikAcuan           string `json:"gy_pada_titik_acuan"`
	HdrKe                      string `json:"hdr_ke"`
	LepasAplikator             string `json:"lepas_aplikator"`
	TindakanSelesai            string `json:"tindakan_selesai"`
	JumlahPerdarahan           string `json:"jumlah_perdarahan"`
	InstruksiPascaTindakan1    string `json:"instruksi_pasca_tindakan_1"`
	InstruksiPascaTindakan2    string `json:"instruksi_pasca_tindakan_2"`
	InstruksiPascaTindakan3    string `json:"instruksi_pasca_tindakan_3"`
}

type LaporanBrakhiterapiOvoidUpdate struct {
	ID                         string `json:"id" binding:"required"`
	NamaPasien                 string `json:"nama_pasien"`
	NoRm                       string `json:"no_rm"`
	NoRegistrasi               string `json:"no_registrasi"`
	TanggalLahir               string `json:"tanggal_lahir"`
	JenisKelamin               string `json:"jenis_kelamin"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	Diagnosis                  string `json:"diagnosis"`
	TanggalPelaksanaan         string `json:"tanggal_pelaksanaan"`
	JenisBrakhiterapi          string `json:"jenis_brakhiterapi"`
	TindakanKe                 string `json:"tindakan_ke"`
	DokterPelaksana            string `json:"dokter_pelaksana"`
	KdDokterPelaksana          int64  `json:"kd_dokter_pelaksana"`
	Asisten                    string `json:"asisten"`
	KdAsisten                  int    `json:"kd_asisten"`
	DokterAnestesi             string `json:"dokter_anestesi"`
	KdDokterAnestesi           int64  `json:"kd_dokter_anestesi"`
	FisikaMedis                string `json:"fisika_medis"`
	KdFisikaMedis              int    `json:"kd_fisika_medis"`
	Radiografer                string `json:"radiografer"`
	KdRadiografer			   int    `json:"kd_radiografer"`
	PasienPosisiLitotomi       string `json:"pasien_posisi_litotomi"`
	TindakanAsepsisAntisepsis  string `json:"tindakan_asepsis_antisepsis"`
	PasangKateterBuli          string `json:"pasang_kateter_buli"`
	BalonKateterDiisiKontras   string `json:"balon_kateter_diisi_kontras"`
	Udara					   string `json:"udara"`
	PemeriksaanFisikGinekologi string `json:"pemeriksaan_fisik_ginekologi"`
	Inspeksi                   string `json:"inspeksi"`
	Inspekulo                  string `json:"inspekulo"`
	VT                         string `json:"vt"`
	PasangAplikator            string `json:"pasang_aplikator"`
	PasangTamponVagina         string `json:"pasang_tampon_vagina"`
	PasangKateterRectum        string `json:"pasang_kateter_rectum"`
	PasangMarkerRectum         string `json:"pasang_marker_rectum"`
	DilakukanFiksasiAplikator  string `json:"dilakukan_fiksasi_aplikator"`
	SimulasiDenganCArm         string `json:"simulasi_dengan_c_arm"`
	PlanningTPS                string `json:"planning_tps"`
	DilakukanRadiasi           string `json:"dilakukan_radiasi"`
	GyPadaTitikAcuan           string `json:"gy_pada_titik_acuan"`
	HdrKe                      string `json:"hdr_ke"`
	LepasAplikator             string `json:"lepas_aplikator"`
	TindakanSelesai            string `json:"tindakan_selesai"`
	JumlahPerdarahan           string `json:"jumlah_perdarahan"`
	InstruksiPascaTindakan1    string `json:"instruksi_pasca_tindakan_1"`
	InstruksiPascaTindakan2    string `json:"instruksi_pasca_tindakan_2"`
	InstruksiPascaTindakan3    string `json:"instruksi_pasca_tindakan_3"`
}