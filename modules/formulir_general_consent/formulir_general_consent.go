package formulirgeneralconsent

import (
	"time"
)

type FormulirGeneralConsent struct {
  ID                      string    `json:"id" gorm:"primaryKey;type:varchar(50);column:id"`
  NoRegistrasi            string    `json:"no_registrasi" gorm:"type:varchar(100);column:no_registrasi"`
  NamaPasien              string    `json:"nama_pasien" gorm:"type:varchar(100);column:nama_pasien"`
  NoRM                    string    `json:"no_rm" gorm:"type:varchar(50);column:no_rm"`
  TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:date;column:tanggal_lahir"`
  JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(10);column:jenis_kelamin"`
  KdJenisKelamin          int       `json:"kd_jenis_kelamin" gorm:"type:int;column:kd_jenis_kelamin"`
  AlamatPasien            string    `json:"alamat_pasien" gorm:"type:text;column:alamat_pasien"`
  NoTelpPasien            string    `json:"no_telp_pasien" gorm:"type:varchar(20);column:no_telp_pasien"`
  NamaWali                string    `json:"nama_wali" gorm:"type:varchar(100);column:nama_wali"`
  KdWali                  int       `json:"kd_wali" gorm:"type:int;column:kd_wali"`
  AlamatWali              string    `json:"alamat_wali" gorm:"type:text;column:alamat_wali"`
  NoTelpWali              string    `json:"no_telp_wali" gorm:"type:varchar(20);column:no_telp_wali"`
  PersetujuanPerawatan    string    `json:"persetujuan_perawatan" gorm:"type:varchar(20);column:persetujuan_perawatan"`
  PelepasanInformasi      string    `json:"pelepasan_informasi" gorm:"type:varchar(20);column:pelepasan_informasi"`
  NamaAnggotaKeluarga1    string    `json:"nama_anggota_keluarga_1" gorm:"type:varchar(100);column:nama_anggota_keluarga_1"`
  NamaAnggotaKeluarga2    string    `json:"nama_anggota_keluarga_2" gorm:"type:varchar(100);column:nama_anggota_keluarga_2"`
  NamaAnggotaKeluarga3    string    `json:"nama_anggota_keluarga_3" gorm:"type:varchar(100);column:nama_anggota_keluarga_3"`
  HakDanKewajibanPasien   string    `json:"hak_dan_kewajiban_pasien" gorm:"type:varchar(20);column:hak_dan_kewajiban_pasien"`
  InformasiRawatInap      string    `json:"informasi_rawat_inap" gorm:"type:varchar(20);column:informasi_rawat_inap"`
  PrivasiMengizinkan      string    `json:"privasi_mengizinkan" gorm:"type:varchar(20);column:privasi_mengizinkan"`
  PrivasiTidakMengizinkan string    `json:"privasi_tidak_mengizinkan" gorm:"type:varchar(20);column:privasi_tidak_mengizinkan"`
  PrivasiKeterangan       string    `json:"privasi_keterangan" gorm:"type:text;column:privasi_keterangan"`
  InformasiBiaya          string    `json:"informasi_biaya" gorm:"type:varchar(20);column:informasi_biaya"`
  TandaTanganWali         string    `json:"tanda_tangan_wali" gorm:"type:varchar(100);column:tanda_tangan_wali"`
  TanggalWali             string    `json:"tanggal_wali" gorm:"type:date;column:tanggal_wali"`
  TandaTanganSaksi        string    `json:"tanda_tangan_saksi" gorm:"type:varchar(100);column:tanda_tangan_saksi"`
  TanggalSaksi            string    `json:"tanggal_saksi" gorm:"type:date;column:tanggal_saksi"`
  NamaPetugasMedis        string    `json:"nama_petugas_medis" gorm:"type:varchar(100);column:nama_petugas_medis"`
  TipePetugasMedis        string    `json:"tipe_petugas_medis" gorm:"type:varchar(20);column:tipe_petugas_medis"`
  KdPetugasMedis          int       `json:"kd_petugas_medis" gorm:"type:int;column:kd_petugas_medis"`
  CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
  UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type FormulirGeneralConsentCreate struct {
	ID                      string    `json:"id"`
	NoRegistrasi            string    `json:"no_registrasi"`
	NamaPasien              string    `json:"nama_pasien"`
	NoRM                    string    `json:"no_rm"`
	TanggalLahir            string    `json:"tanggal_lahir"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	AlamatPasien            string    `json:"alamat_pasien"`
	NoTelpPasien            string    `json:"no_telp_pasien"`
	NamaWali                string    `json:"nama_wali"`
	KdWali                  int       `json:"kd_wali"`
	AlamatWali              string    `json:"alamat_wali"`
	NoTelpWali              string    `json:"no_telp_wali"`
	PersetujuanPerawatan    string    `json:"persetujuan_perawatan"`
	PelepasanInformasi      string    `json:"pelepasan_informasi"`
	NamaAnggotaKeluarga1    string    `json:"nama_anggota_keluarga_1"`
	NamaAnggotaKeluarga2    string    `json:"nama_anggota_keluarga_2"`
	NamaAnggotaKeluarga3    string    `json:"nama_anggota_keluarga_3"`
	HakDanKewajibanPasien   string    `json:"hak_dan_kewajiban_pasien"`
	InformasiRawatInap      string    `json:"informasi_rawat_inap"`
	PrivasiMengizinkan      string    `json:"privasi_mengizinkan"`
	PrivasiTidakMengizinkan string    `json:"privasi_tidak_mengizinkan"`
	PrivasiKeterangan       string    `json:"privasi_keterangan"`
	InformasiBiaya          string    `json:"informasi_biaya"`
	TandaTanganWali         string    `json:"tanda_tangan_wali"`
	TanggalWali             string    `json:"tanggal_wali"`
	TandaTanganSaksi        string    `json:"tanda_tangan_saksi"`
	TanggalSaksi            string    `json:"tanggal_saksi"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	CreatedAt               time.Time `json:"-"`
	UpdatedAt               time.Time `json:"-"`
}

type FormulirGeneralConsentUpdate struct {
	ID                      string    `json:"id"`
	NoRegistrasi            string    `json:"no_registrasi"`
	NamaPasien              string    `json:"nama_pasien"`
	NoRM                    string    `json:"no_rm"`
	TanggalLahir            string    `json:"tanggal_lahir"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	AlamatPasien            string    `json:"alamat_pasien"`
	NoTelpPasien            string    `json:"no_telp_pasien"`
	NamaWali                string    `json:"nama_wali"`
	KdWali                  int       `json:"kd_wali"`
	AlamatWali              string    `json:"alamat_wali"`
	NoTelpWali              string    `json:"no_telp_wali"`
	PersetujuanPerawatan    string    `json:"persetujuan_perawatan"`
	PelepasanInformasi      string    `json:"pelepasan_informasi"`
	NamaAnggotaKeluarga1    string    `json:"nama_anggota_keluarga_1"`
	NamaAnggotaKeluarga2    string    `json:"nama_anggota_keluarga_2"`
	NamaAnggotaKeluarga3    string    `json:"nama_anggota_keluarga_3"`
	HakDanKewajibanPasien   string    `json:"hak_dan_kewajiban_pasien"`
	InformasiRawatInap      string    `json:"informasi_rawat_inap"`
	PrivasiMengizinkan      string    `json:"privasi_mengizinkan"`
	PrivasiTidakMengizinkan string    `json:"privasi_tidak_mengizinkan"`
	PrivasiKeterangan       string    `json:"privasi_keterangan"`
	InformasiBiaya          string    `json:"informasi_biaya"`
	TandaTanganWali         string    `json:"tanda_tangan_wali"`
	TanggalWali             string    `json:"tanggal_wali"`
	TandaTanganSaksi        string    `json:"tanda_tangan_saksi"`
	TanggalSaksi            string    `json:"tanggal_saksi"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	CreatedAt               time.Time `json:"-"`
	UpdatedAt               time.Time `json:"-"`
}
