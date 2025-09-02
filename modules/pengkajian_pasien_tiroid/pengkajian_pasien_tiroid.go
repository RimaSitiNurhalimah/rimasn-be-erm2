package PengkajianPasienTiroid

import (
	"time"
)

type PengkajianPasienTiroid struct {
	ID                          string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                        string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                        string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis              int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                    string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	Tgl                         string    `json:"tgl" gorm:"type:varchar(50)"`
	SumberData                  string    `json:"sumber_data" gorm:"type:varchar(225)"`
	Lainnya                     string    `json:"lainnya" gorm:"type:varchar(225)"`
	Rujukan                     string    `json:"rujukan" gorm:"type:varchar(50)"`
	RujukanRs                   string    `json:"rujukan_rs" gorm:"type:varchar(50)"`
	DiagnosaRujukan             string    `json:"diagnosa_rujukan" gorm:"type:text"`
	NamaLengkap                 string    `json:"nama_lengkap" gorm:"type:varchar(225)"`
	Usia                        string    `json:"usia" gorm:"type:varchar(225)"`
	Kebangsaan                  string    `json:"kebangsaan" gorm:"type:varchar(225)"`
	Alamat                      string    `json:"alamat" gorm:"type:varchar(225)"`
	TelpKantor                  string    `json:"telp_kantor" gorm:"type:varchar(50)"`
	TelpRumah                   string    `json:"telp_rumah" gorm:"type:varchar(50)"`
	Agama                       string    `json:"agama" gorm:"type:varchar(225)"`
	Anamnesa                    string    `json:"anamnesa" gorm:"type:text"`
	NafsuMakan                  string    `json:"nafsu_makan" gorm:"type:varchar(225)"`
	BeratBadan                  string    `json:"berat_badan" gorm:"type:varchar(225)"`
	Gugup                       string    `json:"gugup" gorm:"type:varchar(225)"`
	Emosi                       string    `json:"emosi" gorm:"type:varchar(225)"`
	PembesaranTiroid            string    `json:"pembesaran_tiroid" gorm:"type:varchar(225)"`
	Hiperdosis                  string    `json:"hiperdosis" gorm:"type:varchar(225)"`
	TidakTahanPanas             string    `json:"tidak_tahan_panas" gorm:"type:varchar(225)"`
	Menses                      string    `json:"menses" gorm:"type:varchar(225)"`
	Defekasi                    string    `json:"defekasi" gorm:"type:varchar(225)"`
	LekasLelah                  string    `json:"lekas_lelah" gorm:"type:varchar(225)"`
	RambutRontok                string    `json:"rambut_rontok" gorm:"type:varchar(225)"`
	Thremor                     string    `json:"thremor" gorm:"type:varchar(225)"`
	Exopthalmus                 string    `json:"exopthalmus" gorm:"type:varchar(225)"`
	Palpitasi                   string    `json:"palpitasi" gorm:"type:varchar(225)"`
	NamaObat                    string    `json:"nama_obat" gorm:"type:varchar(225)"`
	Dosis                       string    `json:"dosis" gorm:"type:varchar(225)"`
	DugaanDokter                string    `json:"dugaan_dokter" gorm:"type:text"`
	PengobatanYangTelahDiterima string    `json:"pengobatan_yang_telah_diterima" gorm:"type:text"`
	XFotoLab                    string    `json:"x_foto_lab" gorm:"type:text"`
	Tanggal                     string    `json:"tanggal" gorm:"type:varchar(225)"`
	Hasil                       string    `json:"hasil" gorm:"type:varchar(225)"`
	JenisPemeriksaan            string    `json:"jenis_pemeriksaan" gorm:"type:varchar(225)"`
	KelenjarTiroid              string    `json:"kelenjar_tiroid" gorm:"type:text"`
	Tremor                      string    `json:"tremor" gorm:"type:varchar(225)"`
	Wajah                       string    `json:"wajah" gorm:"type:varchar(225)"`
	Nadi                        string    `json:"nadi" gorm:"type:varchar(225)"`
	Suhu                        string    `json:"suhu" gorm:"type:varchar(225)"`
	TB                          string    `json:"tb" gorm:"type:varchar(225)"`
	BB                          string    `json:"bb" gorm:"type:varchar(225)"`
	IntruksiPemeriksaan         string    `json:"intruksi_pemeriksaan" gorm:"type:varchar(225)"`
	CreatedAt                   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianPasienTiroidCreate struct {
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm" binding:"required"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	TglLahir                    string `json:"tgl_lahir"`
	Tgl                         string `json:"tgl"`
	SumberData                  string `json:"sumber_data"`
	Lainnya                     string `json:"lainnya"`
	Rujukan                     string `json:"rujukan"`
	RujukanRs                   string `json:"rujukan_rs"`
	DiagnosaRujukan             string `json:"diagnosa_rujukan"`
	NamaLengkap                 string `json:"nama_lengkap"`
	Usia                        string `json:"usia"`
	Kebangsaan                  string `json:"kebangsaan"`
	Alamat                      string `json:"alamat"`
	TelpKantor                  string `json:"telp_kantor"`
	TelpRumah                   string `json:"telp_rumah"`
	Agama                       string `json:"agama"`
	Anamnesa                    string `json:"anamnesa"`
	NafsuMakan                  string `json:"nafsu_makan"`
	BeratBadan                  string `json:"berat_badan"`
	Gugup                       string `json:"gugup"`
	Emosi                       string `json:"emosi"`
	PembesaranTiroid            string `json:"pembesaran_tiroid"`
	Hiperdosis                  string `json:"hiperdosis"`
	TidakTahanPanas             string `json:"tidak_tahan_panas"`
	Menses                      string `json:"menses"`
	Defekasi                    string `json:"defekasi"`
	LekasLelah                  string `json:"lekas_lelah"`
	RambutRontok                string `json:"rambut_rontok"`
	Thremor                     string `json:"thremor"`
	Exopthalmus                 string `json:"exopthalmus"`
	Palpitasi                   string `json:"palpitasi"`
	NamaObat                    string `json:"nama_obat"`
	Dosis                       string `json:"dosis"`
	DugaanDokter                string `json:"dugaan_dokter"`
	PengobatanYangTelahDiterima string `json:"pengobatan_yang_telah_diterima"`
	XFotoLab                    string `json:"x_foto_lab"`
	Tanggal                     string `json:"tanggal"`
	Hasil                       string `json:"hasil"`
	JenisPemeriksaan            string `json:"jenis_pemeriksaan"`
	KelenjarTiroid              string `json:"kelenjar_tiroid"`
	Tremor                      string `json:"tremor"`
	Wajah                       string `json:"wajah"`
	Nadi                        string `json:"nadi"`
	Suhu                        string `json:"suhu"`
	TB                          string `json:"tb"`
	BB                          string `json:"bb"`
	IntruksiPemeriksaan         string `json:"intruksi_pemeriksaan"`
}

type PengkajianPasienTiroidUpdate struct {
	ID                          string `json:"id" binding:"required"`
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	TglLahir                    string `json:"tgl_lahir"`
	Tgl                         string `json:"tgl"`
	SumberData                  string `json:"sumber_data"`
	Lainnya                     string `json:"lainnya"`
	Rujukan                     string `json:"rujukan"`
	RujukanRs                   string `json:"rujukan_rs"`
	DiagnosaRujukan             string `json:"diagnosa_rujukan"`
	NamaLengkap                 string `json:"nama_lengkap"`
	Usia                        string `json:"usia"`
	Kebangsaan                  string `json:"kebangsaan"`
	Alamat                      string `json:"alamat"`
	TelpKantor                  string `json:"telp_kantor"`
	TelpRumah                   string `json:"telp_rumah"`
	Agama                       string `json:"agama"`
	Anamnesa                    string `json:"anamnesa"`
	NafsuMakan                  string `json:"nafsu_makan"`
	BeratBadan                  string `json:"berat_badan"`
	Gugup                       string `json:"gugup"`
	Emosi                       string `json:"emosi"`
	PembesaranTiroid            string `json:"pembesaran_tiroid"`
	Hiperdosis                  string `json:"hiperdosis"`
	TidakTahanPanas             string `json:"tidak_tahan_panas"`
	Menses                      string `json:"menses"`
	Defekasi                    string `json:"defekasi"`
	LekasLelah                  string `json:"lekas_lelah"`
	RambutRontok                string `json:"rambut_rontok"`
	Thremor                     string `json:"thremor"`
	Exopthalmus                 string `json:"exopthalmus"`
	Palpitasi                   string `json:"palpitasi"`
	NamaObat                    string `json:"nama_obat"`
	Dosis                       string `json:"dosis"`
	DugaanDokter                string `json:"dugaan_dokter"`
	PengobatanYangTelahDiterima string `json:"pengobatan_yang_telah_diterima"`
	XFotoLab                    string `json:"x_foto_lab"`
	Tanggal                     string `json:"tanggal"`
	Hasil                       string `json:"hasil"`
	JenisPemeriksaan            string `json:"jenis_pemeriksaan"`
	KelenjarTiroid              string `json:"kelenjar_tiroid"`
	Tremor                      string `json:"tremor"`
	Wajah                       string `json:"wajah"`
	Nadi                        string `json:"nadi"`
	Suhu                        string `json:"suhu"`
	TB                          string `json:"tb"`
	BB                          string `json:"bb"`
	IntruksiPemeriksaan         string `json:"intruksi_pemeriksaan"`
}
