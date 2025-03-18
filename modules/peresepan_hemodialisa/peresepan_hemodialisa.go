package peresepan_hemodialisa

type PeresepanHemodialisa struct {
	ID                         string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi               string `json:"no_registrasi" gorm:"type:text"`
	NoRm                       string `json:"no_rm" gorm:"type:text"`
	Nama                       string `json:"nama" gorm:"type:text"`
	JenisKelamin               string `json:"jenis_kelamin" gorm:"type:text"`
	BbKeringTglSatu            string `json:"bb_kering_tgl_satu" gorm:"type:text"`
	FrekuensiHdTglSatu         string `json:"frekuensi_hd_tgl_satu" gorm:"type:text"`
	LamaHdTglSatu              string `json:"lama_hd_tgl_satu" gorm:"type:text"`
	DialiserLuasTglSatu        string `json:"dialiser_luas_tgl_satu" gorm:"type:text"`
	DialisisFlowTglSatu        string `json:"dialisis_flow_tgl_satu" gorm:"type:text"`
	KecepatanAliranTglSatu     string `json:"kecepatan_aliran_tgl_satu" gorm:"type:text"`
	JenisAksesVaskulerTglSatu  string `json:"jenis_akses_vaskuler_tgl_satu" gorm:"type:text"`
	UkuranJarumFistulaTglSatu  string `json:"ukuran_jarum_fistula_tgl_satu" gorm:"type:text"`
	HeparinAwalTglSatu         string `json:"heparin_awal_tgl_satu" gorm:"type:text"`
	HeparinPemeliharaanTglSatu string `json:"heparin_pemeliharaan_tgl_satu" gorm:"type:text"`
	KDDokterTglSatu            int64  `json:"kd_dokter_tgl_satu" gorm:"type:int"`
	NamaDokterTglSatu          string `json:"nama_dokter_tgl_satu" gorm:"type:text"`

	BbKeringTglDua            string `json:"bb_kering_tgl_dua" gorm:"type:text"`
	FrekuensiHdTglDua         string `json:"frekuensi_hd_tgl_dua" gorm:"type:text"`
	LamaHdTglDua              string `json:"lama_hd_tgl_dua" gorm:"type:text"`
	DialiserLuasTglDua        string `json:"dialiser_luas_tgl_dua" gorm:"type:text"`
	DialisisFlowTglDua        string `json:"dialisis_flow_tgl_dua" gorm:"type:text"`
	KecepatanAliranTglDua     string `json:"kecepatan_aliran_tgl_dua" gorm:"type:text"`
	JenisAksesVaskulerTglDua  string `json:"jenis_akses_vaskuler_tgl_dua" gorm:"type:text"`
	UkuranJarumFistulaTglDua  string `json:"ukuran_jarum_fistula_tgl_dua" gorm:"type:text"`
	HeparinAwalTglDua         string `json:"heparin_awal_tgl_dua" gorm:"type:text"`
	HeparinPemeliharaanTglDua string `json:"heparin_pemeliharaan_tgl_dua" gorm:"type:text"`
	KDDokterTglDua            int64  `json:"kd_dokter_tgl_dua" gorm:"type:int"`
	NamaDokterTglDua          string `json:"nama_dokter_tgl_dua" gorm:"type:text"`

	// Tanggal 3
	BbKeringTglTiga            string `json:"bb_kering_tgl_tiga" gorm:"type:text"`
	FrekuensiHdTglTiga         string `json:"frekuensi_hd_tgl_tiga" gorm:"type:text"`
	LamaHdTglTiga              string `json:"lama_hd_tgl_tiga" gorm:"type:text"`
	DialiserLuasTglTiga        string `json:"dialiser_luas_tgl_tiga" gorm:"type:text"`
	DialisisFlowTglTiga        string `json:"dialisis_flow_tgl_tiga" gorm:"type:text"`
	KecepatanAliranTglTiga     string `json:"kecepatan_aliran_tgl_tiga" gorm:"type:text"`
	JenisAksesVaskulerTglTiga  string `json:"jenis_akses_vaskuler_tgl_tiga" gorm:"type:text"`
	UkuranJarumFistulaTglTiga  string `json:"ukuran_jarum_fistula_tgl_tiga" gorm:"type:text"`
	HeparinAwalTglTiga         string `json:"heparin_awal_tgl_tiga" gorm:"type:text"`
	HeparinPemeliharaanTglTiga string `json:"heparin_pemeliharaan_tgl_tiga" gorm:"type:text"`
	KDDokterTglTiga            int64  `json:"kd_dokter_tgl_tiga" gorm:"type:int"`
	NamaDokterTglTiga          string `json:"nama_dokter_tgl_tiga" gorm:"type:text"`

	// Tanggal 4
	BbKeringTglEmpat            string `json:"bb_kering_tgl_empat" gorm:"type:text"`
	FrekuensiHdTglEmpat         string `json:"frekuensi_hd_tgl_empat" gorm:"type:text"`
	LamaHdTglEmpat              string `json:"lama_hd_tgl_empat" gorm:"type:text"`
	DialiserLuasTglEmpat        string `json:"dialiser_luas_tgl_empat" gorm:"type:text"`
	DialisisFlowTglEmpat        string `json:"dialisis_flow_tgl_empat" gorm:"type:text"`
	KecepatanAliranTglEmpat     string `json:"kecepatan_aliran_tgl_empat" gorm:"type:text"`
	JenisAksesVaskulerTglEmpat  string `json:"jenis_akses_vaskuler_tgl_empat" gorm:"type:text"`
	UkuranJarumFistulaTglEmpat  string `json:"ukuran_jarum_fistula_tgl_empat" gorm:"type:text"`
	HeparinAwalTglEmpat         string `json:"heparin_awal_tgl_empat" gorm:"type:text"`
	HeparinPemeliharaanTglEmpat string `json:"heparin_pemeliharaan_tgl_empat" gorm:"type:text"`
	KDDokterTglEmpat            int64  `json:"kd_dokter_tgl_empat" gorm:"type:int"`
	NamaDokterTglEmpat          string `json:"nama_dokter_tgl_empat" gorm:"type:text"`

	// Tanggal 5
	BbKeringTglLima            string `json:"bb_kering_tgl_lima" gorm:"type:text"`
	FrekuensiHdTglLima         string `json:"frekuensi_hd_tgl_lima" gorm:"type:text"`
	LamaHdTglLima              string `json:"lama_hd_tgl_lima" gorm:"type:text"`
	DialiserLuasTglLima        string `json:"dialiser_luas_tgl_lima" gorm:"type:text"`
	DialisisFlowTglLima        string `json:"dialisis_flow_tgl_lima" gorm:"type:text"`
	KecepatanAliranTglLima     string `json:"kecepatan_aliran_tgl_lima" gorm:"type:text"`
	JenisAksesVaskulerTglLima  string `json:"jenis_akses_vaskuler_tgl_lima" gorm:"type:text"`
	UkuranJarumFistulaTglLima  string `json:"ukuran_jarum_fistula_tgl_lima" gorm:"type:text"`
	HeparinAwalTglLima         string `json:"heparin_awal_tgl_lima" gorm:"type:text"`
	HeparinPemeliharaanTglLima string `json:"heparin_pemeliharaan_tgl_lima" gorm:"type:text"`
	KDDokterTglLima            int64  `json:"kd_dokter_tgl_lima" gorm:"type:int"`
	NamaDokterTglLima          string `json:"nama_dokter_tgl_lima" gorm:"type:text"`

	// Tanggal 6
	BbKeringTglEnam            string `json:"bb_kering_tgl_enam" gorm:"type:text"`
	FrekuensiHdTglEnam         string `json:"frekuensi_hd_tgl_enam" gorm:"type:text"`
	LamaHdTglEnam              string `json:"lama_hd_tgl_enam" gorm:"type:text"`
	DialiserLuasTglEnam        string `json:"dialiser_luas_tgl_enam" gorm:"type:text"`
	DialisisFlowTglEnam        string `json:"dialisis_flow_tgl_enam" gorm:"type:text"`
	KecepatanAliranTglEnam     string `json:"kecepatan_aliran_tgl_enam" gorm:"type:text"`
	JenisAksesVaskulerTglEnam  string `json:"jenis_akses_vaskuler_tgl_enam" gorm:"type:text"`
	UkuranJarumFistulaTglEnam  string `json:"ukuran_jarum_fistula_tgl_enam" gorm:"type:text"`
	HeparinAwalTglEnam         string `json:"heparin_awal_tgl_enam" gorm:"type:text"`
	HeparinPemeliharaanTglEnam string `json:"heparin_pemeliharaan_tgl_enam" gorm:"type:text"`
	KDDokterTglEnam            int64  `json:"kd_dokter_tgl_enam" gorm:"type:int"`
	NamaDokterTglEnam          string `json:"nama_dokter_tgl_enam" gorm:"type:text"`
}

