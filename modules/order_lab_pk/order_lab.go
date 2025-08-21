package order_lab

import (
	"time"
)

type OrderLab struct {
	NomorOrder            string    `json:"nomor_order" gorm:"column:nomor_order;primaryKey"`
	TujuanOrder           string    `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	TanggalLahir          string    `json:"tanggal_lahir" gorm:"column:tanggal_lahir;"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	NamaPasien            string    `json:"nama_pasien"`
	TipeLab               string    `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	CaraBayar             string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	StandarPelayanan      string    `json:"standar_pelayanan"`
	Kelas                 string    `json:"kelas"`
	KdInstalasi           int64     `json:"kd_instalasi" gorm:"column:kd_instalasi"`
	NamaInstalasi         string    `json:"nama_instalasi" gorm:"column:nama_instalasi"`
	KdUnitPelayanan       int64     `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string    `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis"`
	KdDokter              int64     `json:"kd_dokter" gorm:"column:kd_dokter"`
	NamaDokter            string    `json:"nama_dokter" gorm:"column:nama_dokter"`
	NoRm                  string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KdDokterLab           int64     `json:"kd_dokter_lab" gorm:"column:kd_dokter_lab"`
	NamaDokterLab         string    `json:"nama_dokter_lab" gorm:"column:nama_dokter_lab"`
	RencanaPeriksa        string    `json:"rencana_periksa" gorm:"column:rencana_periksa"`
	TanggalPemeriksaan    string    `json:"tanggal_pemeriksaan" gorm:"column:tanggal_pemeriksaan"`
	WaktuPemeriksaan      string    `json:"waktu_pemeriksaan" gorm:"column:waktu_pemeriksaan"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" gorm:"column:status_pemeriksaan"`
	Diagnosa              string    `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string    `json:"jenis_pemeriksaan" gorm:"column:jenis_pemeriksaan"`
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
	CaraPengambilanBahan  string    `json:"cara_pengambilan_bahan" gorm:"column:cara_pengambilan_bahan;type:varchar(225);"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" gorm:"column:tanggal_rencana_periksa;type:varchar(225);"`
	Lokasi                string    `json:"lokasi" gorm:"column:lokasi;type:varchar(225);"`
	Bed                   string    `json:"bed" gorm:"type:varchar(100)"`
	KirimKeLab            string    `json:"kirim_ke_lab" gorm:"column:kirim_ke_lab;type:varchar(225);"`
	Draf                  string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	Selesai               string    `json:"selesai" gorm:"column:selesai;type:varchar(225);"`
	Diterima              string    `json:"diterima" gorm:"column:diterima;type:varchar(225);"`
	StatusOrder           string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	TanggalRegistrasi     string    `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(225);"`
	NoAntrian             string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(225);"`
	JenisPesertaBpjs      string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(255)"`
	Backdate              string    `json:"backdate" gorm:"column:backdate;type:varchar(225);"`
	AlamatIdentitas       string    `json:"alamat_identitas" gorm:"column:alamat_identitas;type:varchar(255);"`
	TelpIdentitas         string    `json:"telp_identitas" gorm:"column:telp_identitas;type:varchar(255);"`
	Agama                 string    `json:"agama" gorm:"column:agama;type:varchar(255);"`
	Bangsa                string    `json:"bangsa"`
	Suku                  string    `json:"suku"`
	NoAntrianApm          string    `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(225);"`
	SampleID              string    `json:"sample_id" gorm:"column:sample_id;type:varchar(255);"`
	Specimen              string    `json:"specimen" gorm:"column:specimen;type:varchar(255);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderLabCreate struct {
	NomorOrder            string `json:"nomor_order" gorm:"column:nomor_order;primaryKey"`
	TanggalLahir          string `json:"tanggal_lahir" gorm:"column:tanggal_lahir;"`
	TujuanOrder           string `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	JenisKelamin          string `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	NoRegistrasi          string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NamaPasien            string `json:"nama_pasien"`
	TipeLab               string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	NoRm                  string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	CaraBayar             string `json:"cara_bayar" gorm:"type:varchar(20)"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	Kelas                 string `json:"kelas"`
	KdInstalasi           int64  `json:"kd_instalasi" gorm:"column:kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi" gorm:"column:nama_instalasi"`
	KdUnitPelayanan       int64  `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdDokter              int64  `json:"kd_dokter" gorm:"column:kd_dokter"`
	NamaDokter            string `json:"nama_dokter" gorm:"column:nama_dokter"`
	KdDokterLab           int64  `json:"kd_dokter_lab" gorm:"column:kd_dokter_lab"`
	NamaDokterLab         string `json:"nama_dokter_lab" gorm:"column:nama_dokter_lab"`
	RencanaPeriksa        string `json:"rencana_periksa" gorm:"column:rencana_periksa"`
	TanggalPemeriksaan    string `json:"tanggal_pemeriksaan" gorm:"column:tanggal_pemeriksaan"`
	WaktuPemeriksaan      string `json:"waktu_pemeriksaan" gorm:"column:waktu_pemeriksaan"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa" gorm:"column:tanggal_rencana_periksa;type:varchar(225);"`
	StatusPemeriksaan     string `json:"status_pemeriksaan" gorm:"column:status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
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
	CaraPengambilanBahan  string `json:"cara_pengambilan_bahan" gorm:"column:cara_pengambilan_bahan;type:varchar(225);"`
	Lokasi                string `json:"lokasi" gorm:"column:lokasi;type:varchar(225);"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan" gorm:"column:jenis_pemeriksaan"`
	TanggalOrder          string `json:"tanggal_order" gorm:"column:tanggal_order"`
	TanggalHasil          string `json:"tanggal_hasil" gorm:"column:tanggal_hasil"`
	WaktuHasil            string `json:"waktu_hasil" gorm:"column:waktu_hasil"`
	WaktuOrder            string `json:"waktu_order"`
	Draf                  string `json:"draf"`
	TanggalRegistrasi     string `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(225);"`
	NoAntrian             string `json:"no_antrian" gorm:"column:no_antrian;type:varchar(225);"`
	JenisPesertaBpjs      string `json:"jenis_peserta_bpjs" gorm:"type:varchar(255)"`
	Backdate              string `json:"backdate" gorm:"column:backdate;type:varchar(225);"`
	AlamatIdentitas       string `json:"alamat_identitas" gorm:"column:alamat_identitas;type:varchar(255);"`
	TelpIdentitas         string `json:"telp_identitas" gorm:"column:telp_identitas;type:varchar(255);"`
	Agama                 string `json:"agama" gorm:"column:agama;type:varchar(255);"`
	Bangsa                string `json:"bangsa"`
	Suku                  string `json:"suku"`
	NoAntrianApm          string `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(225);"`
}

