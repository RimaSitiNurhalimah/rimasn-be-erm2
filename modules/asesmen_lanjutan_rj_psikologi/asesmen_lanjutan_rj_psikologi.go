package asesmen_lanjutan_rj_psikologi

import "time"

type AsesmenLanjutanRJPsikologi struct {
	ID                      string    `json:"id" gorm:"primaryKey;type:char(14)"`
	IDPengkajianAwalAsesmen string    `json:"id_pengkajian_awal_asesmen" gorm:"type:char(14)"`
	NoRM                    string    `json:"no_rm" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text"`
	Anamnesa                string    `json:"anamnesa" gorm:"type:text"`
	Fisik                   string    `json:"fisik" gorm:"type:text"`
	Psikis                  string    `json:"psikis" gorm:"type:text"`
	FisikLain               string    `json:"fisik_lain" gorm:"type:text"`
	PsikisLain              string    `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang    string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis       string    `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                string    `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya    string    `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan   string    `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut     string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain string    `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen          string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen              string    `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen string    `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen   int64     `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen string    `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenLanjutanRJPsikologiCreate struct {
	IDPengkajianAwalAsesmen string    `json:"id_pengkajian_awal_asesmen" gorm:"type:char(14)"`
	NoRM                    string    `json:"no_rm" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text"`
	Anamnesa                string    `json:"anamnesa" gorm:"type:text"`
	Fisik                   string    `json:"fisik" gorm:"type:text"`
	Psikis                  string    `json:"psikis" gorm:"type:text"`
	FisikLain               string    `json:"fisik_lain" gorm:"type:text"`
	PsikisLain              string    `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang    string    `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis       string    `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                string    `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya    string    `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan   string    `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut     string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain string    `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen          string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen              string    `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen string    `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen   int64     `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen string    `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
}

type AsesmenLanjutanRJPsikologiUpdate struct {
	ID                      string `json:"id" binding:"required"`
	IDPengkajianAwalAsesmen string `json:"id_pengkajian_awal_asesmen" gorm:"type:char(14)"`
	NoRM                    string `json:"no_rm" gorm:"type:text"`
	NoRegistrasi            string `json:"no_registrasi" gorm:"type:text"`
	Anamnesa                string `json:"anamnesa" gorm:"type:text"`
	Fisik                   string `json:"fisik" gorm:"type:text"`
	Psikis                  string `json:"psikis" gorm:"type:text"`
	FisikLain               string `json:"fisik_lain" gorm:"type:text"`
	PsikisLain              string `json:"psikis_lain" gorm:"type:text"`
	PemeriksaanPenunjang    string `json:"pemeriksaan_penunjang" gorm:"type:text"`
	PemeriksaanPsikis       string `json:"pemeriksaan_psikis" gorm:"type:text"`
	Diagnosa                string `json:"diagnosa" gorm:"type:text"`
	PertemuanSelanjutnya    string `json:"pertemuan_selanjutnya" gorm:"type:text"`
	RencanaTerapiTindakan   string `json:"rencana_terapi_tindakan" gorm:"type:text"`
	RencanaTindakLanjut     string `json:"rencana_tindak_lanjut" gorm:"type:text"`
	RencanaTindakLanjutLain string `json:"rencana_tindak_lanjut_lain" gorm:"type:text"`
	TanggalAsesmen          string `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen              string `json:"jam_asesmen" gorm:"type:text"`
	TipePetugasMedisAsesmen string `json:"tipe_petugas_medis_asesmen" gorm:"type:text"`
	KdPetugasMedisAsesmen   int64  `json:"kd_petugas_medis_asesmen" gorm:"type:bigint"`
	NamaPetugasMedisAsesmen string `json:"nama_petugas_medis_asesmen" gorm:"type:text"`
}

/*
Contoh JSON untuk Create Asesmen Lanjutan Rawat Jalan Psikologi:

{
  "id_pengkajian_awal_asesmen": "20240115083000",
  "no_rm": "123456789",
  "no_registrasi": "REG001",
  "anamnesa": "Pasien mengeluh sulit tidur selama 2 bulan terakhir",
  "fisik": "Keadaan umum baik, kesadaran compos mentis",
  "psikis": "Mood depresif, afek datar",
  "fisik_lain": "Tidak ada kelainan fisik lainnya",
  "psikis_lain": "Tidak ada kelainan psikis lainnya",
  "pemeriksaan_penunjang": "Tidak diperlukan",
  "pemeriksaan_psikis": "MMPI, BDI",
  "diagnosa": "F32.1 - Depresi ringan",
  "pertemuan_selanjutnya": "1 minggu lagi",
  "rencana_terapi_tindakan": "Terapi kognitif behavioral",
  "rencana_tindak_lanjut": "Kontrol rutin",
  "rencana_tindak_lanjut_lain": "Konsultasi dengan psikiater jika diperlukan",
  "tanggal_asesmen": "2024-01-15",
  "jam_asesmen": "08:30",
  "tipe_petugas_medis_asesmen": "Psikolog",
  "kd_petugas_medis_asesmen": 1001,
  "nama_petugas_medis_asesmen": "Dr. Jane Smith"
}
*/
