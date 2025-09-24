package asesmenkeperawataninstalasigawatdarurat

import "time"

type AsesmenKeperawatanInstalasiGawatDarurat struct {
	ID                 		 string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRM               		 string    `json:"no_rm" gorm:"type:varchar(100)"`
	NoRegistrasi       		 string    `json:"no_registrasi" gorm:"type:varchar(100)"`
	Nama               		 string    `json:"nama" gorm:"type:varchar(200)"`
	Umur               	     string    `json:"umur" gorm:"type:varchar(50)"`
	TanggalLahir       		 string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	JenisKelamin       		 string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin     		 int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Diagnosa           		 string    `json:"diagnosa" gorm:"type:text"`
	NamaKeluarga      	     string    `json:"nama_keluarga" gorm:"type:varchar(200)"`
	DibawaOleh         		 string    `json:"dibawa_oleh" gorm:"type:varchar(100)"`
	CaraAnamnesa			 string    `json:"cara_anamnesa" gorm:"type:varchar(200)"`
	Keluhan            		 string    `json:"keluhan" gorm:"type:text"`
	Psikologis         		 string    `json:"psikologis" gorm:"type:text"`
	Social             		 string    `json:"social" gorm:"type:text"`
	Ekonomi             	 string    `json:"ekonomi" gorm:"type:text"`
	Kultural           		 string    `json:"kultural" gorm:"type:text"`
	Spiritual          		 string    `json:"spiritual" gorm:"type:text"`
	Pekerjaan		  		 string    `json:"pekerjaan" gorm:"type:varchar(200)"`
	Ethnis              	 string    `json:"ethnis" gorm:"type:varchar(100)"`
	Agama               	 string    `json:"agama" gorm:"type:varchar(100)"`
	SkalaTriase         	 string    `json:"skala_triase" gorm:"type:varchar(50)"`
	KeteranganTriase  	     string    `json:"keterangan_triase" gorm:"type:varchar(200)"`
	ResponTime          	 string    `json:"respon_time" gorm:"type:varchar(100)"`
	RiwayatPenyakitTerdahulu string	   `json:"riwayat_penyakit_terdahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga  string    `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaanObat    string    `json:"riwayat_penggunaan_obat" gorm:"type:text"`
	SkriningNyeri       	 string    `json:"skrining_nyeri" gorm:"type:varchar(100)"`
	SkalaNyeri    	  	     string    `json:"skala_nyeri" gorm:"type:varchar(100)"`
	SkriningResikoJatuh		 string    `json:"skrining_resiko_jatuh" gorm:"type:varchar(100)"`
	SkriningFungsional 		 string    `json:"skrining_fungsional" gorm:"type:varchar(100)"`
	SkriningNutrisi   	     string    `json:"skrining_nutrisi" gorm:"type:varchar(100)"`
	BB                	     string    `json:"bb" gorm:"type:varchar(50)"` 
	TB           	         string    `json:"tb" gorm:"type:varchar(50)"`
	PemeriksaanFisik	     string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	MasalahKeperawatan	     string    `json:"masalah_keperawatan" gorm:"type:text"`
	PasienTinggalDengan		 string    `json:"pasien_tinggal_dengan" gorm:"type:varchar(200)"`
	LetakKamarPasien  	     string    `json:"letak_kamar_pasien" gorm:"type:varchar(200)"`
	KebutuhanBantuan         string    `json:"kebutuhan_bantuan" gorm:"type:varchar(100)"`
	AlatBantu        	     string    `json:"alat_bantu" gorm:"type:varchar(200)"`
	RencanaKeperawatan	     string    `json:"rencana_keperawatan" gorm:"type:text"`
	KeluhanUtama      	     string    `json:"keluhan_utama" gorm:"type:text"`
	PemeriksaanPenunjang	 string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	GCS            		     string    `json:"gcs" gorm:"type:varchar(50)"`
	TekananDarah     	     string    `json:"tekanan_darah" gorm:"type:varchar(50)"`
	Suhu            	     string    `json:"suhu" gorm:"type:varchar(50)"`
	DenyutNadi  	         string    `json:"denyut_nadi" gorm:"type:varchar(50)"`
	Pernapasan  	         string    `json:"pernapasan" gorm:"type:varchar(50)"`
	SaturasiO2	  	         string    `json:"saturasi_o2" gorm:"type:varchar(50)"`
	Airway     		         string    `json:"airway" gorm:"type:varchar(200)"`
	Breathing   	         string    `json:"breathing" gorm:"type:varchar(200)"`
	Circulation 	         string    `json:"circulation" gorm:"type:varchar(200)"`
	Disability  	         string    `json:"disability" gorm:"type:varchar(200)"`
	WarnaKulit  	         string    `json:"warna_kulit" gorm:"type:varchar(100)"`
	Perdarahan   	         string    `json:"perdarahan" gorm:"type:varchar(100)"`
	TurgorKulit  	         string    `json:"turgor_kulit" gorm:"type:varchar(100)"`
	Pupil        	         string    `json:"pupil" gorm:"type:varchar(100)"`
	ReflekCahaya 	         string    `json:"reflek_cahaya" gorm:"type:varchar(100)"`
	Kepala       	         string    `json:"kepala" gorm:"type:text"`
	Mulut       	         string    `json:"mulut" gorm:"type:text"`
	Thoraks     	         string    `json:"thoraks" gorm:"type:text"`
	Abdomen    	             string    `json:"abdomen" gorm:"type:text"`
	StatusLokalis     	     string    `json:"status_lokalis" gorm:"type:text"`
	Genetalia          	     string    `json:"genetalia" gorm:"type:text"`
	Ekstremitas       	     string    `json:"ekstremitas" gorm:"type:text"`
	DiagnosaUtama            string    `json:"diagnosa_utama" gorm:"type:text"`
	DiagnosaSekunder         string    `json:"diagnosa_sekunder" gorm:"type:text"`
	Terapi                   string    `json:"terapi" gorm:"type:text"`
	NamaObat                 string    `json:"nama_obat" gorm:"type:varchar(200)"`
	Dosis                    string    `json:"dosis" gorm:"type:varchar(100)"`
	Waktu                    string    `json:"waktu" gorm:"type:varchar(100)"`
	CaraPemberian            string    `json:"cara_pemberian" gorm:"type:varchar(200)"`
	Ttdpemberiobat           string    `json:"ttdpemberiobat" gorm:"type:varchar(200)"`
	Namapemberiobat          string    `json:"namapemberiobat" gorm:"type:varchar(200)"`
	NamaTindakan             string    `json:"nama_tindakan" gorm:"type:varchar(200)"`
	NamaPelaksanaTindakan    string    `json:"nama_pelaksana_tindakan" gorm:"type:varchar(200)"`
	TtdPelaksanaTindakan     string    `json:"ttd_pelaksana_tindakan" gorm:"type:varchar(200)"`
	TanggalTindakanKonsul    string    `json:"tanggal_tindakan_konsul" gorm:"type:varchar(20)"`
	JamTindakanKonsul        string    `json:"jam_tindakan_konsul" gorm:"type:varchar(20)"`
	TanggalTindakanJawaban 	 string    `json:"tanggal_tindakan_jawaban" gorm:"type:varchar(20)"`
	JamTindakanJawaban       string    `json:"jam_tindakan_jawaban" gorm:"type:varchar(20)"`
	TtdKeluarga        	     string    `json:"ttd_keluarga" gorm:"type:varchar(200)"`
	TtdPetugas         	     string    `json:"ttd_petugas" gorm:"type:varchar(200)"`
	NamaPetugasMedis  	     string    `json:"nama_petugas_medis" gorm:"type:varchar(200)"`
	TipePetugasMedis  	     string    `json:"tipe_petugas_medis" gorm:"type:varchar(100)"`
	KdPetugasMedis   	     int       `json:"kd_petugas_medis" gorm:"type:int"`
	Diet                     string    `json:"diet" gorm:"type:text"`
	MetodePemindahanPasien 	 string    `json:"metode_pemindahan_pasien" gorm:"type:varchar(100)"`
	PeralatanYangMenyertai   string    `json:"peralatan_yang_menyertai" gorm:"type:text"`
	RencanaTindakLanjut      string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	KondisiSaatKeluarIGD     string    `json:"kondisi_saat_keluar_igd" gorm:"type:text"`
	TransportasiRujukPulang  string    `json:"transportasi_rujuk_pulang" gorm:"type:varchar(100)"`
	NamaDokterPenanggungJawab string   `json:"nama_dokter_penanggung_jawab" gorm:"type:varchar(200)"`
	KdDokter                  int      `json:"kd_dokter" gorm:"type:int"`
	CreatedAt                 time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"updated_at" gorm:"autoUpdateTime"`
} 

type AsesmenKeperawatanInstalasiGawatDaruratCreate struct {
	NoRM                     string    `json:"no_rm"`
	NoRegistrasi             string    `json:"no_registrasi"`
	Nama                     string    `json:"nama"`
	Umur                     string    `json:"umur"`
	TanggalLahir             string    `json:"tanggal_lahir"`
	JenisKelamin             string    `json:"jenis_kelamin"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin"`
	Diagnosa                 string    `json:"diagnosa"`
	NamaKeluarga             string    `json:"nama_keluarga"`
	DibawaOleh               string    `json:"dibawa_oleh"`
	CaraAnamnesa             string    `json:"cara_anamnesa"`
	Keluhan                  string    `json:"keluhan"`
	Psikologis               string    `json:"psikologis"`
	Social                   string    `json:"social"`
	Ekonomi                  string    `json:"ekonomi"`
	Kultural                 string    `json:"kultural"`
	Spiritual                string    `json:"spiritual"`
	Pekerjaan                string    `json:"pekerjaan"`
	Ethnis                   string    `json:"ethnis"`
	Agama                    string    `json:"agama"`
	SkalaTriase              string    `json:"skala_triase"`
	KeteranganTriase         string    `json:"keterangan_triase"`
	ResponTime               string    `json:"respon_time"`
	RiwayatPenyakitTerdahulu string    `json:"riwayat_penyakit_terdahulu"`
	RiwayatPenyakitKeluarga  string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat    string    `json:"riwayat_penggunaan_obat"`
	SkriningNyeri            string    `json:"skrining_nyeri"`
	SkalaNyeri               string    `json:"skala_nyeri"`
	SkriningResikoJatuh      string    `json:"skrining_resiko_jatuh"`
	SkriningFungsional       string    `json:"skrining_fungsional"`
	SkriningNutrisi          string    `json:"skrining_nutrisi"`
	BB                       string    `json:"bb"`
	TB                       string    `json:"tb"`
	PemeriksaanFisik         string    `json:"pemeriksaan_fisik"`
	MasalahKeperawatan       string    `json:"masalah_keperawatan"`
	PasienTinggalDengan      string    `json:"pasien_tinggal_dengan"`
	LetakKamarPasien         string    `json:"letak_kamar_pasien"`
	KebutuhanBantuan         string    `json:"kebutuhan_bantuan"`
	AlatBantu                string    `json:"alat_bantu"`
	RencanaKeperawatan       string    `json:"rencana_keperawatan"`
	KeluhanUtama             string    `json:"keluhan_utama"`
	PemeriksaanPenunjang     string    `json:"pemeriksaan_penunjang"`
	GCS                      string    `json:"gcs"`
	TekananDarah             string    `json:"tekanan_darah"`
	Suhu                     string    `json:"suhu"`
	DenyutNadi               string    `json:"denyut_nadi"`
	Pernapasan               string    `json:"pernapasan"`
	SaturasiO2               string    `json:"saturasi_o2"`
	Airway                   string    `json:"airway"`
	Breathing                string    `json:"breathing"`
	Circulation              string    `json:"circulation"`
	Disability               string    `json:"disability"`
	WarnaKulit               string    `json:"warna_kulit"`
	Perdarahan               string    `json:"perdarahan"`
	TurgorKulit              string    `json:"turgor_kulit"`
	Pupil                    string    `json:"pupil"`
	ReflekCahaya             string    `json:"reflek_cahaya"`
	Kepala                   string    `json:"kepala"`
	Mulut                    string    `json:"mulut"`
	Thoraks                  string    `json:"thoraks"`
	Abdomen                  string    `json:"abdomen"`
	StatusLokalis            string    `json:"status_lokalis"`
	Genetalia                string    `json:"genetalia"`
	Ekstremitas              string    `json:"ekstremitas"`
	DiagnosaUtama            string    `json:"diagnosa_utama"`
	DiagnosaSekunder         string    `json:"diagnosa_sekunder"`
	Terapi                   string    `json:"terapi"`
	NamaObat                 string    `json:"nama_obat"`
	Dosis                    string    `json:"dosis"`
	Waktu                    string    `json:"waktu"`
	CaraPemberian            string    `json:"cara_pemberian"`
	Ttdpemberiobat           string    `json:"ttdpemberiobat"`
	Namapemberiobat          string    `json:"namapemberiobat"`
	NamaTindakan             string    `json:"nama_tindakan"`
	NamaPelaksanaTindakan    string    `json:"nama_pelaksana_tindakan"`
	TtdPelaksanaTindakan     string    `json:"ttd_pelaksana_tindakan"`
	TanggalTindakanKonsul    string    `json:"tanggal_tindakan_konsul"`
	JamTindakanKonsul        string    `json:"jam_tindakan_konsul"`
	TanggalTindakanJawaban   string    `json:"tanggal_tindakan_jawaban"`
	JamTindakanJawaban       string    `json:"jam_tindakan_jawaban"`
	TtdKeluarga              string    `json:"ttd_keluarga"`
	TtdPetugas               string    `json:"ttd_petugas"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis"`
	KdPetugasMedis           int       `json:"kd_petugas_medis"`
	Diet                     string    `json:"diet"`
	MetodePemindahanPasien   string    `json:"metode_pemindahan_pasien"`
	PeralatanYangMenyertai   string    `json:"peralatan_yang_menyertai"`
	RencanaTindakLanjut      string    `json:"rencana_tindak_lanjut"`
	KondisiSaatKeluarIGD     string    `json:"kondisi_saat_keluar_igd"`
	TransportasiRujukPulang  string    `json:"transportasi_rujuk_pulang"`
	NamaDokterPenanggungJawab string   `json:"nama_dokter_penanggung_jawab"`
	KdDokter                  int      `json:"kd_dokter"`
}

