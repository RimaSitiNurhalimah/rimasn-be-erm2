package catatanedukasiterintegrasipasienkeluarga

import (
	"time"
)

type CatatanEdukasiTerintegrasiPasienKeluarga struct {
	ID                                   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama                                 string    `json:"nama" gorm:"type:varchar(255)"`
	NoRM                                 string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi                         string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TanggalLahir                         string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	Umur                                 string    `json:"umur" gorm:"type:varchar(20)"`
	JenisKelamin                         string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin                       int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan                              string    `json:"ruangan" gorm:"type:varchar(255)"`
	KdRuangan                            int       `json:"kd_ruangan" gorm:"type:int"`
	TanggalJam                           string    `json:"tanggal_jam" gorm:"type:datetime"`
	TopikEdukasi                         string    `json:"topik_edukasi" gorm:"type:text"`
	HambatanBelajar                      string    `json:"hambatan_belajar" gorm:"type:varchar(255)"`
	MetodePembelajaran                   string    `json:"metode_pembelajaran" gorm:"type:varchar(255)"`
	PenerimaEdukasi                      string    `json:"penerima_edukasi" gorm:"type:varchar(255)"`
	EvaluasiPembelajaran                 string    `json:"evaluasi_pembelajaran" gorm:"type:text"`
	NamaEdukator                         string    `json:"nama_edukator" gorm:"type:varchar(255)"`
	TtdEdukator                          string    `json:"ttd_edukator" gorm:"type:varchar(255)"`
	NamaPenerima                         string    `json:"nama_penerima" gorm:"type:varchar(255)"`
	TtdPenerima                          string    `json:"ttd_penerima" gorm:"type:varchar(255)"`
	Keterangan                           string    `json:"keterangan" gorm:"type:text"`
	GayaBelajar                          string    `json:"gaya_belajar" gorm:"type:varchar(255)"`
	TanggalTtd                           string    `json:"tanggal_ttd" gorm:"type:datetime"`
	TanggalJamRencanaTindakan            string    `json:"tanggal_jam_rencana_tindakan" gorm:"type:datetime"`
	TanggalJamPengobatan                 string    `json:"tanggal_jam_pengobatan" gorm:"type:datetime"`
	TanggalJamHasilPelayanan             string    `json:"tanggal_jam_hasil_pelayanan" gorm:"type:datetime"`
	TanggalJamJenisPelayanan             string    `json:"tanggal_jam_jenis_pelayanan" gorm:"type:datetime"`
	TanggalJamAlurPelayanan              string    `json:"tanggal_jam_alur_pelayanan" gorm:"type:datetime"`
	TanggalJamEdukasi                    string    `json:"tanggal_jam_edukasi" gorm:"type:datetime"`
	HambatanBelajarRencanaTindakan       string    `json:"hambatan_belajar_rencana_tindakan" gorm:"type:varchar(255)"`
	HambatanBelajarPengobatan            string    `json:"hambatan_belajar_pengobatan" gorm:"type:varchar(255)"`
	HambatanBelajarHasilPelayanan        string    `json:"hambatan_belajar_hasil_pelayanan" gorm:"type:varchar(255)"`
	HambatanBelajarJenisPelayanan        string    `json:"hambatan_belajar_jenis_pelayanan" gorm:"type:varchar(255)"`
	HambatanBelajarAlurPelayanan         string    `json:"hambatan_belajar_alur_pelayanan" gorm:"type:varchar(255)"`
	HambatanBelajarEdukasi               string    `json:"hambatan_belajar_edukasi" gorm:"type:varchar(255)"`
	PenerimaEdukasiRencanaTindakan       string    `json:"penerima_edukasi_rencana_tindakan" gorm:"type:varchar(255)"`
	PenerimaEdukasiPengobatan            string    `json:"penerima_edukasi_pengobatan" gorm:"type:varchar(255)"`
	PenerimaEdukasiHasilPelayanan        string    `json:"penerima_edukasi_hasil_pelayanan" gorm:"type:varchar(255)"`
	PenerimaEdukasiJenisPelayanan        string    `json:"penerima_edukasi_jenis_pelayanan" gorm:"type:varchar(255)"`
	PenerimaEdukasiAlurPelayanan         string    `json:"penerima_edukasi_alur_pelayanan" gorm:"type:varchar(255)"`
	PenerimaEdukasiEdukasi               string    `json:"penerima_edukasi_edukasi" gorm:"type:varchar(255)"`
	MetodePembelajaranRencanaTindakan    string    `json:"metode_pembelajaran_rencana_tindakan" gorm:"type:varchar(255)"`
	MetodePembelajaranPengobatan         string    `json:"metode_pembelajaran_pengobatan" gorm:"type:varchar(255)"`
	MetodePembelajaranHasilPelayanan     string    `json:"metode_pembelajaran_hasil_pelayanan" gorm:"type:varchar(255)"`
	MetodePembelajaranJenisPelayanan     string    `json:"metode_pembelajaran_jenis_pelayanan" gorm:"type:varchar(255)"`
	MetodePembelajaranAlurPelayanan      string    `json:"metode_pembelajaran_alur_pelayanan" gorm:"type:varchar(255)"`
	MetodePembelajaranEdukasi            string    `json:"metode_pembelajaran_edukasi" gorm:"type:varchar(255)"`
	HasilPembelajaranRencanaTindakan     string    `json:"hasil_pembelajaran_rencana_tindakan" gorm:"type:text"`
	HasilPembelajaranPengobatan          string    `json:"hasil_pembelajaran_pengobatan" gorm:"type:text"`
	HasilPembelajaranHasilPelayanan      string    `json:"hasil_pembelajaran_hasil_pelayanan" gorm:"type:text"`
	HasilPembelajaranJenisPelayanan      string    `json:"hasil_pembelajaran_jenis_pelayanan" gorm:"type:text"`
	HasilPembelajaranAlurPelayanan       string    `json:"hasil_pembelajaran_alur_pelayanan" gorm:"type:text"`
	HasilPembelajaranEdukasi             string    `json:"hasil_pembelajaran_edukasi" gorm:"type:text"`
	NamaEdukatorRencanaTindakan          string    `json:"nama_edukator_rencana_tindakan" gorm:"type:varchar(255)"`
	NamaEdukatorPengobatan               string    `json:"nama_edukator_pengobatan" gorm:"type:varchar(255)"`
	NamaEdukatorHasilPelayanan           string    `json:"nama_edukator_hasil_pelayanan" gorm:"type:varchar(255)"`
	NamaEdukatorJenisPelayanan           string    `json:"nama_edukator_jenis_pelayanan" gorm:"type:varchar(255)"`
	NamaEdukatorAlurPelayanan            string    `json:"nama_edukator_alur_pelayanan" gorm:"type:varchar(255)"`
	NamaEdukatorEdukasi                  string    `json:"nama_edukator_edukasi" gorm:"type:varchar(255)"`
	NamaPenerimaRencanaTindakan          string    `json:"nama_penerima_rencana_tindakan" gorm:"type:varchar(255)"`
	NamaPenerimaPengobatan               string    `json:"nama_penerima_pengobatan" gorm:"type:varchar(255)"`
	NamaPenerimaHasilPelayanan           string    `json:"nama_penerima_hasil_pelayanan" gorm:"type:varchar(255)"`
	NamaPenerimaJenisPelayanan           string    `json:"nama_penerima_jenis_pelayanan" gorm:"type:varchar(255)"`
	NamaPenerimaAlurPelayanan            string    `json:"nama_penerima_alur_pelayanan" gorm:"type:varchar(255)"`
	NamaPenerimaEdukasi                  string    `json:"nama_penerima_edukasi" gorm:"type:varchar(255)"`
	KeteranganRencanaTindakan            string    `json:"keterangan_rencana_tindakan" gorm:"type:text"`
	KeteranganPengobatan                 string    `json:"keterangan_pengobatan" gorm:"type:text"`
	KeteranganHasilPelayanan             string    `json:"keterangan_hasil_pelayanan" gorm:"type:text"`
	KeteranganJenisPelayanan             string    `json:"keterangan_jenis_pelayanan" gorm:"type:text"`
	KeteranganAlurPelayanan              string    `json:"keterangan_alur_pelayanan" gorm:"type:text"`
	KeteranganEdukasi                    string    `json:"keterangan_edukasi" gorm:"type:text"`
	CreatedAt                            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                            time.Time `json:"-" gorm:"autoUpdateTime"`
}


