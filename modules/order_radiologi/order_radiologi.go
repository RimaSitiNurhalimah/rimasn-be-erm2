package order_radiologi

import (
	"time"
)

type OrderRadiologi struct {
	NomorOrder            string    `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	Rujukan               string    `json:"rujukan" gorm:"column:rujukan;type:varchar(255);"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	TanggalLahir          string    `json:"tanggal_lahir" gorm:"column:tanggal_lahir;type:varchar(255);"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	NoRm                  string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien            string    `json:"nama_pasien"`
	StandarPelayanan      string    `json:"standar_pelayanan"`
	Kelas                 string    `json:"kelas"`
	CaraBayar             string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi         string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan       int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis"`
	KdDokterRadiologi     int64     `json:"kd_dokter_radiologi" grom:"column:kd_dokter_radiologi"`
	NamaDokterRadiologi   string    `json:"nama_dokter_radiologi" grom:"column:nama_dokter_radiologi"`
	KdDokter              int64     `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter            string    `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa        string    `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalPemeriksaan    string    `json:"tanggal_pemeriksaan" grom:"column:tanggal_pemeriksaan"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	WaktuPemeriksaan      string    `json:"waktu_pemeriksaan" grom:"column:waktu_pemeriksaan"`
	TanggalHasil          string    `json:"tanggal_hasil" grom:"column:tanggal_hasil"`
	WaktuHasil            string    `json:"waktu_hasil" grom:"column:waktu_hasil"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string    `json:"diagnosa" grom:"column:diagnosa"`
	TanggalOrder          string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	WaktuOrder            string    `json:"waktu_order"`
	KDGedung              int64     `json:"kd_gedung" gorm:"type:int"`
	Gedung                string    `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan             int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruangan               string    `json:"ruangan" gorm:"type:varchar(100)"`
	KDKategoriKamar       int64     `json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar         string    `json:"kategori_kamar" gorm:"type:varchar(100)"`
	KDKamar               int64     `json:"kd_kamar" gorm:"type:int"`
	Kamar                 string    `json:"kamar" gorm:"type:varchar(100)"`
	KDBed                 int64     `json:"kd_bed" gorm:"type:int"`
	Bed                   string    `json:"bed" gorm:"type:varchar(100)"`
	Draf                  string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	KirimKeRadiologi      string    `json:"kirim_ke_radiologi" gorm:"column:kirim_ke_radiologi;type:varchar(225);"`
	Diterima              string    `json:"diterima" gorm:"column:diterima;type:varchar(10)"`
	Selesai               string    `json:"selesai" gorm:"column:selesai;type:varchar(10)"`
	StatusOrder           string    `json:"status_order" gorm:"type:varchar(255)"`
	TanggalRegistrasi     string    `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(255);"`
	NoAntrian             string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(225);"`
	Backdate              string    `json:"backdate" gorm:"column:backdate;type:varchar(225);"`
	AlamatIdentitas       string    `json:"alamat_identitas" gorm:"column:alamat_identitas;type:varchar(255);"`
	NoAntrianApm          string    `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(225);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PayloadTindakanOrderRadiologi struct {
	OrderRadiologi          OrderRadiologi             `json:"order_radiologi"`
	ListOrderRadiologiItems []OrderRadiologiItems      `json:"list_radiologi_items"`
	ListTindakanRadiologi   []TindakanOrderRadiologi   `json:"list_tindakan_radiologi"`
	ListTindakanBersama     []TindakanBersamaRadiologi `json:"list_tindakan_bersama"`
}

type OrderRadiologiItems struct {
	ID                  string `json:"id"`
	NomorOrder          string `json:"nomor_order"`
	IDItem              int64  `json:"id_item"`
	NamaItem            string `json:"nama_item"`
	KategoriItem        string `json:"kategori_item"`
	KodeModalitas       string `json:"kode_modalitas"`
	Keterangan          string `json:"keterangan"`
	WaktuHasil          string `json:"waktu_hasil"`
	TanggalHasil        string `json:"tanggal_hasil"`
	PencatatanExpertise string `json:"pencatatan_expertise"`
	Hasil               string `json:"hasil"`
}

type OrderRadiologiItemsCreate struct {
	NomorOrder              string `json:"nomor_order"`
	IDItem                  int64  `json:"id_item"`
	NamaItem                string `json:"nama_item"`
	KategoriItem            string `json:"kategori_item"`
	IDItemDisesuaikan       int64  `json:"id_item_disesuaikan"  gorm:"column:id_item_disesuaikan;type:int;"`
	NamaItemDisesuaikan     string `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255);"`
	KategoriItemDisesuaikan string `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255);"`
	KodeModalitas           string `json:"kode_modalitas"`
	Keterangan              string `json:"keterangan"`
	Hasil                   string `json:"hasil"`
}

