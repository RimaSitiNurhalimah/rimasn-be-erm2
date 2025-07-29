package pengkajian_awal_rj_psikologi

import "time"

type PengkajianAwalAsesmenRJPsikologi struct {
	ID                         string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRM                       string    `json:"no_rm" gorm:"type:text"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                 string    `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir               string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"type:text"`
	TanggalPengkajian          string    `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian              string    `json:"jam_pengkajian" gorm:"type:text"`
	Oleh                       string    `json:"oleh" gorm:"type:text"`
	OlehLain                   string    `json:"oleh_lain" gorm:"type:text"`
	KdUnitLayanan              string    `json:"kd_unit_layanan" gorm:"type:text"`
	UnitLayanan                string    `json:"unit_layanan" gorm:"type:text"`
	CaraAnamnesa               string    `json:"cara_anamnesa" gorm:"type:text"`
	Keluhan                    string    `json:"keluhan" gorm:"type:text"`
	SkriningPsikologi          string    `json:"skrining_psikologi" gorm:"type:text"`
	RiwayatPenyakitDahulu      string    `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga    string    `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaanObat      string    `json:"riwayat_penggunaan_obat" gorm:"type:text"`
	ApakahTampakMembahayakan   string    `json:"apakah_tampak_membahayakan" gorm:"type:text"`
	Observasi                  string    `json:"observasi" gorm:"type:text"`
	HarapanPerubahan           string    `json:"harapan_perubahan" gorm:"type:text"`
	RencanaTindakan            string    `json:"rencana_tindakan" gorm:"type:text"`
	KebutuhanEdukasi           string    `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain       string    `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	TipePetugasMedisPengkajian string    `json:"tipe_petugas_medis_pengkajian" gorm:"type:text"`
	KdPetugasMedisPengkajian   int64     `json:"kd_petugas_medis_pengkajian" gorm:"type:bigint"`
	NamaPetugasMedisPengkajian string    `json:"nama_petugas_medis_pengkajian" gorm:"type:text"`
	Anamnesa                   string    `json:"anamnesa" gorm:"type:text"`
	Fisik                      string    `json:"fisik" gorm:"type:text"`
	Psikis                     string    `json:"psikis" gorm:"type:text"`
	FisikLain                  string    `json:"fisik_lain" gorm:"type:text"`
	PsikisLain                 string    `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang       string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis          string    `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                   string    `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya       string    `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan      string    `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut        string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain    string    `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen             string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                 string    `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen    string    `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen      int64     `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen    string    `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianAwalAsesmenRJPsikologiCreate struct {
	NoRM                       string    `json:"no_rm" gorm:"type:text"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                 string    `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir               string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"type:text"`
	TanggalPengkajian          string    `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian              string    `json:"jam_pengkajian" gorm:"type:text"`
	Oleh                       string    `json:"oleh" gorm:"type:text"`
	OlehLain                   string    `json:"oleh_lain" gorm:"type:text"`
	KdUnitLayanan              string    `json:"kd_unit_layanan" gorm:"type:text"`
	UnitLayanan                string    `json:"unit_layanan" gorm:"type:text"`
	CaraAnamnesa               string    `json:"cara_anamnesa" gorm:"type:text"`
	Keluhan                    string    `json:"keluhan" gorm:"type:text"`
	SkriningPsikologi          string    `json:"skrining_psikologi" gorm:"type:text"`
	RiwayatPenyakitDahulu      string    `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga    string    `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaanObat      string    `json:"riwayat_penggunaan_obat" gorm:"type:text"`
	ApakahTampakMembahayakan   string    `json:"apakah_tampak_membahayakan" gorm:"type:text"`
	Observasi                  string    `json:"observasi" gorm:"type:text"`
	HarapanPerubahan           string    `json:"harapan_perubahan" gorm:"type:text"`
	RencanaTindakan            string    `json:"rencana_tindakan" gorm:"type:text"`
	KebutuhanEdukasi           string    `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain       string    `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	TipePetugasMedisPengkajian string    `json:"tipe_petugas_medis_pengkajian" gorm:"type:text"`
	KdPetugasMedisPengkajian   int64     `json:"kd_petugas_medis_pengkajian" gorm:"type:bigint"`
	NamaPetugasMedisPengkajian string    `json:"nama_petugas_medis_pengkajian" gorm:"type:text"`
	Anamnesa                   string    `json:"anamnesa" gorm:"type:text"`
	Fisik                      string    `json:"fisik" gorm:"type:text"`
	Psikis                     string    `json:"psikis" gorm:"type:text"`
	FisikLain                  string    `json:"fisik_lain" gorm:"type:text"`
	PsikisLain                 string    `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang       string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis          string    `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                   string    `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya       string    `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan      string    `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut        string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain    string    `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen             string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                 string    `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen    string    `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen      int64     `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen    string    `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
}

type PengkajianAwalAsesmenRJPsikologiUpdate struct {
	ID                         string `json:"id" binding:"required"`
	NoRM                       string `json:"no_rm" gorm:"type:text"`
	NoRegistrasi               string `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                 string `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir               string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin               string `json:"jenis_kelamin" gorm:"type:text"`
	TanggalPengkajian          string `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian              string `json:"jam_pengkajian" gorm:"type:text"`
	Oleh                       string `json:"oleh" gorm:"type:text"`
	OlehLain                   string `json:"oleh_lain" gorm:"type:text"`
	KdUnitLayanan              string `json:"kd_unit_layanan" gorm:"type:text"`
	UnitLayanan                string `json:"unit_layanan" gorm:"type:text"`
	CaraAnamnesa               string `json:"cara_anamnesa" gorm:"type:text"`
	Keluhan                    string `json:"keluhan" gorm:"type:text"`
	SkriningPsikologi          string `json:"skrining_psikologi" gorm:"type:text"`
	RiwayatPenyakitDahulu      string `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga    string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaanObat      string `json:"riwayat_penggunaan_obat" gorm:"type:text"`
	ApakahTampakMembahayakan   string `json:"apakah_tampak_membahayakan" gorm:"type:text"`
	Observasi                  string `json:"observasi" gorm:"type:text"`
	HarapanPerubahan           string `json:"harapan_perubahan" gorm:"type:text"`
	RencanaTindakan            string `json:"rencana_tindakan" gorm:"type:text"`
	KebutuhanEdukasi           string `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain       string `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	TipePetugasMedisPengkajian string `json:"tipe_petugas_medis_pengkajian" gorm:"type:text"`
	KdPetugasMedisPengkajian   int64  `json:"kd_petugas_medis_pengkajian" gorm:"type:bigint"`
	NamaPetugasMedisPengkajian string `json:"nama_petugas_medis_pengkajian" gorm:"type:text"`
	Anamnesa                   string `json:"anamnesa" gorm:"type:text"`
	Fisik                      string `json:"fisik" gorm:"type:text"`
	Psikis                     string `json:"psikis" gorm:"type:text"`
	FisikLain                  string `json:"fisik_lain" gorm:"type:text"`
	PsikisLain                 string `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang       string `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis          string `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                   string `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya       string `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan      string `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut        string `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain    string `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen             string `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                 string `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen    string `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen      int64  `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen    string `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
}

/*
Contoh JSON untuk Create Pengkajian Awal Rawat Jalan Psikologi:

{
  "no_rm": "123456789",
  "no_registrasi": "REG001",
  "nama_pasien": "John Doe",
  "tanggal_lahir": "1990-01-01",
  "jenis_kelamin": "L",
  "tanggal_pengkajian": "2024-01-15",
  "jam_pengkajian": "08:30",
  "oleh": "Pasien",
  "oleh_lain": "",
  "kd_unit_layanan": "PSI",
  "unit_layanan": "Psikologi",
  "cara_anamnesa": "Autoanamnesa",
  "keluhan": "Sulit tidur, cemas berlebihan",
  "skrining_psikologi": "Depresi ringan",
  "riwayat_penyakit_dahulu": "Tidak ada",
  "riwayat_penyakit_keluarga": "Tidak ada",
  "riwayat_penggunaan_obat": "Tidak ada",
  "apakah_tampak_membahayakan": "Tidak",
  "observasi": "Pasien tampak cemas, sulit berkonsentrasi",
  "harapan_perubahan": "Mengurangi kecemasan dan dapat tidur dengan nyenyak",
  "rencana_tindakan": "Terapi kognitif behavioral",
  "kebutuhan_edukasi": "Teknik relaksasi",
  "kebutuhan_edukasi_lain": "",
  "tipe_petugas_medis_pengkajian": "Psikolog",
  "kd_petugas_medis_pengkajian": 1001,
  "nama_petugas_medis_pengkajian": "Dr. Jane Smith",
  "anamnesa": "Pasien mengeluh sulit tidur selama 2 bulan terakhir",
  "fisik": "Keadaan umum baik, kesadaran compos mentis",
  "psikis": "Mood depresif, afek datar",
  "fisik_lain": "Tidak ada kelainan fisik lainnya",
  "psikis_lain": "Tidak ada kelainan psikis lainnya",
  "pemeriksaan_penunjang": "Tidak diperlukan",
  "pemeriksaan_psikis": "MMPI, BDI",
  "diagnosa": "F32.1 - Depresi ringan",
  "pertemuan_selanjutnya": "1 minggu lagi",
  "rencana_terapi_tindakan": "Terapi kognitif behavioral",
  "rencana_tindak_lanjut": "Kontrol rutin",
  "rencana_tindak_lanjut_lain": "Konsultasi dengan psikiater jika diperlukan",
  "tanggal_asesmen": "2024-01-15",
  "jam_asesmen": "08:30",
  "tipe_petugas_medis_asesmen": "Psikolog",
  "kd_petugas_medis_asesmen": 1001,
  "nama_petugas_medis_asesmen": "Dr. Jane Smith"
}
*/
