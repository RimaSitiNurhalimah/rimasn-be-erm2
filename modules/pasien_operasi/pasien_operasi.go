package pasien_operasi

import (
	"time"
)

type PasienOperasi struct {
	NomorOrder                    string `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	TanggalRegistrasi             string `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(20);default:null"`
	KDUnitBpjs                    string `json:"kd_unit_bpjs" grom:"column:kd_unit_bpjs;type:varchar(255);"`
	NoPesertaBpjs                 string `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	KodeBooking                   string `json:"kode_booking" gorm:"column:kode_booking;type:varchar(255);"`
	NoRegistrasi                  string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm                          string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien                    string `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	CaraBayar                     string `json:"cara_bayar" gorm:"type:varchar(20)"`
	JenisKelamin                  string `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	TanggalLahir                  string `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	KdInstalasi                   int64  `json:"kd_instalasi" grom:"column:kd_instalasi;type:int;"`
	NamaInstalasi                 string `json:"nama_instalasi" grom:"column:nama_instalasi;type:varchar(255);"`
	KdUnitLayanan                 int64  `json:"kd_unit_layanan" grom:"column:kd_unit_layanan;type:int;"`
	NamaUnitLayanan               string `json:"nama_unit_layanan" grom:"column:nama_unit_layanan;type:varchar(255);"`
	KdUnitLayananDokterOperator   int64  `json:"kd_unit_layanan_dokter_operator" grom:"column:kd_unit_layanan_dokter_operator;type:int;"`
	NamaUnitLayananDokterOperator string `json:"nama_unit_layanan_dokter_operator" grom:"column:nama_unit_layanan_dokter_operator;type:varchar(255);"`
	KdDokterPengirim              int64  `json:"kd_dokter_pengirim" grom:"column:kd_dokter_pengirim;type:int;"`
	NamaDokterPengirim            string `json:"nama_dokter_pengirim" grom:"column:nama_dokter_pengirim;type:varchar(255);"`
	KdDokterOperator              int64  `json:"kd_dokter_operator" grom:"column:kd_dokter_operator;type:int;"`
	NamaDokterOperator            string `json:"nama_dokter_operator" grom:"column:nama_dokter_operator;type:varchar(255);"`
	TanggalOperasi                string `json:"tanggal_operasi" grom:"column:tanggal_operasi;type:varchar(20);"`
	JamMulai                      string `json:"jam_mulai" grom:"column:jam_mulai;type:varchar(40);"`
	JamMulaiDisetujui             string `json:"jam_mulai_disetujui" grom:"column:jam_mulai_disetujui;type:varchar(40);default:null"`
	JamSelesai                    string `json:"jam_selesai" grom:"column:jam_selesai;type:varchar(40);"`
	JamSelesaiDisetujui           string `json:"jam_selesai_disetujui" grom:"column:jam_selesai_disetujui;type:varchar(40);default:null"`
	DiganosaPraBedah              string `json:"diganosa_pra_bedah" grom:"column:diganosa_pra_bedah;type:varchar(255);default:null"`
	GolonganOperasi               string `json:"golongan_operasi" grom:"column:golongan_operasi;type:varchar(255);default:null"`
	MacamOperasi                  string `json:"macam_operasi" grom:"column:macam_operasi;type:varchar(255);default:null"`
	UrgensiOperasi                string `json:"urgensi_operasi" grom:"column:urgensi_operasi;type:varchar(255);default:null"`
	KdGedung                      int64  `json:"kd_gedung"`
	Gedung                        string `json:"gedung"`
	KdRuangan                     int64  `json:"kd_ruangan"`
	Ruangan                       string `json:"ruangan"`
	KdKamar                       int64  `json:"kd_kamar"`
	Kamar                         string `json:"kamar"`
	Diajukan                      string `json:"diajukan" grom:"column:diajukan;type:varchar(255);default:null"`
	TanggalOrder                  string `json:"tanggal_order" gorm:"column:tanggal_order"`
	Diterima                      string `json:"diterima" gorm:"column:diterima;type:varchar(30);default:null"`
	Selesai                       string `json:"selesai" gorm:"column:selesai;type:varchar(30);default:null"`
	KdPerawatAsisten              int64  `json:"kd_perawat_asisten" gorm:"column:kd_perawat_asisten;type:int;"`
	NamaPerawatAsisten            string `json:"nama_perawat_asisten" gorm:"column:nama_perawat_asisten;type:varchar(255);"`
	KdPerawatIntrumen             int64  `json:"kd_perawat_intrumen" gorm:"column:kd_perawat_intrumen;type:int;"`
	NamaPerawatIntrumen           string `json:"nama_perawat_intrumen" gorm:"column:nama_perawat_intrumen;type:varchar(255);"`
	NamaPetugasSirkolator         string `json:"nama_petugas_sirkolator" gorm:"column:nama_petugas_sirkolator;type:varchar(255);"`
	KdDokterAnestesi              int64  `json:"kd_dokter_anestesi" gorm:"column:kd_dokter_anestesi;type:int;"`
	NamaDokterAnestesi            string `json:"nama_dokter_anestesi" gorm:"column:nama_dokter_anestesi;type:varchar(255);"`
	TanggalOperasiDisetujui       string `json:"tanggal_operasi_disetujui" gorm:"column:tanggal_operasi_disetujui;type:varchar(255);"`
	StatusOrder                   string `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	KamarOperasi                  string `json:"kamar_operasi" gorm:"column:kamar_operasi;type:varchar(255);"`
	OperasiKe                     int64  `json:"operasi_ke" gorm:"column:operasi_ke;type:int;"`
	KdKamarOperasi                int64  `json:"kd_kamar_operasi" gorm:"column:kd_kamar_operasi;type:int;"`
	KdRuanganOperasi              int64  `json:"kd_ruangan_operasi" gorm:"column:kd_ruangan_operasi;type:int;"`
	NamaRuanganOperasi            string `json:"nama_ruangan_operasi" gorm:"column:nama_ruangan_operasi;type:varchar(255);"`
	KdGedungOperasi               int64  `json:"kd_gedung_operasi" gorm:"column:kd_gedung_operasi;type:int;"`
	NamaGedungOperasi             string `json:"nama_gedung_operasi" gorm:"column:nama_gedung_operasi;type:varchar(255);"`
	MutasiRuangan                 string `json:"mutasi_ruangan" gorm:"column:mutasi_ruangan;type:varchar(255);"`

	// payload buat catatan dokter operat
	SignIn                                  string `json:"sign_in" gorm:"column:sign_in;type:varchar(255);"`
	SignOut                                 string `json:"sign_out" gorm:"column:sign_out;type:varchar(255);"`
	TimeOut                                 string `json:"time_out" gorm:"column:time_out;type:varchar(255);"`
	SelesaiOperasi                          string `json:"selesai_operasi" gorm:"column:selesai_operasi;type:varchar(255);"`
	DiagnosaPascaBedah                      string `json:"diagnosa_pasca_bedah" gorm:"column:diagnosa_pasca_bedah;type:varchar(255);"`
	Induksi                                 string `json:"induksi" gorm:"column:induksi;type:varchar(255);"`
	Extubasi                                string `json:"extubasi" gorm:"column:extubasi;type:varchar(255);"`
	PosisiPasien                            string `json:"posisi_pasien" gorm:"column:posisi_pasien;type:varchar(255);"`
	JumlahPendarahanDanTransfusi            string `json:"jumlah_pendarahan_dan_transfusi" gorm:"column:jumlah_pendarahan_dan_transfusi;type:varchar(255);"`
	UraianPembedahan                        string `json:"uraian_pembedahan" gorm:"column:uraian_pembedahan;type:text;"`
	UraianPembedahanOperatorDua             string `json:"uraian_pembedahan_operator_dua" gorm:"column:uraian_pembedahan_operator_dua;type:text;"`
	UraianPembedahanOperatorTiga            string `json:"uraian_pembedahan_operator_tiga" gorm:"column:uraian_pembedahan_operator_tiga;type:text;"`
	UraianPembedahanOperatorEmpat           string `json:"uraian_pembedahan_operator_empat" gorm:"column:uraian_pembedahan_operator_empat;type:text;"`
	UraianPembedahanOperatorLima            string `json:"uraian_pembedahan_operator_lima" gorm:"column:uraian_pembedahan_operator_lima;type:text;"`
	InstruksiPostOperasi                    string `json:"instruksi_post_operasi" gorm:"column:instruksi_post_operasi;type:varchar(255);"`
	UraianPembedahanKeterangan              string `json:"uraian_pembedahan_keterangan" gorm:"column:uraian_pembedahan_keterangan;type:text;"`
	UraianPembedahanKeteranganOperatorDua   string `json:"uraian_pembedahan_keterangan_operator_dua" gorm:"column:uraian_pembedahan_keterangan_operator_dua;type:text;"`
	UraianPembedahanKeteranganOperatorTiga  string `json:"uraian_pembedahan_keterangan_operator_tiga" gorm:"column:uraian_pembedahan_keterangan_operator_tiga;type:text;"`
	UraianPembedahanKeteranganOperatorEmpat string `json:"uraian_pembedahan_keterangan_operator_empat" gorm:"column:uraian_pembedahan_keterangan_operator_empat;type:text;"`
	UraianPembedahanKeteranganOperatorLima  string `json:"uraian_pembedahan_keterangan_operator_lima" gorm:"column:uraian_pembedahan_keterangan_operator_lima;type:text;"`
	PenataAnestesi                          string `json:"penata_anestesi" gorm:"column:penata_anestesi;type:varchar(255);"`
	TindakanOperasi                         string `json:"tindakan_operasi" gorm:"column:tindakan_operasi;type:text;"`
	TindakanOperasiOperatorDua              string `json:"tindakan_operasi_operator_dua" gorm:"column:tindakan_operasi_operator_dua;type:text;"`
	TindakanOperasiOperatorTiga             string `json:"tindakan_operasi_operator_tiga" gorm:"column:tindakan_operasi_operator_tiga;type:text;"`
	TindakanOperasiOperatorEmpat            string `json:"tindakan_operasi_operator_empat" gorm:"column:tindakan_operasi_operator_empat;type:text;"`
	TindakanOperasiOperatorLima             string `json:"tindakan_operasi_operator_lima" gorm:"column:tindakan_operasi_operator_lima;type:text;"`
	Icd9                                    string `json:"icd_9" gorm:"column:icd_9;type:varchar(255);"`
	Icd10                                   string `json:"icd_10" gorm:"column:icd_10;type:varchar(255);"`
	TransfusiDarah                          string `json:"transfusi_darah"`
	JumlahLabuDarah                         string `json:"jumlah_labu_darah"`
	PA                                      string `json:"pa"`

	// payload buat catatan dokter anastesi
	AnestesiPremedikasi string `json:"anestesi_premedikasi" gorm:"column:anestesi_premedikasi;type:varchar(255);"`
	AnestesiJenis       string `json:"anestesi_jenis" gorm:"column:anestesi_jenis;type:varchar(255);"`
	AnestesiBahan       string `json:"anestesi_bahan" gorm:"column:anestesi_bahan;type:varchar(255);"`
	KdPenataAnestesi    string `json:"kd_penata_anestesi" gorm:"column:kd_penata_anestesi;type:varchar(255);"`

	// tambahan field untuk dokter operator
	KdDokterOperatorDua     int64  `json:"kd_dokter_operator_dua"`
	NamaDokterOperatorDua   string `json:"nama_dokter_operator_dua"`
	KdDokterOperatorTiga    int64  `json:"kd_dokter_operator_tiga"`
	NamaDokterOperatorTiga  string `json:"nama_dokter_operator_tiga"`
	KdDokterOperatorEmpat   int64  `json:"kd_dokter_operator_empat"`
	NamaDokterOperatorEmpat string `json:"nama_dokter_operator_empat"`
	KdDokterOperatorLima    int64  `json:"kd_dokter_operator_lima"`
	NamaDokterOperatorLima  string `json:"nama_dokter_operator_lima"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UpdateDokterOperator struct {
	NomorOrder                   string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	SignIn                       string `json:"sign_in" gorm:"column:sign_in;type:varchar(255);"`
	SignOut                      string `json:"sign_out" gorm:"column:sign_out;type:varchar(255);"`
	TimeOut                      string `json:"time_out" gorm:"column:time_out;type:varchar(255);"`
	SelesaiOperasi               string `json:"selesai_operasi" gorm:"column:selesai_operasi;type:varchar(255);"`
	DiagnosaPascaBedah           string `json:"diagnosa_pasca_bedah" gorm:"column:diagnosa_pasca_bedah;type:varchar(255);"`
	Induksi                      string `json:"induksi" gorm:"column:induksi;type:varchar(255);"`
	Extubasi                     string `json:"extubasi" gorm:"column:extubasi;type:varchar(255);"`
	PosisiPasien                 string `json:"posisi_pasien" gorm:"column:posisi_pasien;type:varchar(255);"`
	JumlahPendarahanDanTransfusi string `json:"jumlah_pendarahan_dan_transfusi" gorm:"column:jumlah_pendarahan_dan_transfusi;type:varchar(255);"`
	UraianPembedahan             string `json:"uraian_pembedahan" gorm:"column:uraian_pembedahan;type:varchar(255);"`
	InstruksiPostOperasi         string `json:"instruksi_post_operasi" gorm:"column:instruksi_post_operasi;type:varchar(255);"`
	UraianPembedahanKeterangan   string `json:"uraian_pembedahan_keterangan" gorm:"column:uraian_pembedahan_keterangan;type:varchar(255);"`
	TindakanOperasi              string `json:"tindakan_operasi" gorm:"column:tindakan_operasi;type:varchar(255);"`
	Icd9                         string `json:"icd_9" gorm:"column:icd_9;type:varchar(255);"`
	Icd10                        string `json:"icd_10" gorm:"column:icd_10;type:varchar(255);"`
	TransfusiDarah               string `json:"transfusi_darah"`
	JumlahLabuDarah              string `json:"jumlah_labu_darah"`
	PA                           string `json:"pa"`
}

type UpdateDokterAnestesi struct {
	NomorOrder          string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	AnestesiPremedikasi string `json:"anestesi_premedikasi" gorm:"column:anestesi_premedikasi;type:varchar(255);"`
	AnestesiJenis       string `json:"anestesi_jenis" gorm:"column:anestesi_jenis;type:varchar(255);"`
	AnestesiBahan       string `json:"anestesi_bahan" gorm:"column:anestesi_bahan;type:varchar(255);"`
}

type UpdateOperasi struct {
	NomorOrder                              string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	SignIn                                  string `json:"sign_in" gorm:"column:sign_in;type:varchar(255);"`
	SignOut                                 string `json:"sign_out" gorm:"column:sign_out;type:varchar(255);"`
	TimeOut                                 string `json:"time_out" gorm:"column:time_out;type:varchar(255);"`
	SelesaiOperasi                          string `json:"selesai_operasi" gorm:"column:selesai_operasi;type:varchar(255);"`
	DiagnosaPascaBedah                      string `json:"diagnosa_pasca_bedah" gorm:"column:diagnosa_pasca_bedah;type:varchar(255);"`
	Induksi                                 string `json:"induksi" gorm:"column:induksi;type:varchar(255);"`
	Extubasi                                string `json:"extubasi" gorm:"column:extubasi;type:varchar(255);"`
	PosisiPasien                            string `json:"posisi_pasien" gorm:"column:posisi_pasien;type:varchar(255);"`
	JumlahPendarahanDanTransfusi            string `json:"jumlah_pendarahan_dan_transfusi" gorm:"column:jumlah_pendarahan_dan_transfusi;type:varchar(255);"`
	UraianPembedahan                        string `json:"uraian_pembedahan" gorm:"column:uraian_pembedahan;type:text;"`
	UraianPembedahanOperatorDua             string `json:"uraian_pembedahan_operator_dua" gorm:"column:uraian_pembedahan_operator_dua;type:text;"`
	UraianPembedahanOperatorTiga            string `json:"uraian_pembedahan_operator_tiga" gorm:"column:uraian_pembedahan_operator_tiga;type:text;"`
	UraianPembedahanOperatorEmpat           string `json:"uraian_pembedahan_operator_empat" gorm:"column:uraian_pembedahan_operator_empat;type:text;"`
	UraianPembedahanOperatorLima            string `json:"uraian_pembedahan_operator_lima" gorm:"column:uraian_pembedahan_operator_lima;type:text;"`
	InstruksiPostOperasi                    string `json:"instruksi_post_operasi" gorm:"column:instruksi_post_operasi;type:text;"`
	UraianPembedahanKeterangan              string `json:"uraian_pembedahan_keterangan" gorm:"column:uraian_pembedahan_keterangan;type:text;"`
	UraianPembedahanKeteranganOperatorDua   string `json:"uraian_pembedahan_keterangan_operator_dua" gorm:"column:uraian_pembedahan_keterangan_operator_dua;type:text;"`
	UraianPembedahanKeteranganOperatorTiga  string `json:"uraian_pembedahan_keterangan_operator_tiga" gorm:"column:uraian_pembedahan_keterangan_operator_tiga;type:text;"`
	UraianPembedahanKeteranganOperatorEmpat string `json:"uraian_pembedahan_keterangan_operator_empat" gorm:"column:uraian_pembedahan_keterangan_operator_empat;type:text;"`
	UraianPembedahanKeteranganOperatorLima  string `json:"uraian_pembedahan_keterangan_operator_lima" gorm:"column:uraian_pembedahan_keterangan_operator_lima;type:text;"`
	TindakanOperasi                         string `json:"tindakan_operasi" gorm:"column:tindakan_operasi;type:text;"`
	TindakanOperasiOperatorDua              string `json:"tindakan_operasi_operator_dua" gorm:"column:tindakan_operasi_operator_dua;type:text;"`
	TindakanOperasiOperatorTiga             string `json:"tindakan_operasi_operator_tiga" gorm:"column:tindakan_operasi_operator_tiga;type:text;"`
	TindakanOperasiOperatorEmpat            string `json:"tindakan_operasi_operator_empat" gorm:"column:tindakan_operasi_operator_empat;type:text;"`
	TindakanOperasiOperatorLima             string `json:"tindakan_operasi_operator_lima" gorm:"column:tindakan_operasi_operator_lima;type:text;"`
	Icd9                                    string `json:"icd_9" gorm:"column:icd_9;type:varchar(255);"`
	Icd10                                   string `json:"icd_10" gorm:"column:icd_10;type:varchar(255);"`
	TransfusiDarah                          string `json:"transfusi_darah"`
	JumlahLabuDarah                         string `json:"jumlah_labu_darah"`
	PA                                      string `json:"pa"`

	// payload buat catatan dokter anastesi
	AnestesiPremedikasi string `json:"anestesi_premedikasi" gorm:"column:anestesi_premedikasi;type:varchar(255);"`
	AnestesiJenis       string `json:"anestesi_jenis" gorm:"column:anestesi_jenis;type:varchar(255);"`
	AnestesiBahan       string `json:"anestesi_bahan" gorm:"column:anestesi_bahan;type:varchar(255);"`
}

type DateCount struct {
	Date         string `json:"date"`
	TotalOperasi int    `json:"total_operasi"`
}

type PasienOperasiByTanggal struct {
	TanggalOperasi          string `json:"tanggal_operasi"`
	TanggalOperasiDisetujui string `json:"tanggal_operasi_disetujui"`
	JamMulai                string `json:"jam_mulai"`
	JamSelesai              string `json:"jam_selesai"`
	JamMulaiDisetujui       string `json:"jam_mulai_disetujui"`
	JamSelesaiDisetujui     string `json:"jam_selesai_disetujui"`
	StatusOrder             string `json:"status_order"`
}

type UpdateIntruksiPostOperasi struct {
	NomorOrder           string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	InstruksiPostOperasi string `json:"instruksi_post_operasi" gorm:"column:instruksi_post_operasi;type:varchar(255);"`
}

type UpdateDokterOperatorDua struct {
	NomorOrder                            string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	UraianPembedahanOperatorDua           string `json:"uraian_pembedahan_operator_dua" gorm:"column:uraian_pembedahan_operator_dua;type:text;"`
	TindakanOperasiOperatorDua            string `json:"tindakan_operasi_operator_dua" gorm:"column:tindakan_operasi_operator_dua;type:text;"`
	UraianPembedahanKeteranganOperatorDua string `json:"uraian_pembedahan_keterangan_operator_dua" gorm:"column:uraian_pembedahan_keterangan_operator_dua;type:text;"`
}

type UpdateDokterOperatorTiga struct {
	NomorOrder                             string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	UraianPembedahanOperatorTiga           string `json:"uraian_pembedahan_operator_tiga" gorm:"column:uraian_pembedahan_operator_tiga;type:text;"`
	TindakanOperasiOperatorTiga            string `json:"tindakan_operasi_operator_tiga" gorm:"column:tindakan_operasi_operator_tiga;type:text;"`
	UraianPembedahanKeteranganOperatorTiga string `json:"uraian_pembedahan_keterangan_operator_tiga" gorm:"column:uraian_pembedahan_keterangan_operator_tiga;type:text;"`
}

type UpdateDokterOperatorEmpat struct {
	NomorOrder                              string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	UraianPembedahanOperatorEmpat           string `json:"uraian_pembedahan_operator_empat" gorm:"column:uraian_pembedahan_operator_empat;type:text;"`
	TindakanOperasiOperatorEmpat            string `json:"tindakan_operasi_operator_empat" gorm:"column:tindakan_operasi_operator_empat;type:text;"`
	UraianPembedahanKeteranganOperatorEmpat string `json:"uraian_pembedahan_keterangan_operator_empat" gorm:"column:uraian_pembedahan_keterangan_operator_empat;type:text;"`
}

type UpdateDokterOperatorLima struct {
	NomorOrder                             string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	UraianPembedahanOperatorLima           string `json:"uraian_pembedahan_operator_lima" gorm:"column:uraian_pembedahan_operator_lima;type:text;"`
	TindakanOperasiOperatorLima            string `json:"tindakan_operasi_operator_lima" gorm:"column:tindakan_operasi_operator_lima;type:text;"`
	UraianPembedahanKeteranganOperatorLima string `json:"uraian_pembedahan_keterangan_operator_lima" gorm:"column:uraian_pembedahan_keterangan_operator_lima;type:text;"`
}

type UpdateDokterOperatorByNumber struct {
	NomorOrder                   string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	DokterOperator               string `json:"dokter_operator"` // 1, 2, 3, 4, atau 5
	SignIn                       string `json:"sign_in" gorm:"column:sign_in;type:varchar(255);"`
	SignOut                      string `json:"sign_out" gorm:"column:sign_out;type:varchar(255);"`
	TimeOut                      string `json:"time_out" gorm:"column:time_out;type:varchar(255);"`
	SelesaiOperasi               string `json:"selesai_operasi" gorm:"column:selesai_operasi;type:varchar(255);"`
	DiagnosaPascaBedah           string `json:"diagnosa_pasca_bedah" gorm:"column:diagnosa_pasca_bedah;type:varchar(255);"`
	Induksi                      string `json:"induksi" gorm:"column:induksi;type:varchar(255);"`
	Extubasi                     string `json:"extubasi" gorm:"column:extubasi;type:varchar(255);"`
	PosisiPasien                 string `json:"posisi_pasien" gorm:"column:posisi_pasien;type:varchar(255);"`
	JumlahPendarahanDanTransfusi string `json:"jumlah_pendarahan_dan_transfusi" gorm:"column:jumlah_pendarahan_dan_transfusi;type:varchar(255);"`
	UraianPembedahan             string `json:"uraian_pembedahan" gorm:"column:uraian_pembedahan;type:varchar(255);"`
	InstruksiPostOperasi         string `json:"instruksi_post_operasi" gorm:"column:instruksi_post_operasi;type:varchar(255);"`
	UraianPembedahanKeterangan   string `json:"uraian_pembedahan_keterangan" gorm:"column:uraian_pembedahan_keterangan;type:varchar(255);"`
	TindakanOperasi              string `json:"tindakan_operasi" gorm:"column:tindakan_operasi;type:varchar(255);"`
	Icd9                         string `json:"icd_9" gorm:"column:icd_9;type:varchar(255);"`
	Icd10                        string `json:"icd_10" gorm:"column:icd_10;type:varchar(255);"`
	TransfusiDarah               string `json:"transfusi_darah"`
	JumlahLabuDarah              string `json:"jumlah_labu_darah"`
	PA                           string `json:"pa"`

	UraianPembedahanOperatorDua             string `json:"uraian_pembedahan_operator_dua" gorm:"column:uraian_pembedahan_operator_dua;type:text;"`
	UraianPembedahanOperatorTiga            string `json:"uraian_pembedahan_operator_tiga" gorm:"column:uraian_pembedahan_operator_tiga;type:text;"`
	UraianPembedahanOperatorEmpat           string `json:"uraian_pembedahan_operator_empat" gorm:"column:uraian_pembedahan_operator_empat;type:text;"`
	UraianPembedahanOperatorLima            string `json:"uraian_pembedahan_operator_lima" gorm:"column:uraian_pembedahan_operator_lima;type:text;"`
	UraianPembedahanKeteranganOperatorDua   string `json:"uraian_pembedahan_keterangan_operator_dua" gorm:"column:uraian_pembedahan_keterangan_operator_dua;type:text;"`
	UraianPembedahanKeteranganOperatorTiga  string `json:"uraian_pembedahan_keterangan_operator_tiga" gorm:"column:uraian_pembedahan_keterangan_operator_tiga;type:text;"`
	UraianPembedahanKeteranganOperatorEmpat string `json:"uraian_pembedahan_keterangan_operator_empat" gorm:"column:uraian_pembedahan_keterangan_operator_empat;type:text;"`
	UraianPembedahanKeteranganOperatorLima  string `json:"uraian_pembedahan_keterangan_operator_lima" gorm:"column:uraian_pembedahan_keterangan_operator_lima;type:text;"`
	PenataAnestesi                          string `json:"penata_anestesi" gorm:"column:penata_anestesi;type:varchar(255);"`
	TindakanOperasiOperatorDua              string `json:"tindakan_operasi_operator_dua" gorm:"column:tindakan_operasi_operator_dua;type:text;"`
	TindakanOperasiOperatorTiga             string `json:"tindakan_operasi_operator_tiga" gorm:"column:tindakan_operasi_operator_tiga;type:text;"`
	TindakanOperasiOperatorEmpat            string `json:"tindakan_operasi_operator_empat" gorm:"column:tindakan_operasi_operator_empat;type:text;"`
	TindakanOperasiOperatorLima             string `json:"tindakan_operasi_operator_lima" gorm:"column:tindakan_operasi_operator_lima;type:text;"`
}

type PublishStatusOperasi struct {
	NomorOrder string `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
}

// Struct untuk laporan tahunan operasi
type LaporanTahunanOperasi struct {
	Tahun        string                `json:"tahun"`
	TotalOperasi int64                 `json:"total_operasi"`
	DataPerBulan []DataOperasiPerBulan `json:"data_per_bulan"`
	TopOperasi   []TopJenisOperasi     `json:"top_operasi"`
	Summary      SummaryLaporanTahunan `json:"summary"`
	GeneratedAt  time.Time             `json:"generated_at"`
}

type DataOperasiPerBulan struct {
	Bulan           string `json:"bulan"`
	TotalOperasi    int64  `json:"total_operasi"`
	OperasiSelesai  int64  `json:"operasi_selesai"`
	OperasiDiterima int64  `json:"operasi_diterima"`
	OperasiBatal    int64  `json:"operasi_batal"`
}

type TopJenisOperasi struct {
	No           int     `json:"no"`
	JenisOperasi string  `json:"jenis_operasi"`
	Januari      int64   `json:"januari"`
	Februari     int64   `json:"februari"`
	Maret        int64   `json:"maret"`
	April        int64   `json:"april"`
	Mei          int64   `json:"mei"`
	Juni         int64   `json:"juni"`
	Juli         int64   `json:"juli"`
	Agustus      int64   `json:"agustus"`
	September    int64   `json:"september"`
	Oktober      int64   `json:"oktober"`
	November     int64   `json:"november"`
	Desember     int64   `json:"desember"`
	Jumlah       int64   `json:"jumlah"`
	Presentase   float64 `json:"presentase"`
}

type SummaryLaporanTahunan struct {
	TotalOperasiTahun      int64   `json:"total_operasi_tahun"`
	OperasiTerbanyak       string  `json:"operasi_terbanyak"`
	JumlahOperasiTerbanyak int64   `json:"jumlah_operasi_terbanyak"`
	RataRataPerBulan       float64 `json:"rata_rata_per_bulan"`
	BulanPalingSibuk       string  `json:"bulan_paling_sibuk"`
	BulanPalingSepi        string  `json:"bulan_paling_sepi"`
	PersentaseSelesai      float64 `json:"persentase_selesai"`
	PersentaseDiterima     float64 `json:"persentase_diterima"`
	PersentaseBatal        float64 `json:"persentase_batal"`
}

// Request untuk generate laporan tahunan
type RequestLaporanTahunan struct {
	Tahun         string `json:"tahun" binding:"required"`
	LimitTop      int    `json:"limit_top"`      // Jumlah top operasi (default 20)
	IncludeDetail bool   `json:"include_detail"` // Include detail per bulan
}

// Struct untuk laporan RL 3.6 Pembedahan
type LaporanRL36Pembedahan struct {
	DataSpesialisasi []DataSpesialisasiRL36 `json:"data"`
}

type DataSpesialisasiRL36 struct {
	No                int    `json:"no"`
	JenisSpesialisasi string `json:"jenis_spesialisasi"`
	Total             int64  `json:"total"`
	Khusus            int64  `json:"khusus"`
	Besar             int64  `json:"besar"`
	Sedang            int64  `json:"sedang"`
	Kecil             int64  `json:"kecil"`
}

// Request untuk generate laporan RL 3.6
type RequestLaporanRL36 struct {
	Tahun string `json:"tahun" binding:"required"`
	Bulan string `json:"bulan" binding:"required"`
}