type AsesmenKeperawatanInstalasiGawatDaruratUpdate struct {
	ID                       string    `json:"id"`
	NoRM                     string    `json:"no_rm"`
	NoRegistrasi             string    `json:"no_registrasi"`
	Nama                     string    `json:"nama"`
	Umur                     string    `json:"umur"`
	TanggalLahir             string    `json:"tanggal_lahir"`
	JenisKelamin             string    `json:"jenis_kelamin"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin"`
	Diagnosa                 string    `json:"diagnosa"`
	NamaKeluarga             string    `json:"nama_keluarga"`
	DibawaOleh               string    `json:"dibawa_oleh"`
	CaraAnamnesa             string    `json:"cara_anamnesa"`
	Keluhan                  string    `json:"keluhan"`
	Psikologis               string    `json:"psikologis"`
	Social                   string    `json:"social"`
	Ekonomi                  string    `json:"ekonomi"`
	Kultural                 string    `json:"kultural"`
	Spiritual                string    `json:"spiritual"`
	Pekerjaan                string    `json:"pekerjaan"`
	Ethnis                   string    `json:"ethnis"`
	Agama                    string    `json:"agama"`
	SkalaTriase              string    `json:"skala_triase"`
	KeteranganTriase         string    `json:"keterangan_triase"`
	ResponTime               string    `json:"respon_time"`
	RiwayatPenyakitTerdahulu string    `json:"riwayat_penyakit_terdahulu"`
	RiwayatPenyakitKeluarga  string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat    string    `json:"riwayat_penggunaan_obat"`
	SkriningNyeri            string    `json:"skrining_nyeri"`
	SkalaNyeri               string    `json:"skala_nyeri"`
	SkriningResikoJatuh      string    `json:"skrining_resiko_jatuh"`
	SkriningFungsional       string    `json:"skrining_fungsional"`
	SkriningNutrisi          string    `json:"skrining_nutrisi"`
	BB                       string    `json:"bb"`
	TB                       string    `json:"tb"`
	PemeriksaanFisik         string    `json:"pemeriksaan_fisik"`
	MasalahKeperawatan       string    `json:"masalah_keperawatan"`
	PasienTinggalDengan      string    `json:"pasien_tinggal_dengan"`
	LetakKamarPasien         string    `json:"letak_kamar_pasien"`
	KebutuhanBantuan         string    `json:"kebutuhan_bantuan"`
	AlatBantu                string    `json:"alat_bantu"`
	RencanaKeperawatan       string    `json:"rencana_keperawatan"`
	KeluhanUtama             string    `json:"keluhan_utama"`
	PemeriksaanPenunjang     string    `json:"pemeriksaan_penunjang"`
	GCS                      string    `json:"gcs"`
	TekananDarah             string    `json:"tekanan_darah"`
	Suhu                     string    `json:"suhu"`
	DenyutNadi               string    `json:"denyut_nadi"`
	Pernapasan               string    `json:"pernapasan"`
	SaturasiO2               string    `json:"saturasi_o2"`
	Airway                   string    `json:"airway"`
	Breathing                string    `json:"breathing"`
	Circulation              string    `json:"circulation"`
	Disability               string    `json:"disability"`
	WarnaKulit               string    `json:"warna_kulit"`
	Perdarahan               string    `json:"perdarahan"`
	TurgorKulit              string    `json:"turgor_kulit"`
	Pupil                    string    `json:"pupil"`
	ReflekCahaya             string    `json:"reflek_cahaya"`
	Kepala                   string    `json:"kepala"`
	Mulut                    string    `json:"mulut"`
	Thoraks                  string    `json:"thoraks"`
	Abdomen                  string    `json:"abdomen"`
	StatusLokalis            string    `json:"status_lokalis"`
	Genetalia                string    `json:"genetalia"`
	Ekstremitas              string    `json:"ekstremitas"`
	DiagnosaUtama            string    `json:"diagnosa_utama"`
	DiagnosaSekunder         string    `json:"diagnosa_sekunder"`
	Terapi                   string    `json:"terapi"`
	NamaObat                 string    `json:"nama_obat"`
	Dosis                    string    `json:"dosis"`
	Waktu                    string    `json:"waktu"`
	CaraPemberian            string    `json:"cara_pemberian"`
	Ttdpemberiobat           string    `json:"ttdpemberiobat"`
	Namapemberiobat          string    `json:"namapemberiobat"`
	NamaTindakan             string    `json:"nama_tindakan"`
	NamaPelaksanaTindakan    string    `json:"nama_pelaksana_tindakan"`
	TtdPelaksanaTindakan     string    `json:"ttd_pelaksana_tindakan"`
	TanggalTindakanKonsul    string    `json:"tanggal_tindakan_konsul"`
	JamTindakanKonsul        string    `json:"jam_tindakan_konsul"`
	TanggalTindakanJawaban   string    `json:"tanggal_tindakan_jawaban"`
	JamTindakanJawaban       string    `json:"jam_tindakan_jawaban"`
	TtdKeluarga              string    `json:"ttd_keluarga"`
	TtdPetugas               string    `json:"ttd_petugas"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis"`
	KdPetugasMedis           int       `json:"kd_petugas_medis"`
	Diet                     string    `json:"diet"`
	MetodePemindahanPasien   string    `json:"metode_pemindahan_pasien"`
	PeralatanYangMenyertai   string    `json:"peralatan_yang_menyertai"`
	RencanaTindakLanjut      string    `json:"rencana_tindak_lanjut"`
	KondisiSaatKeluarIGD     string    `json:"kondisi_saat_keluar_igd"`
	TransportasiRujukPulang  string    `json:"transportasi_rujuk_pulang"`
	NamaDokterPenanggungJawab string   `json:"nama_dokter_penanggung_jawab"`
	KdDokter                  int      `json:"kd_dokter"`
}
