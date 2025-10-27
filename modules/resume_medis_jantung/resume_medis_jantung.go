package resumemedisjantung

import "time"

type ResumeMedisJantung struct {
	ID      	             string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama    	             string    `json:"nama" gorm:"type:varchar(100)"`
	NoRM    	             string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi  	         string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TglLahir	             string    `json:"tgl_lahir" gorm:"type:varchar(20)"`  
	JenisKelamin       	     string    `json:"jenis_kelamin" gorm:"type:varchar(10)"` 
	KdJenisKelamin           int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	TglMasuk                 string    `json:"tgl_masuk" gorm:"type:varchar(20)"`
	TglKeluar      	         string    `json:"tgl_keluar" gorm:"type:varchar(20)"`
	Ruangan         	     string    `json:"ruangan" gorm:"type:varchar(100)"`
	PenanggungPembayaran	 string    `json:"penanggung_pembayaran" gorm:"type:varchar(100)"`
	DiagnosisMasalahMasuk	 string    `json:"diagnosis_masalah_masuk" gorm:"type:text"`
	RiwayatPenyakit          string    `json:"riwayat_penyakit" gorm:"type:text"`
	PemeriksaanFisik    	 string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	PemeriksaanPenunjang 	 string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	TerapiSelamaDirumahSakit string    `json:"terapi_selama_dirumah_sakit" gorm:"type:text"`
	HasilKonsultasi          string    `json:"hasil_konsultasi" gorm:"type:text"`
	DiagnosisUtama			 string    `json:"diagnosis_utama" gorm:"type:text"`
	ICD10Utama			     string    `json:"icd10_utama" gorm:"type:varchar(50)"`
	DiagnosisSekunder1       string    `json:"diagnosis_sekunder_1" gorm:"column:diagnosis_sekunder_1;type:text"`
	DiagnosisSekunder2       string    `json:"diagnosis_sekunder_2" gorm:"column:diagnosis_sekunder_2;type:text"`
	DiagnosisSekunder3       string    `json:"diagnosis_sekunder_3" gorm:"column:diagnosis_sekunder_3;type:text"`
	DiagnosisSekunder4  	 string    `json:"diagnosis_sekunder_4" gorm:"column:diagnosis_sekunder_4;type:text"`
	ICD10Sekunder1     	     string    `json:"icd10_sekunder_1" gorm:"column:icd10_sekunder_1;type:varchar(50)"`
	ICD10Sekunder2    	     string    `json:"icd10_sekunder_2" gorm:"column:icd10_sekunder_2;type:varchar(50)"`
	ICD10Sekunder3    	     string    `json:"icd10_sekunder_3" gorm:"column:icd10_sekunder_3;type:varchar(50)"`
	ICD10Sekunder4    	     string    `json:"icd10_sekunder_4" gorm:"column:icd10_sekunder_4;type:varchar(50)"`
	TindakanProsedur1  		 string    `json:"tindakan_prosedur_1" gorm:"column:tindakan_prosedur_1;type:text"`
	TindakanProsedur2  		 string    `json:"tindakan_prosedur_2" gorm:"column:tindakan_prosedur_2;type:text"`
	ICD9Tindakan1      		 string    `json:"icd9_tindakan_1" gorm:"column:icd9_tindakan_1;type:varchar(50)"`
	ICD9Tindakan2      		 string	   `json:"icd9_tindakan_2" gorm:"column:icd9_tindakan_2;type:varchar(50)"`
	Pengobatan               string    `json:"pengobatan" gorm:"type:text"`
	Alergi                   string    `json:"alergi" gorm:"type:text"`
	HasilLabBelumSelesai     string    `json:"hasil_lab_belum_selesai" gorm:"type:text"`
	Diet                     string    `json:"diet" gorm:"type:text"`
	Instruksi                string    `json:"instruksi" gorm:"type:text"`
	KondisiWaktuKeluar       string	   `json:"kondisi_waktu_keluar" gorm:"type:text"`
	PengobatanDilanjutkan    string    `json:"pengobatan_dilanjutkan" gorm:"type:text"`
	TanggalKontrolPoliklinik string    `json:"tanggal_kontrol_poliklinik" gorm:"type:varchar(20)"`
	NamaObat1        	     string    `json:"nama_obat_1" gorm:"column:nama_obat_1;type:varchar(100)"`
	Jumlah1         	     int       `json:"jumlah_1" gorm:"column:jumlah_1;type:int"`
	Dosis1          	     string    `json:"dosis_1" gorm:"column:dosis_1;type:varchar(50)"`
	Frekuensi1       	     string    `json:"frekuensi_1" gorm:"column:frekuensi_1;type:varchar(50)"`
	CaraPemberianObat1		 string    `json:"cara_pemberian_obat_1" gorm:"column:cara_pemberian_obat_1;type:varchar(100)"`
	NamaObat2          		 string	   `json:"nama_obat_2" gorm:"column:nama_obat_2;type:varchar(100)"`
	Jumlah2            		 int       `json:"jumlah_2" gorm:"column:jumlah_2;type:int"`
	Dosis2             		 string    `json:"dosis_2" gorm:"column:dosis_2;type:varchar(50)"`
	Frekuensi2            	 string	   `json:"frekuensi_2" gorm:"column:frekuensi_2;type:varchar(50)"`
	CaraPemberianObat2 	  	 string	   `json:"cara_pemberian_obat_2" gorm:"column:cara_pemberian_obat_2;type:varchar(100)"`
	TtdPasien             	 string    `json:"ttd_pasien" gorm:"type:text"`
	TtdKeluargaPasien     	 string    `json:"ttd_keluarga_pasien" gorm:"type:text"`
	DokterPenanggungJawab 	 string    `json:"dokter_penanggung_jawab" gorm:"type:varchar(100)"`
	KdDokter              	 int       `json:"kd_dokter" gorm:"type:int"`
	TanggalDibuat         	 string    `json:"tanggal_dibuat" gorm:"type:varchar(20)"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}

type ResumeMedisJantungCreate struct {
	Nama                     string    `json:"nama"`
	NoRM                     string    `json:"no_rm"`
	NoRegistrasi  	         string    `json:"no_registrasi"`
	TglLahir                 string    `json:"tgl_lahir"`              
	JenisKelamin             string    `json:"jenis_kelamin"`          
	KdJenisKelamin           int       `json:"kd_jenis_kelamin"`
	TglMasuk                 string    `json:"tgl_masuk"`
	TglKeluar                string    `json:"tgl_keluar"`
	Ruangan                  string    `json:"ruangan"`
	PenanggungPembayaran     string    `json:"penanggung_pembayaran"`
	DiagnosisMasalahMasuk    string    `json:"diagnosis_masalah_masuk"`
	RiwayatPenyakit          string    `json:"riwayat_penyakit"`
	PemeriksaanFisik         string    `json:"pemeriksaan_fisik"`
	PemeriksaanPenunjang     string    `json:"pemeriksaan_penunjang"`
	TerapiSelamaDirumahSakit string   `json:"terapi_selama_dirumah_sakit"`
	HasilKonsultasi          string    `json:"hasil_konsultasi"`
	DiagnosisUtama           string    `json:"diagnosis_utama"`
	ICD10Utama               string    `json:"icd10_utama"`
	DiagnosisSekunder1       string    `json:"diagnosis_sekunder_1"`
	DiagnosisSekunder2       string    `json:"diagnosis_sekunder_2"`
	DiagnosisSekunder3       string    `json:"diagnosis_sekunder_3"`
	DiagnosisSekunder4       string    `json:"diagnosis_sekunder_4"`
	ICD10Sekunder1           string    `json:"icd10_sekunder_1"`
	ICD10Sekunder2           string    `json:"icd10_sekunder_2"`
	ICD10Sekunder3           string    `json:"icd10_sekunder_3"`
	ICD10Sekunder4           string    `json:"icd10_sekunder_4"`
	TindakanProsedur1        string    `json:"tindakan_prosedur_1"`
	TindakanProsedur2        string    `json:"tindakan_prosedur_2"`
	ICD9Tindakan1            string    `json:"icd9_tindakan_1"`
	ICD9Tindakan2            string    `json:"icd9_tindakan_2"`
	Pengobatan               string    `json:"pengobatan"`
	Alergi                   string    `json:"alergi"`
	HasilLabBelumSelesai     string    `json:"hasil_lab_belum_selesai"`
	Diet                     string    `json:"diet"`
	Instruksi                string    `json:"instruksi"`
	KondisiWaktuKeluar       string    `json:"kondisi_waktu_keluar"`
	PengobatanDilanjutkan    string    `json:"pengobatan_dilanjutkan"`
	TanggalKontrolPoliklinik string   `json:"tanggal_kontrol_poliklinik"`
	NamaObat1                string    `json:"nama_obat_1"`
	Jumlah1                  int       `json:"jumlah_1"`
	Dosis1                   string    `json:"dosis_1"`
	Frekuensi1               string    `json:"frekuensi_1"`
	CaraPemberianObat1       string    `json:"cara_pemberian_obat_1"`
	NamaObat2                string    `json:"nama_obat_2"`
	Jumlah2                  int       `json:"jumlah_2"`
	Dosis2                   string    `json:"dosis_2"`
	Frekuensi2               string    `json:"frekuensi_2"`
	CaraPemberianObat2       string    `json:"cara_pemberian_obat_2"`
	TtdPasien                string    `json:"ttd_pasien"`
	TtdKeluargaPasien        string    `json:"ttd_keluarga_pasien"`
	DokterPenanggungJawab    string    `json:"dokter_penanggung_jawab"`
	KdDokter                 int       `json:"kd_dokter"`
	TanggalDibuat            string    `json:"tanggal_dibuat"`
}


type ResumeMedisJantungUpdate struct {
	ID                       string    `json:"id"`
	Nama                     string    `json:"nama"`
	NoRegistrasi  	         string    `json:"no_registrasi"`
	NoRM                     string    `json:"no_rm"`
	TglLahir                 string    `json:"tgl_lahir"`              
	JenisKelamin             string    `json:"jenis_kelamin"`          
	KdJenisKelamin           int       `json:"kd_jenis_kelamin"`
	TglMasuk                 string    `json:"tgl_masuk"`
	TglKeluar                string    `json:"tgl_keluar"`
	Ruangan                  string    `json:"ruangan"`
	PenanggungPembayaran     string    `json:"penanggung_pembayaran"`
	DiagnosisMasalahMasuk    string    `json:"diagnosis_masalah_masuk"`
	RiwayatPenyakit          string    `json:"riwayat_penyakit"`
	PemeriksaanFisik         string    `json:"pemeriksaan_fisik"`
	PemeriksaanPenunjang     string    `json:"pemeriksaan_penunjang"`
	TerapiSelamaDirumahSakit string    `json:"terapi_selama_dirumah_sakit"`
	HasilKonsultasi          string    `json:"hasil_konsultasi"`
	DiagnosisUtama           string    `json:"diagnosis_utama"`
	ICD10Utama               string    `json:"icd10_utama"`
	DiagnosisSekunder1       string    `json:"diagnosis_sekunder_1"`
	DiagnosisSekunder2       string    `json:"diagnosis_sekunder_2"`
	DiagnosisSekunder3       string    `json:"diagnosis_sekunder_3"`
	DiagnosisSekunder4       string    `json:"diagnosis_sekunder_4"`
	ICD10Sekunder1           string    `json:"icd10_sekunder_1"`
	ICD10Sekunder2           string    `json:"icd10_sekunder_2"`
	ICD10Sekunder3           string    `json:"icd10_sekunder_3"`
	ICD10Sekunder4           string    `json:"icd10_sekunder_4"`
	TindakanProsedur1        string    `json:"tindakan_prosedur_1"`
	TindakanProsedur2        string    `json:"tindakan_prosedur_2"`
	ICD9Tindakan1            string    `json:"icd9_tindakan_1"`
	ICD9Tindakan2            string    `json:"icd9_tindakan_2"`
	Pengobatan               string    `json:"pengobatan"`
	Alergi                   string    `json:"alergi"`
	HasilLabBelumSelesai     string    `json:"hasil_lab_belum_selesai"`
	Diet                     string    `json:"diet"`
	Instruksi                string    `json:"instruksi"`
	KondisiWaktuKeluar       string    `json:"kondisi_waktu_keluar"`
	PengobatanDilanjutkan    string    `json:"pengobatan_dilanjutkan"`
	TanggalKontrolPoliklinik string   `json:"tanggal_kontrol_poliklinik"`
	NamaObat1                string    `json:"nama_obat_1"`
	Jumlah1                  int       `json:"jumlah_1"`
	Dosis1                   string    `json:"dosis_1"`
	Frekuensi1               string    `json:"frekuensi_1"`
	CaraPemberianObat1       string    `json:"cara_pemberian_obat_1"`
	NamaObat2                string    `json:"nama_obat_2"`
	Jumlah2                  int       `json:"jumlah_2"`
	Dosis2                   string    `json:"dosis_2"`
	Frekuensi2               string    `json:"frekuensi_2"`
	CaraPemberianObat2       string    `json:"cara_pemberian_obat_2"`
	TtdPasien                string    `json:"ttd_pasien"`
	TtdKeluargaPasien        string    `json:"ttd_keluarga_pasien"`
	DokterPenanggungJawab    string    `json:"dokter_penanggung_jawab"`
	KdDokter                 int       `json:"kd_dokter"`
	TanggalDibuat            string    `json:"tanggal_dibuat"`
}
