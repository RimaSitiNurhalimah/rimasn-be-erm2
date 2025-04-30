package assesmenawalrehabmedis

type AsesmenAwalRehabMedis struct {
	NoRegistrasi                       string `json:"no_registrasi"`
	NoRm                               string `json:"no_rm"`
	KDDokter                           string `json:"kd_dokter"`
	NamaDokter                         string `json:"nama_dokter"`
	NomorOrder                         string `json:"nomor_order"`
	Anamnesa                           string `json:"anamnesa"`
	PemeriksaanFisikDanUjiFungsi       string `json:"pemeriksaan_fisik_dan_uji_fungsi"`
	KDDiagnosisMedis                   string `json:"kd_diagnosis_medis"`
	DiagnosisMedis                     string `json:"diagnosis_medis"`
	KdDiagnosisFungsi                  string `json:"kd_diagnosis_fungsi"`
	DiagnosisFungsi                    string `json:"diagnosis_fungsi"`
	PemeriksaanPenunjang               string `json:"pemeriksaan_penunjang"`
	TataLaksanaKpr                     string `json:"tata_laksana_kpr"`
	Anjuran                            string `json:"anjuran"`
	Evaluasi                           string `json:"evaluasi"`
	DeskripsiSuspekPenyakitAkibatKerja string `json:"deskripsi_suspek_penyakit_akibat_kerja"`
	SuspekPenyakitAkibatKerja          string `json:"suspek_penyakit_akibat_kerja"`
}