type OrderRadiologiCreate struct {
	NoRegistrasi          string `json:"no_registrasi"`
	Rujukan               string `json:"rujukan"`
	NoRm                  string `json:"no_rm"`
	NamaPasien            string `json:"nama_pasien"`
	CaraBayar             string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64  `json:"kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi"`
	KdUnitPelayanan       int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan     string `json:"nama_unit_pelayanan"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdDokter              int64  `json:"kd_dokter"`
	NamaDokter            string `json:"nama_dokter"`
	KdDokterRadiologi     int64  `json:"kd_dokter_radiologi"`
	NamaDokterRadiologi   string `json:"nama_dokter_radiologi"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalPemeriksaan    string `json:"tanggal_pemeriksaan"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	Kelas                 string `json:"kelas"`
	KDGedung              int64  `json:"kd_gedung" gorm:"type:int"`
	Gedung                string `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan             int64  `json:"kd_ruangan" gorm:"type:int"`
	Ruangan               string `json:"ruangan" gorm:"type:varchar(100)"`
	KDKategoriKamar       int64  `json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar         string `json:"kategori_kamar" gorm:"type:varchar(100)"`
	KDKamar               int64  `json:"kd_kamar" gorm:"type:int"`
	Kamar                 string `json:"kamar" gorm:"type:varchar(100)"`
	KDBed                 int64  `json:"kd_bed" gorm:"type:int"`
	Bed                   string `json:"bed" gorm:"type:varchar(100)"`
	WaktuOrder            string `json:"waktu_order"`
	Draf                  string `json:"draf"`
	WaktuPemeriksaan      string `json:"waktu_pemeriksaan"`
	TanggalHasil          string `json:"tanggal_hasil"`
	WaktuHasil            string `json:"waktu_hasil"`
	JenisKelamin          string `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	TanggalLahir          string `json:"tanggal_lahir" gorm:"column:tanggal_lahir;type:varchar(255);"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	TanggalRegistrasi     string `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(255);"`
	NoAntrian             string `json:"no_antrian" gorm:"column:no_antrian;type:varchar(225);"`
	Backdate              string `json:"backdate" gorm:"column:backdate;type:varchar(225);"`
	TanggalOrder          string `json:"tanggal_order"`
	AlamatIdentitas       string `json:"alamat_identitas" gorm:"column:alamat_identitas;type:varchar(255);"`
	NoAntrianApm          string `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(225);"`
}

type OrderRadiologiUpdate struct {
	NomorOrder            string `json:"nomor_order"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalPemeriksaan    string `json:"tanggal_pemeriksaan"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	Kelas                 string `json:"kelas"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	WaktuPemeriksaan      string `json:"waktu_pemeriksaan"`
	Rujukan               string `json:"rujukan"`
	Keterangan            string `json:"keterangan"`
	KdDokterRadiologi     int64  `json:"kd_dokter_radiologi"`
	NamaDokterRadiologi   string `json:"nama_dokter_radiologi"`
}

type TindakanOrderRadiologi struct {
	IdTindakan       string                     `json:"id_tindakan" grom:"column:id_tindakan;primaryKey"`
	NomorOrder       string                     `json:"nomor_order" grom:"column:nomor_order;"`
	KodeTindakan     int64                      `json:"kode_tindakan"  gorm:"column:kode_tindakan;type:int;"`
	NamaTindakan     string                     `json:"nama_tindakan" gorm:"column:nama_tindakan;type:varchar(255);"`
	Biaya            int64                      `json:"biaya"`
	DukunganAnestesi string                     `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(255);"`
	Qty              int64                      `json:"qty" gorm:"column:qty;type:int8;"`
	CaraBayar        string                     `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	TindakanBersama  []TindakanBersamaRadiologi `json:"tindakan_bersama" gorm:"-"`
}

type TindakanOrderRadiologiCreate struct {
	NomorOrder       string `json:"nomor_order"`
	KodeTindakan     int64  `json:"kode_tindakan"`
	NamaTindakan     string `json:"nama_tindakan"`
	Biaya            int64  `json:"biaya"`
	DukunganAnestesi string `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(255);"`
	Qty              int64  `json:"qty" gorm:"column:qty;type:int8;"`
	CaraBayar        string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
}

type TindakanBersamaRadiologi struct {
	Id               string    `json:"id" gorm:"column:id;primaryKey"`
	IdTindakan       string    `json:"id_tindakan" gorm:"column:id_tindakan;"`
	NomorOrder       string    `json:"nomor_order" gorm:"column:nomor_order;"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type TindakanBersamaRadiologiCreate struct {
	IdTindakan       string `json:"id_tindakan"`
	NomorOrder       string `json:"nomor_order"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
}

type TindakanRadiologiAsuhanKeperawatan struct {
	Tindakan        TindakanOrderRadiologi     `json:"tindakan"`
	TindakanBersama []TindakanBersamaRadiologi `json:"tindakan_bersama"`
}

type TindakanRadiologiAsuhanKeperawatanCreate struct {
	Tindakan        []TindakanOrderRadiologi   `json:"tindakan"`
	TindakanBersama []TindakanBersamaRadiologi `json:"tindakan_bersama"`
}

type TindakanOrderRadiologiResponse struct {
	IdTindakan       string                     `json:"id_tindakan"`
	NomorOrder       string                     `json:"nomor_order"`
	KodeTindakan     int64                      `json:"kode_tindakan"`
	NamaTindakan     string                     `json:"nama_tindakan"`
	Biaya            int64                      `json:"biaya"`
	DukunganAnestesi string                     `json:"dukungan_anestesi"`
	Qty              int64                      `json:"qty"`
	CaraBayar        string                     `json:"cara_bayar"`
	TindakanBersama  []TindakanBersamaRadiologi `json:"tindakan_bersama"`
}
