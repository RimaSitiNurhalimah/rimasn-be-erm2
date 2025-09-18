package cheklistkeselamatanpasien

import "time"

type CheklistKeselamatanPasien struct {
	ID               			  string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRM             			  string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi                  string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien       			  string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	TanggalLahir     			  string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	JenisKelamin     			  string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin    			  int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdentitasGelangPasien         string 	`json:"identitas_gelang_pasien" gorm:"type:varchar(10)"`
	InformedConsentDokterBedah    string 	`json:"informed_consent_dokter_bedah" gorm:"type:varchar(10)"`
	InformedConsentDokterAnestesi string 	`json:"informed_consent_dokter_anestesi" gorm:"type:varchar(10)"`
	LokasiOperasi                 string 	`json:"lokasi_operasi" gorm:"type:varchar(10)"`
	SuratIzinOperasi              string	`json:"surat_izin_operasi" gorm:"type:varchar(10)"`
	LokasiOperasiTanda    		  string 	`json:"lokasi_operasi_tanda" gorm:"type:varchar(10)"`
	PemeriksaanMesin      		  string 	`json:"pemeriksaan_mesin" gorm:"type:varchar(10)"`
	PemeriksaanObatGas    		  string 	`json:"pemeriksaan_obat_gas" gorm:"type:varchar(10)"`
	PemeriksaanOximetri    		  string 	`json:"pemeriksaan_oximetri" gorm:"type:varchar(10)"`
	Alergi                		  string 	`json:"alergi" gorm:"type:varchar(10)"`
	AlergiKeterangan    	      string 	`json:"alergi_keterangan" gorm:"type:text"`
	ResikoAspirasi       		  string 	`json:"resiko_aspirasi" gorm:"type:varchar(10)"`
	ResikoKehilanganDarah 		  string    `json:"resiko_kehilangan_darah" gorm:"type:varchar(10)"`
	IVLine                		  string	`json:"iv_line" gorm:"type:varchar(10)"`
	RencanaAnestesi       		  string 	`json:"rencana_anestesi" gorm:"type:varchar(50)"`
	KonfirmasiNamaPasien  		  string 	`json:"konfirmasi_nama_pasien" gorm:"type:varchar(10)"`
	KonfirmasiProsedur    		  string 	`json:"konfirmasi_prosedur" gorm:"type:varchar(10)"`
	KonfirmasiLokasiInsisi		  string 	`json:"konfirmasi_lokasi_insisi" gorm:"type:varchar(10)"`
	AntibiotikProflaksis  		  string 	`json:"antibiotik_proflaksis" gorm:"type:varchar(10)"`
	AntibiotikJam         		  string 	`json:"antibiotik_jam" gorm:"type:varchar(50)"`
	AntibiotikAlasan      		  string 	`json:"antibiotik_alasan" gorm:"type:text"`
	AntisipasiKejadianKritis	  string 	`json:"antisipasi_kejadian_kritis" gorm:"type:text"`
	ReviewSterilitas     	      string 	`json:"review_sterilitas" gorm:"type:varchar(10)"`
	ReviewTimAnestesi			  string 	`json:"review_tim_anestesi" gorm:"type:varchar(10)"`
	ReviewTimPerawat              string 	`json:"review_tim_perawat" gorm:"type:varchar(10)"`
	ProsedurTercatat      		  string 	`json:"prosedur_tercatat" gorm:"type:varchar(10)"`
	InstrumenJarumBenar   		  string 	`json:"instrumen_jarum_benar" gorm:"type:varchar(10)"`
	SpecimenLabel         		  string 	`json:"specimen_label" gorm:"type:varchar(10)"`
	MasalahPeralatan      		  string 	`json:"masalah_peralatan" gorm:"type:varchar(10)"`
	ReviewMasalahPemulihan		  string 	`json:"review_masalah_pemulihan" gorm:"type:text"`
	HalYangHarusDiperhatikan	  string 	`json:"hal_yang_harus_diperhatikan" gorm:"type:text"`
	TanggalTindakan				  string    `json:"tanggal_tindakan" gorm:"type:date"`
	PerawatOK     				  string    `json:"perawat_ok" gorm:"type:varchar(100)"`
	KdPerawat					  int       `json:"kd_perawat" gorm:"type:int"`
	PenataAnestesi 				  string    `json:"penata_anestesi" gorm:"type:varchar(100)"`
	NamaPetugasMedis			  string 	`json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis              string 	`json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis                int       `json:"kd_petugas_medis" gorm:"type:int"`
	CreatedAt      				  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt      				  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CheklistKeselamatanPasienCreate struct {
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	NamaPasien                  string    `json:"nama_pasien"`
	TanggalLahir                string    `json:"tanggal_lahir"`
	JenisKelamin                string    `json:"jenis_kelamin"`
	KdJenisKelamin              int       `json:"kd_jenis_kelamin"`
	IdentitasGelangPasien       string    `json:"identitas_gelang_pasien"`
	InformedConsentDokterBedah  string    `json:"informed_consent_dokter_bedah"`
	InformedConsentDokterAnestesi string  `json:"informed_consent_dokter_anestesi"`
	LokasiOperasi               string    `json:"lokasi_operasi"`
	SuratIzinOperasi            string    `json:"surat_izin_operasi"`
	LokasiOperasiTanda          string    `json:"lokasi_operasi_tanda"`
	PemeriksaanMesin            string    `json:"pemeriksaan_mesin"`
	PemeriksaanObatGas          string    `json:"pemeriksaan_obat_gas"`
	PemeriksaanOximetri         string    `json:"pemeriksaan_oximetri"`
	Alergi                      string    `json:"alergi"`
	AlergiKeterangan            string    `json:"alergi_keterangan"`
	ResikoAspirasi              string    `json:"resiko_aspirasi"`
	ResikoKehilanganDarah       string    `json:"resiko_kehilangan_darah"`
	IVLine                      string    `json:"iv_line"`
	RencanaAnestesi             string    `json:"rencana_anestesi"`
	KonfirmasiNamaPasien        string    `json:"konfirmasi_nama_pasien"`
	KonfirmasiProsedur          string    `json:"konfirmasi_prosedur"`
	KonfirmasiLokasiInsisi      string    `json:"konfirmasi_lokasi_insisi"`
	AntibiotikProflaksis        string    `json:"antibiotik_proflaksis"`
	AntibiotikJam               string    `json:"antibiotik_jam"`
	AntibiotikAlasan            string    `json:"antibiotik_alasan"`
	AntisipasiKejadianKritis    string    `json:"antisipasi_kejadian_kritis"`
	ReviewSterilitas            string    `json:"review_sterilitas"`
	ReviewTimAnestesi           string    `json:"review_tim_anestesi"`
	ReviewTimPerawat            string    `json:"review_tim_perawat"`
	ProsedurTercatat            string    `json:"prosedur_tercatat"`
	InstrumenJarumBenar         string    `json:"instrumen_jarum_benar"`
	SpecimenLabel               string    `json:"specimen_label"`
	MasalahPeralatan            string    `json:"masalah_peralatan"`
	ReviewMasalahPemulihan      string    `json:"review_masalah_pemulihan"`
	HalYangHarusDiperhatikan    string    `json:"hal_yang_harus_diperhatikan"`
	TanggalTindakan             string    `json:"tanggal_tindakan"`
	PerawatOK                   string    `json:"perawat_ok"`
	KdPerawat                   int       `json:"kd_perawat"`
	PenataAnestesi              string    `json:"penata_anestesi"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
	CreatedAt                   time.Time `json:"-"`
	UpdatedAt                   time.Time `json:"-"`
}
type CheklistKeselamatanPasienUpdate struct {
	ID                          string    `json:"id"`
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	NamaPasien                  string    `json:"nama_pasien"`
	TanggalLahir                string    `json:"tanggal_lahir"`
	JenisKelamin                string    `json:"jenis_kelamin"`
	KdJenisKelamin              int       `json:"kd_jenis_kelamin"`
	IdentitasGelangPasien       string    `json:"identitas_gelang_pasien"`
	InformedConsentDokterBedah  string    `json:"informed_consent_dokter_bedah"`
	InformedConsentDokterAnestesi string  `json:"informed_consent_dokter_anestesi"`
	LokasiOperasi               string    `json:"lokasi_operasi"`
	SuratIzinOperasi            string    `json:"surat_izin_operasi"`
	LokasiOperasiTanda          string    `json:"lokasi_operasi_tanda"`
	PemeriksaanMesin            string    `json:"pemeriksaan_mesin"`
	PemeriksaanObatGas          string    `json:"pemeriksaan_obat_gas"`
	PemeriksaanOximetri         string    `json:"pemeriksaan_oximetri"`
	Alergi                      string    `json:"alergi"`
	AlergiKeterangan            string    `json:"alergi_keterangan"`
	ResikoAspirasi              string    `json:"resiko_aspirasi"`
	ResikoKehilanganDarah       string    `json:"resiko_kehilangan_darah"`
	IVLine                      string    `json:"iv_line"`
	RencanaAnestesi             string    `json:"rencana_anestesi"`
	KonfirmasiNamaPasien        string    `json:"konfirmasi_nama_pasien"`
	KonfirmasiProsedur          string    `json:"konfirmasi_prosedur"`
	KonfirmasiLokasiInsisi      string    `json:"konfirmasi_lokasi_insisi"`
	AntibiotikProflaksis        string    `json:"antibiotik_proflaksis"`
	AntibiotikJam               string    `json:"antibiotik_jam"`
	AntibiotikAlasan            string    `json:"antibiotik_alasan"`
	AntisipasiKejadianKritis    string    `json:"antisipasi_kejadian_kritis"`
	ReviewSterilitas            string    `json:"review_sterilitas"`
	ReviewTimAnestesi           string    `json:"review_tim_anestesi"`
	ReviewTimPerawat            string    `json:"review_tim_perawat"`
	ProsedurTercatat            string    `json:"prosedur_tercatat"`
	InstrumenJarumBenar         string    `json:"instrumen_jarum_benar"`
	SpecimenLabel               string    `json:"specimen_label"`
	MasalahPeralatan            string    `json:"masalah_peralatan"`
	ReviewMasalahPemulihan      string    `json:"review_masalah_pemulihan"`
	HalYangHarusDiperhatikan    string    `json:"hal_yang_harus_diperhatikan"`
	TanggalTindakan             string    `json:"tanggal_tindakan"`
	PerawatOK                   string    `json:"perawat_ok"`
	KdPerawat                   int       `json:"kd_perawat"`
	PenataAnestesi              string    `json:"penata_anestesi"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
}
