package formulir_rj_fisik_rehab

import "time"

type LayananKedokteranFisikDanRehabilitasiMcu struct {
	ID                         string    `json:"id" gorm:"primaryKey;type:varchar(50);column:id"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(255);column:no_registrasi"`
	TanggalKunjungan           string    `json:"tanggal_kunjungan" gorm:"type:date;column:tanggal_kunjungan"`
	NoRM                       string    `json:"no_rm" gorm:"type:varchar(255);column:no_rm"`
	NamaPasien                 string    `json:"nama_pasien" gorm:"type:varchar(255);column:nama_pasien"`
	TanggalLahir               string    `json:"tanggal_lahir" gorm:"type:date;column:tanggal_lahir"`
	Alamat                     string    `json:"alamat" gorm:"type:text;column:alamat"`
	NoTelpHP                   string    `json:"telp_hp" gorm:"type:varchar(20);column:telp_hp"`
	IdItem 					   string 	 `json:"id_item" gorm:"type:varchar(255);column:id_item"`
	HubunganTertanggung        string    `json:"hubungan_tertanggung" gorm:"type:varchar(255);column:hubungan_tertanggung"`
	TanggalPelayanan           string    `json:"tanggal_pelayanan" gorm:"type:date;column:tanggal_pelayanan"`
	Anamnesa                   string    `json:"anamnesa" gorm:"type:text;column:anamnesa"`
	PemeriksaanFisikUjiFungsi  string    `json:"pemeriksaan_fisik_uji_fungsi" gorm:"type:text;column:pemeriksaan_fisik_uji_fungsi"`
	DiagnosisMedisICD10        string    `json:"diagnosis_medis_icd10" gorm:"type:varchar(255);column:diagnosis_medis_icd10"`
	DiagnosisFungsiICD10       string    `json:"diagnosis_fungsi_icd10" gorm:"type:varchar(255);column:diagnosis_fungsi_icd10"`
	PemeriksaanPenunjang       string    `json:"pemeriksaan_penunjang" gorm:"type:text;column:pemeriksaan_penunjang"`
	TatalaksanaKFRICD9CM       string    `json:"tatalaksana_kfr_icd9_cm" gorm:"type:text;column:tatalaksana_kfr_icd9_cm"`
	Anjuran                    string    `json:"anjuran" gorm:"type:text;column:anjuran"`
	Evaluasi                   string    `json:"evaluasi" gorm:"type:text;column:evaluasi"`
	SuspekPenyakitAkibatKerja  string    `json:"suspek_penyakit_akibat_kerja" gorm:"type:varchar(5);column:suspek_penyakit_akibat_kerja"`
	KdPetugasMedis             string    `json:"kd_petugas_medis" gorm:"type:varchar(50);column:kd_petugas_medis"`
	NamaPetugasMedis           string    `json:"nama_petugas_medis" gorm:"type:varchar(255);column:nama_petugas_medis"`
	TipePetugasMedis           string    `json:"tipe_petugas_medis" gorm:"type:varchar(50);column:tipe_petugas_medis"`
	NamaPasienTtd              string    `json:"nama_pasien_ttd" gorm:"type:varchar(255);column:nama_pasien_ttd"`
	NamaDokterSpKFR            string    `json:"nama_dokter_spkfr" gorm:"type:varchar(255);column:nama_dokter_spkfr"`
	KdDokterSpKFR              int       `json:"kd_dokter_spkfr" gorm:"type:int;column:kd_dokter_spkfr"`
	NIPDokterSpKFR             string    `json:"nip_dokter_spkfr" gorm:"type:varchar(255);column:nip_dokter_spkfr"`
	TempatTtd                  string    `json:"tempat_ttd" gorm:"type:varchar(255);column:tempat_ttd"`
	TanggalTtd                 string    `json:"tanggal_ttd" gorm:"type:date;column:tanggal_ttd"`
	HasilUmumMCU               string    `json:"hasil_umum_mcu" gorm:"typevarchar(255);column:hasil_umum_mcu"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LayananKedokteranFisikDanRehabilitasiMcuCreate struct {
	NoRegistrasi              string    `json:"no_registrasi"`
	TanggalKunjungan          string    `json:"tanggal_kunjungan"`
	NoRM                      string    `json:"no_rm"`
	NamaPasien                string    `json:"nama_pasien"`
	TanggalLahir              string    `json:"tanggal_lahir"`
	Alamat                    string    `json:"alamat"`
	NoTelpHP                  string    `json:"telp_hp"`
	IdItem 					  string 	`json:"id_item"`
	HubunganTertanggung       string    `json:"hubungan_tertanggung"`
	TanggalPelayanan          string    `json:"tanggal_pelayanan"`
	Anamnesa                  string    `json:"anamnesa"`
	PemeriksaanFisikUjiFungsi string    `json:"pemeriksaan_fisik_uji_fungsi"`
	DiagnosisMedisICD10       string    `json:"diagnosis_medis_icd10"`
	DiagnosisFungsiICD10      string    `json:"diagnosis_fungsi_icd10"`
	PemeriksaanPenunjang      string    `json:"pemeriksaan_penunjang"`
	TatalaksanaKFRICD9CM      string    `json:"tatalaksana_kfr_icd9_cm"`
	Anjuran                   string    `json:"anjuran"`
	Evaluasi                  string    `json:"evaluasi"`
	SuspekPenyakitAkibatKerja string    `json:"suspek_penyakit_akibat_kerja"`
	KdPetugasMedis            string    `json:"kd_petugas_medis"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis"`
	NamaPasienTtd             string    `json:"nama_pasien_ttd"`
	NamaDokterSpKFR           string    `json:"nama_dokter_spkfr"`
	KdDokterSpKFR             int       `json:"kd_dokter_spkfr"`
	NIPDokterSpKFR            string    `json:"nip_dokter_spkfr"`
	TempatTtd                 string    `json:"tempat_ttd"`
	TanggalTtd                string    `json:"tanggal_ttd"`
	HasilUmumMCU              string    `json:"hasil_umum_mcu"`
	
}

