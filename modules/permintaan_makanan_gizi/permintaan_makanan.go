package permintaan_makanan

import "time"

type PermintaanMakanan struct {
	NomorOrder             string    `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	Tanggal                string    `json:"tanggal" gorm:"column:tanggal;type:varchar(255);"`
	KDRuangRawat           int64     `json:"kd_ruang_rawat" gorm:"column:kd_ruang_rawat;type:int;"`
	RuangRawat             string    `json:"ruang_rawat" gorm:"column:ruang_rawat;type:varchar(255);"`
	Kapasitas              int       `json:"kapasitas" gorm:"column:kapasitas;type:int;"`
	TanggalCetak           string    `json:"tanggal_cetak" gorm:"column:tanggal_cetak;type:varchar(255);"`
	KDPetugasMedis         int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KirimKeGizi            string    `json:"kirim_ke_gizi" gorm:"column:kirim_ke_gizi;type:varchar(255);"`
	StatusOrder            string    `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	DiterimaInstalasi      string    `json:"diterima_instalasi" gorm:"column:diterima_instalasi;type:varchar(255);"`
	SelesaiInstalasi       string    `json:"selesai_instalasi" gorm:"column:selesai_instalasi;type:varchar(255);"`
	DiterimaAdm            string    `json:"diterima_adm" gorm:"column:diterima_adm;type:varchar(255);"`
	SelesaiAdm             string    `json:"selesai_adm" gorm:"column:selesai_adm;type:varchar(255);"`
	StatusOrderAdm         string    `json:"status_order_adm" gorm:"column:status_order_adm;type:varchar(255);"`
	StatusPengembalianAlat string    `json:"status_pengembalian_alat" gorm:"column:status_pengembalian_alat;type:varchar(255);"`
	PengembalianAlat       string    `json:"pengembalian_alat" gorm:"column:pengembalian_alat;type:varchar(255);"`
	SesiMakan              string    `json:"sesi_makan" gorm:"column:sesi_makan;type:varchar(255);"`
	CreatedAt              time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"_" gorm:"autoUpdateTime"`
}

type PermintaanMakananCreate struct {
	Tanggal          string `json:"tanggal" binding:"required"`
	KDRuangRawat     int64  `json:"kd_ruang_rawat" binding:"required"`
	RuangRawat       string `json:"ruang_rawat" binding:"required"`
	Kapasitas        int    `json:"kapasitas" binding:"required,min=1"`
	TanggalCetak     string `json:"tanggal_cetak"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis string `json:"tipe_petugas_medis" binding:"required"`
	SesiMakan        string `json:"sesi_makan"`
}

type PermintaanMakananUpdate struct {
	NomorOrder       string `json:"nomor_order" binding:"required"`
	Tanggal          string `json:"tanggal" binding:"required"`
	KDRuangRawat     int64  `json:"kd_ruang_rawat" binding:"required"`
	RuangRawat       string `json:"ruang_rawat" binding:"required"`
	Kapasitas        int    `json:"kapasitas" binding:"required,min=1"`
	TanggalCetak     string `json:"tanggal_cetak"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis string `json:"tipe_petugas_medis" binding:"required"`
	SesiMakan        string `json:"sesi_makan"`
}

type PermintaanMakananResponse struct {
	NomorOrder           string                 `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	Tanggal              string                 `json:"tanggal" gorm:"column:tanggal;type:varchar(255);"`
	KDRuangRawat         int64                  `json:"kd_ruang_rawat" gorm:"column:kd_ruang_rawat;type:int;"`
	RuangRawat           string                 `json:"ruang_rawat" gorm:"column:ruang_rawat;type:varchar(255);"`
	Kapasitas            int                    `json:"kapasitas" gorm:"column:kapasitas;type:int;"`
	TanggalCetak         string                 `json:"tanggal_cetak" gorm:"column:tanggal_cetak;type:varchar(255);"`
	KDPetugasMedis       int64                  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis     string                 `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	TipePetugasMedis     string                 `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KirimKeGizi          string                 `json:"kirim_ke_gizi" gorm:"column:kirim_ke_gizi;type:varchar(255);"`
	StatusOrder          string                 `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	DiterimaInstalasi    string                 `json:"diterima_instalasi" gorm:"column:diterima_instalasi;type:varchar(255);"`
	SelesaiInstalasi     string                 `json:"selesai_instalasi" gorm:"column:selesai_instalasi;type:varchar(255);"`
	DiterimaAdm          string                 `json:"diterima_adm" gorm:"column:diterima_adm;type:varchar(255);"`
	SelesaiAdm           string                 `json:"selesai_adm" gorm:"column:selesai_adm;type:varchar(255);"`
	SesiMakan            string                 `json:"sesi_makan" gorm:"column:sesi_makan;type:varchar(255);"`
	StatusOrderAdm       string                 `json:"status_order_adm" gorm:"column:status_order_adm;type:varchar(255);"`
	PasienPermintaanGizi []PasienPermintaanGizi `json:"pasien_permintaan_gizi"`
}

type PasienPermintaanGizi struct {
	ID                   string    `json:"id" gorm:"primaryKey;column:id;type:varchar(14);"`
	NomorOrder           string    `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	NamaPasien           string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRM                 string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	Umur                 int       `json:"umur" gorm:"column:umur;type:int;"`
	Kelas                string    `json:"kelas" gorm:"column:kelas;type:varchar(255);"`
	JenisMakanan         string    `json:"jenis_makanan" gorm:"column:jenis_makanan;type:varchar(255);"`
	TKTP                 string    `json:"tktp" gorm:"column:tktp;type:varchar(255);"`
	DietKhusus           string    `json:"diet_khusus" gorm:"column:diet_khusus;type:varchar(255);"`
	Keterangan           string    `json:"keterangan" gorm:"column:keterangan;type:text;"`
	Ceklis               bool      `json:"ceklis" gorm:"column:ceklis;type:boolean;default:false;"`
	CeklisAdm            bool      `json:"ceklis_adm" gorm:"column:ceklis_adm;type:boolean;default:false;"`
	CeklisAlatMakan      bool      `json:"ceklis_alat_makan" gorm:"column:ceklis_alat_makan;type:boolean;default:false;"`
	CeklisAlatMakanGizi  bool      `json:"ceklis_alat_makan_gizi" gorm:"column:ceklis_alat_makan_gizi;type:boolean;default:false;"`
	SkorSkriningLanjutan string    `json:"skor_skrining_lanjutan" gorm:"column:skor_skrining_lanjutan;type:varchar(255);"`
	InterpretasiSkor     string    `json:"interpretasi_skor" gorm:"column:interpretasi_skor;type:varchar(255);"`
	CreatedAt            time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"_" gorm:"autoUpdateTime"`
}

type PasienPermintaanGiziCreate struct {
	ID                   string `json:"id"`
	NomorOrder           string `json:"nomor_order" binding:"required"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NoRM                 string `json:"no_rm"`
	Umur                 int    `json:"umur"`
	Kelas                string `json:"kelas"`
	JenisMakanan         string `json:"jenis_makanan"`
	TKTP                 string `json:"tktp"`
	DietKhusus           string `json:"diet_khusus"`
	Keterangan           string `json:"keterangan"`
	SkorSkriningLanjutan string `json:"skor_skrining_lanjutan"`
	InterpretasiSkor     string `json:"interpretasi_skor"`
}

