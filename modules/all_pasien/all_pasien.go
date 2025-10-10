package allpasien

import "time"

type AllPasien struct {
	NoRm                    string    `json:"no_rm" gorm:"type:text" required:"true"`
	IDKonsulRawatBersama    string    `json:"id_konsul_rawat_bersama" gorm:"type:text"`
	NomorOrder              string    `json:"nomor_order" gorm:"type:text"`
	NoAntrian               string    `json:"no_antrian" gorm:"type:text"`
	NamaPasien              string    `json:"nama_pasien" gorm:"type:text" required:"true"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	CaraBayar               string    `json:"cara_bayar"`
	TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text" required:"true"`
	TanggalRegistrasi       string    `json:"tanggal_registrasi" gorm:"type:text" required:"true"`
	JamMasuk                string    `json:"jam_masuk" gorm:"type:text" required:"true"`
	TanggalPulang           string    `json:"tanggal_pulang" gorm:"type:text" required:"true"`
	WaktuSelesaiLayanan     string    `json:"waktu_selesai_layanan" gorm:"type:text"`
	StatusKedatangan        bool      `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	StatusSelesaiLayanan    *bool     `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	KdInstalasi             int64     `json:"kd_instalasi" gorm:"type:int8" required:"true"`
	Instalasi               string    `json:"instalasi" gorm:"type:text" required:"true"`
	KdGedung                int       `json:"kd_gedung" gorm:"type:int"`
	Gedung                  string    `json:"gedung" gorm:"type:text"`
	KdRuangan               int       `json:"kd_ruangan" gorm:"type:int"`
	Ruangan                 string    `json:"ruangan" gorm:"type:text"`
	KdKamar                 int       `json:"kd_kamar" gorm:"type:int"`
	Kamar                   string    `json:"kamar" gorm:"type:text"`
	KdBed                   int       `json:"kd_bed" gorm:"type:int"`
	Bed                     string    `json:"bed" gorm:"type:text"`
	KdUnitLayanan           int64     `json:"kd_unit_layanan" gorm:"type:int8" required:"true"`
	UnitLayanan             string    `json:"unit_layanan" gorm:"type:text" required:"true"`
	KDDokter                string    `json:"kd_dokter" gorm:"type:text" required:"true"`
	Dokter                  string    `json:"dokter" gorm:"type:text" required:"true"`
	KDDokterBpjs            string    `json:"kd_dokter_bpjs"`
	AsalPasien              string    `json:"asal_pasien"`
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
	StatusLayanan           string    `json:"status_layanan"`
	KdInstalasiTujuan       int       `json:"kd_instalasi_tujuan" gorm:"type:int8"`
	NamaInstalasiTujuan     string    `json:"nama_instalasi_tujuan" gorm:"type:varchar(255)"`
	KdUnitLayananTujuan     int       `json:"kd_unit_layanan_tujuan" gorm:"type:int8"`
	UnitLayananTujuan       string    `json:"unit_layanan_tujuan" gorm:"type:varchar(255)"`
	KdDokterTujuan          int       `json:"kd_dokter_tujuan" gorm:"type:int4"`
	KdDokterBpjsTujuan      string    `json:"kd_dokter_bpjs_tujuan" gorm:"type:varchar(255)"`
	DokterTujuan            string    `json:"dokter_tujuan" gorm:"type:varchar(255)"`
	KdDokterOperatorDua     int64     `json:"kd_dokter_operator_dua"`
	NamaDokterOperatorDua   string    `json:"nama_dokter_operator_dua"`
	KdDokterOperatorTiga    int64     `json:"kd_dokter_operator_tiga"`
	NamaDokterOperatorTiga  string    `json:"nama_dokter_operator_tiga"`
	KdDokterOperatorEmpat   int64     `json:"kd_dokter_operator_empat"`
	NamaDokterOperatorEmpat string    `json:"nama_dokter_operator_empat"`
	KdDokterOperatorLima    int64     `json:"kd_dokter_operator_lima"`
	NamaDokterOperatorLima  string    `json:"nama_dokter_operator_lima"`
	KdDokterAnestesi        int64     `json:"kd_dokter_anestesi" gorm:"column:kd_dokter_anestesi;type:int;"`
	NamaDokterAnestesi      string    `json:"nama_dokter_anestesi" gorm:"column:nama_dokter_anestesi;type:varchar(255);"`
	KdDokterOperator        int64     `json:"kd_dokter_operator" gorm:"column:kd_dokter_operator;type:int;"`
	NamaDokterOperator      string    `json:"nama_dokter_operator" gorm:"column:nama_dokter_operator;type:varchar(255);"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}