type PeresepanHemodialisaCreate struct {
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	NoRm         string `json:"no_rm" gorm:"type:text"`
	Nama         string `json:"nama" gorm:"type:text"`
	JenisKelamin string `json:"jenis_kelamin" gorm:"type:text"`

	// Tanggal 1
	BbKeringTglSatu            string `json:"bb_kering_tgl_satu" gorm:"type:text"`
	FrekuensiHdTglSatu         string `json:"frekuensi_hd_tgl_satu" gorm:"type:text"`
	LamaHdTglSatu              string `json:"lama_hd_tgl_satu" gorm:"type:text"`
	DialiserLuasTglSatu        string `json:"dialiser_luas_tgl_satu" gorm:"type:text"`
	DialisisFlowTglSatu        string `json:"dialisis_flow_tgl_satu" gorm:"type:text"`
	KecepatanAliranTglSatu     string `json:"kecepatan_aliran_tgl_satu" gorm:"type:text"`
	JenisAksesVaskulerTglSatu  string `json:"jenis_akses_vaskuler_tgl_satu" gorm:"type:text"`
	UkuranJarumFistulaTglSatu  string `json:"ukuran_jarum_fistula_tgl_satu" gorm:"type:text"`
	HeparinAwalTglSatu         string `json:"heparin_awal_tgl_satu" gorm:"type:text"`
	HeparinPemeliharaanTglSatu string `json:"heparin_pemeliharaan_tgl_satu" gorm:"type:text"`
	KDDokterTglSatu            int64  `json:"kd_dokter_tgl_satu" gorm:"type:int"`
	NamaDokterTglSatu          string `json:"nama_dokter_tgl_satu" gorm:"type:text"`

	// Tanggal 2
	BbKeringTglDua            string `json:"bb_kering_tgl_dua" gorm:"type:text"`
	FrekuensiHdTglDua         string `json:"frekuensi_hd_tgl_dua" gorm:"type:text"`
	LamaHdTglDua              string `json:"lama_hd_tgl_dua" gorm:"type:text"`
	DialiserLuasTglDua        string `json:"dialiser_luas_tgl_dua" gorm:"type:text"`
	DialisisFlowTglDua        string `json:"dialisis_flow_tgl_dua" gorm:"type:text"`
	KecepatanAliranTglDua     string `json:"kecepatan_aliran_tgl_dua" gorm:"type:text"`
	JenisAksesVaskulerTglDua  string `json:"jenis_akses_vaskuler_tgl_dua" gorm:"type:text"`
	UkuranJarumFistulaTglDua  string `json:"ukuran_jarum_fistula_tgl_dua" gorm:"type:text"`
	HeparinAwalTglDua         string `json:"heparin_awal_tgl_dua" gorm:"type:text"`
	HeparinPemeliharaanTglDua string `json:"heparin_pemeliharaan_tgl_dua" gorm:"type:text"`
	KDDokterTglDua            int64  `json:"kd_dokter_tgl_dua" gorm:"type:int"`
	NamaDokterTglDua          string `json:"nama_dokter_tgl_dua" gorm:"type:text"`

	// Tanggal 3
	BbKeringTglTiga            string `json:"bb_kering_tgl_tiga" gorm:"type:text"`
	FrekuensiHdTglTiga         string `json:"frekuensi_hd_tgl_tiga" gorm:"type:text"`
	LamaHdTglTiga              string `json:"lama_hd_tgl_tiga" gorm:"type:text"`
	DialiserLuasTglTiga        string `json:"dialiser_luas_tgl_tiga" gorm:"type:text"`
	DialisisFlowTglTiga        string `json:"dialisis_flow_tgl_tiga" gorm:"type:text"`
	KecepatanAliranTglTiga     string `json:"kecepatan_aliran_tgl_tiga" gorm:"type:text"`
	JenisAksesVaskulerTglTiga  string `json:"jenis_akses_vaskuler_tgl_tiga" gorm:"type:text"`
	UkuranJarumFistulaTglTiga  string `json:"ukuran_jarum_fistula_tgl_tiga" gorm:"type:text"`
	HeparinAwalTglTiga         string `json:"heparin_awal_tgl_tiga" gorm:"type:text"`
	HeparinPemeliharaanTglTiga string `json:"heparin_pemeliharaan_tgl_tiga" gorm:"type:text"`
	KDDokterTglTiga            int64  `json:"kd_dokter_tgl_tiga" gorm:"type:int"`
	NamaDokterTglTiga          string `json:"nama_dokter_tgl_tiga" gorm:"type:text"`

	// Tanggal 4
	BbKeringTglEmpat            string `json:"bb_kering_tgl_empat" gorm:"type:text"`
	FrekuensiHdTglEmpat         string `json:"frekuensi_hd_tgl_empat" gorm:"type:text"`
	LamaHdTglEmpat              string `json:"lama_hd_tgl_empat" gorm:"type:text"`
	DialiserLuasTglEmpat        string `json:"dialiser_luas_tgl_empat" gorm:"type:text"`
	DialisisFlowTglEmpat        string `json:"dialisis_flow_tgl_empat" gorm:"type:text"`
	KecepatanAliranTglEmpat     string `json:"kecepatan_aliran_tgl_empat" gorm:"type:text"`
	JenisAksesVaskulerTglEmpat  string `json:"jenis_akses_vaskuler_tgl_empat" gorm:"type:text"`
	UkuranJarumFistulaTglEmpat  string `json:"ukuran_jarum_fistula_tgl_empat" gorm:"type:text"`
	HeparinAwalTglEmpat         string `json:"heparin_awal_tgl_empat" gorm:"type:text"`
	HeparinPemeliharaanTglEmpat string `json:"heparin_pemeliharaan_tgl_empat" gorm:"type:text"`
	KDDokterTglEmpat            int64  `json:"kd_dokter_tgl_empat" gorm:"type:int"`
	NamaDokterTglEmpat          string `json:"nama_dokter_tgl_empat" gorm:"type:text"`

	// Tanggal 5
	BbKeringTglLima            string `json:"bb_kering_tgl_lima" gorm:"type:text"`
	FrekuensiHdTglLima         string `json:"frekuensi_hd_tgl_lima" gorm:"type:text"`
	LamaHdTglLima              string `json:"lama_hd_tgl_lima" gorm:"type:text"`
	DialiserLuasTglLima        string `json:"dialiser_luas_tgl_lima" gorm:"type:text"`
	DialisisFlowTglLima        string `json:"dialisis_flow_tgl_lima" gorm:"type:text"`
	KecepatanAliranTglLima     string `json:"kecepatan_aliran_tgl_lima" gorm:"type:text"`
	JenisAksesVaskulerTglLima  string `json:"jenis_akses_vaskuler_tgl_lima" gorm:"type:text"`
	UkuranJarumFistulaTglLima  string `json:"ukuran_jarum_fistula_tgl_lima" gorm:"type:text"`
	HeparinAwalTglLima         string `json:"heparin_awal_tgl_lima" gorm:"type:text"`
	HeparinPemeliharaanTglLima string `json:"heparin_pemeliharaan_tgl_lima" gorm:"type:text"`
	KDDokterTglLima            int64  `json:"kd_dokter_tgl_lima" gorm:"type:int"`
	NamaDokterTglLima          string `json:"nama_dokter_tgl_lima" gorm:"type:text"`

	// Tanggal 6
	BbKeringTglEnam            string `json:"bb_kering_tgl_enam" gorm:"type:text"`
	FrekuensiHdTglEnam         string `json:"frekuensi_hd_tgl_enam" gorm:"type:text"`
	LamaHdTglEnam              string `json:"lama_hd_tgl_enam" gorm:"type:text"`
	DialiserLuasTglEnam        string `json:"dialiser_luas_tgl_enam" gorm:"type:text"`
	DialisisFlowTglEnam        string `json:"dialisis_flow_tgl_enam" gorm:"type:text"`
	KecepatanAliranTglEnam     string `json:"kecepatan_aliran_tgl_enam" gorm:"type:text"`
	JenisAksesVaskulerTglEnam  string `json:"jenis_akses_vaskuler_tgl_enam" gorm:"type:text"`
	UkuranJarumFistulaTglEnam  string `json:"ukuran_jarum_fistula_tgl_enam" gorm:"type:text"`
	HeparinAwalTglEnam         string `json:"heparin_awal_tgl_enam" gorm:"type:text"`
	HeparinPemeliharaanTglEnam string `json:"heparin_pemeliharaan_tgl_enam" gorm:"type:text"`
	KDDokterTglEnam            int64  `json:"kd_dokter_tgl_enam" gorm:"type:int"`
	NamaDokterTglEnam          string `json:"nama_dokter_tgl_enam" gorm:"type:text"`
}

