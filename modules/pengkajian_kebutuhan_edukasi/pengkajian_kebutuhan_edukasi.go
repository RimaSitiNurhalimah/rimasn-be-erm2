package pengkajian_kebutuhan_edukasi

import "time"

type PengkajianKebutuhanEdukasi struct {
	ID                          string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi                string `json:"no_registrasi" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Agama                       string `json:"agama" gorm:"type:text"`
	Alamat                      string `json:"alamat" gorm:"type:text"`
	TingkatPendidikan           string `json:"tingkat_pendidikan" gorm:"type:text"`
	TingkatPendidikanLain       string `json:"tingkat_pendidikan_lain" gorm:"type:text"`
	PenerimaEdukasi             string `json:"penerima_edukasi" gorm:"type:text"`
	PenerimaEdukasiLain         string `json:"penerima_edukasi_lain" gorm:"type:text"`
	Bicara                      string `json:"bicara" gorm:"type:text"`
	SeranganGangguanBicaraKapan string `json:"serangan_gangguan_bicara_kapan" gorm:"type:text"`
	BahasaSehari                string `json:"bahasa_sehari" gorm:"type:text"`
	BahasaDaerah                string `json:"bahasa_daerah" gorm:"type:text"`
	BahasaLain                  string `json:"bahasa_lain" gorm:"type:text"`
	PerluPenterjemah            string `json:"perlu_penterjemah" gorm:"type:text"`
	BahasaPenterjemah           string `json:"bahasa_penterjemah" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanBelajar             string `json:"hambatan_belajar" gorm:"type:text"`
	MetodePembelajaran          string `json:"metode_pembelajaran" gorm:"type:text"`
	MetodePembelajaranLain      string `json:"metode_pembelajaran_lain" gorm:"type:text"`
	MetodeEdukasi               string `json:"metode_edukasi" gorm:"type:text"`
	KesediaanEdukasi            string `json:"kesediaan_edukasi" gorm:"type:text"`

	// Kebutuhan dan Rencana Edukasi
	EdukasiMedis           string `json:"edukasi_medis" gorm:"type:text"`
	EdukasiMedisLain       string `json:"edukasi_medis_lain" gorm:"type:text"`
	ManajemenNyeri         string `json:"manajemen_nyeri" gorm:"type:text"`
	ManajemenNyeriLain     string `json:"manajemen_nyeri_lain" gorm:"type:text"`
	EdukasiKeperawatan     string `json:"edukasi_keperawatan" gorm:"type:text"`
	EdukasiKeperawatanLain string `json:"edukasi_keperawatan_lain" gorm:"type:text"`
	EdukasiPengobatan      string `json:"edukasi_pengobatan" gorm:"type:text"`
	EdukasiPengobatanLain  string `json:"edukasi_pengobatan_lain" gorm:"type:text"`
	RehabilitasiMedik      string `json:"rehabilitasi_medik" gorm:"type:text"`
	RohaniawanCare         string `json:"rohaniawan_care" gorm:"type:text"`
	RohaniawanCareLain     string `json:"rohaniawan_care_lain" gorm:"type:text"`
	DietNutrisi            string `json:"diet_nutrisi" gorm:"type:text"`
	DietNutrisiLain        string `json:"diet_nutrisi_lain" gorm:"type:text"`

	EvaluasiPembelajaran string `json:"evaluasi_pembelajaran" gorm:"type:text"`

	TanggalPengkajian   string `json:"tanggal_pengkajian" gorm:"type:text"`
	KDPetugasPengkaji   int64  `json:"kd_petugas_pengkaji" gorm:"type:int"`
	NamaPetugasPengkaji string `json:"nama_petugas_pengkaji" gorm:"type:text"`
	JamPengkajian       string `json:"jam_pengkajian" gorm:"type:text"`

	CreatedAt time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"_" gorm:"autoUpdateTime"`
}

type PengkajianKebutuhanEdukasiCreate struct {
	NoRegistrasi                string `json:"no_registrasi" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Agama                       string `json:"agama" gorm:"type:text"`
	Alamat                      string `json:"alamat" gorm:"type:text"`
	TingkatPendidikan           string `json:"tingkat_pendidikan" gorm:"type:text"`
	TingkatPendidikanLain       string `json:"tingkat_pendidikan_lain" gorm:"type:text"`
	PenerimaEdukasi             string `json:"penerima_edukasi" gorm:"type:text"`
	PenerimaEdukasiLain         string `json:"penerima_edukasi_lain" gorm:"type:text"`
	Bicara                      string `json:"bicara" gorm:"type:text"`
	SeranganGangguanBicaraKapan string `json:"serangan_gangguan_bicara_kapan" gorm:"type:text"`
	BahasaSehari                string `json:"bahasa_sehari" gorm:"type:text"`
	BahasaDaerah                string `json:"bahasa_daerah" gorm:"type:text"`
	BahasaLain                  string `json:"bahasa_lain" gorm:"type:text"`
	PerluPenterjemah            string `json:"perlu_penterjemah" gorm:"type:text"`
	BahasaPenterjemah           string `json:"bahasa_penterjemah" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanBelajar             string `json:"hambatan_belajar" gorm:"type:text"`
	MetodePembelajaran          string `json:"metode_pembelajaran" gorm:"type:text"`
	MetodePembelajaranLain      string `json:"metode_pembelajaran_lain" gorm:"type:text"`
	MetodeEdukasi               string `json:"metode_edukasi" gorm:"type:text"`
	KesediaanEdukasi            string `json:"kesediaan_edukasi" gorm:"type:text"`

	// Kebutuhan dan Rencana Edukasi
	EdukasiMedis           string `json:"edukasi_medis" gorm:"type:text"`
	EdukasiMedisLain       string `json:"edukasi_medis_lain" gorm:"type:text"`
	ManajemenNyeri         string `json:"manajemen_nyeri" gorm:"type:text"`
	ManajemenNyeriLain     string `json:"manajemen_nyeri_lain" gorm:"type:text"`
	EdukasiKeperawatan     string `json:"edukasi_keperawatan" gorm:"type:text"`
	EdukasiKeperawatanLain string `json:"edukasi_keperawatan_lain" gorm:"type:text"`
	EdukasiPengobatan      string `json:"edukasi_pengobatan" gorm:"type:text"`
	EdukasiPengobatanLain  string `json:"edukasi_pengobatan_lain" gorm:"type:text"`
	RehabilitasiMedik      string `json:"rehabilitasi_medik" gorm:"type:text"`
	RohaniawanCare         string `json:"rohaniawan_care" gorm:"type:text"`
	RohaniawanCareLain     string `json:"rohaniawan_care_lain" gorm:"type:text"`
	DietNutrisi            string `json:"diet_nutrisi" gorm:"type:text"`
	DietNutrisiLain        string `json:"diet_nutrisi_lain" gorm:"type:text"`

	EvaluasiPembelajaran string `json:"evaluasi_pembelajaran" gorm:"type:text"`

	TanggalPengkajian   string `json:"tanggal_pengkajian" gorm:"type:text"`
	KDPetugasPengkaji   int64  `json:"kd_petugas_pengkaji" gorm:"type:int"`
	NamaPetugasPengkaji string `json:"nama_petugas_pengkaji" gorm:"type:text"`
	JamPengkajian       string `json:"jam_pengkajian" gorm:"type:text"`
}

type PengkajianKebutuhanEdukasiUpdate struct {
	ID                          string `json:"id" binding:"required" example:"PKJ202401150001"`
	NoRegistrasi                string `json:"no_registrasi" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Agama                       string `json:"agama" gorm:"type:text"`
	Alamat                      string `json:"alamat" gorm:"type:text"`
	TingkatPendidikan           string `json:"tingkat_pendidikan" gorm:"type:text"`
	TingkatPendidikanLain       string `json:"tingkat_pendidikan_lain" gorm:"type:text"`
	PenerimaEdukasi             string `json:"penerima_edukasi" gorm:"type:text"`
	PenerimaEdukasiLain         string `json:"penerima_edukasi_lain" gorm:"type:text"`
	Bicara                      string `json:"bicara" gorm:"type:text"`
	SeranganGangguanBicaraKapan string `json:"serangan_gangguan_bicara_kapan" gorm:"type:text"`
	BahasaSehari                string `json:"bahasa_sehari" gorm:"type:text"`
	BahasaDaerah                string `json:"bahasa_daerah" gorm:"type:text"`
	BahasaLain                  string `json:"bahasa_lain" gorm:"type:text"`
	PerluPenterjemah            string `json:"perlu_penterjemah" gorm:"type:text"`
	BahasaPenterjemah           string `json:"bahasa_penterjemah" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanBelajar             string `json:"hambatan_belajar" gorm:"type:text"`
	MetodePembelajaran          string `json:"metode_pembelajaran" gorm:"type:text"`
	MetodePembelajaranLain      string `json:"metode_pembelajaran_lain" gorm:"type:text"`
	MetodeEdukasi               string `json:"metode_edukasi" gorm:"type:text"`
	KesediaanEdukasi            string `json:"kesediaan_edukasi" gorm:"type:text"`

	// Kebutuhan dan Rencana Edukasi
	EdukasiMedis           string `json:"edukasi_medis" gorm:"type:text"`
	EdukasiMedisLain       string `json:"edukasi_medis_lain" gorm:"type:text"`
	ManajemenNyeri         string `json:"manajemen_nyeri" gorm:"type:text"`
	ManajemenNyeriLain     string `json:"manajemen_nyeri_lain" gorm:"type:text"`
	EdukasiKeperawatan     string `json:"edukasi_keperawatan" gorm:"type:text"`
	EdukasiKeperawatanLain string `json:"edukasi_keperawatan_lain" gorm:"type:text"`
	EdukasiPengobatan      string `json:"edukasi_pengobatan" gorm:"type:text"`
	EdukasiPengobatanLain  string `json:"edukasi_pengobatan_lain" gorm:"type:text"`
	RehabilitasiMedik      string `json:"rehabilitasi_medik" gorm:"type:text"`
	RohaniawanCare         string `json:"rohaniawan_care" gorm:"type:text"`
	RohaniawanCareLain     string `json:"rohaniawan_care_lain" gorm:"type:text"`
	DietNutrisi            string `json:"diet_nutrisi" gorm:"type:text"`
	DietNutrisiLain        string `json:"diet_nutrisi_lain" gorm:"type:text"`

	EvaluasiPembelajaran string `json:"evaluasi_pembelajaran" gorm:"type:text"`

	TanggalPengkajian   string `json:"tanggal_pengkajian" gorm:"type:text"`
	KDPetugasPengkaji   int64  `json:"kd_petugas_pengkaji" gorm:"type:int"`
	NamaPetugasPengkaji string `json:"nama_petugas_pengkaji" gorm:"type:text"`
	JamPengkajian       string `json:"jam_pengkajian" gorm:"type:text"`
}

/*
Contoh JSON untuk Create Pengkajian Kebutuhan Edukasi:

{
  "no_registrasi": "REG001",
  "no_rm": "123456789",
  "nama_pasien": "John Doe",
  "tanggal_lahir": "1990-01-15",
  "jenis_kelamin": "L",
  "agama": "Islam",
  "alamat": "Jl. Contoh No. 123, Jakarta",
  "tingkat_pendidikan": "SMA",
  "tingkat_pendidikan_lain": "",
  "penerima_edukasi": "Pasien",
  "penerima_edukasi_lain": "",
  "bicara": "Normal",
  "serangan_gangguan_bicara_kapan": "",
  "bahasa_sehari": "Indonesia, aktif",
  "bahasa_daerah": "Jawa, pasif",
  "bahasa_lain": "",
  "perlu_penterjemah": "Tidak",
  "bahasa_penterjemah": "",
  "bahasa_isyarat": "Tidak",
  "hambatan_belajar": "Tidak Ada Hambatan Belajar",
  "metode_pembelajaran": "Diskusi",
  "metode_pembelajaran_lain": "",
  "metode_edukasi": "Diskusi, Demonstrasi",
  "kesediaan_edukasi": "Ya",
  "edukasi_medis": "Penjelasan penyakit, penyebab, tanda dan gejala",
  "edukasi_medis_lain": "",
  "manajemen_nyeri": "Farmakologi dan Non Farmakologi",
  "manajemen_nyeri_lain": "",
  "edukasi_keperawatan": "Hak dan kewajiban, tata tertib berkunjung",
  "edukasi_keperawatan_lain": "",
  "edukasi_pengobatan": "Nama obat dan kegunaannya, aturan pemakaian",
  "edukasi_pengobatan_lain": "",
  "rehabilitasi_medik": "Dokter Sp.KFR, FT",
  "rohaniawan_care": "Bimbingan Rohani",
  "rohaniawan_care_lain": "",
  "diet_nutrisi": "Diet rendah garam",
  "diet_nutrisi_lain": "",
  "evaluasi_pembelajaran": "Pemahaman Secara Verbal",
  "tanggal_pengkajian": "2024-01-15",
  "kd_petugas_pengkaji": "DR001",
  "nama_petugas_pengkaji": "Dr. Smith",
  "jam_pengkajian": "09:00"
}

Contoh JSON untuk Update Pengkajian Kebutuhan Edukasi:

{
  "id": "PKJ202401150001",
  "no_registrasi": "REG001",
  "no_rm": "123456789",
  "nama_pasien": "John Doe Updated",
  "tanggal_lahir": "1990-01-15",
  "jenis_kelamin": "L",
  "agama": "Islam",
  "alamat": "Jl. Contoh No. 123, Jakarta",
  "tingkat_pendidikan": "SMA",
  "tingkat_pendidikan_lain": "",
  "penerima_edukasi": "Pasien",
  "penerima_edukasi_lain": "",
  "bicara": "Normal",
  "serangan_gangguan_bicara_kapan": "",
  "bahasa_sehari": "Indonesia, aktif",
  "bahasa_daerah": "Jawa, pasif",
  "bahasa_lain": "",
  "perlu_penterjemah": "Tidak",
  "bahasa_penterjemah": "",
  "bahasa_isyarat": "Tidak",
  "hambatan_belajar": "Tidak Ada Hambatan Belajar",
  "metode_pembelajaran": "Diskusi",
  "metode_pembelajaran_lain": "",
  "metode_edukasi": "Diskusi, Demonstrasi",
  "kesediaan_edukasi": "Ya",
  "edukasi_medis": "Penjelasan penyakit, penyebab, tanda dan gejala",
  "edukasi_medis_lain": "",
  "manajemen_nyeri": "Farmakologi dan Non Farmakologi",
  "manajemen_nyeri_lain": "",
  "edukasi_keperawatan": "Hak dan kewajiban, tata tertib berkunjung",
  "edukasi_keperawatan_lain": "",
  "edukasi_pengobatan": "Nama obat dan kegunaannya, aturan pemakaian",
  "edukasi_pengobatan_lain": "",
  "rehabilitasi_medik": "Dokter Sp.KFR, FT",
  "rohaniawan_care": "Bimbingan Rohani",
  "rohaniawan_care_lain": "",
  "diet_nutrisi": "Diet rendah garam",
  "diet_nutrisi_lain": "",
  "evaluasi_pembelajaran": "Pemahaman Secara Verbal",
  "tanggal_pengkajian": "2024-01-15",
  "kd_petugas_pengkaji": "DR001",
  "nama_petugas_pengkaji": "Dr. Smith",
  "jam_pengkajian": "09:00"
}
*/