type PasienPermintaanGiziUpdate struct {
	ID                   string `json:"id" binding:"required,len=14"`
	NomorOrder           string `json:"nomor_order"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NoRM                 string `json:"no_rm" binding:"required"`
	Umur                 int    `json:"umur"`
	Kelas                string `json:"kelas"`
	JenisMakanan         string `json:"jenis_makanan"`
	TKTP                 string `json:"tktp"`
	DietKhusus           string `json:"diet_khusus"`
	Keterangan           string `json:"keterangan"`
	SkorSkriningLanjutan string `json:"skor_skrining_lanjutan"`
	InterpretasiSkor     string `json:"interpretasi_skor"`
}

// Response model untuk menggabungkan data order dengan data pasien
type PermintaanMakananWithPasien struct {
	NomorOrder        string                 `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	Tanggal           string                 `json:"tanggal" gorm:"column:tanggal;type:varchar(255);"`
	KDRuangRawat      int64                  `json:"kd_ruang_rawat" gorm:"column:kd_ruang_rawat;type:int;"`
	RuangRawat        string                 `json:"ruang_rawat" gorm:"column:ruang_rawat;type:varchar(255);"`
	Kapasitas         int                    `json:"kapasitas" gorm:"column:kapasitas;type:int;"`
	TanggalCetak      string                 `json:"tanggal_cetak" gorm:"column:tanggal_cetak;type:varchar(255);"`
	KDPetugasMedis    int64                  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis  string                 `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	TipePetugasMedis  string                 `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KirimKeGizi       string                 `json:"kirim_ke_gizi" gorm:"column:kirim_ke_gizi;type:varchar(255);"`
	StatusOrder       string                 `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	DiterimaInstalasi string                 `json:"diterima_instalasi" gorm:"column:diterima_instalasi;type:varchar(255);"`
	SelesaiInstalasi  string                 `json:"selesai_instalasi" gorm:"column:selesai_instalasi;type:varchar(255);"`
	DiterimaAdm       string                 `json:"diterima_adm" gorm:"column:diterima_adm;type:varchar(255);"`
	SelesaiAdm        string                 `json:"selesai_adm" gorm:"column:selesai_adm;type:varchar(255);"`
	StatusOrderAdm    string                 `json:"status_order_adm" gorm:"column:status_order_adm;type:varchar(255);"`
	SesiMakan         string                 `json:"sesi_makan" gorm:"column:sesi_makan;type:varchar(255);"`
	DataPasien        []PasienPermintaanGizi `json:"data_pasien"`
}

// Payload untuk mengirim data ke gizi
type PayloadPermintaanMakanan struct {
	PermintaanMakanan PermintaanMakanan      `json:"permintaan_makanan"`
	DataPasien        []PasienPermintaanGizi `json:"data_pasien"`
}

type UpdateDiterimaAdm struct {
	NomorOrder  string `json:"nomor_order" binding:"required"`
	DiterimaAdm string `json:"diterima_adm" binding:"required"`
}

type UpdateSelesaiAdm struct {
	NomorOrder string `json:"nomor_order" binding:"required"`
	SelesaiAdm string `json:"selesai_adm" binding:"required"`
}

type UpdateCeklisAdm struct {
	Id        string `json:"id" binding:"required"`
	CeklisAdm bool   `json:"ceklis_adm"`
}

type UpdateCeklisAlatMakanGizi struct {
	Id              string `json:"id" binding:"required"`
	CeklisAlatMakan bool   `json:"ceklis_alat_makan"`
}

type UpdateStatusPengembalian struct {
	NomorOrder             string `json:"nomor_order" binding:"required"`
	StatusPengembalianAlat string `json:"status_pengembalian_alat"`
	PengembalianAlat       string `json:"pengembalian_alat"`
}