type PeresepanHemodialisaUpdate struct {
	ID           string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	NoRm         string `json:"no_rm" gorm:"type:text"`
	Nama         string `json:"nama" gorm:"type:text"`
	JenisKelamin string `json:"jenis_kelamin" gorm:"type:text"`

	// Tanggal 1
	BbKeringTglSatu            string `json:"bb_kering_tgl_satu" gorm:"type:text"`
	FrekuensiHdTglSatu         string `json:"frekuensi_hd_tgl_satu" gorm:"type:text"`
	LamaHdTglSatu              string `json:"lama_hd_tgl_satu" gorm:"type:text"`
	DialiserLuasTglSatu        string `json:"dialiser_luas_tgl_satu" gorm:"type:text"`
	DialisisFlowTglSatu        string `json:"dialisis_flow_tgl_satu" gorm:"type:text"`
	KecepatanAliranTglSatu     string `json:"kecepatan_aliran_tgl_satu" gorm:"type:text"`
	JenisAksesVaskulerTglSatu  string `json:"jenis_akses_vaskuler_tgl_satu" gorm:"type:text"`
	UkuranJarumFistulaTglSatu  string `json:"ukuran_jarum_fistula_tgl_satu" gorm:"type:text"`
	HeparinAwalTglSatu         string `json:"heparin_awal_tgl_satu" gorm:"type:text"`
	HeparinPemeliharaanTglSatu string `json:"heparin_pemeliharaan_tgl_satu" gorm:"type:text"`
	KDDokterTglSatu            int64  `json:"kd_dokter_tgl_satu" gorm:"type:int"`
	NamaDokterTglSatu          string `json:"nama_dokter_tgl_satu" gorm:"type:text"`

	// Tanggal 2
	BbKeringTglDua            string `json:"bb_kering_tgl_dua" gorm:"type:text"`
	FrekuensiHdTglDua         string `json:"frekuensi_hd_tgl_dua" gorm:"type:text"`
	LamaHdTglDua              string `json:"lama_hd_tgl_dua" gorm:"type:text"`
	DialiserLuasTglDua        string `json:"dialiser_luas_tgl_dua" gorm:"type:text"`
	DialisisFlowTglDua        string `json:"dialisis_flow_tgl_dua" gorm:"type:text"`
	KecepatanAliranTglDua     string `json:"kecepatan_aliran_tgl_dua" gorm:"type:text"`
	JenisAksesVaskulerTglDua  string `json:"jenis_akses_vaskuler_tgl_dua" gorm:"type:text"`
	UkuranJarumFistulaTglDua  string `json:"ukuran_jarum_fistula_tgl_dua" gorm:"type:text"`
	HeparinAwalTglDua         string `json:"heparin_awal_tgl_dua" gorm:"type:text"`
	HeparinPemeliharaanTglDua string `json:"heparin_pemeliharaan_tgl_dua" gorm:"type:text"`
	KDDokterTglDua            int64  `json:"kd_dokter_tgl_dua" gorm:"type:int"`
	NamaDokterTglDua          string `json:"nama_dokter_tgl_dua" gorm:"type:text"`

	// Tanggal 3
	BbKeringTglTiga            string `json:"bb_kering_tgl_tiga" gorm:"type:text"`
	FrekuensiHdTglTiga         string `json:"frekuensi_hd_tgl_tiga" gorm:"type:text"`
	LamaHdTglTiga              string `json:"lama_hd_tgl_tiga" gorm:"type:text"`
	DialiserLuasTglTiga        string `json:"dialiser_luas_tgl_tiga" gorm:"type:text"`
	DialisisFlowTglTiga        string `json:"dialisis_flow_tgl_tiga" gorm:"type:text"`
	KecepatanAliranTglTiga     string `json:"kecepatan_aliran_tgl_tiga" gorm:"type:text"`
	JenisAksesVaskulerTglTiga  string `json:"jenis_akses_vaskuler_tgl_tiga" gorm:"type:text"`
	UkuranJarumFistulaTglTiga  string `json:"ukuran_jarum_fistula_tgl_tiga" gorm:"type:text"`
	HeparinAwalTglTiga         string `json:"heparin_awal_tgl_tiga" gorm:"type:text"`
	HeparinPemeliharaanTglTiga string `json:"heparin_pemeliharaan_tgl_tiga" gorm:"type:text"`
	KDDokterTglTiga            int64  `json:"kd_dokter_tgl_tiga" gorm:"type:int"`
	NamaDokterTglTiga          string `json:"nama_dokter_tgl_tiga" gorm:"type:text"`

	// Tanggal 4
	BbKeringTglEmpat            string `json:"bb_kering_tgl_empat" gorm:"type:text"`
	FrekuensiHdTglEmpat         string `json:"frekuensi_hd_tgl_empat" gorm:"type:text"`
	LamaHdTglEmpat              string `json:"lama_hd_tgl_empat" gorm:"type:text"`
	DialiserLuasTglEmpat        string `json:"dialiser_luas_tgl_empat" gorm:"type:text"`
	DialisisFlowTglEmpat        string `json:"dialisis_flow_tgl_empat" gorm:"type:text"`
	KecepatanAliranTglEmpat     string `json:"kecepatan_aliran_tgl_empat" gorm:"type:text"`
	JenisAksesVaskulerTglEmpat  string `json:"jenis_akses_vaskuler_tgl_empat" gorm:"type:text"`
	UkuranJarumFistulaTglEmpat  string `json:"ukuran_jarum_fistula_tgl_empat" gorm:"type:text"`
	HeparinAwalTglEmpat         string `json:"heparin_awal_tgl_empat" gorm:"type:text"`
	HeparinPemeliharaanTglEmpat string `json:"heparin_pemeliharaan_tgl_empat" gorm:"type:text"`
	KDDokterTglEmpat            int64  `json:"kd_dokter_tgl_empat" gorm:"type:int"`
	NamaDokterTglEmpat          string `json:"nama_dokter_tgl_empat" gorm:"type:text"`

	// Tanggal 5
	BbKeringTglLima            string `json:"bb_kering_tgl_lima" gorm:"type:text"`
	FrekuensiHdTglLima         string `json:"frekuensi_hd_tgl_lima" gorm:"type:text"`
	LamaHdTglLima              string `json:"lama_hd_tgl_lima" gorm:"type:text"`
	DialiserLuasTglLima        string `json:"dialiser_luas_tgl_lima" gorm:"type:text"`
	DialisisFlowTglLima        string `json:"dialisis_flow_tgl_lima" gorm:"type:text"`
	KecepatanAliranTglLima     string `json:"kecepatan_aliran_tgl_lima" gorm:"type:text"`
	JenisAksesVaskulerTglLima  string `json:"jenis_akses_vaskuler_tgl_lima" gorm:"type:text"`
	UkuranJarumFistulaTglLima  string `json:"ukuran_jarum_fistula_tgl_lima" gorm:"type:text"`
	HeparinAwalTglLima         string `json:"heparin_awal_tgl_lima" gorm:"type:text"`
	HeparinPemeliharaanTglLima string `json:"heparin_pemeliharaan_tgl_lima" gorm:"type:text"`
	KDDokterTglLima            int64  `json:"kd_dokter_tgl_lima" gorm:"type:int"`
	NamaDokterTglLima          string `json:"nama_dokter_tgl_lima" gorm:"type:text"`

	// Tanggal 6
	BbKeringTglEnam            string `json:"bb_kering_tgl_enam" gorm:"type:text"`
	FrekuensiHdTglEnam         string `json:"frekuensi_hd_tgl_enam" gorm:"type:text"`
	LamaHdTglEnam              string `json:"lama_hd_tgl_enam" gorm:"type:text"`
	DialiserLuasTglEnam        string `json:"dialiser_luas_tgl_enam" gorm:"type:text"`
	DialisisFlowTglEnam        string `json:"dialisis_flow_tgl_enam" gorm:"type:text"`
	KecepatanAliranTglEnam     string `json:"kecepatan_aliran_tgl_enam" gorm:"type:text"`
	JenisAksesVaskulerTglEnam  string `json:"jenis_akses_vaskuler_tgl_enam" gorm:"type:text"`
	UkuranJarumFistulaTglEnam  string `json:"ukuran_jarum_fistula_tgl_enam" gorm:"type:text"`
	HeparinAwalTglEnam         string `json:"heparin_awal_tgl_enam" gorm:"type:text"`
	HeparinPemeliharaanTglEnam string `json:"heparin_pemeliharaan_tgl_enam" gorm:"type:text"`
	KDDokterTglEnam            int64  `json:"kd_dokter_tgl_enam" gorm:"type:int"`
	NamaDokterTglEnam          string `json:"nama_dokter_tgl_enam" gorm:"type:text"`
}
