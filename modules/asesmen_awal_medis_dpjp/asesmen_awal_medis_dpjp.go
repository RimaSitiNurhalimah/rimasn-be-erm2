package asesmenawalmedisdpjp

import "time"

type AsesmenAwalMedisDpjp struct {
	ID                                  string    `json:"id" gorm:"primaryKey"`
	Nama                                string    `json:"nama_pasien"`
	NoRm                                string    `json:"no_rm"`
	NoRegistrasi                        string    `json:"no_registrasi"`
	TglLahir                            string    `json:"tanggal_lahir"`
	JenisKelamin                        string    `json:"jenis_kelamin"`
	KeluhanUtama                        string    `json:"keluhan_utama"`
	KeadaanUmum                         string    `json:"keadaan_umum"`
	RiwayatPekerjaan                    string    `json:"riwayat_pekerjaan"`
	RiwayatPenyakitDalamKeluarga        string    `json:"riwayat_penyakit_dalam_keluarga"`
	RiwayatPenyakitDalamKeluargaLainnya string    `json:"riwayat_penyakit_dalam_keluarga_lainnya"`
	RiwayatPenyakitDahulu               string    `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitSekarang             string    `json:"riwayat_penyakit_sekarang"`
	Kesadaran                           string    `json:"kesadaran"`
	Tb                                  string    `json:"tb"`
	Bb                                  string    `json:"bb"`
	Imt                                 string    `json:"imt"`
	TekananDarah                        string    `json:"tekanan_darah"`
	SuhuTubuh                           string    `json:"suhu_tubuh"`
	Nadi                                string    `json:"nadi"`
	NadiLainnya                         string    `json:"nadi_lainnya"`
	Pernafasan                          string    `json:"pernafasan"`
	PernafasanLainnya                   string    `json:"pernafasan_lainnya"`
	PeriksaLuar                         string    `json:"periksa_luar"`
	Inspekulo                           string    `json:"inspekulo"`
	PeriksaDalam                        string    `json:"periksa_dalam"`
	Porsio                              string    `json:"porsio"`
	Pendaftaran                         string    `json:"pendaftaran"`
	Pembukaan                           string    `json:"pembukaan"`
	Ketuban                             string    `json:"ketuban"`
	Terbawah                            string    `json:"terbawah"`
	Penurunan                           string    `json:"penurunan"`
	Petunjuk                            string    `json:"petunjuk"`
	PemeriksaanPenunjang                string    `json:"pemeriksaan_penunjang"`
	DiagnosaKerja                       string    `json:"diagnosa_kerja"`
	Terapi                              string    `json:"terapi"`
	RencanaEdukasi                      string    `json:"rencana_edukasi"`
	Prognosis                           string    `json:"prognosis"`
	KdPetugasMedis                      int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis                    string    `json:"nama_petugas_medis"`
	TipePetugasMedis                    string    `json:"tipe_petugas_medis"`
	Tanggal                             string    `json:"tanggal"`
	Jam                                 string    `json:"jam"`
	CreatedAt                           time.Time `json:"created_at"`
	UpdatedAt                           time.Time `json:"updated_at"`
}

type AsesmenAwalMedisDpjpCreate struct {
	Nama                                string `json:"nama_pasien"`
	NoRm                                string `json:"no_rm"`
	NoRegistrasi                        string `json:"no_registrasi"`
	TglLahir                            string `json:"tanggal_lahir"`
	JenisKelamin                        string `json:"jenis_kelamin"`
	KeluhanUtama                        string `json:"keluhan_utama"`
	KeadaanUmum                         string `json:"keadaan_umum"`
	RiwayatPekerjaan                    string `json:"riwayat_pekerjaan"`
	RiwayatPenyakitDalamKeluarga        string `json:"riwayat_penyakit_dalam_keluarga"`
	RiwayatPenyakitDalamKeluargaLainnya string `json:"riwayat_penyakit_dalam_keluarga_lainnya"`
	RiwayatPenyakitDahulu               string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitSekarang             string `json:"riwayat_penyakit_sekarang"`
	Kesadaran                           string `json:"kesadaran"`
	Tb                                  string `json:"tb"`
	Bb                                  string `json:"bb"`
	Imt                                 string `json:"imt"`
	TekananDarah                        string `json:"tekanan_darah"`
	SuhuTubuh                           string `json:"suhu_tubuh"`
	Nadi                                string `json:"nadi"`
	NadiLainnya                         string `json:"nadi_lainnya"`
	Pernafasan                          string `json:"pernafasan"`
	PernafasanLainnya                   string `json:"pernafasan_lainnya"`
	PeriksaLuar                         string `json:"periksa_luar"`
	Inspekulo                           string `json:"inspekulo"`
	PeriksaDalam                        string `json:"periksa_dalam"`
	Porsio                              string `json:"porsio"`
	Pendaftaran                         string `json:"pendaftaran"`
	Pembukaan                           string `json:"pembukaan"`
	Ketuban                             string `json:"ketuban"`
	Terbawah                            string `json:"terbawah"`
	Penurunan                           string `json:"penurunan"`
	Petunjuk                            string `json:"petunjuk"`
	PemeriksaanPenunjang                string `json:"pemeriksaan_penunjang"`
	DiagnosaKerja                       string `json:"diagnosa_kerja"`
	Terapi                              string `json:"terapi"`
	RencanaEdukasi                      string `json:"rencana_edukasi"`
	Prognosis                           string `json:"prognosis"`
	KdPetugasMedis                      int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis                    string `json:"nama_petugas_medis"`
	TipePetugasMedis                    string `json:"tipe_petugas_medis"`
	Tanggal                             string `json:"tanggal"`
	Jam                                 string `json:"jam"`
}

type AsesmenAwalMedisDpjpUpdate struct {
	ID                                  string    `json:"id" gorm:"primaryKey"`
	Nama                                string    `json:"nama_pasien"`
	NoRm                                string    `json:"no_rm"`
	NoRegistrasi                        string    `json:"no_registrasi"`
	TglLahir                            string    `json:"tanggal_lahir"`
	JenisKelamin                        string    `json:"jenis_kelamin"`
	KeluhanUtama                        string    `json:"keluhan_utama"`
	KeadaanUmum                         string    `json:"keadaan_umum"`
	RiwayatPekerjaan                    string    `json:"riwayat_pekerjaan"`
	RiwayatPenyakitDalamKeluarga        string    `json:"riwayat_penyakit_dalam_keluarga"`
	RiwayatPenyakitDalamKeluargaLainnya string    `json:"riwayat_penyakit_dalam_keluarga_lainnya"`
	RiwayatPenyakitDahulu               string    `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitSekarang             string    `json:"riwayat_penyakit_sekarang"`
	Kesadaran                           string    `json:"kesadaran"`
	Tb                                  string    `json:"tb"`
	Bb                                  string    `json:"bb"`
	Imt                                 string    `json:"imt"`
	TekananDarah                        string    `json:"tekanan_darah"`
	SuhuTubuh                           string    `json:"suhu_tubuh"`
	Nadi                                string    `json:"nadi"`
	NadiLainnya                         string    `json:"nadi_lainnya"`
	Pernafasan                          string    `json:"pernafasan"`
	PernafasanLainnya                   string    `json:"pernafasan_lainnya"`
	PeriksaLuar                         string    `json:"periksa_luar"`
	Inspekulo                           string    `json:"inspekulo"`
	PeriksaDalam                        string    `json:"periksa_dalam"`
	Porsio                              string    `json:"porsio"`
	Pendaftaran                         string    `json:"pendaftaran"`
	Pembukaan                           string    `json:"pembukaan"`
	Ketuban                             string    `json:"ketuban"`
	Terbawah                            string    `json:"terbawah"`
	Penurunan                           string    `json:"penurunan"`
	Petunjuk                            string    `json:"petunjuk"`
	PemeriksaanPenunjang                string    `json:"pemeriksaan_penunjang"`
	DiagnosaKerja                       string    `json:"diagnosa_kerja"`
	Terapi                              string    `json:"terapi"`
	RencanaEdukasi                      string    `json:"rencana_edukasi"`
	Prognosis                           string    `json:"prognosis"`
	KdPetugasMedis                      int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis                    string    `json:"nama_petugas_medis"`
	TipePetugasMedis                    string    `json:"tipe_petugas_medis"`
	Tanggal                             string    `json:"tanggal"`
	Jam                                 string    `json:"jam"`
	CreatedAt                           time.Time `json:"created_at"`
	UpdatedAt                           time.Time `json:"updated_at"`
}
