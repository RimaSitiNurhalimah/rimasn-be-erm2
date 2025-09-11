package BlankoRujukanRsLainJantung

import (
	"time"
)

type BlankoRujukanRsLainJantung struct {
	ID                                    string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                                  string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                                  string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis                      string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis                      string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                          string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                        int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                              string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                          string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                        int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	DariRuangan                           string    `json:"dari_ruangan" gorm:"type:varchar(255)"`
	Tanggal                               string    `json:"tanggal" gorm:"type:varchar(255)"`
	NoTelepon                             string    `json:"no_telepon" gorm:"type:varchar(225)"`
	AmbulanceBerangkatPukul               string    `json:"ambulance_berangkat_pukul" gorm:"type:varchar(225)"`
	TibaDiTempatTujuanPukul               string    `json:"tiba_di_tempat_tujuan_pukul" gorm:"type:varchar(225)"`
	AlasanMerujuk                         string    `json:"alasan_merujuk" gorm:"type:varchar(225)"`
	Klinikal                              string    `json:"klinikal" gorm:"type:text"`
	NonKlinikal                           string    `json:"non_klinikal" gorm:"type:varchar(225)"`
	NonKlinikalLainnya                    string    `json:"non_klinikal_lainnya" gorm:"type:varchar(225)"`
	DiagnosisMedis                        string    `json:"diagnosis_medis" gorm:"type:varchar(225)"`
	CatatanKlinis                         string    `json:"catatan_klinis" gorm:"type:varchar(225)"`
	Alergi                                string    `json:"alergi" gorm:"type:varchar(225)"`
	Pengobatan                            string    `json:"pengobatan" gorm:"type:varchar(225)"`
	RiwayatPenyakit                       string    `json:"riwayat_penyakit" gorm:"type:varchar(225)"`
	RiwayatPenyakitLainnya                string    `json:"riwayat_penyakit_lainnya" gorm:"type:varchar(225)"`
	IntakeOralTerakhir                    string    `json:"intake_oral_terakhir" gorm:"type:text"`
	TindakanYangTelahDilakukan            string    `json:"tindakan_yang_telah_dilakukan" gorm:"type:text"`
	KondisiPasienSaatIni                  string    `json:"kondisi_pasien_saat_ini" gorm:"type:varchar(225)"`
	Kesadaran                             string    `json:"kesadaran" gorm:"type:varchar(225)"`
	GCS                                   string    `json:"gcs" gorm:"type:varchar(225)"`
	E                                     string    `json:"e" gorm:"type:varchar(225)"`
	V                                     string    `json:"v" gorm:"type:varchar(225)"`
	M                                     string    `json:"m" gorm:"type:varchar(225)"`
	Pupil                                 string    `json:"pupil" gorm:"type:varchar(225)"`
	ReflexCahaya                          string    `json:"reflex_cahaya" gorm:"type:varchar(225)"`
	TD                                    string    `json:"td" gorm:"type:varchar(225)"`
	Nadi                                  string    `json:"nadi" gorm:"type:varchar(225)"`
	Suhu                                  string    `json:"suhu" gorm:"type:varchar(225)"`
	Pernafasan                            string    `json:"pernafasan" gorm:"type:varchar(225)"`
	PasienMemakaiPeralatanMedis           string    `json:"pasien_memakai_peralatan_medis" gorm:"type:varchar(225)"`
	PerawatanPasienLanjutan               string    `json:"perawatan_pasien_lanjutan" gorm:"type:varchar(225)"`
	KejadianKlinisSelamaDilakukanTransfer string    `json:"kejadian_klinis_selama_dilakukan_transfer" gorm:"type:varchar(225)"`
	TanggalDanWaktuSerahTerimaPasien      string    `json:"tanggal_dan_waktu_serah_terima_pasien" gorm:"type:varchar(225)"`
	StaffYangMelakukanRujukan             string    `json:"staff_yang_melakukan_rujukan" gorm:"type:varchar(225)"`
	StaffYangMenerimaPasien               string    `json:"staff_yang_menerima_pasien" gorm:"type:varchar(225)"`
	CreatedAt                             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type BlankoRujukanRsLainJantungCreate struct {
	Nama                                  string `json:"nama"`
NoRm                                  string `json:"no_rm"`
NamaPetugasMedis                      string `json:"nama_petugas_medis"`
TipePetugasMedis                      string `json:"tipe_petugas_medis"`
NoRegistrasi                          string `json:"no_registrasi"`
KdPetugasMedis                        int64  `json:"kd_petugas_medis"`
TglLahir                              string `json:"tgl_lahir"`
JenisKelamin                          string `json:"jenis_kelamin"`
KdJenisKelamin                        int64  `json:"kd_jenis_kelamin"`
DariRuangan                           string `json:"dari_ruangan"`
Tanggal                               string `json:"tanggal"`
NoTelepon                             string `json:"no_telepon"`
AmbulanceBerangkatPukul               string `json:"ambulance_berangkat_pukul"`
TibaDiTempatTujuanPukul               string `json:"tiba_di_tempat_tujuan_pukul"`
AlasanMerujuk                         string `json:"alasan_merujuk"`
Klinikal                              string `json:"klinikal"`
NonKlinikal                           string `json:"non_klinikal"`
NonKlinikalLainnya                    string `json:"non_klinikal_lainnya"`
DiagnosisMedis                        string `json:"diagnosis_medis"`
CatatanKlinis                         string `json:"catatan_klinis"`
Alergi                                string `json:"alergi"`
Pengobatan                            string `json:"pengobatan"`
RiwayatPenyakit                       string `json:"riwayat_penyakit"`
RiwayatPenyakitLainnya                string `json:"riwayat_penyakit_lainnya"`
IntakeOralTerakhir                    string `json:"intake_oral_terakhir"`
TindakanYangTelahDilakukan            string `json:"tindakan_yang_telah_dilakukan"`
KondisiPasienSaatIni                  string `json:"kondisi_pasien_saat_ini"`
Kesadaran                             string `json:"kesadaran"`
GCS                                   string `json:"gcs"`
E                                     string `json:"e"`
V                                     string `json:"v"`
M                                     string `json:"m"`
Pupil                                 string `json:"pupil"`
ReflexCahaya                          string `json:"reflex_cahaya"`
TD                                    string `json:"td"`
Nadi                                  string `json:"nadi"`
Suhu                                  string `json:"suhu"`
Pernafasan                            string `json:"pernafasan"`
PasienMemakaiPeralatanMedis           string `json:"pasien_memakai_peralatan_medis"`
PerawatanPasienLanjutan               string `json:"perawatan_pasien_lanjutan"`
KejadianKlinisSelamaDilakukanTransfer string `json:"kejadian_klinis_selama_dilakukan_transfer"`
TanggalDanWaktuSerahTerimaPasien      string `json:"tanggal_dan_waktu_serah_terima_pasien"`
StaffYangMelakukanRujukan             string `json:"staff_yang_melakukan_rujukan"`
StaffYangMenerimaPasien               string `json:"staff_yang_menerima_pasien"`

}

type BlankoRujukanRsLainJantungUpdate struct {
	ID                    string `json:"id" binding:"required"`
	Nama                                  string `json:"nama"`
NoRm                                  string `json:"no_rm"`
NamaPetugasMedis                      string `json:"nama_petugas_medis"`
TipePetugasMedis                      string `json:"tipe_petugas_medis"`
NoRegistrasi                          string `json:"no_registrasi"`
KdPetugasMedis                        int64  `json:"kd_petugas_medis"`
TglLahir                              string `json:"tgl_lahir"`
JenisKelamin                          string `json:"jenis_kelamin"`
KdJenisKelamin                        int64  `json:"kd_jenis_kelamin"`
DariRuangan                           string `json:"dari_ruangan"`
Tanggal                               string `json:"tanggal"`
NoTelepon                             string `json:"no_telepon"`
AmbulanceBerangkatPukul               string `json:"ambulance_berangkat_pukul"`
TibaDiTempatTujuanPukul               string `json:"tiba_di_tempat_tujuan_pukul"`
AlasanMerujuk                         string `json:"alasan_merujuk"`
Klinikal                              string `json:"klinikal"`
NonKlinikal                           string `json:"non_klinikal"`
NonKlinikalLainnya                    string `json:"non_klinikal_lainnya"`
DiagnosisMedis                        string `json:"diagnosis_medis"`
CatatanKlinis                         string `json:"catatan_klinis"`
Alergi                                string `json:"alergi"`
Pengobatan                            string `json:"pengobatan"`
RiwayatPenyakit                       string `json:"riwayat_penyakit"`
RiwayatPenyakitLainnya                string `json:"riwayat_penyakit_lainnya"`
IntakeOralTerakhir                    string `json:"intake_oral_terakhir"`
TindakanYangTelahDilakukan            string `json:"tindakan_yang_telah_dilakukan"`
KondisiPasienSaatIni                  string `json:"kondisi_pasien_saat_ini"`
Kesadaran                             string `json:"kesadaran"`
GCS                                   string `json:"gcs"`
E                                     string `json:"e"`
V                                     string `json:"v"`
M                                     string `json:"m"`
Pupil                                 string `json:"pupil"`
ReflexCahaya                          string `json:"reflex_cahaya"`
TD                                    string `json:"td"`
Nadi                                  string `json:"nadi"`
Suhu                                  string `json:"suhu"`
Pernafasan                            string `json:"pernafasan"`
PasienMemakaiPeralatanMedis           string `json:"pasien_memakai_peralatan_medis"`
PerawatanPasienLanjutan               string `json:"perawatan_pasien_lanjutan"`
KejadianKlinisSelamaDilakukanTransfer string `json:"kejadian_klinis_selama_dilakukan_transfer"`
TanggalDanWaktuSerahTerimaPasien      string `json:"tanggal_dan_waktu_serah_terima_pasien"`
StaffYangMelakukanRujukan             string `json:"staff_yang_melakukan_rujukan"`
StaffYangMenerimaPasien               string `json:"staff_yang_menerima_pasien"`
}
