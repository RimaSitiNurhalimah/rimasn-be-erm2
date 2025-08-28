package pemeriksaanfungsi_faal_paru

import (
	"time"
)

type PemeriksaanFungsiFaalParu struct {
	ID string `json:"id" gorm:"primaryKey;type:varchar(20)"`

	// Header
	Nama           string `json:"nama" gorm:"type:varchar(100)"`
	NoRm           string `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi   string `json:"no_registrasi" gorm:"type:varchar(20)"`
	TglLahir       string `json:"tgl_lahir" gorm:"type:varchar(10)"`
	JenisKelamin   string `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	TglPemeriksaan string `json:"tgl_pemeriksaan" gorm:"type:varchar(10)"`
	JamPemeriksaan string `json:"jam_pemeriksaan" gorm:"type:varchar(8)"`
	Ruangan        string `json:"ruangan" gorm:"type:varchar(50)"`
	DiagnosaKlinik string `json:"diagnosa_klinik" gorm:"type:text"`
	IndikasiSpiro  string `json:"indikasi_spiro" gorm:"type:text"`
	Spirometri     string `json:"spirometri" gorm:"type:varchar(100)"`

	// Section 1: Identitas
	IdentitasPendidikan string `json:"identitas_pendidikan" gorm:"type:varchar(100)"`
	IdentitasPekerjaan  string `json:"identitas_pekerjaan" gorm:"type:varchar(100)"`
	IdentitasAgama      string `json:"identitas_agama" gorm:"type:varchar(50)"`
	IdentitasSuku       string `json:"identitas_suku" gorm:"type:varchar(50)"`
	IdentitasGolDarah   string `json:"identitas_gol_darah" gorm:"type:varchar(10)"`
	IdentitasAlamat     string `json:"identitas_alamat" gorm:"type:text"`

	// Section 2: Data Fisik
	Bb            string `json:"bb" gorm:"type:varchar(20)"`
	PbTb          string `json:"pb_tb" gorm:"type:varchar(20)"`
	Lk            string `json:"lk" gorm:"type:varchar(20)"`
	PredictedVcKv string `json:"predicted_vc_kv" gorm:"type:varchar(20)"`
	PredictedMvv  string `json:"predicted_mvv" gorm:"type:varchar(20)"`

	// Section 3: Hasil Pemeriksaan
	HasilSpirometri                string `json:"hasil_spirometri" gorm:"type:varchar(100)"`
	HasilKapasitasVitalValue       string `json:"hasil_kapasitas_vital_value" gorm:"type:varchar(20)"`
	HasilKapasitasVitalPersen      string `json:"hasil_kapasitas_vital_persen" gorm:"type:varchar(20)"`
	HasilKapasitasVitalPaksaValue  string `json:"hasil_kapasitas_vital_paksa_value" gorm:"type:varchar(20)"`
	HasilKapasitasVitalPaksaPersen string `json:"hasil_kapasitas_vital_paksa_persen" gorm:"type:varchar(20)"`
	HasilVep12Value                string `json:"hasil_vep1_2_value" gorm:"type:varchar(20)"`
	HasilVep12Persen               string `json:"hasil_vep1_2_persen" gorm:"type:varchar(20)"`
	HasilVep1Value                 string `json:"hasil_vep1_value" gorm:"type:varchar(20)"`
	HasilVep1Persen                string `json:"hasil_vep1_persen" gorm:"type:varchar(20)"`
	HasilVrp3Value                 string `json:"hasil_vrp3_value" gorm:"type:varchar(20)"`
	HasilVrp3Persen                string `json:"hasil_vrp3_persen" gorm:"type:varchar(20)"`
	HasilArusTengahEkspMaksValue   string `json:"hasil_arus_tengah_eksp_maks_value" gorm:"type:varchar(20)"`
	HasilArusTengahEkspMaksPersen  string `json:"hasil_arus_tengah_eksp_maks_persen" gorm:"type:varchar(20)"`
	HasilArusPuncakEkspMaksValue   string `json:"hasil_arus_puncak_eksp_maks_value" gorm:"type:varchar(20)"`
	HasilArusPuncakEkspMaksPersen  string `json:"hasil_arus_puncak_eksp_maks_persen" gorm:"type:varchar(20)"`
	HasilKapasitasNapasMaksValue   string `json:"hasil_kapasitas_napas_maks_value" gorm:"type:varchar(20)"`
	HasilKapasitasNapasMaksPersen  string `json:"hasil_kapasitas_napas_maks_persen" gorm:"type:varchar(20)"`
	HasilVolumeNapas1MenitValue    string `json:"hasil_volume_napas_1_menit_value" gorm:"type:varchar(20)"`
	HasilVolumeNapas1MenitPersen   string `json:"hasil_volume_napas_1_menit_persen" gorm:"type:varchar(20)"`
	HasilFrekuensiNapasValue       string `json:"hasil_frekuensi_napas_value" gorm:"type:varchar(20)"`
	HasilVolumeNapasValue          string `json:"hasil_volume_napas_value" gorm:"type:varchar(20)"`
	HasilVentilasiO2Value          string `json:"hasil_ventilasi_o2_value" gorm:"type:varchar(20)"`
	HasilEkuivalenVentilasiO2Value string `json:"hasil_ekuivalen_ventilasi_o2_value" gorm:"type:varchar(20)"`

	// Section 4: Kesimpulan dan Anjuran
	KesimpulanDalamBatasNormal       bool   `json:"kesimpulan_dalam_batas_normal" gorm:"type:boolean"`
	KesimpulanRestriktif             string `json:"kesimpulan_restriktif" gorm:"type:varchar(100)"`
	KesimpulanObstruktif             string `json:"kesimpulan_obstruktif" gorm:"type:varchar(100)"`
	KesimpulanSmallAirwayObstruction string `json:"kesimpulan_small_airway_obstruction" gorm:"type:varchar(100)"`
	KesimpulanTerdiagnosis           string `json:"kesimpulan_terdiagnosis" gorm:"type:varchar(50)"`
	ToleransiAnestesiUmum            string `json:"toleransi_anestesi_umum" gorm:"type:varchar(50)"`

	AnjuranFisioterapiParu    bool   `json:"anjuran_fisioterapi_paru" gorm:"type:boolean"`
	AnjuranAnalisaGasDarah    bool   `json:"anjuran_analisa_gas_darah" gorm:"type:boolean"`
	AnjuranSpiroDiulang       bool   `json:"anjuran_spiro_diulang" gorm:"type:boolean"`
	AnjuranSpiroDiulangAlasan string `json:"anjuran_spiro_diulang_alasan" gorm:"type:text"`

	// Footer
	TanggalLaporan   string `json:"tanggal_laporan" gorm:"type:varchar(10)"`
	KdPetugasMedis   int    `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis string `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type PemeriksaanFungsiFaalParuCreate struct {
	// Header
	Nama           string `json:"nama" binding:"required"`
	NoRm           string `json:"no_rm" binding:"required"`
	NoRegistrasi   string `json:"no_registrasi" binding:"required"`
	TglLahir       string `json:"tgl_lahir"`
	JenisKelamin   string `json:"jenis_kelamin"`
	TglPemeriksaan string `json:"tgl_pemeriksaan"`
	JamPemeriksaan string `json:"jam_pemeriksaan"`
	Ruangan        string `json:"ruangan"`
	DiagnosaKlinik string `json:"diagnosa_klinik"`
	IndikasiSpiro  string `json:"indikasi_spiro"`
	Spirometri     string `json:"spirometri"`

	// Section 1: Identitas
	IdentitasPendidikan string `json:"identitas_pendidikan"`
	IdentitasPekerjaan  string `json:"identitas_pekerjaan"`
	IdentitasAgama      string `json:"identitas_agama"`
	IdentitasSuku       string `json:"identitas_suku"`
	IdentitasGolDarah   string `json:"identitas_gol_darah"`
	IdentitasAlamat     string `json:"identitas_alamat"`

	// Section 2: Data Fisik
	Bb            string `json:"bb"`
	PbTb          string `json:"pb_tb"`
	Lk            string `json:"lk"`
	PredictedVcKv string `json:"predicted_vc_kv"`
	PredictedMvv  string `json:"predicted_mvv"`

	// Section 3: Hasil Pemeriksaan
	HasilSpirometri                string `json:"hasil_spirometri"`
	HasilKapasitasVitalValue       string `json:"hasil_kapasitas_vital_value"`
	HasilKapasitasVitalPersen      string `json:"hasil_kapasitas_vital_persen"`
	HasilKapasitasVitalPaksaValue  string `json:"hasil_kapasitas_vital_paksa_value"`
	HasilKapasitasVitalPaksaPersen string `json:"hasil_kapasitas_vital_paksa_persen"`
	HasilVep12Value                string `json:"hasil_vep1_2_value"`
	HasilVep12Persen               string `json:"hasil_vep1_2_persen"`
	HasilVep1Value                 string `json:"hasil_vep1_value"`
	HasilVep1Persen                string `json:"hasil_vep1_persen"`
	HasilVrp3Value                 string `json:"hasil_vrp3_value"`
	HasilVrp3Persen                string `json:"hasil_vrp3_persen"`
	HasilArusTengahEkspMaksValue   string `json:"hasil_arus_tengah_eksp_maks_value"`
	HasilArusTengahEkspMaksPersen  string `json:"hasil_arus_tengah_eksp_maks_persen"`
	HasilArusPuncakEkspMaksValue   string `json:"hasil_arus_puncak_eksp_maks_value"`
	HasilArusPuncakEkspMaksPersen  string `json:"hasil_arus_puncak_eksp_maks_persen"`
	HasilKapasitasNapasMaksValue   string `json:"hasil_kapasitas_napas_maks_value"`
	HasilKapasitasNapasMaksPersen  string `json:"hasil_kapasitas_napas_maks_persen"`
	HasilVolumeNapas1MenitValue    string `json:"hasil_volume_napas_1_menit_value"`
	HasilVolumeNapas1MenitPersen   string `json:"hasil_volume_napas_1_menit_persen"`
	HasilFrekuensiNapasValue       string `json:"hasil_frekuensi_napas_value"`
	HasilVolumeNapasValue          string `json:"hasil_volume_napas_value"`
	HasilVentilasiO2Value          string `json:"hasil_ventilasi_o2_value"`
	HasilEkuivalenVentilasiO2Value string `json:"hasil_ekuivalen_ventilasi_o2_value"`

	// Section 4: Kesimpulan dan Anjuran
	KesimpulanDalamBatasNormal       bool   `json:"kesimpulan_dalam_batas_normal"`
	KesimpulanRestriktif             string `json:"kesimpulan_restriktif"`
	KesimpulanObstruktif             string `json:"kesimpulan_obstruktif"`
	KesimpulanSmallAirwayObstruction string `json:"kesimpulan_small_airway_obstruction"`
	KesimpulanTerdiagnosis           string `json:"kesimpulan_terdiagnosis"`
	ToleransiAnestesiUmum            string `json:"toleransi_anestesi_umum"`

	AnjuranFisioterapiParu    bool   `json:"anjuran_fisioterapi_paru"`
	AnjuranAnalisaGasDarah    bool   `json:"anjuran_analisa_gas_darah"`
	AnjuranSpiroDiulang       bool   `json:"anjuran_spiro_diulang"`
	AnjuranSpiroDiulangAlasan string `json:"anjuran_spiro_diulang_alasan"`

	// Footer
	TanggalLaporan   string `json:"tanggal_laporan"`
	KdPetugasMedis   int    `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
}

type PemeriksaanFungsiFaalParuUpdate struct {
	ID string `json:"id" binding:"required"`

	// Header
	Nama           string `json:"nama"`
	NoRm           string `json:"no_rm"`
	NoRegistrasi   string `json:"no_registrasi"`
	TglLahir       string `json:"tgl_lahir"`
	JenisKelamin   string `json:"jenis_kelamin"`
	TglPemeriksaan string `json:"tgl_pemeriksaan"`
	JamPemeriksaan string `json:"jam_pemeriksaan"`
	Ruangan        string `json:"ruangan"`
	DiagnosaKlinik string `json:"diagnosa_klinik"`
	IndikasiSpiro  string `json:"indikasi_spiro"`
	Spirometri     string `json:"spirometri"`

	// Section 1: Identitas
	IdentitasPendidikan string `json:"identitas_pendidikan"`
	IdentitasPekerjaan  string `json:"identitas_pekerjaan"`
	IdentitasAgama      string `json:"identitas_agama"`
	IdentitasSuku       string `json:"identitas_suku"`
	IdentitasGolDarah   string `json:"identitas_gol_darah"`
	IdentitasAlamat     string `json:"identitas_alamat"`

	// Section 2: Data Fisik
	Bb            string `json:"bb"`
	PbTb          string `json:"pb_tb"`
	Lk            string `json:"lk"`
	PredictedVcKv string `json:"predicted_vc_kv"`
	PredictedMvv  string `json:"predicted_mvv"`

	// Section 3: Hasil Pemeriksaan
	HasilSpirometri                string `json:"hasil_spirometri"`
	HasilKapasitasVitalValue       string `json:"hasil_kapasitas_vital_value"`
	HasilKapasitasVitalPersen      string `json:"hasil_kapasitas_vital_persen"`
	HasilKapasitasVitalPaksaValue  string `json:"hasil_kapasitas_vital_paksa_value"`
	HasilKapasitasVitalPaksaPersen string `json:"hasil_kapasitas_vital_paksa_persen"`
	HasilVep12Value                string `json:"hasil_vep1_2_value"`
	HasilVep12Persen               string `json:"hasil_vep1_2_persen"`
	HasilVep1Value                 string `json:"hasil_vep1_value"`
	HasilVep1Persen                string `json:"hasil_vep1_persen"`
	HasilVrp3Value                 string `json:"hasil_vrp3_value"`
	HasilVrp3Persen                string `json:"hasil_vrp3_persen"`
	HasilArusTengahEkspMaksValue   string `json:"hasil_arus_tengah_eksp_maks_value"`
	HasilArusTengahEkspMaksPersen  string `json:"hasil_arus_tengah_eksp_maks_persen"`
	HasilArusPuncakEkspMaksValue   string `json:"hasil_arus_puncak_eksp_maks_value"`
	HasilArusPuncakEkspMaksPersen  string `json:"hasil_arus_puncak_eksp_maks_persen"`
	HasilKapasitasNapasMaksValue   string `json:"hasil_kapasitas_napas_maks_value"`
	HasilKapasitasNapasMaksPersen  string `json:"hasil_kapasitas_napas_maks_persen"`
	HasilVolumeNapas1MenitValue    string `json:"hasil_volume_napas_1_menit_value"`
	HasilVolumeNapas1MenitPersen   string `json:"hasil_volume_napas_1_menit_persen"`
	HasilFrekuensiNapasValue       string `json:"hasil_frekuensi_napas_value"`
	HasilVolumeNapasValue          string `json:"hasil_volume_napas_value"`
	HasilVentilasiO2Value          string `json:"hasil_ventilasi_o2_value"`
	HasilEkuivalenVentilasiO2Value string `json:"hasil_ekuivalen_ventilasi_o2_value"`

	// Section 4: Kesimpulan dan Anjuran
	KesimpulanDalamBatasNormal       bool   `json:"kesimpulan_dalam_batas_normal"`
	KesimpulanRestriktif             string `json:"kesimpulan_restriktif"`
	KesimpulanObstruktif             string `json:"kesimpulan_obstruktif"`
	KesimpulanSmallAirwayObstruction string `json:"kesimpulan_small_airway_obstruction"`
	KesimpulanTerdiagnosis           string `json:"kesimpulan_terdiagnosis"`
	ToleransiAnestesiUmum            string `json:"toleransi_anestesi_umum"`

	AnjuranFisioterapiParu    bool   `json:"anjuran_fisioterapi_paru"`
	AnjuranAnalisaGasDarah    bool   `json:"anjuran_analisa_gas_darah"`
	AnjuranSpiroDiulang       bool   `json:"anjuran_spiro_diulang"`
	AnjuranSpiroDiulangAlasan string `json:"anjuran_spiro_diulang_alasan"`

	// Footer
	TanggalLaporan   string `json:"tanggal_laporan"`
	KdPetugasMedis   int    `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
}
