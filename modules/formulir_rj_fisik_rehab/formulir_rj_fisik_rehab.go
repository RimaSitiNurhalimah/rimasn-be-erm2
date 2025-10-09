package formulir_rjkfr

import (
	"time"
)


type FormulirRJKFR struct {
	// --- Umum & Metadata ---
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(50);column:id"`
	NoRegistrasi string    `json:"no_registrasi" gorm:"type:varchar(100);column:no_registrasi"`
	TglKunjungan string    `json:"tanggal_kunjungan" gorm:"type:date;column:tanggal_kunjungan"`
	
	// --- Bagian I: Diisi oleh Pasien / Peserta ---
	NoRM        string    `json:"no_rm" gorm:"type:varchar(50);column:no_rm"`
	NamaPasien  string    `json:"nama_pasien" gorm:"type:varchar(100);column:nama_pasien"`
	TglLahir    string    `json:"tanggal_lahir" gorm:"type:date;column:tanggal_lahir"`
	Alamat      string    `json:"alamat" gorm:"type:text;column:alamat"`
	TelpHP      string    `json:"telp_hp" gorm:"type:varchar(20);column:telp_hp"`
	HubunganTertanggung string    `json:"hubungan_tertanggung" gorm:"type:varchar(20);column:hubungan_tertanggung"` // Suami/Istri, Anak, Lainnya
	KdHubunganTertanggung int    `json:"kd_hubungan_tertanggung" gorm:"type:int;column:kd_hubungan_tertanggung"` 

	// --- Bagian II: Diisi oleh Dokter SpKFR ---
	TglPelayanan string    `json:"tanggal_pelayanan" gorm:"type:date;column:tanggal_pelayanan"`

	// Status Checkbox Pelayanan (menggunakan string 'Ya'/'Tidak' atau '1'/'0')
	Anamnesa        string    `json:"anamnesa" gorm:"type:varchar(5);column:anamnesa"`
	PemeriksaanFisik string    `json:"pemeriksaan_fisik_uji_fungsi" gorm:"type:varchar(5);column:pemeriksaan_fisik_uji_fungsi"`
	DiagnosisMedis string    `json:"diagnosis_medis" gorm:"type:varchar(5);column:diagnosis_medis"` // (ICD-10)
	DiagnosisFungsi string    `json:"diagnosis_fungsi" gorm:"type:varchar(5);column:diagnosis_fungsi"` // (ICD-10)
	PemeriksaanPenunjang string    `json:"pemeriksaan_penunjang" gorm:"type:varchar(5);column:pemeriksaan_penunjang"`
	TatalaksanaKFR string    `json:"tatalaksana_kfr" gorm:"type:varchar(5);column:tatalaksana_kfr"` // (ICD-9 CM)

	// Detail Input
	DetailAnamnesa string    `json:"detail_anamnesa" gorm:"type:text;column:detail_anamnesa"`
	DetailPemeriksaanFisik string `json:"detail_pemeriksaan_fisik" gorm:"type:text;column:detail_pemeriksaan_fisik"`
	KodeICD10_Medis string    `json:"kode_icd10_medis" gorm:"type:varchar(50);column:kode_icd10_medis"`
	KodeICD10_Fungsi string    `json:"kode_icd10_fungsi" gorm:"type:varchar(50);column:kode_icd10_fungsi"`
	DetailPemeriksaanPenunjang string `json:"detail_pemeriksaan_penunjang" gorm:"type:text;column:detail_pemeriksaan_penunjang"`
	KodeICD9CM_KFR string    `json:"kode_icd9cm_kfr" gorm:"type:varchar(50);column:kode_icd9cm_kfr"`

	Anjuran         string    `json:"anjuran" gorm:"type:text;column:anjuran"`
	Evaluasi        string    `json:"evaluasi" gorm:"type:text;column:evaluasi"`
	SuspekPenyakitAkibatKerja string `json:"suspek_penyakit_akibat_kerja" gorm:"type:varchar(5);column:suspek_penyakit_akibat_kerja"` // Ya/Tidak
	KetSuspek       string    `json:"keterangan_suspek" gorm:"type:varchar(100);column:keterangan_suspek"` // Ya (...)

	// --- Tanda Tangan ---
	NamaPasienTtd   string    `json:"nama_pasien_ttd" gorm:"type:varchar(100);column:nama_pasien_ttd"`
	NamaDokterSpKFR string    `json:"nama_dokter_spkfr" gorm:"type:varchar(100);column:nama_dokter_spkfr"`
	NIPDokterSpKFR  string    `json:"nip_dokter_spkfr" gorm:"type:varchar(50);column:nip_dokter_spkfr"`
	TempatTtd       string    `json:"tempat_ttd" gorm:"type:varchar(50);column:tempat_ttd"`
	TanggalTtd      string    `json:"tanggal_ttd" gorm:"type:date;column:tanggal_ttd"`
	
	// --- Waktu (standar) ---
	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

