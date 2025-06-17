package assesmenawalrehabmedis

import "time"

type AsesmenAwalRehabMedis struct {
	NomorOrder                         string    `json:"nomor_order" gorm:"type:text"`
	NoRegistrasi                       string    `json:"no_registrasi" gorm:"type:text"`
	NoSep                              string    `json:"no_sep" gorm:"type:text"`
	NoRm                               string    `json:"no_rm" gorm:"type:text"`
	JenisKelamin                       string    `json:"jenis_kelamin" gorm:"type:text"`
	CaraBayar                          string    `json:"cara_bayar" gorm:"type:text"`
	NamaPasien                         string    `json:"nama_pasien" gorm:"type:text"`
	KDDokter                           string    `json:"kd_dokter" gorm:"type:text"`
	NamaDokter                         string    `json:"nama_dokter" gorm:"type:text"`
	Anamnesa                           string    `json:"anamnesa" gorm:"type:text"`
	PemeriksaanFisikDanUjiFungsi       string    `json:"pemeriksaan_fisik_dan_uji_fungsi" gorm:"type:text"`
	KDDiagnosisMedis                   string    `json:"kd_diagnosis_medis" gorm:"type:text"`
	DiagnosisMedis                     string    `json:"diagnosis_medis" gorm:"type:text"`
	KdDiagnosisFungsi                  string    `json:"kd_diagnosis_fungsi" gorm:"type:text"`
	DiagnosisFungsi                    string    `json:"diagnosis_fungsi" gorm:"type:text"`
	PemeriksaanPenunjang               string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	TataLaksanaKpr                     string    `json:"tata_laksana_kpr" gorm:"type:text"`
	Anjuran                            string    `json:"anjuran" gorm:"type:text"`
	Evaluasi                           string    `json:"evaluasi" gorm:"type:text"`
	DeskripsiSuspekPenyakitAkibatKerja string    `json:"deskripsi_suspek_penyakit_akibat_kerja" gorm:"type:text"`
	SuspekPenyakitAkibatKerja          *bool     `json:"suspek_penyakit_akibat_kerja"`
	KDTataLaksanaKpr                   string    `json:"kd_tata_laksana_kpr"`
	StatusProgramTerapi                string    `json:"status_program_terapi" gorm:"type:text"`
	CreatedAt                          time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt                          time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type AsesmenAwalRehabMedisCreate struct {
	NoRegistrasi                       string `json:"no_registrasi" gorm:"type:text"`
	NoSep                              string `json:"no_sep" gorm:"type:text"`
	CaraBayar                          string `json:"cara_bayar" gorm:"type:text"`
	JenisKelamin                       string `json:"jenis_kelamin" gorm:"type:text"`
	NoRm                               string `json:"no_rm" gorm:"type:text"`
	NamaPasien                         string `json:"nama_pasien" gorm:"type:text"`
	KDDokter                           string `json:"kd_dokter" gorm:"type:text"`
	NamaDokter                         string `json:"nama_dokter" gorm:"type:text"`
	Anamnesa                           string `json:"anamnesa" gorm:"type:text"`
	PemeriksaanFisikDanUjiFungsi       string `json:"pemeriksaan_fisik_dan_uji_fungsi" gorm:"type:text"`
	KDDiagnosisMedis                   string `json:"kd_diagnosis_medis" gorm:"type:text"`
	DiagnosisMedis                     string `json:"diagnosis_medis" gorm:"type:text"`
	KdDiagnosisFungsi                  string `json:"kd_diagnosis_fungsi" gorm:"type:text"`
	DiagnosisFungsi                    string `json:"diagnosis_fungsi" gorm:"type:text"`
	PemeriksaanPenunjang               string `json:"pemeriksaan_penunjang" gorm:"type:text"`
	TataLaksanaKpr                     string `json:"tata_laksana_kpr" gorm:"type:text"`
	Anjuran                            string `json:"anjuran" gorm:"type:text"`
	Evaluasi                           string `json:"evaluasi" gorm:"type:text"`
	DeskripsiSuspekPenyakitAkibatKerja string `json:"deskripsi_suspek_penyakit_akibat_kerja" gorm:"type:text"`
	SuspekPenyakitAkibatKerja          *bool  `json:"suspek_penyakit_akibat_kerja"`
	StatusProgramTerapi                string `json:"status_program_terapi" gorm:"type:text"`
	Jenis                              string `json:"jenis" gorm:"type:text"`
	KDTataLaksanaKpr                   string `json:"kd_tata_laksana_kpr"`
}

type AsesmenAwalRehabMedisUpdate struct {
	NomorOrder                         string `json:"nomor_order" gorm:"type:text"`
	NoRegistrasi                       string `json:"no_registrasi" gorm:"type:text"`
	NoSep                              string `json:"no_sep" gorm:"type:text"`
	CaraBayar                          string `json:"cara_bayar" gorm:"type:text"`
	JenisKelamin                       string `json:"jenis_kelamin" gorm:"type:text"`
	NoRm                               string `json:"no_rm" gorm:"type:text"`
	NamaPasien                         string `json:"nama_pasien" gorm:"type:text"`
	KDDokter                           string `json:"kd_dokter" gorm:"type:text"`
	NamaDokter                         string `json:"nama_dokter" gorm:"type:text"`
	Anamnesa                           string `json:"anamnesa" gorm:"type:text"`
	PemeriksaanFisikDanUjiFungsi       string `json:"pemeriksaan_fisik_dan_uji_fungsi" gorm:"type:text"`
	KDDiagnosisMedis                   string `json:"kd_diagnosis_medis" gorm:"type:text"`
	DiagnosisMedis                     string `json:"diagnosis_medis" gorm:"type:text"`
	KdDiagnosisFungsi                  string `json:"kd_diagnosis_fungsi" gorm:"type:text"`
	DiagnosisFungsi                    string `json:"diagnosis_fungsi" gorm:"type:text"`
	PemeriksaanPenunjang               string `json:"pemeriksaan_penunjang" gorm:"type:text"`
	TataLaksanaKpr                     string `json:"tata_laksana_kpr" gorm:"type:text"`
	Anjuran                            string `json:"anjuran" gorm:"type:text"`
	Evaluasi                           string `json:"evaluasi" gorm:"type:text"`
	DeskripsiSuspekPenyakitAkibatKerja string `json:"deskripsi_suspek_penyakit_akibat_kerja" gorm:"type:text"`
	SuspekPenyakitAkibatKerja          *bool  `json:"suspek_penyakit_akibat_kerja"`
	StatusProgramTerapi                string `json:"status_program_terapi" gorm:"type:text"`
	KDTataLaksanaKpr                   string `json:"kd_tata_laksana_kpr"`
}

type TerapiPasienRehabMedis struct {
	ID    string `json:"id"`
	NoSep string `json:"no_sep" gorm:"type:text"`
	// Status        string    `json:"status" gorm:"type:text"`
	NomorOrder    string    `json:"nomor_order" gorm:"type:text"`
	Tanggal       string    `json:"tanggal" gorm:"type:text"`
	KdProgram     string    `json:"kd_program"`
	Program       string    `json:"program"`
	KDPetugas     int64     `json:"kd_petugas"`
	NamaPetugas   string    `json:"nama_petugas"`
	HasilDiDapat  string    `json:"hasil_di_dapat"`
	Kesimpulan    string    `json:"kesimpulan"`
	Rekomendasi   string    `json:"rekomendasi"`
	DilakukanOleh string    `json:"dilakukan_oleh"`
	CreatedAt     time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type TerapiPasienRehabMedisCreate struct {
	NoSep         string    `json:"no_sep" gorm:"type:text"`
	NomorOrder    string    `json:"nomor_order" gorm:"type:text"`
	Tanggal       string    `json:"tanggal" gorm:"type:text"`
	KdProgram     string    `json:"kd_program"`
	Program       string    `json:"program"`
	KDPetugas     int64     `json:"kd_petugas"`
	NamaPetugas   string    `json:"nama_petugas"`
	DilakukanOleh string    `json:"dilakukan_oleh"`
	CreatedAt     time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type TerapiPasienRehabMedisUpdate struct {
	ID            string    `json:"id"`
	NoSep         string    `json:"no_sep" gorm:"type:text"`
	NomorOrder    string    `json:"nomor_order" gorm:"type:text"`
	NoRm          string    `json:"no_rm" gorm:"type:text"`
	Tanggal       string    `json:"tanggal" gorm:"type:text"`
	KdProgram     string    `json:"kd_program"`
	Program       string    `json:"program"`
	KDPetugas     int64     `json:"kd_petugas"`
	NamaPetugas   string    `json:"nama_petugas"`
	DilakukanOleh string    `json:"dilakukan_oleh"`
	CreatedAt     time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type TerapiPasienRehabMedisUpdateHasil struct {
	ID           string `json:"id"`
	HasilDiDapat string `json:"hasil_di_dapat"`
	Kesimpulan   string `json:"kesimpulan"`
	Rekomendasi  string `json:"rekomendasi"`
}

type TerapiPasienRehabMedisUpdateStatus struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}
