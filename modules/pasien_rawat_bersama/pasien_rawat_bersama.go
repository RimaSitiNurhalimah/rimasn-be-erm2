package pasienrawatbersama

type PasienRawatBersama struct {
	ID                   string `json:"id" gorm:"type:varchar(255)"`
	Diagnosa             string `json:"diagnosa" gorm:"type:text"`
	NoRegistrasi         string `json:"no_registrasi" gorm:"type:varchar(30)"`
	KategoriPasien       string `json:"kategori_pasien" gorm:"type:varchar(100)"`
	NoRm                 string `json:"no_rm" gorm:"type:varchar(30)"`
	NamaPasien           string `json:"nama_pasien" gorm:"type:varchar(50)"`
	JenisKelamin         string `json:"jenis_kelamin" gorm:"type:varchar(30)"`
	StandarPelayanan     string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	Kelas                string `json:"kelas" gorm:"type:varchar(225)"`
	CaraBayar            string `json:"cara_bayar" gorm:"type:varchar(30)"`
	NoSep                string `json:"no_sep" gorm:"type:varchar(255)"`
	FotoUrlPasien        string `json:"foto_url_pasien" gorm:"type:text"`
	FotoUrlIdentitas     string `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien           string `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas        string `json:"foto_identitas" gorm:"type:text"`
	NoPesertaBpjs        string `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	TanggalRegistrasi    string `json:"tanggal_registrasi" gorm:"type:varchar(50)"`
	JamMasuk             string `json:"jam_masuk" gorm:"type:varchar(50)"`
	NoReferensi          string `json:"no_referensi" gorm:"type:varchar(100)"`
	Referensi            string `json:"referensi" gorm:"type:varchar(100)"`
	KdGedung             int    `json:"kd_gedung" gorm:"type:int8"`
	Gedung               string `json:"gedung" gorm:"type:text"`
	KdRuangan            int    `json:"kd_ruangan" gorm:"type:int8"`
	Ruangan              string `json:"ruangan" gorm:"type:text"`
	KdKategoriKamar      int    `json:"kd_kategori_kamar" gorm:"type:int8"`
	KategoriKamar        string `json:"kategori_kamar" gorm:"type:text"`
	KdKamar              int    `json:"kd_kamar" gorm:"type:int8"`
	Kamar                string `json:"kamar" gorm:"type:text"`
	KdBed                int    `json:"kd_bed" gorm:"type:int8"`
	Bed                  string `json:"bed" gorm:"type:text"`
	KdInstalasi          int    `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi        string `json:"nama_instalasi" gorm:"type:varchar(255)"`
	KdUnitBpjs           string `json:"kd_unit_bpjs" gorm:"type:varchar(100)"`
	KdUnitLayanan        int    `json:"kd_unit_layanan" gorm:"type:int8"`
	UnitLayanan          string `json:"unit_layanan" gorm:"type:varchar(255)"`
	KdDokter             int    `json:"kd_dokter" gorm:"type:int4"`
	KdDokterBpjs         string `json:"kd_dokter_bpjs" gorm:"type:varchar(255)"`
	Dokter               string `json:"dokter" gorm:"type:varchar(255)"`
	KdInstalasiTujuan    int    `json:"kd_instalasi_tujuan" gorm:"type:int8"`
	NamaInstalasiTujuan  string `json:"nama_instalasi_tujuan" gorm:"type:varchar(255)"`
	KdUnitBpjsTujuan     string `json:"kd_unit_bpjs_tujuan" gorm:"type:varchar(100)"`
	KdUnitLayananTujuan  int    `json:"kd_unit_layanan_tujuan" gorm:"type:int8"`
	UnitLayananTujuan    string `json:"unit_layanan_tujuan" gorm:"type:varchar(255)"`
	KdDokterTujuan       int    `json:"kd_dokter_tujuan" gorm:"type:int4"`
	KdDokterBpjsTujuan   string `json:"kd_dokter_bpjs_tujuan" gorm:"type:varchar(255)"`
	DokterTujuan         string `json:"dokter_tujuan" gorm:"type:varchar(255)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan" gorm:"type:bool"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan" gorm:"type:varchar(50)"`
	StatusInvite         string `json:"status_invite" gorm:"type:varchar(255)"`
	WaktuInviteTerkirim  string `json:"waktu_invite_terkirim" gorm:"type:varchar(50)"`
	TanggalLahir         string `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	Cppt                 int64  `json:"cppt" gorm:"type:int8;default:0"`
	OrderRadiologi       int64  `json:"order_radiologi" gorm:"type:int8;default:0"`
	OrderLab             int64  `json:"order_lab" gorm:"type:int8;default:0"`
	OrderObat            int64  `json:"order_obat" gorm:"type:int8;default:0"`
	DiagnosaDokter       int64  `json:"diagnosa_dokter" gorm:"type:int8;default:0"`
	DiagnosaPerawat      int64  `json:"diagnosa_perawat" gorm:"type:int8;default:0"`
	TindakanCpptDokter   int64  `json:"tindakan_cppt_dokter" gorm:"type:int8;default:0"`
	TindakanCpptPerawat  int64  `json:"tindakan_cppt_perawat" gorm:"type:int8;default:0"`
	OrderBhp             int64  `json:"order_bhp" gorm:"type:int8;default:0"`
	OrderAmhp            int64  `json:"order_amhp" gorm:"type:int8;default:0"`
	Tindakan             int64  `json:"tindakan" gorm:"type:int8;default:0"`
	Koding               int64  `json:"koding" gorm:"type:int8;default:0"`
	AsesmenAwalMedis     int64  `json:"asesmen_awal_medis" gorm:"type:int8;default:0"`
}

type PasienRawatBersamaCreate struct {
	NoRegistrasi        string `json:"no_registrasi"`
	Diagnosa            string `json:"diagnosa"`
	KdInstalasiTujuan   int    `json:"kd_instalasi_tujuan"`
	NamaInstalasiTujuan string `json:"nama_instalasi_tujuan"`
	KdUnitBpjsTujuan    string `json:"kd_unit_bpjs_tujuan"`
	KdUnitLayananTujuan int    `json:"kd_unit_layanan_tujuan"`
	UnitLayananTujuan   string `json:"unit_layanan_tujuan"`
	KdDokterTujuan      int    `json:"kd_dokter_tujuan"`
	KdDokterBpjsTujuan  string `json:"kd_dokter_bpjs_tujuan"`
	DokterTujuan        string `json:"dokter_tujuan"`
	Keterangan          string `json:"keterangan"`
}

type PasienRawatBersamaUpdate struct {
	ID                   string `json:"id"`
	Diagnosa             string `json:"diagnosa"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdInstalasiTujuan    int    `json:"kd_instalasi_tujuan"`
	NamaInstalasiTujuan  string `json:"nama_instalasi_tujuan"`
	KdUnitBpjsTujuan     string `json:"kd_unit_bpjs_tujuan"`
	KdUnitLayananTujuan  int    `json:"kd_unit_layanan_tujuan"`
	UnitLayananTujuan    string `json:"unit_layanan_tujuan"`
	KdDokterTujuan       int    `json:"kd_dokter_tujuan"`
	KdDokterBpjsTujuan   string `json:"kd_dokter_bpjs_tujuan"`
	DokterTujuan         string `json:"dokter_tujuan"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan"`
}

