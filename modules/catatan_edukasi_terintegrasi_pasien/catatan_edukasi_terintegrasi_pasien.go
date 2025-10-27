package CatatanEdukasiTerintegrasiPasien

import (
	"time"
)

type CatatanEdukasiTerintegrasiPasien struct {
	ID                         string    `json:"id" gorm:"primaryKey;column:id;type:varchar(50);"`
	Nama                       string    `json:"nama" gorm:"column:nama;type:varchar(255);"`
	NoRm                       string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	TglLahir                   string    `json:"tgl_lahir" gorm:"column:tgl_lahir;type:varchar(50)"`
	KdJenisKelamin             int64     `json:"kd_jenis_kelamin" gorm:"column:kd_jenis_kelamin;type:int"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(50)"`
	NamaPetugasMedis           string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis           string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis             int64     `json:"kd_petugas_medis" gorm:"type:int"`
	Ruangan                    string    `json:"ruangan" gorm:"column:ruangan;type:varchar(50)"`
	HambatanBelajar            string    `json:"hambatan_belajar" gorm:"column:hambatan_belajar;type:varchar(225)"`
	HambatanBahasa             string    `json:"hambatan_bahasa" gorm:"column:hambatan_bahasa;type:varchar(225)"`
	PertimbanganNilaiDanBudaya string    `json:"pertimbangan_nilai_dan_budaya" gorm:"column:pertimbangan_nilai_dan_budaya;type:varchar(255)"`
	GayaBelajarYangDisukai     string    `json:"gaya_belajar_yang_disukai" gorm:"column:gaya_belajar_yang_disukai;type:varchar(255)"`
	PenerimaEdukasi            string    `json:"penerima_edukasi" gorm:"column:penerima_edukasi;type:varchar(255)"`
	PenerimaEdukasiLainnya     string    `json:"penerima_edukasi_lainnya" gorm:"column:penerima_edukasi_lainnya;type:varchar(255)"`
	MetodePembelajaran         string    `json:"metode_pembelajaran" gorm:"column:metode_pembelajaran;type:varchar(255)"`
	MetodePembelajaranLainnya  string    `json:"metode_pembelajaran_lainnya" gorm:"column:metode_pembelajaran_lainnya;type:varchar(255)"`
	EvaluasiPembelajaran       string    `json:"evaluasi_pembelajaran" gorm:"column:evaluasi_pembelajaran;type:varchar(255)"`
	TanggalDanTandaTangan      string    `json:"tanggal_dan_tanda_tangan" gorm:"column:tanggal_dan_tanda_tangan;type:varchar(255)"`
	KdRuangan                  int64     `json:"kd_ruangan" gorm:"column:kd_ruangan;type:int"`
	KdGedung                   int64     `json:"kd_gedung" gorm:"column:kd_gedung;type:int"`
	Gedung                     string    `json:"gedung" gorm:"column:gedung;type:varchar(255)"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CatatanEdukasiTerintegrasiPasienCreate struct {
	Nama                       string `json:"nama"`
	NoRm                       string `json:"no_rm"`
	TglLahir                   string `json:"tgl_lahir"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	JenisKelamin               string `json:"jenis_kelamin"`
	NamaPetugasMedis           string `json:"nama_petugas_medis"`
	TipePetugasMedis           string `json:"tipe_petugas_medis"`
	NoRegistrasi               string `json:"no_registrasi"`
	KdPetugasMedis             int64  `json:"kd_petugas_medis"`
	Ruangan                    string `json:"ruangan"`
	HambatanBelajar            string `json:"hambatan_belajar"`
	HambatanBahasa             string `json:"hambatan_bahasa"`
	PertimbanganNilaiDanBudaya string `json:"pertimbangan_nilai_dan_budaya"`
	GayaBelajarYangDisukai     string `json:"gaya_belajar_yang_disukai"`
	PenerimaEdukasi            string `json:"penerima_edukasi"`
	PenerimaEdukasiLainnya     string `json:"penerima_edukasi_lainnya"`
	MetodePembelajaran         string `json:"metode_pembelajaran"`
	MetodePembelajaranLainnya  string `json:"metode_pembelajaran_lainnya"`
	EvaluasiPembelajaran       string `json:"evaluasi_pembelajaran"`
	TanggalDanTandaTangan      string `json:"tanggal_dan_tanda_tangan"`
	KdRuangan                  int64  `json:"kd_ruangan"`
	KdGedung                   int64  `json:"kd_gedung"`
	Gedung                     string `json:"gedung"`
}

