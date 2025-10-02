package resumemedisrawatinap

import "time"

type ResumeMedisRawatInap struct {
	ID              string `json:"id"`
	NoRm            string `json:"no_rm"`
	CaraBayar       string `json:"cara_bayar"`
	NoTelepon       string `json:"no_telepon"`
	NoRegistrasi    string `json:"no_registrasi"`
	Nama            string `json:"nama"`
	TanggalLahir    string `json:"tanggal_lahir"`
	JenisKelamin    string `json:"jenis_kelamin"`
	NoIdentitas     string `json:"no_identitas"`
	Alamat          string `json:"alamat"`
	RuangPerawatan  string `json:"ruang_perawatan"`
	JumlahHariRawat string `json:"jumlah_hari_rawat"`
	NoSEP           string `json:"no_sep"`
	NoKartu         string `json:"no_kartu"`
	IndikasiMrs     string `json:"indikasi_mrs"`

	// Tanggal-tanggal penting
	TanggalMRS        string `json:"tanggal_mrs"` // Masuk Rumah Sakit
	TanggalKRS        string `json:"tanggal_krs"` // Keluar Rumah Sakit
	TanggalDijaminSEP string `json:"tanggal_dijamin_sep"`

	// Anamnesa
	KeluhanUtama              string `json:"keluhan_utama"`
	LamaKeluhan               string `json:"lama_keluhan"`
	RiwayatPenyakitSekarang   string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitPenyobatan string `json:"riwayat_penyakit_penyobatan"`

	// Pemeriksaan Penting
	Fisik                    string `json:"fisik"`
	Laboratorium             string `json:"laboratorium"`
	PatologiAnatomi          string `json:"patologi_anatomi"`
	Mikrobiologi             string `json:"mikrobiologi"`
	Radiologi                string `json:"radiologi"`
	PemeriksaanPenunjangLain string `json:"pemeriksaan_penunjang_lain"`

	// Diagnosa
	DiagnosisUtama       string `json:"diagnosa_utama"`
	DiagnosisSekunder    string `json:"diagnosa_sekunder"`
	DiagnosaKomplikasi   string `json:"diagnosa_komplikasi"`
	DiagnosaKoMorbiditas string `json:"diagnosa_ko_morbiditas"`
	DiagnosisPA          string `json:"diagnosis_pa"`

	MasalahUtamaYgDiHadapi string `json:"masalah_utama_yg_di_hadapi"`
	Konsultasi             string `json:"konsultasi"`

	// Terapi
	TerapiMedisOperatif    string `json:"terapi_medis_operatif"`
	TerapiMedisNonOperatif string `json:"terapi_medis_non_operatif"`

	NoResep    string `json:"no_resep"`
	NamaObat   string `json:"nama_obat"`
	Frekuensi  string `json:"frekuensi"`
	Dosis      string `json:"dosis"`
	CaraMinum  string `json:"cara_minum"`
	WaktuMinum string `json:"waktu_minum"`
	Jumlah     string `json:"jumlah"`

	// obat racikan
	NomorResepRacikan string `json:"nomor_resep_racikan"`
	NamaRacikan       string `json:"nama_racikan"`
	FrekuensiRacikan  string `json:"frekuensi_racikan"`
	CaraMinumRacikan  string `json:"cara_minum_racikan"`
	SatuanRacikan     string `json:"satuan_racikan"`
	TotalHariRacikan  string `json:"total_hari_racikan"`
	KomposisiRacikan  string `json:"komposisi_racikan"`
	CatatanRacikan    string `json:"catatan_racikan"`
	JumlahRacikan     string `json:"jumlah_racikan"`

	// efek residual
	EfekResidual string `json:"efek_residual"`

	KeadaanWaktuKrsKet string `json:"keadaan_waktu_krs_ket"`
	SebabMeninggal     string `json:"sebab_meninggal"`
	WaktuMeninggal     string `json:"waktu_meninggal"`

	// Rumah Sakit
	RumahSakit string `json:"rumah_sakit"`
	Tanggal    string `json:"tanggal"`
	Poli       string `json:"poli"`
	LainLain   string `json:"lain_lain"`

	KDPetugasMenyerahkan string `json:"kd_petugas_menyerahkan"`
	PetugasMenyerahkan   string `json:"petugas_menyerahkan"`
	TanggalMenyerahkan   string `json:"tanggal_menyerahkan"`
	nik                  string `json:"nik"`
	KeluhanLain          string `json:"keluhan_lain"`
	nip                  string `json:"nip"`
	StatusVerifikator    *bool  `json:"status_verifikator"`
	CentangObat          string `json:"centang_obat"`
	CentangObatDua       string `json:"centang_obat_dua"`
	HemodialisaPenunjang string `json:"hemodialisa_penunjang"`
	ISHemodialisa        *bool  `json:"is_hemodialisa"`
	KdDokter             int64  `json:"kd_dokter"`
	NamaDokter           string `json:"nama_dokter"`
	Cppt                 string `json:"cppt"`

	CreatedAt time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"_" gorm:"autoUpdateTime"`
}

type ResumeMedisRawatInapCreate struct {
	NoRm                      string `json:"no_rm"`
	CaraBayar                 string `json:"cara_bayar"`
	NoTelepon                 string `json:"no_telepon"`
	NoRegistrasi              string `json:"no_registrasi"`
	Nama                      string `json:"nama"`
	TanggalLahir              string `json:"tanggal_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	NoIdentitas               string `json:"no_identitas"`
	Alamat                    string `json:"alamat"`
	RuangPerawatan            string `json:"ruang_perawatan"`
	JumlahHariRawat           string `json:"jumlah_hari_rawat"`
	NoSEP                     string `json:"no_sep"`
	NoKartu                   string `json:"no_kartu"`
	IndikasiMrs               string `json:"indikasi_mrs"`
	TanggalMRS                string `json:"tanggal_mrs"`
	TanggalKRS                string `json:"tanggal_krs"`
	TanggalDijaminSEP         string `json:"tanggal_dijamin_sep"`
	KeluhanUtama              string `json:"keluhan_utama"`
	LamaKeluhan               string `json:"lama_keluhan"`
	RiwayatPenyakitSekarang   string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitPenyobatan string `json:"riwayat_penyakit_penyobatan"`
	Fisik                     string `json:"fisik"`
	Laboratorium              string `json:"laboratorium"`
	PatologiAnatomi           string `json:"patologi_anatomi"`
	Mikrobiologi              string `json:"mikrobiologi"`
	Radiologi                 string `json:"radiologi"`
	PemeriksaanPenunjangLain  string `json:"pemeriksaan_penunjang_lain"`
	DiagnosisUtama            string `json:"diagnosa_utama"`
	DiagnosisSekunder         string `json:"diagnosa_sekunder"`
	DiagnosaKomplikasi        string `json:"diagnosa_komplikasi"`
	DiagnosaKoMorbiditas      string `json:"diagnosa_ko_morbiditas"`
	DiagnosisPA               string `json:"diagnosis_pa"`
	MasalahUtamaYgDiHadapi    string `json:"masalah_utama_yg_di_hadapi"`
	Konsultasi                string `json:"konsultasi"`
	TerapiMedisOperatif       string `json:"terapi_medis_operatif"`
	TerapiMedisNonOperatif    string `json:"terapi_medis_non_operatif"`
	NoResep                   string `json:"no_resep"`
	NamaObat                  string `json:"nama_obat"`
	Frekuensi                 string `json:"frekuensi"`
	Dosis                     string `json:"dosis"`
	CaraMinum                 string `json:"cara_minum"`
	WaktuMinum                string `json:"waktu_minum"`
	Jumlah                    string `json:"jumlah"`
	EfekResidual              string `json:"efek_residual"`
	KeadaanWaktuKrsKet        string `json:"keadaan_waktu_krs_ket"`
	SebabMeninggal            string `json:"sebab_meninggal"`
	WaktuMeninggal            string `json:"waktu_meninggal"`
	RumahSakit                string `json:"rumah_sakit"`
	Tanggal                   string `json:"tanggal"`
	Poli                      string `json:"poli"`
	LainLain                  string `json:"lain_lain"`
	KDPetugasMenyerahkan      string `json:"kd_petugas_menyerahkan"`
	PetugasMenyerahkan        string `json:"petugas_menyerahkan"`
	TanggalMenyerahkan        string `json:"tanggal_menyerahkan"`
	nik                       string `json:"nik"`
	nip                       string `json:"nip"`
	StatusVerifikator         *bool  `json:"status_verifikator"`
	CentangObat               string `json:"centang_obat"`
	CentangObatDua            string `json:"centang_obat_dua"`
	KeluhanLain               string `json:"keluhan_lain"`

	NomorResepRacikan    string `json:"nomor_resep_racikan"`
	NamaRacikan          string `json:"nama_racikan"`
	FrekuensiRacikan     string `json:"frekuensi_racikan"`
	CaraMinumRacikan     string `json:"cara_minum_racikan"`
	SatuanRacikan        string `json:"satuan_racikan"`
	TotalHariRacikan     string `json:"total_hari_racikan"`
	KomposisiRacikan     string `json:"komposisi_racikan"`
	CatatanRacikan       string `json:"catatan_racikan"`
	JumlahRacikan        string `json:"jumlah_racikan"`
	HemodialisaPenunjang string `json:"hemodialisa_penunjang"`
	ISHemodialisa        *bool  `json:"is_hemodialisa"`
	KdDokter             int64  `json:"kd_dokter"`
	NamaDokter           string `json:"nama_dokter"`
	Cppt                 string `json:"cppt"`
}

