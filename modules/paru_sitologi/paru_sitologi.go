package parusitologi

import (
	"time"
)

type PemeriksaanParuSitologi struct {
	ID string `json:"id" gorm:"primaryKey;type:varchar(20)"`

	// Header
	Nama             string `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi     string `json:"no_registrasi" gorm:"type:varchar(20)"`
	NoRm             string `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir         string `json:"tgl_lahir" gorm:"type:varchar(10)"`
	JenisKelamin     string `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	TglPemeriksaan   string `json:"tgl_pemeriksaan" gorm:"type:varchar(10)"`
	JamPemeriksaan   string `json:"jam_pemeriksaan" gorm:"type:varchar(8)"`
	Ruangan          string `json:"ruangan" gorm:"type:varchar(50)"`
	KdPetugasMedis   int    `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis string `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	RumahSakit       string `json:"rumah_sakit" gorm:"type:varchar(100)"`

	// Examination Request
	PemeriksaanDikehendaki string `json:"pemeriksaan_dikehendaki" gorm:"type:text"`
	PernahDiperiksa        string `json:"pernah_diperiksa" gorm:"type:varchar(10)"`
	NoSediaanLalu          string `json:"no_sediaan_lalu" gorm:"type:varchar(50)"`
	RsPemeriksaanLalu      string `json:"rs_pemeriksaan_lalu" gorm:"type:varchar(100)"`

	// Section 1: Bahan-Bahan (Specimen)
	BahanParu               string `json:"bahan_paru" gorm:"type:varchar(100)"`
	BahanRonggaTubuh        string `json:"bahan_rongga_tubuh" gorm:"type:varchar(100)"`
	BahanRonggaTubuhCatatan string `json:"bahan_rongga_tubuh_catatan" gorm:"type:text"`
	BahanPayudara           string `json:"bahan_payudara" gorm:"type:varchar(100)"`
	BahanPayudaraCatatan    string `json:"bahan_payudara_catatan" gorm:"type:text"`
	BahanSaluranKemih       string `json:"bahan_saluran_kemih" gorm:"type:varchar(100)"`
	BahanLambung            string `json:"bahan_lambung" gorm:"type:varchar(100)"`
	BahanLainLain           string `json:"bahan_lain_lain" gorm:"type:varchar(100)"`

	// Section 2: Hasil Pemeriksaan (Clinical Info)
	KeteranganKlinik string `json:"keterangan_klinik" gorm:"type:text"`
	Lokalisasi       string `json:"lokalisasi" gorm:"type:varchar(100)"`
	Kelainan         string `json:"kelainan" gorm:"type:text"`
	DiagnostikKlinik string `json:"diagnostik_klinik" gorm:"type:text"`

	// Anamnesa Khusus Tumor Paru
	AnamnesaBatuk            string `json:"anamnesa_batuk" gorm:"type:varchar(10)"`
	AnamnesaBatukDarah       string `json:"anamnesa_batuk_darah" gorm:"type:varchar(10)"`
	AnamnesaBatukDarahLama   string `json:"anamnesa_batuk_darah_lama" gorm:"type:varchar(50)"`
	AnamnesaDahak            string `json:"anamnesa_dahak" gorm:"type:varchar(10)"`
	AnamnesaDahakJumlah      string `json:"anamnesa_dahak_jumlah" gorm:"type:varchar(50)"`
	AnamnesaDahakWarna       string `json:"anamnesa_dahak_warna" gorm:"type:varchar(100)"`
	AnamnesaSesakNapas       string `json:"anamnesa_sesak_napas" gorm:"type:varchar(10)"`
	AnamnesaNyeriDada        string `json:"anamnesa_nyeri_dada" gorm:"type:varchar(10)"`
	AnamnesaMerokok          string `json:"anamnesa_merokok" gorm:"type:varchar(10)"`
	AnamnesaMerokokBanyaknya string `json:"anamnesa_merokok_banyaknya" gorm:"type:varchar(100)"`
	AnamnesaMerokokLama      string `json:"anamnesa_merokok_lama" gorm:"type:varchar(100)"`
	AnamnesaMerokokJenis     string `json:"anamnesa_merokok_jenis" gorm:"type:varchar(100)"`

	// Riwayat Penyakit
	RiwayatPenyakit string `json:"riwayat_penyakit" gorm:"type:text"`

	// Radiologi
	RadiologiType string `json:"radiologi_type" gorm:"type:varchar(100)"`

	// Tindakan
	Tindakan string `json:"tindakan" gorm:"type:varchar(50)"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type PemeriksaanParuSitologiCreate struct {
	// Header
	Nama             string `json:"nama" binding:"required"`
	NoRegistrasi     string `json:"no_registrasi" binding:"required"`
	NoRm             string `json:"no_rm" binding:"required"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	TglPemeriksaan   string `json:"tgl_pemeriksaan"`
	JamPemeriksaan   string `json:"jam_pemeriksaan"`
	Ruangan          string `json:"ruangan"`
	KdPetugasMedis   int    `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	RumahSakit       string `json:"rumah_sakit"`

	// Examination Request
	PemeriksaanDikehendaki string `json:"pemeriksaan_dikehendaki"`
	PernahDiperiksa        string `json:"pernah_diperiksa"`
	NoSediaanLalu          string `json:"no_sediaan_lalu"`
	RsPemeriksaanLalu      string `json:"rs_pemeriksaan_lalu"`

	// Section 1: Bahan-Bahan (Specimen)
	BahanParu               string `json:"bahan_paru"`
	BahanRonggaTubuh        string `json:"bahan_rongga_tubuh"`
	BahanRonggaTubuhCatatan string `json:"bahan_rongga_tubuh_catatan"`
	BahanPayudara           string `json:"bahan_payudara"`
	BahanPayudaraCatatan    string `json:"bahan_payudara_catatan"`
	BahanSaluranKemih       string `json:"bahan_saluran_kemih"`
	BahanLambung            string `json:"bahan_lambung"`
	BahanLainLain           string `json:"bahan_lain_lain"`

	// Section 2: Hasil Pemeriksaan (Clinical Info)
	KeteranganKlinik string `json:"keterangan_klinik"`
	Lokalisasi       string `json:"lokalisasi"`
	Kelainan         string `json:"kelainan"`
	DiagnostikKlinik string `json:"diagnostik_klinik"`

	// Anamnesa Khusus Tumor Paru
	AnamnesaBatuk            string `json:"anamnesa_batuk"`
	AnamnesaBatukDarah       string `json:"anamnesa_batuk_darah"`
	AnamnesaBatukDarahLama   string `json:"anamnesa_batuk_darah_lama"`
	AnamnesaDahak            string `json:"anamnesa_dahak"`
	AnamnesaDahakJumlah      string `json:"anamnesa_dahak_jumlah"`
	AnamnesaDahakWarna       string `json:"anamnesa_dahak_warna"`
	AnamnesaSesakNapas       string `json:"anamnesa_sesak_napas"`
	AnamnesaNyeriDada        string `json:"anamnesa_nyeri_dada"`
	AnamnesaMerokok          string `json:"anamnesa_merokok"`
	AnamnesaMerokokBanyaknya string `json:"anamnesa_merokok_banyaknya"`
	AnamnesaMerokokLama      string `json:"anamnesa_merokok_lama"`
	AnamnesaMerokokJenis     string `json:"anamnesa_merokok_jenis"`

	// Riwayat Penyakit
	RiwayatPenyakit string `json:"riwayat_penyakit"`

	// Radiologi
	RadiologiType string `json:"radiologi_type"`

	// Tindakan
	Tindakan string `json:"tindakan"`
}

type PemeriksaanParuSitologiUpdate struct {
	ID string `json:"id" binding:"required"`

	// Header
	Nama             string `json:"nama"`
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	TglPemeriksaan   string `json:"tgl_pemeriksaan"`
	JamPemeriksaan   string `json:"jam_pemeriksaan"`
	Ruangan          string `json:"ruangan"`
	KdPetugasMedis   int    `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	RumahSakit       string `json:"rumah_sakit"`

	// Examination Request
	PemeriksaanDikehendaki string `json:"pemeriksaan_dikehendaki"`
	PernahDiperiksa        string `json:"pernah_diperiksa"`
	NoSediaanLalu          string `json:"no_sediaan_lalu"`
	RsPemeriksaanLalu      string `json:"rs_pemeriksaan_lalu"`

	// Section 1: Bahan-Bahan (Specimen)
	BahanParu               string `json:"bahan_paru"`
	BahanRonggaTubuh        string `json:"bahan_rongga_tubuh"`
	BahanRonggaTubuhCatatan string `json:"bahan_rongga_tubuh_catatan"`
	BahanPayudara           string `json:"bahan_payudara"`
	BahanPayudaraCatatan    string `json:"bahan_payudara_catatan"`
	BahanSaluranKemih       string `json:"bahan_saluran_kemih"`
	BahanLambung            string `json:"bahan_lambung"`
	BahanLainLain           string `json:"bahan_lain_lain"`

	// Section 2: Hasil Pemeriksaan (Clinical Info)
	KeteranganKlinik string `json:"keterangan_klinik"`
	Lokalisasi       string `json:"lokalisasi"`
	Kelainan         string `json:"kelainan"`
	DiagnostikKlinik string `json:"diagnostik_klinik"`

	// Anamnesa Khusus Tumor Paru
	AnamnesaBatuk            string `json:"anamnesa_batuk"`
	AnamnesaBatukDarah       string `json:"anamnesa_batuk_darah"`
	AnamnesaBatukDarahLama   string `json:"anamnesa_batuk_darah_lama"`
	AnamnesaDahak            string `json:"anamnesa_dahak"`
	AnamnesaDahakJumlah      string `json:"anamnesa_dahak_jumlah"`
	AnamnesaDahakWarna       string `json:"anamnesa_dahak_warna"`
	AnamnesaSesakNapas       string `json:"anamnesa_sesak_napas"`
	AnamnesaNyeriDada        string `json:"anamnesa_nyeri_dada"`
	AnamnesaMerokok          string `json:"anamnesa_merokok"`
	AnamnesaMerokokBanyaknya string `json:"anamnesa_merokok_banyaknya"`
	AnamnesaMerokokLama      string `json:"anamnesa_merokok_lama"`
	AnamnesaMerokokJenis     string `json:"anamnesa_merokok_jenis"`

	// Riwayat Penyakit
	RiwayatPenyakit string `json:"riwayat_penyakit"`

	// Radiologi
	RadiologiType string `json:"radiologi_type"`

	// Tindakan
	Tindakan string `json:"tindakan"`
}