type CatatanEdukasiTerintegrasiPasienUpdate struct {
	ID                         string `json:"id"`
	Nama                       string `json:"nama"`
	NoRm                       string `json:"no_rm"`
	TglLahir                   string `json:"tgl_lahir"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	JenisKelamin               string `json:"jenis_kelamin"`
	NamaPetugasMedis           string `json:"nama_petugas_medis"`
	TipePetugasMedis           string `json:"tipe_petugas_medis"`
	NoRegistrasi               string `json:"no_registrasi"`
	KdPetugasMedis             int64  `json:"kd_petugas_medis"`
	Ruangan                    string `json:"ruangan"`
	HambatanBelajar            string `json:"hambatan_belajar"`
	HambatanBahasa             string `json:"hambatan_bahasa"`
	PertimbanganNilaiDanBudaya string `json:"pertimbangan_nilai_dan_budaya"`
	GayaBelajarYangDisukai     string `json:"gaya_belajar_yang_disukai"`
	PenerimaEdukasi            string `json:"penerima_edukasi"`
	PenerimaEdukasiLainnya     string `json:"penerima_edukasi_lainnya"`
	MetodePembelajaran         string `json:"metode_pembelajaran"`
	MetodePembelajaranLainnya  string `json:"metode_pembelajaran_lainnya"`
	EvaluasiPembelajaran       string `json:"evaluasi_pembelajaran"`
	TanggalDanTandaTangan      string `json:"tanggal_dan_tanda_tangan"`
	KdRuangan                  int64  `json:"kd_ruangan"`
	KdGedung                   int64  `json:"kd_gedung"`
	Gedung                     string `json:"gedung"`
}

type TopikEdukasi struct {
	ID                                 string    `json:"id" gorm:"primaryKey;column:id;type:varchar(14);"`
	IdCatatanEdukasiTerintegrasiPasien string    `json:"id_catatan_edukasi_terintegrasi_pasien" gorm:"column:id_catatan_edukasi_terintegrasi_pasien;type:varchar(255);"`
	TglJam                             string    `json:"tgl_jam" gorm:"column:tgl_jam;type:varchar(255);"`
	TopikEdukasi                       int64     `json:"topik_edukasi" gorm:"column:topik_edukasi;type:int8;"`
	HalamanBelajar                     string    `json:"halaman_belajar" gorm:"column:halaman_belajar;type:varchar(255);"`
	HalamanEdukasi                     string    `json:"halaman_edukasi" gorm:"column:halaman_edukasi;type:varchar(255);"`
	MetodePembelajaran                 string    `json:"metode_pembelajaran" gorm:"column:metode_pembelajaran;type:varchar(255);"`
	EvaluasiPembelajaran               string    `json:"evaluasi_pembelajaran" gorm:"column:evaluasi_pembelajaran;type:varchar(255);"`
	TandaTangan                        string    `json:"tanda_tangan" gorm:"column:tanda_tangan;type:varchar(255);"`
	TandaTanganNamaPenerimaEdukasi     string    `json:"tanda_tangan_nama_penerima_edukasi" gorm:"column:tanda_tangan_nama_penerima_edukasi;type:varchar(255);"`
	Keterangan                         string    `json:"keterangan" gorm:"column:keterangan;type:varchar(255);"`
	CreatedAt                          time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                          time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TopikEdukasiCreate struct {
	ID                                 string `json:"id"`
	IdCatatanEdukasiTerintegrasiPasien string `json:"id_catatan_edukasi_terintegrasi_pasien"`
	TglJam                             string `json:"tgl_jam"`
	TopikEdukasi                       int64  `json:"topik_edukasi"`
	HalamanBelajar                     string `json:"halaman_belajar"`
	HalamanEdukasi                     string `json:"halaman_edukasi"`
	MetodePembelajaran                 string `json:"metode_pembelajaran"`
	EvaluasiPembelajaran               string `json:"evaluasi_pembelajaran"`
	TandaTangan                        string `json:"tanda_tangan"`
	TandaTanganNamaPenerimaEdukasi     string `json:"tanda_tangan_nama_penerima_edukasi"`
	Keterangan                         string `json:"keterangan"`
}

type TopikEdukasiUpdate struct {
	ID                                 string `json:"id"`
	IdCatatanEdukasiTerintegrasiPasien string `json:"id_catatan_edukasi_terintegrasi_pasien"`
	TglJam                             string `json:"tgl_jam"`
	TopikEdukasi                       int64  `json:"topik_edukasi"`
	HalamanBelajar                     string `json:"halaman_belajar"`
	HalamanEdukasi                     string `json:"halaman_edukasi"`
	MetodePembelajaran                 string `json:"metode_pembelajaran"`
	EvaluasiPembelajaran               string `json:"evaluasi_pembelajaran"`
	TandaTangan                        string `json:"tanda_tangan"`
	TandaTanganNamaPenerimaEdukasi     string `json:"tanda_tangan_nama_penerima_edukasi"`
	Keterangan                         string `json:"keterangan"`
}

type PayloadCatatanEdukasiTerintegrasi struct {
	CatatanEdukasiTerintegrasiPasien CatatanEdukasiTerintegrasiPasien `json:"catatan_edukasi_terintegrasi_pasien"`
	TopikEdukasiList                 []TopikEdukasi                   `json:"topik_edukasi"`
}