type OrderLabUpdate struct {
	NomorOrder            string `json:"nomor_order" gorm:"column:nomor_order;primaryKey"`
	TipeLab               string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	RencanaPeriksa        string `json:"rencana_periksa" gorm:"column:rencana_periksa"`
	TanggalPemeriksaan    string `json:"tanggal_pemeriksaan" gorm:"column:tanggal_pemeriksaan"`
	StatusPemeriksaan     string `json:"status_pemeriksaan" gorm:"column:status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan" gorm:"column:jenis_pemeriksaan"`
	KDRuangan             int64  `json:"kd_ruangan" gorm:"kd_ruangan"`
	Ruangan               string `json:"ruangan" gorm:"ruangan"`
	TanggalOrder          string `json:"tanggal_order" gorm:"column:tanggal_order"`
	TujuanOrder           string `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa" gorm:"column:tanggal_rencana_periksa;type:varchar(225);"`
	Lokasi                string `json:"lokasi" gorm:"column:lokasi;type:varchar(225);"`
	CaraPengambilanBahan  string `json:"cara_pengambilan_bahan" gorm:"column:cara_pengambilan_bahan;type:varchar(225);"`
	KdDokterLab           int64  `json:"kd_dokter_lab" gorm:"column:kd_dokter_lab"`
	NamaDokterLab         string `json:"nama_dokter_lab" gorm:"column:nama_dokter_lab"`
}

type PayloadOrderLab struct {
	OrderLab            OrderLab             `json:"order_lab"`
	ListOrderLabItems   []OrderLabItems      `json:"list_order_lab_items"`
	ListTindakanLab     []TindakanLab        `json:"list_tindakan_lab"`
	ListSampleLabMk     []SampleLabMk        `json:"list_sample_lab_mk"`
	ListTindakanBersama []TindakanBersamaLab `json:"list_tindakan_bersama"`
	ListSubItems        []OrderLabSubItems   `json:"list_sub_items"`
}

