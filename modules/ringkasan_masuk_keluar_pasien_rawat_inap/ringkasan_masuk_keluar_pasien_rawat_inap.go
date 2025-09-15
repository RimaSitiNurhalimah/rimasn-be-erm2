package ringkasanmasukkeluarpasienrawatinap

import "time"

type RingkasanMasukKeluarPasienRawatInap struct {
	ID                     string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama                   string    `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NoRM                   string    `json:"no_rm" gorm:"type:varchar(50)"`
	TanggalLahir           string    `json:"tanggal_lahir" gorm:"type:date"`
	JenisKelamin           string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Alamat                 string    `json:"alamat" gorm:"type:text"`
	TeleponRumah           string    `json:"telepon_rumah" gorm:"type:varchar(50)"`
	TeleponSeluler         string    `json:"telepon_seluler" gorm:"type:varchar(50)"`
	NoIdentitas            string    `json:"no_identitas" gorm:"type:varchar(50)"`
	Agama                  string    `json:"agama" gorm:"type:varchar(30)"`
	SukuBangsa             string    `json:"suku_bangsa" gorm:"type:varchar(50)"`
	Kewarganegaraan        string    `json:"kewarganegaraan" gorm:"type:varchar(50)"`
	StatusPerkawinan       string    `json:"status_perkawinan" gorm:"type:varchar(30)"`
	StatusPasien           string    `json:"status_pasien" gorm:"type:varchar(30)"`
	Pekerjaan              string    `json:"pekerjaan" gorm:"type:varchar(100)"`
	Pendidikan             string    `json:"pendidikan" gorm:"type:varchar(50)"`
	TanggalMasuk           string    `json:"tanggal_masuk" gorm:"type:date"`
	JamMasuk               string    `json:"jam_masuk" gorm:"type:varchar(10)"`
	Ruangan                string    `json:"ruangan" gorm:"type:varchar(50)"`
	KelasPerawatan         string    `json:"kelas_perawatan" gorm:"type:varchar(50)"`
	NamaKeluargaTerdekat   string    `json:"nama_keluarga_terdekat" gorm:"type:varchar(100)"`
	HubunganKeluarga       string    `json:"hubungan_keluarga" gorm:"type:varchar(50)"`
	AlamatKeluarga         string    `json:"alamat_keluarga" gorm:"type:text"`
	TeleponRumahKeluarga   string    `json:"telepon_rumah_keluarga" gorm:"type:varchar(50)"`
	TeleponSelulerKeluarga string    `json:"telepon_seluler_keluarga" gorm:"type:varchar(50)"`
	PerhatianKhusus        string    `json:"perhatian_khusus" gorm:"type:text"`
	AlergiObat             string    `json:"alergi_obat" gorm:"type:text"`
	DiagnosaMasuk          string    `json:"diagnosa_masuk" gorm:"type:text"`
	KodeDiagnosaMasuk      string    `json:"kode_diagnosa_masuk" gorm:"type:varchar(50)"`
	DiagnosaKeluar         string    `json:"diagnosa_keluar" gorm:"type:text"`
	KodeDiagnosaKeluar     string    `json:"kode_diagnosa_keluar" gorm:"type:varchar(50)"`
	DokterYangMerawat      string    `json:"dokter_yang_merawat" gorm:"type:varchar(100)"`
	KdDokter               int       `json:"kd_dokter" gorm:"type:int"`
	LamaDirawat            string    `json:"lama_dirawat" gorm:"type:varchar(20)"`
	NamaOperasi            string    `json:"nama_operasi" gorm:"type:varchar(100)"`
	GolonganOperasi        string    `json:"golongan_operasi" gorm:"type:varchar(50)"`
	JenisAnestesi          string    `json:"jenis_anestesi" gorm:"type:varchar(50)"`
	InfeksiNosokomial      string    `json:"infeksi_nosokomial" gorm:"type:varchar(10)"`
	PenyebabInfeksi        string    `json:"penyebab_infeksi" gorm:"type:text"`
	PengobatanRadioterapi  string    `json:"pengobatan_radioterapi" gorm:"type:varchar(100)"`
	KeadaanKeluar          string    `json:"keadaan_keluar" gorm:"type:varchar(50)"`
	CaraKeluar             string    `json:"cara_keluar" gorm:"type:varchar(50)"`
	TanggalPulang          string    `json:"tanggal_pulang" gorm:"type:date"`
	JamPulang              string    `json:"jam_pulang" gorm:"type:varchar(10)"`
	NamaPerusahaan         string    `json:"nama_perusahaan" gorm:"type:varchar(100)"`
	AlamatPenanggung       string    `json:"alamat_penanggung" gorm:"type:text"`
	TeleponPenanggung      string    `json:"telepon_penanggung" gorm:"type:varchar(50)"`
	NomorAsuransi          string    `json:"nomor_asuransi" gorm:"type:varchar(50)"`
	SuratJaminan           string    `json:"surat_jaminan" gorm:"type:varchar(10)"`
	YangDihubungi          string    `json:"yang_dihubungi" gorm:"type:varchar(100)"`
	Keterangan             string    `json:"keterangan" gorm:"type:text"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis         int       `json:"kd_petugas_medis" gorm:"type:int"`
	TanggalFormDibuat      string    `json:"tanggal_form_dibuat" gorm:"type:date"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type RingkasanMasukKeluarPasienRawatInapCreate struct {
	Nama                   string    `json:"nama"`
	NoRegistrasi           string    `json:"no_registrasi"`
	NoRM                   string    `json:"no_rm"`
	TanggalLahir           string    `json:"tanggal_lahir"`
	JenisKelamin           string    `json:"jenis_kelamin"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin"`
	Alamat                 string    `json:"alamat"`
	TeleponRumah           string    `json:"telepon_rumah"`
	TeleponSeluler         string    `json:"telepon_seluler"`
	NoIdentitas            string    `json:"no_identitas"`
	Agama                  string    `json:"agama"`
	SukuBangsa             string    `json:"suku_bangsa"`
	Kewarganegaraan        string    `json:"kewarganegaraan"`
	StatusPerkawinan       string    `json:"status_perkawinan"`
	StatusPasien           string    `json:"status_pasien"`
	Pekerjaan              string    `json:"pekerjaan"`
	Pendidikan             string    `json:"pendidikan"`
	TanggalMasuk           string    `json:"tanggal_masuk"`
	JamMasuk               string    `json:"jam_masuk"`
	Ruangan                string    `json:"ruangan"`
	KelasPerawatan         string    `json:"kelas_perawatan"`
	NamaKeluargaTerdekat   string    `json:"nama_keluarga_terdekat"`
	HubunganKeluarga       string    `json:"hubungan_keluarga"`
	AlamatKeluarga         string    `json:"alamat_keluarga"`
	TeleponRumahKeluarga   string    `json:"telepon_rumah_keluarga"`
	TeleponSelulerKeluarga string    `json:"telepon_seluler_keluarga"`
	PerhatianKhusus        string    `json:"perhatian_khusus"`
	AlergiObat             string    `json:"alergi_obat"`
	DiagnosaMasuk          string    `json:"diagnosa_masuk"`
	KodeDiagnosaMasuk      string    `json:"kode_diagnosa_masuk"`
	DiagnosaKeluar         string    `json:"diagnosa_keluar"`
	KodeDiagnosaKeluar     string    `json:"kode_diagnosa_keluar"`
	DokterYangMerawat      string    `json:"dokter_yang_merawat"`
	KdDokter               int       `json:"kd_dokter"`
	LamaDirawat            string    `json:"lama_dirawat"`
	NamaOperasi            string    `json:"nama_operasi"`
	GolonganOperasi        string    `json:"golongan_operasi"`
	JenisAnestesi          string    `json:"jenis_anestesi"`
	InfeksiNosokomial      string    `json:"infeksi_nosokomial"`
	PenyebabInfeksi        string    `json:"penyebab_infeksi"`
	PengobatanRadioterapi  string    `json:"pengobatan_radioterapi"`
	KeadaanKeluar          string    `json:"keadaan_keluar"`
	CaraKeluar             string    `json:"cara_keluar"`
	TanggalPulang          string    `json:"tanggal_pulang"`
	JamPulang              string    `json:"jam_pulang"`
	NamaPerusahaan         string    `json:"nama_perusahaan"`
	AlamatPenanggung       string    `json:"alamat_penanggung"`
	TeleponPenanggung      string    `json:"telepon_penanggung"`
	NomorAsuransi          string    `json:"nomor_asuransi"`
	SuratJaminan           string    `json:"surat_jaminan"`
	YangDihubungi          string    `json:"yang_dihubungi"`
	Keterangan             string    `json:"keterangan"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis"`
	KdPetugasMedis         int       `json:"kd_petugas_medis"`
	TanggalFormDibuat      string    `json:"tanggal_form_dibuat"`
}

