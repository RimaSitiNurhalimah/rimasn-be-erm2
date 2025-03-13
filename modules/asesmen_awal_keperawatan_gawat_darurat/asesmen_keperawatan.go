package asesmen_keperawatan

type AsesmenAwalKeperawatanGawatDarurat struct {
	ID                                     string `json:"id" gorm:"primaryKey"`
	NoRegistrasi                           string `json:"no_registrasi" gorm:"type:text"`
	NoRm                                   string `json:"no_rm" gorm:"type:text"`
	DibawaKeIGDOleh                        string `json:"dibawa_ke_igd_oleh" gorm:"type:text"`
	DibawaKeIGDOlehLainnya                 string `json:"dibawa_ke_igd_oleh_lainnya" gorm:"type:text"`
	Tanggal                                string `json:"tanggal" gorm:"type:text"`
	JamMasukIGD                            string `json:"jam_masuk_igd" gorm:"type:text"`
	JamDilakukanAnamnesa                   string `json:"jam_dilakukan_anamnesa" gorm:"type:text"`
	CaraAnamnesa                           string `json:"cara_anamnesa" gorm:"type:text"`
	KeluhanUtama                           string `json:"keluhan_utama" gorm:"type:text"`
	Psikologis                             string `json:"psikologis" gorm:"type:text"`
	KondisiPasien                          string `json:"kondisi_pasien" gorm:"type:text"`
	StatusPerkawinan                       string `json:"status_perkawinan" gorm:"type:text"`
	Pekerjaan                              string `json:"pekerjaan" gorm:"type:text"`
	Ethnis                                 string `json:"ethnis" gorm:"type:text"`
	Agama                                  string `json:"agama" gorm:"type:text"`
	RiwayatAlergi                          string `json:"riwayat_alergi" gorm:"type:text"`
	KategoriTriase                         string `json:"kategori_triase" gorm:"type:text"`
	RiwayatPenyakitDahulu                  string `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga                string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaObat                    string `json:"riwayat_pengguna_obat" gorm:"type:text"`
	SkriningNyeri                          string `json:"skrining_nyeri" gorm:"type:text"`
	SkalaNyeri                             string `json:"skala_nyeri" gorm:"type:text"`
	ToolsSkriningResikoJatuh               string `json:"tools_skrining_resiko_jatuh" gorm:"type:text"`
	ResikoJatuh                            string `json:"resiko_jatuh" gorm:"type:text"`
	KebutuhanFungsional                    string `json:"kebutuhan_fungsional" gorm:"type:text"`
	AlatSkriningResikoNutrisional          string `json:"alat_skrining_resiko_nutrisional" gorm:"type:text"`
	ResikoNutrisional                      string `json:"resiko_nutrisional" gorm:"type:text"`
	ImtBB                                  string `json:"imt_bb" gorm:"type:text"`
	ImtTB                                  string `json:"imt_tb" gorm:"type:text"`
	PemeriksaanFisik                       string `json:"pemeriksaan_fisik" gorm:"type:text"`
	MasalahKeperawatanGawatDarurat         string `json:"masalah_keperawatan_gawat_darurat" gorm:"type:text"`
	PasienTinggalDengan                    string `json:"pasien_tinggal_dengan" gorm:"type:text"`
	PasienTinggalDenganLainnya             string `json:"pasien_tinggal_dengan_lainnya" gorm:"type:text"`
	LetakKamarPasien                       string `json:"letak_kamar_pasien" gorm:"type:text"`
	KebutuhanDasarPasien                   string `json:"kebutuhan_dasar_pasien" gorm:"type:text"`
	KebutuhanDasarPasienLainnya            string `json:"kebutuhan_dasar_pasien_lainnya" gorm:"type:text"`
	PasienMembutuhkanAlatBantu             string `json:"pasien_membutuhkan_alat_bantu" gorm:"type:text"`
	PasienMembutuhkanAlatBantuLainnya      string `json:"pasien_membutuhkan_alat_bantu_lainnya" gorm:"type:text"`
	RencanaTindakanKeperawatanGawatDarurat string `json:"rencana_tindakan_keperawatan_gawat_darurat" gorm:"type:text"`
}

type AsesmenAwalKeperawatanGawatDaruratCreate struct {
	NoRegistrasi                           string `json:"no_registrasi"`
	NoRm                                   string `json:"no_rm"`
	DibawaKeIGDOleh                        string `json:"dibawa_ke_igd_oleh"`
	DibawaKeIGDOlehLainnya                 string `json:"dibawa_ke_igd_oleh_lainnya"`
	Tanggal                                string `json:"tanggal"`
	JamMasukIGD                            string `json:"jam_masuk_igd"`
	JamDilakukanAnamnesa                   string `json:"jam_dilakukan_anamnesa"`
	CaraAnamnesa                           string `json:"cara_anamnesa"`
	KeluhanUtama                           string `json:"keluhan_utama"`
	Psikologis                             string `json:"psikologis"`
	KondisiPasien                          string `json:"kondisi_pasien"`
	StatusPerkawinan                       string `json:"status_perkawinan"`
	Pekerjaan                              string `json:"pekerjaan"`
	Ethnis                                 string `json:"ethnis"`
	Agama                                  string `json:"agama"`
	RiwayatAlergi                          string `json:"riwayat_alergi"`
	KategoriTriase                         string `json:"kategori_triase"`
	RiwayatPenyakitDahulu                  string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga                string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaObat                    string `json:"riwayat_pengguna_obat"`
	SkriningNyeri                          string `json:"skrining_nyeri"`
	SkalaNyeri                             string `json:"skala_nyeri"`
	ToolsSkriningResikoJatuh               string `json:"tools_skrining_resiko_jatuh"`
	ResikoJatuh                            string `json:"resiko_jatuh"`
	KebutuhanFungsional                    string `json:"kebutuhan_fungsional"`
	AlatSkriningResikoNutrisional          string `json:"alat_skrining_resiko_nutrisional"`
	ResikoNutrisional                      string `json:"resiko_nutrisional"`
	ImtBB                                  string `json:"imt_bb"`
	ImtTB                                  string `json:"imt_tb"`
	PemeriksaanFisik                       string `json:"pemeriksaan_fisik"`
	MasalahKeperawatanGawatDarurat         string `json:"masalah_keperawatan_gawat_darurat"`
	PasienTinggalDengan                    string `json:"pasien_tinggal_dengan"`
	PasienTinggalDenganLainnya             string `json:"pasien_tinggal_dengan_lainnya"`
	LetakKamarPasien                       string `json:"letak_kamar_pasien"`
	KebutuhanDasarPasien                   string `json:"kebutuhan_dasar_pasien"`
	KebutuhanDasarPasienLainnya            string `json:"kebutuhan_dasar_pasien_lainnya"`
	PasienMembutuhkanAlatBantu             string `json:"pasien_membutuhkan_alat_bantu"`
	PasienMembutuhkanAlatBantuLainnya      string `json:"pasien_membutuhkan_alat_bantu_lainnya"`
	RencanaTindakanKeperawatanGawatDarurat string `json:"rencana_tindakan_keperawatan_gawat_darurat"`
}

type AsesmenAwalKeperawatanGawatDaruratUpdate struct {
	ID                                     string `json:"id"`
	DibawaKeIGDOleh                        string `json:"dibawa_ke_igd_oleh"`
	DibawaKeIGDOlehLainnya                 string `json:"dibawa_ke_igd_oleh_lainnya"`
	Tanggal                                string `json:"tanggal"`
	JamMasukIGD                            string `json:"jam_masuk_igd"`
	JamDilakukanAnamnesa                   string `json:"jam_dilakukan_anamnesa"`
	CaraAnamnesa                           string `json:"cara_anamnesa"`
	KeluhanUtama                           string `json:"keluhan_utama"`
	Psikologis                             string `json:"psikologis"`
	KondisiPasien                          string `json:"kondisi_pasien"`
	StatusPerkawinan                       string `json:"status_perkawinan"`
	Pekerjaan                              string `json:"pekerjaan"`
	Ethnis                                 string `json:"ethnis"`
	Agama                                  string `json:"agama"`
	RiwayatAlergi                          string `json:"riwayat_alergi"`
	KategoriTriase                         string `json:"kategori_triase"`
	RiwayatPenyakitDahulu                  string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga                string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaObat                    string `json:"riwayat_pengguna_obat"`
	SkriningNyeri                          string `json:"skrining_nyeri"`
	SkalaNyeri                             string `json:"skala_nyeri"`
	ToolsSkriningResikoJatuh               string `json:"tools_skrining_resiko_jatuh"`
	ResikoJatuh                            string `json:"resiko_jatuh"`
	KebutuhanFungsional                    string `json:"kebutuhan_fungsional"`
	AlatSkriningResikoNutrisional          string `json:"alat_skrining_resiko_nutrisional"`
	ResikoNutrisional                      string `json:"resiko_nutrisional"`
	ImtBB                                  string `json:"imt_bb"`
	ImtTB                                  string `json:"imt_tb"`
	PemeriksaanFisik                       string `json:"pemeriksaan_fisik"`
	MasalahKeperawatanGawatDarurat         string `json:"masalah_keperawatan_gawat_darurat"`
	PasienTinggalDengan                    string `json:"pasien_tinggal_dengan"`
	PasienTinggalDenganLainnya             string `json:"pasien_tinggal_dengan_lainnya"`
	LetakKamarPasien                       string `json:"letak_kamar_pasien"`
	KebutuhanDasarPasien                   string `json:"kebutuhan_dasar_pasien"`
	KebutuhanDasarPasienLainnya            string `json:"kebutuhan_dasar_pasien_lainnya"`
	PasienMembutuhkanAlatBantu             string `json:"pasien_membutuhkan_alat_bantu"`
	PasienMembutuhkanAlatBantuLainnya      string `json:"pasien_membutuhkan_alat_bantu_lainnya"`
	RencanaTindakanKeperawatanGawatDarurat string `json:"rencana_tindakan_keperawatan_gawat_darurat"`
}