type OrderLabItems struct {
	ID                         string `json:"id"`
	TipeLab                    string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	NomorOrder                 string `json:"nomor_order"`
	IDItem                     int64  `json:"id_item"`
	NamaItem                   string `json:"nama_item"`
	KategoriItem               string `json:"kategori_item"`
	TanggalHasil               string `json:"tanggal_hasil" gorm:"column:tanggal_hasil"`
	WaktuHasil                 string `json:"waktu_hasil" gorm:"column:waktu_hasil"`
	Hasil                      string `json:"hasil"`
	Satuan                     string `json:"satuan"`
	NilaiRujukan               string `json:"nilai_rujukan"`
	Metode                     string `json:"metode"`
	PencatatanHasilPemeriksaan string `json:"pencatatan_hasil_pemeriksaan"`
	HasilFoto                  string `json:"hasil_foto"`
	FotoHasilTindakan          string `json:"foto_hasil_tindakan"`
	FotoUrlHasilTindakan       string `json:"foto_url_hasil_tindakan"`
	IDItemDisesuaikan          int64  `json:"id_item_disesuaikan"  gorm:"column:id_item_disesuaikan;type:int;"`
	NamaItemDisesuaikan        string `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255);"`
	KategoriItemDisesuaikan    string `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255);"`
	SatuanDisesuaikan          string `json:"satuan_disesuaikan" gorm:"column:satuan_disesuaikan;type:varchar(255);"`
	NilaiRujukanDisesuaikan    string `json:"nilai_rujukan_disesuaikan" gorm:"column:nilai_rujukan_disesuaikan;type:varchar(255);"`
	NilaiRujukanMax            string `json:"nilai_rujukan_max" gorm:"column:nilai_rujukan_max;type:varchar(255);"`
	NilaiRujukanMin            string `json:"nilai_rujukan_min" gorm:"column:nilai_rujukan_min;type:varchar(255);"`
	KeteranganKurang           string `json:"keterangan_kurang" gorm:"column:keterangan_kurang;type:varchar(255);"`
	KeteranganNormal           string `json:"keterangan_normal" gorm:"column:keterangan_normal;type:varchar(255);"`
	KeteranganMax              string `json:"keterangan_max" gorm:"column:keterangan_max;type:varchar(255);"`
	KeteranganLebih            string `json:"keterangan_lebih" gorm:"column:keterangan_lebih;type:varchar(255);"`
	Makroskopis                string `json:"makroskopis" gorm:"column:makroskopis;type:varchar(255);"`
	Microskopis                string `json:"microskopis" gorm:"column:microskopis;type:varchar(255);"`
	Catatan                    string `json:"catatan"`
	Saran                      string `json:"saran"`
	Kesimpulan                 string `json:"kesimpulan"`

	Topografi string `json:"topografi" gorm:"column:topografi;type:text;"`
	Primer    string `json:"primer" gorm:"column:primer;type:text;"`
	Morfologi string `json:"morfologi" gorm:"column:morfologi;type:text;"`
}

type OrderLabItemsCreate struct {
	NomorOrder       string `json:"nomor_order"`
	IDItem           int64  `json:"id_item"`
	TipeLab          string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	NamaItem         string `json:"nama_item"`
	KategoriItem     string `json:"kategori_item"`
	Satuan           string `json:"satuan"`
	Metode           string `json:"metode"`
	NilaiRujukan     string `json:"nilai_rujukan"`
	NilaiRujukanMax  string `json:"nilai_rujukan_max"`
	NilaiRujukanMin  string `json:"nilai_rujukan_min"`
	KeteranganKurang string `json:"keterangan_kurang"`
	KeteranganNormal string `json:"keterangan_normal"`
	KeteranganMax    string `json:"keterangan_max"`
	KeteranganLebih  string `json:"keterangan_lebih"`
	TanggalHasil     string `json:"tanggal_hasil" gorm:"column:tanggal_hasil"`
	WaktuHasil       string `json:"waktu_hasil" gorm:"column:waktu_hasil"`

	Topografi string `json:"topografi" gorm:"column:topografi;type:text;"`
	Primer    string `json:"primer" gorm:"column:primer;type:text;"`
	Morfologi string `json:"morfologi" gorm:"column:morfologi;type:text;"`
}

