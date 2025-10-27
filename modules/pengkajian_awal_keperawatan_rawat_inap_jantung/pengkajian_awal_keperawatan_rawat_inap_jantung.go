package PengkajianAwalKeperawatanRawatInapJantung

import (
	"time"
)

type PengkajianAwalKeperawatanRawatInapJantung struct {
	ID                             string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                           string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                           string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis               string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis               string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                   string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                 int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                       string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                   string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                 int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Tanggal                        string    `json:"tanggal" gorm:"type:varchar(255)"`
	Agama                          string    `json:"agama" gorm:"type:varchar(255)"`
	JamDatang                      string    `json:"jam_datang" gorm:"type:varchar(225)"`
	JamPengkajian                  string    `json:"jam_pengkajian" gorm:"type:varchar(225)"`
	GolDarah                       string    `json:"gol_darah" gorm:"type:varchar(225)"`
	Pendidikan                     string    `json:"pendidikan" gorm:"type:varchar(225)"`
	SumberData                     string    `json:"sumber_data" gorm:"type:varchar(225)"`
	SumberDataLainnya              string    `json:"sumber_data_lainnya" gorm:"type:text"`
	Rujukan                        string    `json:"rujukan" gorm:"type:varchar(225)"`
	RS                             string    `json:"rs" gorm:"type:text"`
	DiagnosisRujukan               string    `json:"diagnosis_rujukan" gorm:"type:text"`
	KeluhanUtama                   string    `json:"keluhan_utama" gorm:"type:varchar(225)"`
	RiwayatPenyakitSekarang        string    `json:"riwayat_penyakit_sekarang" gorm:"type:varchar(225)"`
	RiwayatPenyakitLalu            string    `json:"riwayat_penyakit_lalu" gorm:"type:varchar(225)"`
	Penyakit                       string    `json:"penyakit" gorm:"type:text"`
	PernahDirawat                  string    `json:"pernah_dirawat" gorm:"type:varchar(225)"`
	Diagnosis                      string    `json:"diagnosis" gorm:"type:text"`
	Kapan                          string    `json:"kapan" gorm:"type:text"`
	PernahDiOperasi                string    `json:"pernah_di_operasi" gorm:"type:varchar(225)"`
	JenisOperasi                   string    `json:"jenis_operasi" gorm:"type:text"`
	MasihDalamPengobatan           string    `json:"masih_dalam_pengobatan" gorm:"type:varchar(225)"`
	Obat                           string    `json:"obat" gorm:"type:text"`
	RiwayatPenyakitKeluarga        string    `json:"riwayat_penyakit_keluarga" gorm:"type:varchar(225)"`
	RiwayatPenyakitKeluargaLainnya string    `json:"riwayat_penyakit_keluarga_lainnya" gorm:"type:text"`
	KetergantunganTerhadap          string    `json:"ketergantungan_terhadap" gorm:"type:varchar(225)"`
	KetergantunganTerhadapLainnya   string    `json:"ketergantungan_terhadap_lainnya" gorm:"type:text"`
	RiwayatPekerjaan               string    `json:"riwayat_pekerjaan" gorm:"type:varchar(225)"`
	RiwayatPekerjaanSebutkan       string    `json:"riwayat_pekerjaan_sebutkan" gorm:"type:text"`
	RiwayatAlergi                  string    `json:"riwayat_alergi" gorm:"type:varchar(225)"`
	Makanan                        string    `json:"makanan" gorm:"type:text"`
	RiwayatAlergiLainnya           string    `json:"riwayat_alergi_lainnya" gorm:"type:text"`
	Reaksi                         string    `json:"reaksi" gorm:"type:text"`
	TD                             string    `json:"td" gorm:"type:text"`
	Nadi                           string    `json:"nadi" gorm:"type:text"`
	P                              string    `json:"p" gorm:"type:text"`
	Suhu                           string    `json:"suhu" gorm:"type:text"`
	Keluhan                        string    `json:"keluhan" gorm:"type:varchar(225)"`
	KeluhanSebutkan                string    `json:"keluhan_sebutkan" gorm:"type:text"`
	PembatasanMakanan              string    `json:"pembatasan_makanan" gorm:"type:varchar(225)"`
	PembatasanMakananSebutkan      string    `json:"pembatasan_makanan_sebutkan" gorm:"type:text"`
	GigiPalsu                      string    `json:"gigi_palsu" gorm:"type:varchar(225)"`
	Mual                           string    `json:"mual" gorm:"type:varchar(225)"`
	BB                             string    `json:"bb" gorm:"type:text"`
	TB                             string    `json:"tb" gorm:"type:text"`
	Pendengaran                    string    `json:"pendengaran" gorm:"type:varchar(225)"`
	PendengaranSebutkan            string    `json:"pendengaran_sebutkan" gorm:"type:text"`
	Penglihatan                    string    `json:"penglihatan" gorm:"type:varchar(225)"`
	PenglihatanSebutkan            string    `json:"penglihatan_sebutkan" gorm:"type:text"`
	Defekasi                       string    `json:"defekasi" gorm:"type:varchar(225)"`
	DefekasiSebutkan               string    `json:"defekasi_sebutkan" gorm:"type:text"`
	Miksi                          string    `json:"miksi" gorm:"type:varchar(225)"`
	MiksiSebutkan                  string    `json:"miksi_sebutkan" gorm:"type:text"`
	KeadaanKulit                   string    `json:"keadaan_kulit" gorm:"type:varchar(225)"`
	KeadaanKulitSebutkan           string    `json:"keadaan_kulit_sebutkan" gorm:"type:text"`
	SkorNorton                     string    `json:"skor_norton" gorm:"type:text"`
	RisikoDekubitus                string    `json:"risiko_dekubitus" gorm:"type:varchar(225)"`
	LokasiLuka                     string    `json:"lokasi_luka" gorm:"type:varchar(225)"`
	PemeriksaanFisik                string    `json:"pemeriksaan_fisik" gorm:"type:varchar(225)"`
	TerlampirFormPemeriksaan       string    `json:"terlampir_form_pemeriksaan" gorm:"type:varchar(225)"`
	StatusPsikologi                string    `json:"status_psikologi" gorm:"type:varchar(225)"`
	StatusPsikologiLainnya         string    `json:"status_psikologi_lainnya" gorm:"type:text"`
	HubunganPasien                 string    `json:"hubungan_pasien" gorm:"type:varchar(225)"`
	TempatTinggal                  string    `json:"tempat_tinggal" gorm:"type:varchar(225)"`
	TempatTinggalLainnya           string    `json:"tempat_tinggal_lainnya" gorm:"type:text"`
	KerabatDekat                   string    `json:"kerabat_dekat" gorm:"type:varchar(225)"`
	Hubungan                       string    `json:"hubungan" gorm:"type:text"`
	Telepon                        string    `json:"telepon" gorm:"type:text"`
	KegiatanKeagamaan              string    `json:"kegiatan_keagamaan" gorm:"type:text"`
	KegiatanSpiritual              string    `json:"kegiatan_spiritual" gorm:"type:text"`
	TerdapatHambatan               string    `json:"terdapat_hambatan" gorm:"type:varchar(225)"`
	TerdapatHambatanLainnya        string    `json:"terdapat_hambatan_lainnya" gorm:"type:text"`
	DibutuhkanPenerjemah           string    `json:"dibutuhkan_penerjemah" gorm:"type:varchar(225)"`
	DibutuhkanPenerjemahSebutkan   string    `json:"dibutuhkan_penerjemah_sebutkan" gorm:"type:text"`
	KebutuhanEdukasi               string    `json:"kebutuhan_edukasi" gorm:"type:varchar(225)"`
	TindakanKeperawatan            string    `json:"tindakan_keperawatan" gorm:"type:text"`
	LainLain                       string    `json:"lain_lain" gorm:"type:text"`
	BersediaDikunjungi             string    `json:"bersedia_dikunjungi" gorm:"type:varchar(225)"`
	RisikoCedera                   string    `json:"risiko_cedera" gorm:"type:varchar(225)"`
	AktivitasMobilisasi            string    `json:"aktivitas_mobilisasi" gorm:"type:varchar(225)"`
	AktivitasMobilisasiSebutkan    string    `json:"aktivitas_mobilisasi_sebutkan" gorm:"type:text"`
	AlatBantuJalan                 string    `json:"alat_bantu_jalan" gorm:"type:text"`
	Nyeri                          string    `json:"nyeri" gorm:"type:varchar(225)"`
	Lokasi                         string    `json:"lokasi" gorm:"type:text"`
	Frekuensi                      string    `json:"frekuensi" gorm:"type:text"`
	Durasi                         string    `json:"durasi" gorm:"type:text"`
	NyeriHilang                    string    `json:"nyeri_hilang" gorm:"type:varchar(225)"`
	NyeriHilangSebutkan            string    `json:"nyeri_hilang_sebutkan" gorm:"type:text"`
	Parameter                      string    `json:"parameter" gorm:"type:varchar(225)"`
	Skor                           string    `json:"skor" gorm:"type:varchar(225)"`
	SudahDiLaporkanKeNutrisionis   string    `json:"sudah_di_laporkan_ke_nutrisionis" gorm:"type:varchar(225)"`
	Jam                            string    `json:"jam" gorm:"type:varchar(225)"`
	MasalahKeperawatan             string    `json:"masalah_keperawatan" gorm:"type:varchar(225)"`
	TujuanTerukur                  string    `json:"tujuan_terukur" gorm:"type:varchar(225)"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                      time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianAwalKeperawatanRawatInapJantungCreate struct {
	Nama                           string    `json:"nama"`
	NoRm                           string    `json:"no_rm"`
	NamaPetugasMedis               string    `json:"nama_petugas_medis"`
	TipePetugasMedis               string    `json:"tipe_petugas_medis"`
	NoRegistrasi                   string    `json:"no_registrasi"`
	KdPetugasMedis                 int64     `json:"kd_petugas_medis"`
	TglLahir                       string    `json:"tgl_lahir"`
	JenisKelamin                   string    `json:"jenis_kelamin"`
	KdJenisKelamin                 int64     `json:"kd_jenis_kelamin"`
	Tanggal                        string    `json:"tanggal"`
	Agama                          string    `json:"agama"`
	JamDatang                      string    `json:"jam_datang"`
	JamPengkajian                  string    `json:"jam_pengkajian"`
	GolDarah                       string    `json:"gol_darah"`
	Pendidikan                     string    `json:"pendidikan"`
	SumberData                     string    `json:"sumber_data"`
	SumberDataLainnya              string    `json:"sumber_data_lainnya"`
	Rujukan                        string    `json:"rujukan"`
	RS                             string    `json:"rs"`
	DiagnosisRujukan               string    `json:"diagnosis_rujukan"`
	KeluhanUtama                   string    `json:"keluhan_utama"`
	RiwayatPenyakitSekarang        string    `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitLalu            string    `json:"riwayat_penyakit_lalu"`
	Penyakit                       string    `json:"penyakit"`
	PernahDirawat                  string    `json:"pernah_dirawat"`
	Diagnosis                      string    `json:"diagnosis"`
	Kapan                          string    `json:"kapan"`
	PernahDiOperasi                string    `json:"pernah_di_operasi"`
	JenisOperasi                   string    `json:"jenis_operasi"`
	MasihDalamPengobatan           string    `json:"masih_dalam_pengobatan"`
	Obat                           string    `json:"obat"`
	RiwayatPenyakitKeluarga        string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenyakitKeluargaLainnya string    `json:"riwayat_penyakit_keluarga_lainnya"`
	KetergantunganTerhadap         string    `json:"ketergantungan_terhadap"`
	KetergantunganTerhadapLainnya  string    `json:"ketergantungan_terhadap_lainnya"`
	RiwayatPekerjaan               string    `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanSebutkan       string    `json:"riwayat_pekerjaan_sebutkan"`
	RiwayatAlergi                  string    `json:"riwayat_alergi"`
	Makanan                        string    `json:"makanan"`
	RiwayatAlergiLainnya           string    `json:"riwayat_alergi_lainnya"`
	Reaksi                         string    `json:"reaksi"`
	TD                             string    `json:"td"`
	Nadi                           string    `json:"nadi"`
	P                              string    `json:"p"`
	Suhu                           string    `json:"suhu"`
	Keluhan                        string    `json:"keluhan"`
	KeluhanSebutkan                string    `json:"keluhan_sebutkan"`
	PembatasanMakanan              string    `json:"pembatasan_makanan"`
	PembatasanMakananSebutkan      string    `json:"pembatasan_makanan_sebutkan"`
	GigiPalsu                      string    `json:"gigi_palsu"`
	Mual                           string    `json:"mual"`
	BB                             string    `json:"bb"`
	TB                             string    `json:"tb"`
	Pendengaran                    string    `json:"pendengaran"`
	PendengaranSebutkan            string    `json:"pendengaran_sebutkan"`
	Penglihatan                    string    `json:"penglihatan"`
	PenglihatanSebutkan            string    `json:"penglihatan_sebutkan"`
	Defekasi                       string    `json:"defekasi"`
	DefekasiSebutkan               string    `json:"defekasi_sebutkan"`
	Miksi                          string    `json:"miksi"`
	MiksiSebutkan                  string    `json:"miksi_sebutkan"`
	KeadaanKulit                   string    `json:"keadaan_kulit"`
	KeadaanKulitSebutkan           string    `json:"keadaan_kulit_sebutkan"`
	SkorNorton                     string    `json:"skor_norton"`
	RisikoDekubitus                string    `json:"risiko_dekubitus"`
	LokasiLuka                     string    `json:"lokasi_luka"`
	PemeriksaanFisik               string    `json:"pemeriksaan_fisik"`
	TerlampirFormPemeriksaan       string    `json:"terlampir_form_pemeriksaan"`
	StatusPsikologi                string    `json:"status_psikologi"`
	StatusPsikologiLainnya         string    `json:"status_psikologi_lainnya"`
	HubunganPasien                 string    `json:"hubungan_pasien"`
	TempatTinggal                  string    `json:"tempat_tinggal"`
	TempatTinggalLainnya           string    `json:"tempat_tinggal_lainnya"`
	KerabatDekat                   string    `json:"kerabat_dekat"`
	Hubungan                       string    `json:"hubungan"`
	Telepon                        string    `json:"telepon"`
	KegiatanKeagamaan              string    `json:"kegiatan_keagamaan"`
	KegiatanSpiritual              string    `json:"kegiatan_spiritual"`
	TerdapatHambatan               string    `json:"terdapat_hambatan"`
	TerdapatHambatanLainnya        string    `json:"terdapat_hambatan_lainnya"`
	DibutuhkanPenerjemah           string    `json:"dibutuhkan_penerjemah"`
	DibutuhkanPenerjemahSebutkan   string    `json:"dibutuhkan_penerjemah_sebutkan"`
	KebutuhanEdukasi               string    `json:"kebutuhan_edukasi"`
	TindakanKeperawatan            string    `json:"tindakan_keperawatan"`
	LainLain                       string    `json:"lain_lain"`
	BersediaDikunjungi             string    `json:"bersedia_dikunjungi"`
	RisikoCedera                   string    `json:"risiko_cedera"`
	AktivitasMobilisasi            string    `json:"aktivitas_mobilisasi"`
	AktivitasMobilisasiSebutkan    string    `json:"aktivitas_mobilisasi_sebutkan"`
	AlatBantuJalan                 string    `json:"alat_bantu_jalan"`
	Nyeri                          string    `json:"nyeri"`
	Lokasi                         string    `json:"lokasi"`
	Frekuensi                      string    `json:"frekuensi"`
	Durasi                         string    `json:"durasi"`
	NyeriHilang                    string    `json:"nyeri_hilang"`
	NyeriHilangSebutkan            string    `json:"nyeri_hilang_sebutkan"`
	Parameter                      string    `json:"parameter"`
	Skor                           string    `json:"skor"`
	SudahDiLaporkanKeNutrisionis   string    `json:"sudah_di_laporkan_ke_nutrisionis"`
	Jam                            string    `json:"jam"`
	MasalahKeperawatan             string    `json:"masalah_keperawatan"`
	TujuanTerukur                  string    `json:"tujuan_terukur"`
}

type PengkajianAwalKeperawatanRawatInapJantungUpdate struct {
	ID                             string `json:"id" binding:"required"`
	Nama                           string    `json:"nama"`
	NoRm                           string    `json:"no_rm"`
	NamaPetugasMedis               string    `json:"nama_petugas_medis"`
	TipePetugasMedis               string    `json:"tipe_petugas_medis"`
	NoRegistrasi                   string    `json:"no_registrasi"`
	KdPetugasMedis                 int64     `json:"kd_petugas_medis"`
	TglLahir                       string    `json:"tgl_lahir"`
	JenisKelamin                   string    `json:"jenis_kelamin"`
	KdJenisKelamin                 int64     `json:"kd_jenis_kelamin"`
	Tanggal                        string    `json:"tanggal"`
	Agama                          string    `json:"agama"`
	JamDatang                      string    `json:"jam_datang"`
	JamPengkajian                  string    `json:"jam_pengkajian"`
	GolDarah                       string    `json:"gol_darah"`
	Pendidikan                     string    `json:"pendidikan"`
	SumberData                     string    `json:"sumber_data"`
	SumberDataLainnya              string    `json:"sumber_data_lainnya"`
	Rujukan                        string    `json:"rujukan"`
	RS                             string    `json:"rs"`
	DiagnosisRujukan               string    `json:"diagnosis_rujukan"`
	KeluhanUtama                   string    `json:"keluhan_utama"`
	RiwayatPenyakitSekarang        string    `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitLalu            string    `json:"riwayat_penyakit_lalu"`
	Penyakit                       string    `json:"penyakit"`
	PernahDirawat                  string    `json:"pernah_dirawat"`
	Diagnosis                      string    `json:"diagnosis"`
	Kapan                          string    `json:"kapan"`
	PernahDiOperasi                string    `json:"pernah_di_operasi"`
	JenisOperasi                   string    `json:"jenis_operasi"`
	MasihDalamPengobatan           string    `json:"masih_dalam_pengobatan"`
	Obat                           string    `json:"obat"`
	RiwayatPenyakitKeluarga        string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenyakitKeluargaLainnya string    `json:"riwayat_penyakit_keluarga_lainnya"`
	KetergantunganTerhadap         string    `json:"ketergantungan_terhadap"`
	KetergantunganTerhadapLainnya  string    `json:"ketergantungan_terhadap_lainnya"`
	RiwayatPekerjaan               string    `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanSebutkan       string    `json:"riwayat_pekerjaan_sebutkan"`
	RiwayatAlergi                  string    `json:"riwayat_alergi"`
	Makanan                        string    `json:"makanan"`
	RiwayatAlergiLainnya           string    `json:"riwayat_alergi_lainnya"`
	Reaksi                         string    `json:"reaksi"`
	TD                             string    `json:"td"`
	Nadi                           string    `json:"nadi"`
	P                              string    `json:"p"`
	Suhu                           string    `json:"suhu"`
	Keluhan                        string    `json:"keluhan"`
	KeluhanSebutkan                string    `json:"keluhan_sebutkan"`
	PembatasanMakanan              string    `json:"pembatasan_makanan"`
	PembatasanMakananSebutkan      string    `json:"pembatasan_makanan_sebutkan"`
	GigiPalsu                      string    `json:"gigi_palsu"`
	Mual                           string    `json:"mual"`
	BB                             string    `json:"bb"`
	TB                             string    `json:"tb"`
	Pendengaran                    string    `json:"pendengaran"`
	PendengaranSebutkan            string    `json:"pendengaran_sebutkan"`
	Penglihatan                    string    `json:"penglihatan"`
	PenglihatanSebutkan            string    `json:"penglihatan_sebutkan"`
	Defekasi                       string    `json:"defekasi"`
	DefekasiSebutkan               string    `json:"defekasi_sebutkan"`
	Miksi                          string    `json:"miksi"`
	MiksiSebutkan                  string    `json:"miksi_sebutkan"`
	KeadaanKulit                   string    `json:"keadaan_kulit"`
	KeadaanKulitSebutkan           string    `json:"keadaan_kulit_sebutkan"`
	SkorNorton                     string    `json:"skor_norton"`
	RisikoDekubitus                string    `json:"risiko_dekubitus"`
	LokasiLuka                     string    `json:"lokasi_luka"`
	PemeriksaanFisik               string    `json:"pemeriksaan_fisik"`
	TerlampirFormPemeriksaan       string    `json:"terlampir_form_pemeriksaan"`
	StatusPsikologi                string    `json:"status_psikologi"`
	StatusPsikologiLainnya         string    `json:"status_psikologi_lainnya"`
	HubunganPasien                 string    `json:"hubungan_pasien"`
	TempatTinggal                  string    `json:"tempat_tinggal"`
	TempatTinggalLainnya           string    `json:"tempat_tinggal_lainnya"`
	KerabatDekat                   string    `json:"kerabat_dekat"`
	Hubungan                       string    `json:"hubungan"`
	Telepon                        string    `json:"telepon"`
	KegiatanKeagamaan              string    `json:"kegiatan_keagamaan"`
	KegiatanSpiritual              string    `json:"kegiatan_spiritual"`
	TerdapatHambatan               string    `json:"terdapat_hambatan"`
	TerdapatHambatanLainnya        string    `json:"terdapat_hambatan_lainnya"`
	DibutuhkanPenerjemah           string    `json:"dibutuhkan_penerjemah"`
	DibutuhkanPenerjemahSebutkan   string    `json:"dibutuhkan_penerjemah_sebutkan"`
	KebutuhanEdukasi               string    `json:"kebutuhan_edukasi"`
	TindakanKeperawatan            string    `json:"tindakan_keperawatan"`
	LainLain                       string    `json:"lain_lain"`
	BersediaDikunjungi             string    `json:"bersedia_dikunjungi"`
	RisikoCedera                   string    `json:"risiko_cedera"`
	AktivitasMobilisasi            string    `json:"aktivitas_mobilisasi"`
	AktivitasMobilisasiSebutkan    string    `json:"aktivitas_mobilisasi_sebutkan"`
	AlatBantuJalan                 string    `json:"alat_bantu_jalan"`
	Nyeri                          string    `json:"nyeri"`
	Lokasi                         string    `json:"lokasi"`
	Frekuensi                      string    `json:"frekuensi"`
	Durasi                         string    `json:"durasi"`
	NyeriHilang                    string    `json:"nyeri_hilang"`
	NyeriHilangSebutkan            string    `json:"nyeri_hilang_sebutkan"`
	Parameter                      string    `json:"parameter"`
	Skor                           string    `json:"skor"`
	SudahDiLaporkanKeNutrisionis   string    `json:"sudah_di_laporkan_ke_nutrisionis"`
	Jam                            string    `json:"jam"`
	MasalahKeperawatan             string    `json:"masalah_keperawatan"`
	TujuanTerukur                  string    `json:"tujuan_terukur"`
}