type RingkasanMasukKeluarPasienRawatInapUpdate struct {
	ID                     string    `json:"id"`
	Nama                   string    `json:"nama"`
	NoRegistrasi           string    `json:"no_registrasi"`
	NoRM                   string    `json:"no_rm"`
	TanggalLahir           string    `json:"tanggal_lahir"`
	JenisKelamin           string    `json:"jenis_kelamin"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin"`
	Alamat                 string    `json:"alamat"`
	TeleponRumah           string    `json:"telepon_rumah"`
	TeleponSeluler         string    `json:"telepon_seluler"`
	NoIdentitas            string    `json:"no_identitas"`
	Agama                  string    `json:"agama"`
	SukuBangsa             string    `json:"suku_bangsa"`
	Kewarganegaraan        string    `json:"kewarganegaraan"`
	StatusPerkawinan       string    `json:"status_perkawinan"`
	StatusPasien           string    `json:"status_pasien"`
	Pekerjaan              string    `json:"pekerjaan"`
	Pendidikan             string    `json:"pendidikan"`
	TanggalMasuk           string    `json:"tanggal_masuk"`
	JamMasuk               string    `json:"jam_masuk"`
	Ruangan                string    `json:"ruangan"`
	KelasPerawatan         string    `json:"kelas_perawatan"`
	NamaKeluargaTerdekat   string    `json:"nama_keluarga_terdekat"`
	HubunganKeluarga       string    `json:"hubungan_keluarga"`
	AlamatKeluarga         string    `json:"alamat_keluarga"`
	TeleponRumahKeluarga   string    `json:"telepon_rumah_keluarga"`
	TeleponSelulerKeluarga string    `json:"telepon_seluler_keluarga"`
	PerhatianKhusus        string    `json:"perhatian_khusus"`
	AlergiObat             string    `json:"alergi_obat"`
	DiagnosaMasuk          string    `json:"diagnosa_masuk"`
	KodeDiagnosaMasuk      string    `json:"kode_diagnosa_masuk"`
	DiagnosaKeluar         string    `json:"diagnosa_keluar"`
	KodeDiagnosaKeluar     string    `json:"kode_diagnosa_keluar"`
	DokterYangMerawat      string    `json:"dokter_yang_merawat"`
	KdDokter               int       `json:"kd_dokter"`
	LamaDirawat            string    `json:"lama_dirawat"`
	NamaOperasi            string    `json:"nama_operasi"`
	GolonganOperasi        string    `json:"golongan_operasi"`
	JenisAnestesi          string    `json:"jenis_anestesi"`
	InfeksiNosokomial      string    `json:"infeksi_nosokomial"`
	PenyebabInfeksi        string    `json:"penyebab_infeksi"`
	PengobatanRadioterapi  string    `json:"pengobatan_radioterapi"`
	KeadaanKeluar          string    `json:"keadaan_keluar"`
	CaraKeluar             string    `json:"cara_keluar"`
	TanggalPulang          string    `json:"tanggal_pulang"`
	JamPulang              string    `json:"jam_pulang"`
	NamaPerusahaan         string    `json:"nama_perusahaan"`
	AlamatPenanggung       string    `json:"alamat_penanggung"`
	TeleponPenanggung      string    `json:"telepon_penanggung"`
	NomorAsuransi          string    `json:"nomor_asuransi"`
	SuratJaminan           string    `json:"surat_jaminan"`
	YangDihubungi          string    `json:"yang_dihubungi"`
	Keterangan             string    `json:"keterangan"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis"`
	KdPetugasMedis         int       `json:"kd_petugas_medis"`
	TanggalFormDibuat      string    `json:"tanggal_form_dibuat"`
}