type OrderLabItemsUpdate struct {
	ID               string `json:"id"`
	NomorOrder       string `json:"nomor_order"`
	TipeLab          string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	IDItem           int64  `json:"id_item"`
	NamaItem         string `json:"nama_item"`
	KategoriItem     string `json:"kategori_item"`
	Satuan           string `json:"satuan"`
	NilaiRujukan     string `json:"nilai_rujukan"`
	NilaiRujukanMax  string `json:"nilai_rujukan_max"`
	NilaiRujukanMin  string `json:"nilai_rujukan_min"`
	KeteranganKurang string `json:"keterangan_kurang"`
	KeteranganNormal string `json:"keterangan_normal"`
	TanggalHasil     string `json:"tanggal_hasil" gorm:"column:tanggal_hasil"`
	WaktuHasil       string `json:"waktu_hasil" gorm:"column:waktu_hasil"`

	Topografi string `json:"topografi" gorm:"column:topografi;type:text;"`
	Primer    string `json:"primer" gorm:"column:primer;type:text;"`
	Morfologi string `json:"morfologi" gorm:"column:morfologi;type:text;"`
}

type TindakanLab struct {
	IdTindakanLab    string `json:"id_tindakan_lab" gorm:"column:id_tindakan_lab;primaryKey"`
	NomorOrder       string `json:"nomor_order" gorm:"column:nomor_order;"`
	KodeTindakan     int64  `json:"kode_tindakan"`
	NamaTindakan     string `json:"nama_tindakan"`
	Biaya            int64  `json:"biaya"`
	DukunganAnestesi string `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(255);"`
	Qty              int64  `json:"qty"`
	CaraBayar        string `json:"cara_bayar"`
}

type TindakanLabCreate struct {
	NomorOrder       string `json:"nomor_order" gorm:"column:nomor_order;"`
	KodeTindakan     int64  `json:"kode_tindakan"`
	NamaTindakan     string `json:"nama_tindakan"`
	Biaya            int64  `json:"biaya"`
	DukunganAnestesi string `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(255);"`
	Qty              int64  `json:"qty"`
	CaraBayar        string `json:"cara_bayar"`
}