type CatatanEdukasiTerintegrasiPasienKeluargaCreate struct {
	Nama                                 string    `json:"nama"`
	NoRM                                 string    `json:"no_rm"`
	NoRegistrasi                         string    `json:"no_registrasi"`
	TanggalLahir                         string    `json:"tanggal_lahir"`
	Umur                                 string    `json:"umur"`
	JenisKelamin                         string    `json:"jenis_kelamin"`
	KdJenisKelamin                       int       `json:"kd_jenis_kelamin"`
	Ruangan                              string    `json:"ruangan"`
	KdRuangan                            int       `json:"kd_ruangan"`
	TanggalJam                           string    `json:"tanggal_jam"`
	TopikEdukasi                         string    `json:"topik_edukasi"`
	HambatanBelajar                      string    `json:"hambatan_belajar"`
	MetodePembelajaran                   string    `json:"metode_pembelajaran"`
	PenerimaEdukasi                      string    `json:"penerima_edukasi"`
	EvaluasiPembelajaran                 string    `json:"evaluasi_pembelajaran"`
	NamaEdukator                         string    `json:"nama_edukator"`
	TtdEdukator                          string    `json:"ttd_edukator"`
	NamaPenerima                         string    `json:"nama_penerima"`
	TtdPenerima                          string    `json:"ttd_penerima"`
	Keterangan                           string    `json:"keterangan"`
	GayaBelajar                          string    `json:"gaya_belajar"`
	TanggalTtd                           string    `json:"tanggal_ttd"`
	TanggalJamRencanaTindakan            string    `json:"tanggal_jam_rencana_tindakan"`
	TanggalJamPengobatan                 string    `json:"tanggal_jam_pengobatan"`
	TanggalJamHasilPelayanan             string    `json:"tanggal_jam_hasil_pelayanan"`
	TanggalJamJenisPelayanan             string    `json:"tanggal_jam_jenis_pelayanan"`
	TanggalJamAlurPelayanan              string    `json:"tanggal_jam_alur_pelayanan"`
	TanggalJamEdukasi                    string    `json:"tanggal_jam_edukasi"`
	HambatanBelajarRencanaTindakan       string    `json:"hambatan_belajar_rencana_tindakan"`
	HambatanBelajarPengobatan            string    `json:"hambatan_belajar_pengobatan"`
	HambatanBelajarHasilPelayanan        string    `json:"hambatan_belajar_hasil_pelayanan"`
	HambatanBelajarJenisPelayanan        string    `json:"hambatan_belajar_jenis_pelayanan"`
	HambatanBelajarAlurPelayanan         string    `json:"hambatan_belajar_alur_pelayanan"`
	HambatanBelajarEdukasi               string    `json:"hambatan_belajar_edukasi"`
	PenerimaEdukasiRencanaTindakan       string    `json:"penerima_edukasi_rencana_tindakan"`
	PenerimaEdukasiPengobatan            string    `json:"penerima_edukasi_pengobatan"`
	PenerimaEdukasiHasilPelayanan        string    `json:"penerima_edukasi_hasil_pelayanan"`
	PenerimaEdukasiJenisPelayanan        string    `json:"penerima_edukasi_jenis_pelayanan"`
	PenerimaEdukasiAlurPelayanan         string    `json:"penerima_edukasi_alur_pelayanan"`
	PenerimaEdukasiEdukasi               string    `json:"penerima_edukasi_edukasi"`
	MetodePembelajaranRencanaTindakan    string    `json:"metode_pembelajaran_rencana_tindakan"`
	MetodePembelajaranPengobatan         string    `json:"metode_pembelajaran_pengobatan"`
	MetodePembelajaranHasilPelayanan     string    `json:"metode_pembelajaran_hasil_pelayanan"`
	MetodePembelajaranJenisPelayanan     string    `json:"metode_pembelajaran_jenis_pelayanan"`
	MetodePembelajaranAlurPelayanan      string    `json:"metode_pembelajaran_alur_pelayanan"`
	MetodePembelajaranEdukasi            string    `json:"metode_pembelajaran_edukasi"`
	HasilPembelajaranRencanaTindakan     string    `json:"hasil_pembelajaran_rencana_tindakan"`
	HasilPembelajaranPengobatan          string    `json:"hasil_pembelajaran_pengobatan"`
	HasilPembelajaranHasilPelayanan      string    `json:"hasil_pembelajaran_hasil_pelayanan"`
	HasilPembelajaranJenisPelayanan      string    `json:"hasil_pembelajaran_jenis_pelayanan"`
	HasilPembelajaranAlurPelayanan       string    `json:"hasil_pembelajaran_alur_pelayanan"`
	HasilPembelajaranEdukasi             string    `json:"hasil_pembelajaran_edukasi"`
	NamaEdukatorRencanaTindakan          string    `json:"nama_edukator_rencana_tindakan"`
	NamaEdukatorPengobatan               string    `json:"nama_edukator_pengobatan"`
	NamaEdukatorHasilPelayanan           string    `json:"nama_edukator_hasil_pelayanan"`
	NamaEdukatorJenisPelayanan           string    `json:"nama_edukator_jenis_pelayanan"`
	NamaEdukatorAlurPelayanan            string    `json:"nama_edukator_alur_pelayanan"`
	NamaEdukatorEdukasi                  string    `json:"nama_edukator_edukasi"`
	NamaPenerimaRencanaTindakan          string    `json:"nama_penerima_rencana_tindakan"`
	NamaPenerimaPengobatan               string    `json:"nama_penerima_pengobatan"`
	NamaPenerimaHasilPelayanan           string    `json:"nama_penerima_hasil_pelayanan"`
	NamaPenerimaJenisPelayanan           string    `json:"nama_penerima_jenis_pelayanan"`
	NamaPenerimaAlurPelayanan            string    `json:"nama_penerima_alur_pelayanan"`
	NamaPenerimaEdukasi                  string    `json:"nama_penerima_edukasi"`
	KeteranganRencanaTindakan            string    `json:"keterangan_rencana_tindakan"`
	KeteranganPengobatan                 string    `json:"keterangan_pengobatan"`
	KeteranganHasilPelayanan             string    `json:"keterangan_hasil_pelayanan"`
	KeteranganJenisPelayanan             string    `json:"keterangan_jenis_pelayanan"`
	KeteranganAlurPelayanan              string    `json:"keterangan_alur_pelayanan"`
	KeteranganEdukasi                    string    `json:"keterangan_edukasi"`
}

