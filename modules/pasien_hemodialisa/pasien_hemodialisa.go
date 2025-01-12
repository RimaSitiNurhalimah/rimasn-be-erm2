package pasienhemodialisa

import "time"

type PasienHemodialisa struct {
	ID                       string    `json:"id" gorm:"primary_key;type:varchar(14)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(18)"`
	TanggalRegistrasi        string    `json:"tanggal_registrasi" gorm:"type:varchar(10)"`
	NoAntrian                string    `json:"no_antrian" binding:"required" gorm:"type:varchar(5)"`
	TanggalAntrian           string    `json:"tanggal_antrian" binding:"required" gorm:"type:varchar(10)"`
	NoRm                     string    `json:"no_rm" binding:"required" gorm:"type:varchar(30)"`
	NoPesertaBpjs            string    `json:"no_peserta_bpjs" binding:"required" gorm:"type:varchar(30)"`
	JenisPesertaBpjs         string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(30)"`
	NamaPasien               string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50)"`
	TempatLahir              string    `json:"tempat_lahir" binding:"required" gorm:"type:varchar(30)"`
	TanggalLahir             string    `json:"tanggal_lahir" binding:"required" gorm:"type:varchar(10)"`
	Umur                     string    `json:"umur" binding:"required" gorm:"type:varchar(30)"`
	NIK                      string    `json:"nik" gorm:"type:varchar(255);not null"`
	KdJenisKelamin           int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(30)"`
	GolDarah                 string    `json:"gol_darah" gorm:"type:varchar(2)"`
	Resus                    string    `json:"resus" gorm:"type:varchar(1)"`
	Kewarganegaraan          string    `json:"kewarganegaraan" gorm:"type:varchar(30)"`
	KdNegara                 int64     `json:"kd_negara" gorm:"type:int"`
	Negara                   string    `json:"negara" gorm:"type:varchar(30)"`
	JnsIdentitas             string    `json:"jns_identitas" gorm:"type:varchar(30)"`
	NoIdentitas              string    `json:"no_identitas" gorm:"type:varchar(30)"`
	KdSuku                   int64     `json:"kd_suku" gorm:"type:int"`
	Suku                     string    `json:"suku" gorm:"type:varchar(30)"`
	Bahasa                   string    `json:"bahasa" gorm:"type:varchar(30)"`
	KdStatusPernikahan       int64     `json:"kd_status_pernikahan" gorm:"type:int"`
	StatusPernikahan         string    `json:"status_pernikahan" gorm:"type:varchar(30)"`
	KdAgama                  int64     `json:"kd_agama" gorm:"type:int"`
	Agama                    string    `json:"agama" gorm:"type:varchar(30)"`
	KdPendidikan             int64     `json:"kd_pendidikan" gorm:"type:int"`
	Pendidikan               string    `json:"pendidikan" gorm:"type:varchar(30)"`
	NamaAyah                 string    `json:"nama_ayah" gorm:"type:varchar(50)"`
	NamaIbu                  string    `json:"nama_ibu" gorm:"type:varchar(50)"`
	KategoriPasien           string    `json:"kategori_pasien" gorm:"type:varchar(30)"`
	KdPekerjaan              int64     `json:"kd_pekerjaan" gorm:"type:int"`
	Pekerjaan                string    `json:"pekerjaan" gorm:"type:varchar(30)"`
	WaktuDaftar              string    `json:"waktu_daftar" gorm:"type:varchar(20)"`
	KdProvinsiIdentitas      int64     `json:"kd_provinsi_identitas" gorm:"type:int"`
	ProvinsiIdentitas        string    `json:"provinsi_identitas" gorm:"type:varchar(50)"`
	KdKabKotIdentitas        int64     `json:"kd_kab_kot_identitas" gorm:"type:int"`
	KabKotIdentitas          string    `json:"kab_kot_identitas" gorm:"type:varchar(50)"`
	KdKecIdentitas           int64     `json:"kd_kec_identitas" gorm:"type:int"`
	KecIdentitas             string    `json:"kec_identitas" gorm:"type:varchar(50)"`
	KdDesaIdentitas          int64     `json:"kd_desa_identitas" gorm:"type:int"`
	DesaIdentitas            string    `json:"desa_identitas" gorm:"type:varchar(50)"`
	RT                       string    `json:"rt" gorm:"type:varchar(10)"`
	RW                       string    `json:"rw" gorm:"type:varchar(10)"`
	AlamatIdentitas          string    `json:"alamat_identitas" gorm:"type:varchar(255)"`
	KdPosIdentitas           int64     `json:"kd_pos_identitas" gorm:"type:int"`
	TelpIdentitas            string    `json:"telp_identitas" gorm:"type:varchar(50)"`
	KdProvinsiDomisili       int64     `json:"kd_provinsi_domisili" gorm:"type:int"`
	ProvinsiDomisili         string    `json:"provinsi_domisili" gorm:"type:varchar(50)"`
	KdKabKotDomisili         int64     `json:"kd_kab_kot_domisili" gorm:"type:int"`
	KabKotDomisili           string    `json:"kab_kot_domisili" gorm:"type:varchar(50)"`
	KdKecDomisili            int64     `json:"kd_kec_domisili" gorm:"type:int"`
	KecDomisili              string    `json:"kec_domisili" gorm:"type:varchar(50)"`
	KdDesaDomisili           int64     `json:"kd_desa_domisili" gorm:"type:int"`
	DesaDomisili             string    `json:"desa_domisili" gorm:"type:varchar(50)"`
	AlamatDomisili           string    `json:"alamat_domisili" gorm:"type:varchar(50)"`
	PosDomisili              string    `json:"pos_domisili" gorm:"type:varchar(50)"`
	TelpDomisili             string    `json:"telp_domisili" gorm:"type:varchar(15)"`
	NamaLengkapKeluarga      string    `json:"nm_lengkap_keluarga" gorm:"type:varchar(50)"`
	NoKtpKKKeluarga          string    `json:"no_ktp_kk_keluarga" gorm:"type:varchar(20)"`
	PekerjaanKeluarga        string    `json:"pekerjaan_keluarga" gorm:"type:varchar(50)"`
	KontakKeluarga           string    `json:"kontak_keluarga" gorm:"type:varchar(15)"`
	HubunganKeluarga         string    `json:"hubungan_keluarga" gorm:"type:varchar(30)"`
	AlamatKeluarga           string    `json:"alamat_keluarga" gorm:"type:varchar(50)"`
	NmLengkapPenanggungJawab string    `json:"nm_lengkap_penanggung_jawab" gorm:"type:varchar(50)"`
	NoKtpKKPenanggungJawab   string    `json:"no_ktp_kk_penanggung_jawab" gorm:"type:varchar(20)"`
	PekerjaanPenanggungJawab string    `json:"pekerjaan_penanggung_jawab" gorm:"type:varchar(50)"`
	KontakPenanggungJawab    string    `json:"kontak_penanggung_jawab" gorm:"type:varchar(15)"`
	HubunganPenanggungJawab  string    `json:"hubungan_penanggung_jawab" gorm:"type:varchar(30)"`
	AlamatPenanggungJawab    string    `json:"alamat_penanggung_jawab" gorm:"type:varchar(50)"`
	StatusMeninggal          string    `json:"status_meninggal" gorm:"type:varchar(20)"`
	FotoPasien               string    `json:"foto_pasien" gorm:"type:varchar(255)"`
	FotoIdentitas            string    `json:"foto_identitas" gorm:"type:varchar(255)"`
	StandarPelayanan         string    `json:"standar_pelayanan" binding:"required" gorm:"type:varchar(30)"`
	Kelas                    string    `json:"kelas" gorm:"type:varchar(30)"`
	Referensi                string    `json:"referensi" binding:"required" gorm:"type:varchar(30)"`
	NoReferensi              string    `json:"no_referensi" gorm:"type:varchar(30)"`
	JenisPelayanan           string    `json:"jenis_pelayanan" gorm:"type:varchar(14)"`
	KdCaraBayar              int64     `json:"kd_cara_bayar" gorm:"type:int"`
	CaraBayar                string    `json:"cara_bayar" gorm:"type:varchar(255)"`
	NoRekening               string    `json:"no_rekening" gorm:"type:varchar(255)"`
	Biometric                string    `json:"biometric" gorm:"type:varchar(255)"`
	NoSep                    string    `json:"no_sep" gorm:"type:varchar(255)"`
	NotifikasiSep            string    `json:"notifikasi_sep" gorm:"type:varchar(255)"`
	PihakKerjasama           string    `json:"pihak_kerjasama" gorm:"type:varchar(255)"`
	NomorPeserta             string    `json:"nomor_peserta" gorm:"type:varchar(255)"`
	FotoURLPasien            string    `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas         string    `json:"foto_url_identitas" gorm:"type:text"`
	StatusSelesaiLayanan     bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PayloadPasienHemodialisa struct {
	ID                       string    `json:"id"`
	NoRegistrasi             string    `json:"no_registrasi"`
	TanggalRegistrasi        string    `json:"tanggal_registrasi"`
	NoAntrian                string    `json:"no_antrian" binding:"required"`
	TanggalAntrian           string    `json:"tanggal_antrian" binding:"required"`
	NoRm                     string    `json:"no_rm" binding:"required"`
	NoPesertaBpjs            string    `json:"no_peserta_bpjs" binding:"required"`
	JenisPesertaBpjs         string    `json:"jenis_peserta_bpjs"`
	NamaPasien               string    `json:"nama_pasien" binding:"required"`
	TempatLahir              string    `json:"tempat_lahir" binding:"required"`
	TanggalLahir             string    `json:"tanggal_lahir" binding:"required"`
	Umur                     string    `json:"umur" binding:"required"`
	NIK                      string    `json:"nik"`
	KdJenisKelamin           int64     `json:"kd_jenis_kelamin"`
	JenisKelamin             string    `json:"jenis_kelamin"`
	GolDarah                 string    `json:"gol_darah"`
	Resus                    string    `json:"resus"`
	Kewarganegaraan          string    `json:"kewarganegaraan"`
	KdNegara                 int64     `json:"kd_negara"`
	Negara                   string    `json:"negara"`
	JnsIdentitas             string    `json:"jns_identitas"`
	NoIdentitas              string    `json:"no_identitas"`
	KdSuku                   int64     `json:"kd_suku"`
	Suku                     string    `json:"suku"`
	Bahasa                   string    `json:"bahasa"`
	KdStatusPernikahan       int64     `json:"kd_status_pernikahan"`
	StatusPernikahan         string    `json:"status_pernikahan"`
	KdAgama                  int64     `json:"kd_agama"`
	Agama                    string    `json:"agama"`
	KdPendidikan             int64     `json:"kd_pendidikan"`
	Pendidikan               string    `json:"pendidikan"`
	NamaAyah                 string    `json:"nama_ayah"`
	NamaIbu                  string    `json:"nama_ibu"`
	KategoriPasien           string    `json:"kategori_pasien"`
	KdPekerjaan              int64     `json:"kd_pekerjaan"`
	Pekerjaan                string    `json:"pekerjaan"`
	WaktuDaftar              string    `json:"waktu_daftar"`
	KdProvinsiIdentitas      int64     `json:"kd_provinsi_identitas"`
	ProvinsiIdentitas        string    `json:"provinsi_identitas"`
	KdKabKotIdentitas        int64     `json:"kd_kab_kot_identitas"`
	KabKotIdentitas          string    `json:"kab_kot_identitas"`
	KdKecIdentitas           int64     `json:"kd_kec_identitas"`
	KecIdentitas             string    `json:"kec_identitas"`
	KdDesaIdentitas          int64     `json:"kd_desa_identitas"`
	DesaIdentitas            string    `json:"desa_identitas"`
	RT                       string    `json:"rt"`
	RW                       string    `json:"rw"`
	AlamatIdentitas          string    `json:"alamat_identitas"`
	KdPosIdentitas           int64     `json:"kd_pos_identitas"`
	TelpIdentitas            string    `json:"telp_identitas"`
	KdProvinsiDomisili       int64     `json:"kd_provinsi_domisili"`
	ProvinsiDomisili         string    `json:"provinsi_domisili"`
	KdKabKotDomisili         int64     `json:"kd_kab_kot_domisili"`
	KabKotDomisili           string    `json:"kab_kot_domisili"`
	KdKecDomisili            int64     `json:"kd_kec_domisili"`
	KecDomisili              string    `json:"kec_domisili"`
	KdDesaDomisili           int64     `json:"kd_desa_domisili"`
	DesaDomisili             string    `json:"desa_domisili"`
	AlamatDomisili           string    `json:"alamat_domisili"`
	PosDomisili              string    `json:"pos_domisili"`
	TelpDomisili             string    `json:"telp_domisili"`
	NamaLengkapKeluarga      string    `json:"nm_lengkap_keluarga"`
	NoKtpKKKeluarga          string    `json:"no_ktp_kk_keluarga"`
	PekerjaanKeluarga        string    `json:"pekerjaan_keluarga"`
	KontakKeluarga           string    `json:"kontak_keluarga"`
	HubunganKeluarga         string    `json:"hubungan_keluarga"`
	AlamatKeluarga           string    `json:"alamat_keluarga"`
	NmLengkapPenanggungJawab string    `json:"nm_lengkap_penanggung_jawab"`
	NoKtpKKPenanggungJawab   string    `json:"no_ktp_kk_penanggung_jawab"`
	PekerjaanPenanggungJawab string    `json:"pekerjaan_penanggung_jawab"`
	KontakPenanggungJawab    string    `json:"kontak_penanggung_jawab"`
	HubunganPenanggungJawab  string    `json:"hubungan_penanggung_jawab"`
	AlamatPenanggungJawab    string    `json:"alamat_penanggung_jawab"`
	StatusMeninggal          string    `json:"status_meninggal"`
	FotoPasien               string    `json:"foto_pasien"`
	FotoIdentitas            string    `json:"foto_identitas"`
	StandarPelayanan         string    `json:"standar_pelayanan" binding:"required"`
	Kelas                    string    `json:"kelas"`
	Referensi                string    `json:"referensi" binding:"required"`
	NoReferensi              string    `json:"no_referensi"`
	JenisPelayanan           string    `json:"jenis_pelayanan"`
	KdCaraBayar              int64     `json:"kd_cara_bayar"`
	CaraBayar                string    `json:"cara_bayar"`
	NoRekening               string    `json:"no_rekening"`
	Biometric                string    `json:"biometric"`
	NoSep                    string    `json:"no_sep"`
	NotifikasiSep            string    `json:"notifikasi_sep"`
	PihakKerjasama           string    `json:"pihak_kerjasama"`
	NomorPeserta             string    `json:"nomor_peserta"`
	FotoURLPasien            string    `json:"foto_url_pasien"`
	FotoURLIdentitas         string    `json:"foto_url_identitas"`
	StatusSelesaiLayanan     bool      `json:"status_selesai_layanan"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}


func (PasienHemodialisa) TableName() string {
    return "erm.pasien_hemodialisa"
}