type TindakanBersamaLab struct {
	Id               string    `json:"id" gorm:"column:id;primaryKey"`
	IdTindakanLab    string    `json:"id_tindakan_lab" gorm:"column:id_tindakan_lab;"`
	NomorOrder       string    `json:"nomor_order" gorm:"column:nomor_order;"`
	KDPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;"`
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type TindakanBersamaLabCreate struct {
	NomorOrder       string `json:"nomor_order" gorm:"column:nomor_order;"`
	IdTindakanLab    string `json:"id_tindakan_lab" gorm:"column:id_tindakan_lab;"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;"`
	NamaPetugasMedis string `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;"`
	TipePetugasMedis string `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;"`
}

type SampleLabMk struct {
	ID                     string `json:"id"`
	NomorOrder             string `json:"nomor_order"`
	Nama                   string `json:"nama" gorm:"type:varchar(255)"`
	Specimen               string `json:"specimen" gorm:"type:varchar(255)"`
	IDSample               int64  `json:"id_sample" gorm:"primary_key;type:int"`
	WaktuPengambilanSample string `json:"waktu_pengambilan_sample"`
}

type SampleCreate struct {
	ID                     string `json:"id"`
	IDSample               int64  `json:"id_sample"`
	NomorOrder             string `json:"nomor_order"`
	Nama                   string `json:"nama"`
	Specimen               string `json:"specimen"`
	WaktuPengambilanSample string `json:"waktu_pengambilan_sample"`
}

type TindakanLabResponse struct {
	IdTindakanLab    string               `json:"id_tindakan_lab" gorm:"column:id_tindakan_lab;primaryKey"`
	NomorOrder       string               `json:"nomor_order" gorm:"column:nomor_order;"`
	KodeTindakan     int64                `json:"kode_tindakan"`
	NamaTindakan     string               `json:"nama_tindakan"`
	Biaya            int64                `json:"biaya"`
	DukunganAnestesi string               `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(255);"`
	Qty              int64                `json:"qty"`
	CaraBayar        string               `json:"cara_bayar"`
	TindakanBersama  []TindakanBersamaLab `json:"tindakan_bersama"`
}

type OrderLabSubItems struct {
	ID                         string    `json:"id" gorm:"column:id;primaryKey"`
	NomorOrder                 string    `json:"nomor_order" gorm:"column:nomor_order"`
	TipeLab                    string    `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	IDOrderItems               string    `json:"id_order_items" gorm:"column:id_order_items"`
	KdInduk                    int64     `json:"kd_induk" gorm:"column:kd_induk;type:int"`
	IDItem                     int64     `json:"id_item"  gorm:"column:id_item;type:int"`
	NamaItem                   string    `json:"nama_item" gorm:"column:nama_item;type:varchar(255)"`
	KategoriItem               string    `json:"kategori_item"  gorm:"column:kategori_item;type:varchar(255)"`
	Hasil                      string    `json:"hasil" gorm:"column:hasil;type:varchar(255)"`
	Satuan                     string    `json:"satuan" gorm:"column:satuan;type:varchar(255)"`
	NilaiRujukan               string    `json:"nilai_rujukan" gorm:"column:nilai_rujukan;type:varchar(255)"`
	NilaiRujukanMin            string    `json:"nilai_rujukan_min" gorm:"column:nilai_rujukan_min;type:varchar(255)"`
	NilaiRujukanMax            string    `json:"nilai_rujukan_max" gorm:"column:nilai_rujukan_max;type:varchar(255)"`
	KeteranganKurang           string    `json:"keterangan_kurang" gorm:"column:keterangan_kurang;type:varchar(255)"`
	KeteranganNormal           string    `json:"keterangan_normal" gorm:"column:keterangan_normal;type:varchar(255)"`
	KeteranganLebih            string    `json:"keterangan_lebih" gorm:"column:keterangan_lebih;type:varchar(255)"`
	Metode                     string    `json:"metode" gorm:"column:metode;type:varchar(255)"`
	IDItemDisesuaikan          int64     `json:"id_item_disesuaikan" gorm:"column:id_item_disesuaikan;type:int"`
	NamaItemDisesuaikan        string    `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255)"`
	KategoriItemDisesuaikan    string    `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255)"`
	PencatatanHasilPemeriksaan string    `json:"pencatatan_hasil_pemeriksaan" gorm:"column:pencatatan_hasil_pemeriksaan;type:text"`
	HasilFoto                  string    `json:"hasil_foto" gorm:"column:hasil_foto;type:text"`
	FotoHasilTindakan          string    `json:"foto_hasil_tindakan" gorm:"column:foto_hasil_tindakan;type:text"`
	FotoUrlHasilTindakan       string    `json:"foto_url_hasil_tindakan" gorm:"column:foto_url_hasil_tindakan;type:text"`
	TanggalHasil               string    `json:"tanggal_hasil"  gorm:"column:tanggal_hasil;type:varchar(255)"`
	WaktuHasil                 string    `json:"waktu_hasil"  gorm:"column:waktu_hasil;type:varchar(255)"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderLabSubItemsCreate struct {
	NomorOrder                 string `json:"nomor_order" gorm:"column:nomor_order"`
	TipeLab                    string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	IDOrderItems               string `json:"id_order_items" gorm:"column:id_order_items"`
	KdInduk                    int64  `json:"kd_induk" gorm:"column:kd_induk;type:int"`
	IDItem                     int64  `json:"id_item"  gorm:"column:id_item;type:int"`
	NamaItem                   string `json:"nama_item" gorm:"column:nama_item;type:varchar(255)"`
	KategoriItem               string `json:"kategori_item"  gorm:"column:kategori_item;type:varchar(255)"`
	Hasil                      string `json:"hasil" gorm:"column:hasil;type:varchar(255)"`
	Satuan                     string `json:"satuan" gorm:"column:satuan;type:varchar(255)"`
	NilaiRujukan               string `json:"nilai_rujukan" gorm:"column:nilai_rujukan;type:varchar(255)"`
	NilaiRujukanMin            string `json:"nilai_rujukan_min" gorm:"column:nilai_rujukan_min;type:varchar(255)"`
	NilaiRujukanMax            string `json:"nilai_rujukan_max" gorm:"column:nilai_rujukan_max;type:varchar(255)"`
	KeteranganKurang           string `json:"keterangan_kurang" gorm:"column:keterangan_kurang;type:varchar(255)"`
	KeteranganNormal           string `json:"keterangan_normal" gorm:"column:keterangan_normal;type:varchar(255)"`
	KeteranganLebih            string `json:"keterangan_lebih" gorm:"column:keterangan_lebih;type:varchar(255)"`
	Metode                     string `json:"metode" gorm:"column:metode;type:varchar(255)"`
	IDItemDisesuaikan          int64  `json:"id_item_disesuaikan" gorm:"column:id_item_disesuaikan;type:int"`
	NamaItemDisesuaikan        string `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255)"`
	KategoriItemDisesuaikan    string `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255)"`
	PencatatanHasilPemeriksaan string `json:"pencatatan_hasil_pemeriksaan" gorm:"column:pencatatan_hasil_pemeriksaan;type:text"`
	HasilFoto                  string `json:"hasil_foto" gorm:"column:hasil_foto;type:text"`
	FotoHasilTindakan          string `json:"foto_hasil_tindakan" gorm:"column:foto_hasil_tindakan;type:text"`
	FotoUrlHasilTindakan       string `json:"foto_url_hasil_tindakan" gorm:"column:foto_url_hasil_tindakan;type:text"`
	TanggalHasil               string `json:"tanggal_hasil"  gorm:"column:tanggal_hasil;type:varchar(255)"`
	WaktuHasil                 string `json:"waktu_hasil"  gorm:"column:waktu_hasil;type:varchar(255)"`
}