type PasienRawatBersamaResponse struct {
	ID           string `json:"id"`
	StatusInvite string `json:"status_invite"`
	WaktuInvite  string `json:"waktu_invite"`
}

type PasienRawatInap struct {
	Diagnosa             string `json:"diagnosa" gorm:"type:text"`
	NoRegistrasi         string `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	KategoriPasien       string `json:"kategori_pasien" gorm:"type:varchar(100)"`
	NoRm                 string `json:"no_rm" gorm:"type:varchar(30)"`
	NamaPasien           string `json:"nama_pasien" gorm:"type:varchar(50)"`
	JenisKelamin         string `json:"jenis_kelamin" gorm:"type:varchar(30)"`
	StandarPelayanan     string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	Kelas                string `json:"kelas" gorm:"type:varchar(225)"`
	CaraBayar            string `json:"cara_bayar" gorm:"type:varchar(30)"`
	NoSep                string `json:"no_sep" gorm:"type:varchar(255)"`
	FotoUrlPasien        string `json:"foto_url_pasien" gorm:"type:text"`
	FotoUrlIdentitas     string `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien           string `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas        string `json:"foto_identitas" gorm:"type:text"`
	NoPesertaBpjs        string `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	TanggalRegistrasi    string `json:"tanggal_registrasi" gorm:"type:varchar(50)"`
	JamMasuk             string `json:"jam_masuk" gorm:"type:varchar(50)"`
	NoReferensi          string `json:"no_referensi" gorm:"type:varchar(100)"`
	Referensi            string `json:"referensi" gorm:"type:varchar(100)"`
	KdGedung             int    `json:"kd_gedung" gorm:"type:int8"`
	Gedung               string `json:"gedung" gorm:"type:text"`
	KdRuangan            int    `json:"kd_ruangan" gorm:"type:int8"`
	Ruangan              string `json:"ruangan" gorm:"type:text"`
	KdKategoriKamar      int    `json:"kd_kategori_kamar" gorm:"type:int8"`
	KategoriKamar        string `json:"kategori_kamar" gorm:"type:text"`
	KdKamar              int    `json:"kd_kamar" gorm:"type:int8"`
	Kamar                string `json:"kamar" gorm:"type:text"`
	KdBed                int    `json:"kd_bed" gorm:"type:int8"`
	Bed                  string `json:"bed" gorm:"type:text"`
	KdInstalasi          int    `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi        string `json:"nama_instalasi" gorm:"type:varchar(255)"`
	KdUnitBpjs           string `json:"kd_unit_bpjs" gorm:"type:varchar(100)"`
	KdUnitLayanan        int    `json:"kd_unit_layanan" gorm:"type:int8"`
	UnitLayanan          string `json:"unit_layanan" gorm:"type:varchar(255)"`
	KdDokter             int    `json:"kd_dokter" gorm:"type:int4"`
	KdDokterBpjs         string `json:"kd_dokter_bpjs" gorm:"type:varchar(255)"`
	Dokter               string `json:"dokter" gorm:"type:varchar(255)"`
	KdInstalasiTujuan    int    `json:"kd_instalasi_tujuan" gorm:"type:int8"`
	NamaInstalasiTujuan  string `json:"nama_instalasi_tujuan" gorm:"type:varchar(255)"`
	KdUnitBpjsTujuan     string `json:"kd_unit_bpjs_tujuan" gorm:"type:varchar(100)"`
	KdUnitLayananTujuan  int    `json:"kd_unit_layanan_tujuan" gorm:"type:int8"`
	UnitLayananTujuan    string `json:"unit_layanan_tujuan" gorm:"type:varchar(255)"`
	KdDokterTujuan       int    `json:"kd_dokter_tujuan" gorm:"type:int4"`
	KdDokterBpjsTujuan   string `json:"kd_dokter_bpjs_tujuan" gorm:"type:varchar(255)"`
	DokterTujuan         string `json:"dokter_tujuan" gorm:"type:varchar(255)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan" gorm:"type:bool"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan" gorm:"type:varchar(50)"`
	StatusInvite         string `json:"status_invite" gorm:"type:varchar(255)"`
	WaktuInviteTerkirim  string `json:"waktu_invite_terkirim" gorm:"type:varchar(50)"`
	TanggalLahir         string `json:"tanggal_lahir" gorm:"type:varchar(100)"`
}
