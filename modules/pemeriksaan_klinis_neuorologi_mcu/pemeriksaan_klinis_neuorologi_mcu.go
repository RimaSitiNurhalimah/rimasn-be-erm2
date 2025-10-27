package pemeriksaanklinisneuorologimcu

import "time"

type PemeriksaanKlinisNeuorologiMCU struct {
	ID                       string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	IdItem                   string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRM                     string    `json:"no_rm" gorm:"type:varchar(255)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(255)"`
	Nama                     string    `json:"nama" gorm:"type:varchar(255)"`
	Usia                     string    `json:"usia" gorm:"type:varchar(20)"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	PendidikanTerakhir       string    `json:"pendidikan_terakhir" gorm:"type:varchar(255)"`
	PekerjaanTerakhir        string    `json:"pekerjaan_terakhir" gorm:"type:varchar(255)"`
	StatusPerkawinan         string    `json:"status_perkawinan" gorm:"type:varchar(255)"`
	KehidupanSekarang        string    `json:"kehidupan_sekarang" gorm:"type:varchar(255)"`
	KecekatanTangan          string    `json:"kecekatan_tangan" gorm:"type:varchar(255)"`
	Keluhan                  string    `json:"keluhan" gorm:"type:text"`
	Onset                    string    `json:"onset" gorm:"type:varchar(255)"`
	GangguanPenghidu         string    `json:"gangguan_penghidu" gorm:"type:varchar(255)"`
	GangguanPenglihatan      string    `json:"gangguan_penglihatan" gorm:"type:varchar(255)"`
	GangguanPengecapan       string    `json:"gangguan_pengecapan" gorm:"type:varchar(255)"`
	GangguanPendengaran      string    `json:"gangguan_pendengaran" gorm:"type:varchar(255)"`
	GangguanKulit            string    `json:"gangguan_kulit" gorm:"type:varchar(255)"`
	Berdenyut                string    `json:"berdenyut" gorm:"type:varchar(255)"`
	RasaTerikat              string    `json:"rasa_terikat" gorm:"type:varchar(255)"`
	DitusukTusuk             string    `json:"ditusuk_tusuk" gorm:"type:varchar(255)"`
	NyeriLeher               string    `json:"nyeri_leher" gorm:"type:varchar(255)"`
	NyeriPunggung            string    `json:"nyeri_punggung" gorm:"type:varchar(255)"`
	PusingBerputar           string    `json:"pusing_berputar" gorm:"type:varchar(255)"`
	Dizziness                string    `json:"dizziness" gorm:"type:varchar(255)"`
	KeseimbanganBerjalan     string    `json:"keseimbangan_berjalan" gorm:"type:varchar(255)"`
	KeseimbanganPosisi       string    `json:"keseimbangan_posisi" gorm:"type:varchar(255)"`
	KeseimbanganBerputar     string    `json:"keseimbangan_berputar" gorm:"type:varchar(255)"`
	SeringJatuh              string    `json:"sering_jatuh" gorm:"type:varchar(255)"`
	Tremor                   string    `json:"tremor" gorm:"type:varchar(255)"`
	Dystonia                 string    `json:"dystonia" gorm:"type:varchar(255)"`
	Athetosis                string    `json:"athetosis" gorm:"type:varchar(255)"`
	Khorea                   string    `json:"khorea" gorm:"type:varchar(255)"`
	Ballismus                string    `json:"ballismus" gorm:"type:varchar(255)"`
	Spasme                   string    `json:"spasme" gorm:"type:varchar(255)"`
	KelemahanAnggotaGerak    string    `json:"kelemahan_anggota_gerak" gorm:"type:varchar(255)"`
	Kesemutan                string    `json:"kesemutan" gorm:"type:varchar(255)"`
	BowelAtauBladder         string    `json:"bowel_atau_bladder" gorm:"type:varchar(255)"`
	GangguanTidur            string    `json:"gangguan_tidur" gorm:"type:varchar(255)"`
	RiwayatMedikUmum         string    `json:"riwayat_medik_umum" gorm:"type:text"`
	RiwayatNeurologiUmum     string    `json:"riwayat_neurologi_umum" gorm:"type:text"`
	RiwayatNeurobehavior     string    `json:"riwayat_neurobehavior" gorm:"type:text"`
	RiwayatPsikiatrik        string    `json:"riwayat_psikiatrik" gorm:"type:text"`
	RiwayatKeracunan         string    `json:"riwayat_keracunan" gorm:"type:text"`
	RiwayatKeluarga          string    `json:"riwayat_keluarga" gorm:"type:text"`
	Kesadaran                string    `json:"kesadaran" gorm:"type:varchar(255)"`
	NerviKranial             string    `json:"nervi_kranial" gorm:"type:varchar(255)"`
	Motorik                  string    `json:"motorik" gorm:"type:varchar(255)"`
	Kekuatan                 string    `json:"kekuatan" gorm:"type:varchar(255)"`
	Tonus                    string    `json:"tonus" gorm:"type:varchar(255)"`
	Trofi                    string    `json:"trofi" gorm:"type:varchar(255)"`
	Sensorik                 string    `json:"sensorik" gorm:"type:varchar(255)"`
	Exteroseptik             string    `json:"exteroseptik" gorm:"type:varchar(255)"`
	Enteroseptik             string    `json:"enteroseptik" gorm:"type:varchar(255)"`
	SistemOtonom             string    `json:"sistem_otonom" gorm:"type:varchar(255)"`
	ReflekPrimitive          string    `json:"reflek_primitive" gorm:"type:varchar(255)"`
	FingerTappingTest        string    `json:"finger_tapping_test" gorm:"type:varchar(255)"`
	ReflekTendon             string    `json:"reflek_tendon" gorm:"type:varchar(255)"`
	Fisiologis               string    `json:"fisiologis" gorm:"type:varchar(255)"`
	Patologis                string    `json:"patologis" gorm:"type:varchar(255)"`
	Koordinasi               string    `json:"koordinasi" gorm:"type:varchar(255)"`
	CaraBerjalan             string    `json:"cara_berjalan" gorm:"type:varchar(255)"`
	Saran                    string    `json:"saran" gorm:"type:text"`
	TtdDokterSpesialisSaraf  string    `json:"ttd_dokter_spesialis_saraf" gorm:"type:varchar(255)"`
	KdDokterSpesialisSaraf   int       `json:"kd_dokter_spesialis_saraf" gorm:"type:int"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis           int       `json:"kd_petugas_medis" gorm:"type:int"`
	Kesimpulan               string    `json:"kesimpulan" gorm:"type:text"`
	TanggalDibuat            string    `json:"tanggal_dibuat" gorm:"type:varchar(200)"`
	HasilUmumMCU             string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt                time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type PemeriksaanKlinisNeuorologiMCUCreate struct {
	IdItem                  string    `json:"id_item"`
	NoRM                    string    `json:"no_rm"`
	NoRegistrasi            string    `json:"no_registrasi"`
	Nama                    string    `json:"nama"`
	Usia                    string    `json:"usia"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	PendidikanTerakhir      string    `json:"pendidikan_terakhir"`
	PekerjaanTerakhir       string    `json:"pekerjaan_terakhir"`
	StatusPerkawinan        string    `json:"status_perkawinan"`
	KehidupanSekarang       string    `json:"kehidupan_sekarang"`
	KecekatanTangan         string    `json:"kecekatan_tangan"`
	Keluhan                 string    `json:"keluhan"`
	Onset                   string    `json:"onset"`
	GangguanPenghidu        string    `json:"gangguan_penghidu"`
	GangguanPenglihatan     string    `json:"gangguan_penglihatan"`
	GangguanPengecapan      string    `json:"gangguan_pengecapan"`
	GangguanPendengaran     string    `json:"gangguan_pendengaran"`
	GangguanKulit           string    `json:"gangguan_kulit"`
	Berdenyut               string    `json:"berdenyut"`
	RasaTerikat             string    `json:"rasa_terikat"`
	DitusukTusuk            string    `json:"ditusuk_tusuk"`
	NyeriLeher              string    `json:"nyeri_leher"`
	NyeriPunggung           string    `json:"nyeri_punggung"`
	PusingBerputar          string    `json:"pusing_berputar"`
	Dizziness               string    `json:"dizziness"`
	KeseimbanganBerjalan    string    `json:"keseimbangan_berjalan"`
	KeseimbanganPosisi      string    `json:"keseimbangan_posisi"`
	KeseimbanganBerputar    string    `json:"keseimbangan_berputar"`
	SeringJatuh             string    `json:"sering_jatuh"`
	Tremor                  string    `json:"tremor"`
	Dystonia                string    `json:"dystonia"`
	Athetosis               string    `json:"athetosis"`
	Khorea                  string    `json:"khorea"`
	Ballismus               string    `json:"ballismus"`
	Spasme                  string    `json:"spasme"`
	KelemahanAnggotaGerak   string    `json:"kelemahan_anggota_gerak"`
	Kesemutan               string    `json:"kesemutan"`
	BowelAtauBladder        string    `json:"bowel_atau_bladder"`
	GangguanTidur           string    `json:"gangguan_tidur"`
	RiwayatMedikUmum        string    `json:"riwayat_medik_umum"`
	RiwayatNeurologiUmum    string    `json:"riwayat_neurologi_umum"`
	RiwayatNeurobehavior    string    `json:"riwayat_neurobehavior"`
	RiwayatPsikiatrik       string    `json:"riwayat_psikiatrik"`
	RiwayatKeracunan        string    `json:"riwayat_keracunan"`
	RiwayatKeluarga         string    `json:"riwayat_keluarga"`
	Kesadaran               string    `json:"kesadaran"`
	NerviKranial            string    `json:"nervi_kranial"`
	Motorik                 string    `json:"motorik"`
	Kekuatan                string    `json:"kekuatan"`
	Tonus                   string    `json:"tonus"`
	Trofi                   string    `json:"trofi"`
	Sensorik                string    `json:"sensorik"`
	Exteroseptik            string    `json:"exteroseptik"`
	Enteroseptik            string    `json:"enteroseptik"`
	SistemOtonom            string    `json:"sistem_otonom"`
	ReflekPrimitive         string    `json:"reflek_primitive"`
	FingerTappingTest       string    `json:"finger_tapping_test"`
	ReflekTendon            string    `json:"reflek_tendon"`
	Fisiologis              string    `json:"fisiologis"`
	Patologis               string    `json:"patologis"`
	Koordinasi              string    `json:"koordinasi"`
	CaraBerjalan            string    `json:"cara_berjalan"`
	Saran                   string    `json:"saran"`
	TtdDokterSpesialisSaraf string    `json:"ttd_dokter_spesialis_saraf"`
	KdDokterSpesialisSaraf  int       `json:"kd_dokter_spesialis_saraf"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	Kesimpulan              string    `json:"kesimpulan"`
	TanggalDibuat           string    `json:"tanggal_dibuat"`
	HasilUmumMCU            string    `json:"hasil_umum_mcu"`
}

type PemeriksaanKlinisNeuorologiMCUUpdate struct {
	ID                      string    `json:"id"`
	IdItem                  string    `json:"id_item"`
	NoRM                    string    `json:"no_rm"`
	NoRegistrasi            string    `json:"no_registrasi"`
	Nama                    string    `json:"nama"`
	Usia                    string    `json:"usia"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	PendidikanTerakhir      string    `json:"pendidikan_terakhir"`
	PekerjaanTerakhir       string    `json:"pekerjaan_terakhir"`
	StatusPerkawinan        string    `json:"status_perkawinan"`
	KehidupanSekarang       string    `json:"kehidupan_sekarang"`
	KecekatanTangan         string    `json:"kecekatan_tangan"`
	Keluhan                 string    `json:"keluhan"`
	Onset                   string    `json:"onset"`
	GangguanPenghidu        string    `json:"gangguan_penghidu"`
	GangguanPenglihatan     string    `json:"gangguan_penglihatan"`
	GangguanPengecapan      string    `json:"gangguan_pengecapan"`
	GangguanPendengaran     string    `json:"gangguan_pendengaran"`
	GangguanKulit           string    `json:"gangguan_kulit"`
	Berdenyut               string    `json:"berdenyut"`
	RasaTerikat             string    `json:"rasa_terikat"`
	DitusukTusuk            string    `json:"ditusuk_tusuk"`
	NyeriLeher              string    `json:"nyeri_leher"`
	NyeriPunggung           string    `json:"nyeri_punggung"`
	PusingBerputar          string    `json:"pusing_berputar"`
	Dizziness               string    `json:"dizziness"`
	KeseimbanganBerjalan    string    `json:"keseimbangan_berjalan"`
	KeseimbanganPosisi      string    `json:"keseimbangan_posisi"`
	KeseimbanganBerputar    string    `json:"keseimbangan_berputar"`
	SeringJatuh             string    `json:"sering_jatuh"`
	Tremor                  string    `json:"tremor"`
	Dystonia                string    `json:"dystonia"`
	Athetosis               string    `json:"athetosis"`
	Khorea                  string    `json:"khorea"`
	Ballismus               string    `json:"ballismus"`
	Spasme                  string    `json:"spasme"`
	KelemahanAnggotaGerak   string    `json:"kelemahan_anggota_gerak"`
	Kesemutan               string    `json:"kesemutan"`
	BowelAtauBladder        string    `json:"bowel_atau_bladder"`
	GangguanTidur           string    `json:"gangguan_tidur"`
	RiwayatMedikUmum        string    `json:"riwayat_medik_umum"`
	RiwayatNeurologiUmum    string    `json:"riwayat_neurologi_umum"`
	RiwayatNeurobehavior    string    `json:"riwayat_neurobehavior"`
	RiwayatPsikiatrik       string    `json:"riwayat_psikiatrik"`
	RiwayatKeracunan        string    `json:"riwayat_keracunan"`
	RiwayatKeluarga         string    `json:"riwayat_keluarga"`
	Kesadaran               string    `json:"kesadaran"`
	NerviKranial            string    `json:"nervi_kranial"`
	Motorik                 string    `json:"motorik"`
	Kekuatan                string    `json:"kekuatan"`
	Tonus                   string    `json:"tonus"`
	Trofi                   string    `json:"trofi"`
	Sensorik                string    `json:"sensorik"`
	Exteroseptik            string    `json:"exteroseptik"`
	Enteroseptik            string    `json:"enteroseptik"`
	SistemOtonom            string    `json:"sistem_otonom"`
	ReflekPrimitive         string    `json:"reflek_primitive"`
	FingerTappingTest       string    `json:"finger_tapping_test"`
	ReflekTendon            string    `json:"reflek_tendon"`
	Fisiologis              string    `json:"fisiologis"`
	Patologis               string    `json:"patologis"`
	Koordinasi              string    `json:"koordinasi"`
	CaraBerjalan            string    `json:"cara_berjalan"`
	Saran                   string    `json:"saran"`
	TtdDokterSpesialisSaraf string    `json:"ttd_dokter_spesialis_saraf"`
	KdDokterSpesialisSaraf  int       `json:"kd_dokter_spesialis_saraf"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	Kesimpulan              string    `json:"kesimpulan"`
	TanggalDibuat           string    `json:"tanggal_dibuat"`
	HasilUmumMCU            string    `json:"hasil_umum_mcu"`
}