type ResumeMedisRawatInapUpdate struct {
	ID                        string `json:"id"`
	NoRm                      string `json:"no_rm"`
	NoTelepon                 string `json:"no_telepon"`
	NoRegistrasi              string `json:"no_registrasi"`
	Nama                      string `json:"nama"`
	TanggalLahir              string `json:"tanggal_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	NoIdentitas               string `json:"no_identitas"`
	Alamat                    string `json:"alamat"`
	RuangPerawatan            string `json:"ruang_perawatan"`
	JumlahHariRawat           string `json:"jumlah_hari_rawat"`
	NoSEP                     string `json:"no_sep"`
	NoKartu                   string `json:"no_kartu"`
	IndikasiMrs               string `json:"indikasi_mrs"`
	TanggalMRS                string `json:"tanggal_mrs"`
	TanggalKRS                string `json:"tanggal_krs"`
	TanggalDijaminSEP         string `json:"tanggal_dijamin_sep"`
	KeluhanUtama              string `json:"keluhan_utama"`
	LamaKeluhan               string `json:"lama_keluhan"`
	RiwayatPenyakitSekarang   string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitPenyobatan string `json:"riwayat_penyakit_penyobatan"`
	Fisik                     string `json:"fisik"`
	Laboratorium              string `json:"laboratorium"`
	PatologiAnatomi           string `json:"patologi_anatomi"`
	Mikrobiologi              string `json:"mikrobiologi"`
	Radiologi                 string `json:"radiologi"`
	PemeriksaanPenunjangLain  string `json:"pemeriksaan_penunjang_lain"`
	DiagnosisUtama            string `json:"diagnosa_utama"`
	DiagnosisSekunder         string `json:"diagnosa_sekunder"`
	DiagnosaKomplikasi        string `json:"diagnosa_komplikasi"`
	DiagnosaKoMorbiditas      string `json:"diagnosa_ko_morbiditas"`
	DiagnosisPA               string `json:"diagnosis_pa"`
	MasalahUtamaYgDiHadapi    string `json:"masalah_utama_yg_di_hadapi"`
	Konsultasi                string `json:"konsultasi"`
	TerapiMedisOperatif       string `json:"terapi_medis_operatif"`
	TerapiMedisNonOperatif    string `json:"terapi_medis_non_operatif"`
	NoResep                   string `json:"no_resep"`
	NamaObat                  string `json:"nama_obat"`
	Frekuensi                 string `json:"frekuensi"`
	Dosis                     string `json:"dosis"`
	CaraMinum                 string `json:"cara_minum"`
	WaktuMinum                string `json:"waktu_minum"`
	Jumlah                    string `json:"jumlah"`
	EfekResidual              string `json:"efek_residual"`
	KeadaanWaktuKrsKet        string `json:"keadaan_waktu_krs_ket"`
	SebabMeninggal            string `json:"sebab_meninggal"`
	WaktuMeninggal            string `json:"waktu_meninggal"`
	RumahSakit                string `json:"rumah_sakit"`
	Tanggal                   string `json:"tanggal"`
	Poli                      string `json:"poli"`
	LainLain                  string `json:"lain_lain"`
	KDPetugasMenyerahkan      string `json:"kd_petugas_menyerahkan"`
	PetugasMenyerahkan        string `json:"petugas_menyerahkan"`
	TanggalMenyerahkan        string `json:"tanggal_menyerahkan"`
	nik                       string `json:"nik"`
	nip                       string `json:"nip"`
	StatusVerifikator         *bool  `json:"status_verifikator"`
	CentangObat               string `json:"centang_obat"`
	CentangObatDua            string `json:"centang_obat_dua"`
	KeluhanLain               string `json:"keluhan_lain"`

	NomorResepRacikan    string `json:"nomor_resep_racikan"`
	NamaRacikan          string `json:"nama_racikan"`
	FrekuensiRacikan     string `json:"frekuensi_racikan"`
	CaraMinumRacikan     string `json:"cara_minum_racikan"`
	SatuanRacikan        string `json:"satuan_racikan"`
	TotalHariRacikan     string `json:"total_hari_racikan"`
	KomposisiRacikan     string `json:"komposisi_racikan"`
	CatatanRacikan       string `json:"catatan_racikan"`
	JumlahRacikan        string `json:"jumlah_racikan"`
	HemodialisaPenunjang string `json:"hemodialisa_penunjang"`
	CaraBayar            string `json:"cara_bayar"`
	ISHemodialisa        *bool  `json:"is_hemodialisa"`
	KdDokter             int64  `json:"kd_dokter"`
	NamaDokter           string `json:"nama_dokter"`
	Cppt                 string `json:"cppt"`
}

type UpdateStatusVerifikatorRequest struct {
	KdInstalasi            int64  `json:"kd_instalasi" binding:"required"`
	KdPetugasVerifikator   int64  `json:"kd_petugas_verifikator" binding:"required"`
	NamaPetugasVerifikator string `json:"nama_petugas_verifikator" binding:"required"`
	TipePetugasVerifikator string `json:"tipe_petugas_verifikator" binding:"required"`
}

type PatientVerifikatorResponse struct {
	NoRegistrasi            string `json:"no_registrasi"`
	KdInstalasi             string `json:"kd_instalasi"`
	StatusVerifikator       bool   `json:"status_verifikator"`
	KdPetugasVerifikator    string `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator  string `json:"nama_petugas_verifikator"`
	TipePetugasVerifikator  string `json:"tipe_petugas_verifikator"`
	WaktuMulaiVerifikator   string `json:"waktu_mulai_verifikator"`
	WaktuSelesaiVerifikator string `json:"waktu_selesai_verifikator"`
	ResumeOpen              bool   `json:"resume_open"`
}
type ResumeMedisRawatInapResponse struct {
	ResumeMedisRawatInap
	ResumeOpen bool `json:"resume_open"`
}