type LayananKedokteranFisikDanRehabilitasiMcuUpdate struct {
	ID                        string    `json:"id"`
	NoRegistrasi              string    `json:"no_registrasi"`
	TanggalKunjungan          string    `json:"tanggal_kunjungan"`
	NoRM                      string    `json:"no_rm"`
	NamaPasien                string    `json:"nama_pasien"`
	TanggalLahir              string    `json:"tanggal_lahir"`
	Alamat                    string    `json:"alamat"`
	NoTelpHP                  string    `json:"telp_hp"`
	IdItem 					  string 	`json:"id_item"`
	HubunganTertanggung       string    `json:"hubungan_tertanggung"`
	TanggalPelayanan          string    `json:"tanggal_pelayanan"`
	Anamnesa                  string    `json:"anamnesa"`
	PemeriksaanFisikUjiFungsi string    `json:"pemeriksaan_fisik_uji_fungsi"`
	DiagnosisMedisICD10       string    `json:"diagnosis_medis_icd10"`
	DiagnosisFungsiICD10      string    `json:"diagnosis_fungsi_icd10"`
	PemeriksaanPenunjang      string    `json:"pemeriksaan_penunjang"`
	TatalaksanaKFRICD9CM      string    `json:"tatalaksana_kfr_icd9_cm"`
	Anjuran                   string    `json:"anjuran"`
	Evaluasi                  string    `json:"evaluasi"`
	SuspekPenyakitAkibatKerja string    `json:"suspek_penyakit_akibat_kerja"`
	KdPetugasMedis            string    `json:"kd_petugas_medis"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis"`
	NamaPasienTtd             string    `json:"nama_pasien_ttd"`
	NamaDokterSpKFR           string    `json:"nama_dokter_spkfr"`
	KdDokterSpKFR             int       `json:"kd_dokter_spkfr"`
	NIPDokterSpKFR            string    `json:"nip_dokter_spkfr"`
	TempatTtd                 string    `json:"tempat_ttd"`
	TanggalTtd                string    `json:"tanggal_ttd"`
	HasilUmumMCU              string    `json:"hasil_umum_mcu"`
}


