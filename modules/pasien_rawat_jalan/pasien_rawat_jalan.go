package pasien_rawat_jalan

import "time"

type PasienRawatJalan struct {
	NoRegistrasi            string    `json:"no_registrasi" gorm:"primary_key;type:varchar(30);"`
	NoReferensi             string    `json:"no_referensi" gorm:"type:varchar(30)"`
	Referensi               string    `json:"referensi" gorm:"type:varchar(30)"`
	TanggalRegistrasi       string    `json:"tanggal_registrasi" gorm:"type:varchar(30)"`
	JamMasuk                string    `json:"jam_masuk" gorm:"type:varchar(20)"`
	NoPesertaBpjs           string    `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	NoRm                    string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                   string    `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien              string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan           int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	UnitLayanan             string    `json:"unit_layanan" gorm:"type:varchar(255)"`
	KdInstalasi             int64     `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi           string    `json:"nama_instalasi" gorm:"type:varchar(255)"`
	CaraBayar               string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	Kelas                   string    `json:"kelas" gorm:"type:varchar(225)"`
	KdUnitBpjs              string    `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan        string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien           string    `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas        string    `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien              string    `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas           string    `json:"foto_identitas" gorm:"type:text"`
	KDDokter                int64     `json:"kd_dokter"`
	Dokter                  string    `json:"dokter"`
	KDDokterBpjs            string    `json:"kd_dokter_bpjs"`
	TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	StatusSelesaiLayanan    *bool     `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	WaktuSelesaiLayanan     string    `json:"waktu_selesai_layanan"`
	StatusKedatangan        bool      `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	NomorAntrianPoli        string    `json:"nomor_antrian_poli" gorm:"column:nomor_antrian_poli;type:varchar(255);"`
	KodeBooking             string    `json:"kode_booking" gorm:"type:varchar(255);"`
	Cppt                    int64     `json:"cppt" gorm:"type:int8;default:0"`
	OrderRadiologi          int64     `json:"order_radiologi" gorm:"type:int8;default:0"`
	OrderLab                int64     `json:"order_lab" gorm:"type:int8;default:0"`
	OrderObat               int64     `json:"order_obat" gorm:"type:int8;default:0"`
	DiagnosaDokter          int64     `json:"diagnosa_dokter" gorm:"type:int8;default:0"`
	DiagnosaPerawat         int64     `json:"diagnosa_perawat" gorm:"type:int8;default:0"`
	TindakanCpptDokter      int64     `json:"tindakan_cppt_dokter" gorm:"type:int8;default:0"`
	TindakanCpptPerawat     int64     `json:"tindakan_cppt_perawat" gorm:"type:int8;default:0"`
	OrderBhp                int64     `json:"order_bhp" gorm:"type:int8;default:0"`
	OrderAmhp               int64     `json:"order_amhp" gorm:"type:int8;default:0"`
	Tindakan                int64     `json:"tindakan" gorm:"type:int8;default:0"`
	Koding                  int64     `json:"koding" gorm:"type:int8;default:0"`
	Spri                    int64     `json:"spri" gorm:"type:int8;default:0"`
	StatusSep               string    `json:"status_sep" gorm:"type:varchar(255)"`
	AsesmenAwalMedis        int64     `json:"asesmen_awal_medis" gorm:"type:int8;default:0"`
	StatusBilling           string    `json:"status_billing" gorm:"type:varchar(255)"`
	KirimCasemix            string    `json:"kirim_casemix" gorm:"type:boolean;default:false"`
	TanggalPulang           string    `json:"tanggal_pulang" gorm:"type:varchar(255)"`
	NomorSuratMeninggal     string    `json:"nomor_surat_meninggal" gorm:"type:varchar(255)"`
	TanggalMeninggal        string    `json:"tanggal_meninggal" gorm:"type:varchar(255)"`
	NomorLp                 string    `json:"nomor_lp" gorm:"type:varchar(255)"`
	Keterangan              string    `json:"keterangan" gorm:"type:text"`
	SebabMeninggal          string    `json:"sebab_meninggal" gorm:"type:varchar(255)"`
	StatusPulang            string    `json:"status_pulang" gorm:"type:varchar(255)"`
	StatusVerifikator       bool      `json:"status_verifikator" gorm:"type:boolean;default:false"`
	KeteranganKoreksi       string    `json:"keterangan_koreksi"`
	NoAntrian               string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	WaktuMulaiVerifikator   string    `json:"waktu_mulai_verifikator"`
	WaktuSelesaiVerifikator string    `json:"waktu_selesai_verifikator"`
	KdPetugasVerifikator    int64     `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator  string    `json:"nama_petugas_verifikator"`
	TipePetugasVerifikator  string    `json:"tipe_petugas_verifikator"`
	StatusPasien            string    `json:"status_pasien"`
	StatusLayanan           string    `json:"status_layanan"`
	Daftar                  string    `json:"daftar"`
	JenisPesertaBpjs        string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(255)"`
	SelesaiDengan           string    `json:"selesai_dengan" gorm:"type:varchar(255)"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PasienRawatJalanStatus struct {
	NoRegistrasi         string `json:"no_registrasi"`
	StatusSelesaiLayanan *bool  `json:"status_selesai_layanan"`
	KodeBooking          string `json:"kode_booking"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan"`
	TanggalPulang        string `json:"tanggal_pulang" gorm:"type:varchar(255)"`
	NomorSuratMeninggal  string `json:"nomor_surat_meninggal" gorm:"type:varchar(255)"`
	TanggalMeninggal     string `json:"tanggal_meninggal" gorm:"type:varchar(255)"`
	NomorLp              string `json:"nomor_lp" gorm:"type:varchar(255)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
	SebabMeninggal       string `json:"sebab_meninggal" gorm:"type:varchar(255)"`
	StatusPulang         string `json:"status_pulang" gorm:"type:varchar(255)"`
	StatusLayanan        string `json:"status_layanan"`
	SelesaiDengan        string `json:"selesai_dengan" gorm:"type:varchar(255)"`
}

type PasienRawatJalanStatusSpri struct {
	StatusSep string `json:"status_sep"`
}

type PasienRawatJalanStatusPasien struct {
	KirimCasemix      string `json:"kirim_casemix"`
	KeteranganKoreksi string `json:"keterangan_koreksi"`
}

type BatchUpdateStatusPayload struct {
	Data []BatchUpdateStatusItem `json:"data" binding:"required"`
}

type BatchUpdateStatusItem struct {
	NoRegistrasi        string `json:"no_registrasi" binding:"required"`
	TanggalPulang       string `json:"tanggal_pulang" binding:"required"`
	NomorSuratMeninggal string `json:"nomor_surat_meninggal"`
	TanggalMeninggal    string `json:"tanggal_meninggal"`
	NomorLp             string `json:"nomor_lp"`
	Keterangan          string `json:"keterangan"`
	SebabMeninggal      string `json:"sebab_meninggal"`
	StatusPulang        string `json:"status_pulang"`
	SelesaiDengan       string `json:"selesai_dengan"`
}

type BatchUpdateStatusResponse struct {
	Success      []string           `json:"success"`
	Failed       []BatchUpdateError `json:"failed"`
	Total        int                `json:"total"`
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
}

type BatchUpdateError struct {
	NoRegistrasi string `json:"no_registrasi"`
	Error        string `json:"error"`
}

type PasienPerDPJP struct {
	No              int                   `json:"no"`
	KDDokter        int64                 `json:"kd_dokter"`
	Dokter          string                `json:"dokter"`
	KDDokterBpjs    string                `json:"kd_dokter_bpjs"`
	JumlahPasien    int64                 `json:"jumlah_pasien"`
	SudahVerifikasi int64                 `json:"sudah_verifikasi"`
	BlmVerifikasi   int64                 `json:"blm_verifikasi"`
	RawatJalan      RawatJalanBreakdown   `json:"rawat_jalan"`
	RawatInap       RawatInapBreakdown    `json:"rawat_inap"`
	Hemodialisa     HemodialisaBreakdown  `json:"hemodialisa"`
	Kemoterapi      KemoterapiBreakdown   `json:"kemoterapi"`
	Rehabilitasi    RehabilitasiBreakdown `json:"rehabilitasi"`
	Radioterapi     RadioterapiBreakdown  `json:"radioterapi"`
	IGD             IGDBreakdown          `json:"igd"`
}

type RawatJalanBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type RawatInapBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type HemodialisaBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type KemoterapiBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type RehabilitasiBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type RadioterapiBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type IGDBreakdown struct {
	SudahVerifikasi int64 `json:"sudah_verifikasi"`
	BelumVerifikasi int64 `json:"belum_verifikasi"`
}

type GetPasienPerDPJPResponse struct {
	Data  []PasienPerDPJP `json:"data"`
	Total int             `json:"total"`
}