type CatatanEdukasiTerintegrasiPasienKeluargaUpdate struct {
	ID                                   string    `json:"id"`
	Nama                                 string    `json:"nama"`
	NoRM                                 string    `json:"no_rm"`
	NoRegistrasi                         string    `json:"no_registrasi"`
	TanggalLahir                         string    `json:"tanggal_lahir"`
	Umur                                 string    `json:"umur"`
	JenisKelamin                         string    `json:"jenis_kelamin"`
	KdJenisKelamin                       int       `json:"kd_jenis_kelamin"`
	Ruangan                              string    `json:"ruangan"`
	KdRuangan                            int       `json:"kd_ruangan"`
	TanggalJam                           string    `json:"tanggal_jam"`
	TopikEdukasi                         string    `json:"topik_edukasi"`
	HambatanBelajar                      string    `json:"hambatan_belajar"`
	MetodePembelajaran                   string    `json:"metode_pembelajaran"`
	PenerimaEdukasi                      string    `json:"penerima_edukasi"`
	EvaluasiPembelajaran                 string    `json:"evaluasi_pembelajaran"`
	NamaEdukator                         string    `json:"nama_edukator"`
	TtdEdukator                          string    `json:"ttd_edukator"`
	NamaPenerima                         string    `json:"nama_penerima"`
	TtdPenerima                          string    `json:"ttd_penerima"`
	Keterangan                           string    `json:"keterangan"`
	GayaBelajar                          string    `json:"gaya_belajar"`
	TanggalTtd                           string    `json:"tanggal_ttd"`
	TanggalJamRencanaTindakan            string    `json:"tanggal_jam_rencana_tindakan"`
	TanggalJamPengobatan                 string    `json:"tanggal_jam_pengobatan"`
	TanggalJamHasilPelayanan             string    `json:"tanggal_jam_hasil_pelayanan"`
	TanggalJamJenisPelayanan             string    `json:"tanggal_jam_jenis_pelayanan"`
	TanggalJamAlurPelayanan              string    `json:"tanggal_jam_alur_pelayanan"`
	TanggalJamEdukasi                    string    `json:"tanggal_jam_edukasi"`
	HambatanBelajarRencanaTindakan       string    `json:"hambatan_belajar_rencana_tindakan"`
	HambatanBelajarPengobatan            string    `json:"hambatan_belajar_pengobatan"`
	HambatanBelajarHasilPelayanan        string    `json:"hambatan_belajar_hasil_pelayanan"`
	HambatanBelajarJenisPelayanan        string    `json:"hambatan_belajar_jenis_pelayanan"`
	HambatanBelajarAlurPelayanan         string    `json:"hambatan_belajar_alur_pelayanan"`
	HambatanBelajarEdukasi               string    `json:"hambatan_belajar_edukasi"`
	PenerimaEdukasiRencanaTindakan       string    `json:"penerima_edukasi_rencana_tindakan"`
	PenerimaEdukasiPengobatan            string    `json:"penerima_edukasi_pengobatan"`
	PenerimaEdukasiHasilPelayanan        string    `json:"penerima_edukasi_hasil_pelayanan"`
	PenerimaEdukasiJenisPelayanan        string    `json:"penerima_edukasi_jenis_pelayanan"`
	PenerimaEdukasiAlurPelayanan         string    `json:"penerima_edukasi_alur_pelayanan"`
	PenerimaEdukasiEdukasi               string    `json:"penerima_edukasi_edukasi"`
	MetodePembelajaranRencanaTindakan    string    `json:"metode_pembelajaran_rencana_tindakan"`
	MetodePembelajaranPengobatan         string    `json:"metode_pembelajaran_pengobatan"`
	MetodePembelajaranHasilPelayanan     string    `json:"metode_pembelajaran_hasil_pelayanan"`
	MetodePembelajaranJenisPelayanan     string    `json:"metode_pembelajaran_jenis_pelayanan"`
	MetodePembelajaranAlurPelayanan      string    `json:"metode_pembelajaran_alur_pelayanan"`
	MetodePembelajaranEdukasi            string    `json:"metode_pembelajaran_edukasi"`
	HasilPembelajaranRencanaTindakan     string    `json:"hasil_pembelajaran_rencana_tindakan"`
	HasilPembelajaranPengobatan          string    `json:"hasil_pembelajaran_pengobatan"`
	HasilPembelajaranHasilPelayanan      string    `json:"hasil_pembelajaran_hasil_pelayanan"`
	HasilPembelajaranJenisPelayanan      string    `json:"hasil_pembelajaran_jenis_pelayanan"`
	HasilPembelajaranAlurPelayanan       string    `json:"hasil_pembelajaran_alur_pelayanan"`
	HasilPembelajaranEdukasi             string    `json:"hasil_pembelajaran_edukasi"`
	NamaEdukatorRencanaTindakan          string    `json:"nama_edukator_rencana_tindakan"`
	NamaEdukatorPengobatan               string    `json:"nama_edukator_pengobatan"`
	NamaEdukatorHasilPelayanan           string    `json:"nama_edukator_hasil_pelayanan"`
	NamaEdukatorJenisPelayanan           string    `json:"nama_edukator_jenis_pelayanan"`
	NamaEdukatorAlurPelayanan            string    `json:"nama_edukator_alur_pelayanan"`
	NamaEdukatorEdukasi                  string    `json:"nama_edukator_edukasi"`
	NamaPenerimaRencanaTindakan          string    `json:"nama_penerima_rencana_tindakan"`
	NamaPenerimaPengobatan               string    `json:"nama_penerima_pengobatan"`
	NamaPenerimaHasilPelayanan           string    `json:"nama_penerima_hasil_pelayanan"`
	NamaPenerimaJenisPelayanan           string    `json:"nama_penerima_jenis_pelayanan"`
	NamaPenerimaAlurPelayanan            string    `json:"nama_penerima_alur_pelayanan"`
	NamaPenerimaEdukasi                  string    `json:"nama_penerima_edukasi"`
	KeteranganRencanaTindakan            string    `json:"keterangan_rencana_tindakan"`
	KeteranganPengobatan                 string    `json:"keterangan_pengobatan"`
	KeteranganHasilPelayanan             string    `json:"keterangan_hasil_pelayanan"`
	KeteranganJenisPelayanan             string    `json:"keterangan_jenis_pelayanan"`
	KeteranganAlurPelayanan              string    `json:"keterangan_alur_pelayanan"`
	KeteranganEdukasi                    string    `json:"keterangan_edukasi"`
}