type OrderLabItemsResponse struct {
	ID                         string `json:"id"`
	TipeLab                    string `json:"tipe_lab" gorm:"column:tipe_lab;type:varchar(255);"`
	NomorOrder                 string `json:"nomor_order"`
	IDItem                     int64  `json:"id_item"`
	NamaItem                   string `json:"nama_item"`
	KategoriItem               string `json:"kategori_item"`
	TanggalHasil               string `json:"tanggal_hasil" gorm:"column:tanggal_hasil"`
	WaktuHasil                 string `json:"waktu_hasil" gorm:"column:waktu_hasil"`
	Hasil                      string `json:"hasil"`
	Satuan                     string `json:"satuan"`
	NilaiRujukan               string `json:"nilai_rujukan"`
	Metode                     string `json:"metode"`
	PencatatanHasilPemeriksaan string `json:"pencatatan_hasil_pemeriksaan"`
	HasilFoto                  string `json:"hasil_foto"`
	FotoHasilTindakan          string `json:"foto_hasil_tindakan"`
	FotoUrlHasilTindakan       string `json:"foto_url_hasil_tindakan"`
	IDItemDisesuaikan          int64  `json:"id_item_disesuaikan"  gorm:"column:id_item_disesuaikan;type:int;"`
	NamaItemDisesuaikan        string `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255);"`
	KategoriItemDisesuaikan    string `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255);"`
	SatuanDisesuaikan          string `json:"satuan_disesuaikan" gorm:"column:satuan_disesuaikan;type:varchar(255);"`
	NilaiRujukanDisesuaikan    string `json:"nilai_rujukan_disesuaikan" gorm:"column:nilai_rujukan_disesuaikan;type:varchar(255);"`
	NilaiRujukanMax            string `json:"nilai_rujukan_max" gorm:"column:nilai_rujukan_max;type:varchar(255);"`
	NilaiRujukanMin            string `json:"nilai_rujukan_min" gorm:"column:nilai_rujukan_min;type:varchar(255);"`
	KeteranganKurang           string `json:"keterangan_kurang" gorm:"column:keterangan_kurang;type:varchar(255);"`
	KeteranganNormal           string `json:"keterangan_normal" gorm:"column:keterangan_normal;type:varchar(255);"`
	KeteranganMax              string `json:"keterangan_max" gorm:"column:keterangan_max;type:varchar(255);"`
	KeteranganLebih            string `json:"keterangan_lebih" gorm:"column:keterangan_lebih;type:varchar(255);"`
	Makroskopis                string `json:"makroskopis" gorm:"column:makroskopis;type:varchar(255);"`
	Microskopis                string `json:"microskopis" gorm:"column:microskopis;type:varchar(255);"`
	Catatan                    string `json:"catatan"`
	Saran                      string `json:"saran"`
	Kesimpulan                 string `json:"kesimpulan"`

	Topografi string             `json:"topografi" gorm:"column:topografi;type:text;"`
	Primer    string             `json:"primer" gorm:"column:primer;type:text;"`
	Morfologi string             `json:"morfologi" gorm:"column:morfologi;type:text;"`
	SubItems  []OrderLabSubItems `json:"sub_items"`
}
