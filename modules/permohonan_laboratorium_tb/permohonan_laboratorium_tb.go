package permohonan_laboratorium_tb

import "time"

type PermohonanLaboratoriumTB struct {
	ID                        string    `json:"id" gorm:"primaryKey;type:char(14)"`
	FasyankesNama             string    `json:"fasyankes_nama" gorm:"type:varchar(100)"`
	FasyankesTelp             string    `json:"fasyankes_telp" gorm:"type:varchar(20)"`
	TakNama                   string    `json:"tak_nama" gorm:"type:varchar(100)"`
	NamaPasien                string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                      string    `json:"no_rm" gorm:"type:varchar(20)"`
	TanggalLahir              string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	Umur                      string    `json:"umur" gorm:"type:varchar(10)"`
	JenisKelamin              string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	NoRegistrasi              string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	AlamatLengkap             string    `json:"alamat_lengkap" gorm:"type:varchar(200)"`
	Kabkot                    string    `json:"kabkot" gorm:"type:varchar(100)"`
	Provinsi                  string    `json:"provinsi" gorm:"type:varchar(100)"`
	CategoriTB                string    `json:"categori_tb" gorm:"type:varchar(50)"`
	SediaanRegSuspek          string    `json:"sediaan_reg_suspek" gorm:"type:varchar(50)"`
	SediaanTglPengembalian    string    `json:"sediaan_tgl_pengembalian" gorm:"type:varchar(20)"`
	SediaanTglPengiriman      string    `json:"sediaan_tgl_pengiriman" gorm:"type:varchar(20)"`
	SediaanTtdPengambil       string    `json:"sediaan_ttd_pengambil" gorm:"type:varchar(100)"`
	AlasanPemeriksaan         string    `json:"alasan_pemeriksaan" gorm:"type:varchar(100)"`
	FollowupPengobatanBulan   string    `json:"followup_pengobatan_bulan" gorm:"type:varchar(20)"`
	FollowupPascaBulan        string    `json:"followup_pasca_bulan" gorm:"type:varchar(20)"`
	NoRegFasy                 string    `json:"no_reg_fasy" gorm:"type:varchar(20)"`
	NoRegKab                  string    `json:"no_reg_kab" gorm:"type:varchar(20)"`
	JenisJumlahPemeriksaan    string    `json:"jenis_jumlah_pemeriksaan" gorm:"type:varchar(100)"`
	BtaX                      string    `json:"bta_x" gorm:"type:varchar(10)"`
	BiakanX                   string    `json:"biakan_x" gorm:"type:varchar(10)"`
	KlasifikasiPenyakit       string    `json:"klasifikasi_penyakit" gorm:"type:varchar(100)"`
	KlasifikasiPenyakitLokasi string    `json:"klasifikasi_penyakit_lokasi" gorm:"type:varchar(100)"`
	StatusHIV                 string    `json:"status_hiv" gorm:"type:varchar(20)"`
	TipeSpesimon              string    `json:"tipe_spesimon" gorm:"type:varchar(50)"`
	TipeLainnyaKet            string    `json:"tipe_lainnya_ket" gorm:"type:varchar(100)"`
	VisualNanah               string    `json:"visual_nanah" gorm:"type:varchar(10)"`
	VisualBercak              string    `json:"visual_bercak" gorm:"type:varchar(10)"`
	VisualAirliur             string    `json:"visual_airliur" gorm:"type:varchar(10)"`
	KdPetugasMedis            int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	CreatedAt                 time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type PermohonanLaboratoriumTBCreate struct {
	FasyankesNama             string `json:"fasyankes_nama" binding:"required"`
	FasyankesTelp             string `json:"fasyankes_telp" binding:"required"`
	TakNama                   string `json:"tak_nama" binding:"required"`
	NamaPasien                string `json:"nama_pasien" binding:"required"`
	NoRM                      string `json:"no_rm" binding:"required"`
	TanggalLahir              string `json:"tanggal_lahir" binding:"required"`
	Umur                      string `json:"umur" binding:"required"`
	JenisKelamin              string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi              string `json:"no_registrasi" binding:"required"`
	AlamatLengkap             string `json:"alamat_lengkap" binding:"required"`
	Kabkot                    string `json:"kabkot" binding:"required"`
	Provinsi                  string `json:"provinsi" binding:"required"`
	CategoriTB                string `json:"categori_tb" binding:"required"`
	SediaanRegSuspek          string `json:"sediaan_reg_suspek"`
	SediaanTglPengembalian    string `json:"sediaan_tgl_pengembalian"`
	SediaanTglPengiriman      string `json:"sediaan_tgl_pengiriman"`
	SediaanTtdPengambil       string `json:"sediaan_ttd_pengambil"`
	AlasanPemeriksaan         string `json:"alasan_pemeriksaan" binding:"required"`
	FollowupPengobatanBulan   string `json:"followup_pengobatan_bulan"`
	FollowupPascaBulan        string `json:"followup_pasca_bulan"`
	NoRegFasy                 string `json:"no_reg_fasy"`
	NoRegKab                  string `json:"no_reg_kab"`
	JenisJumlahPemeriksaan    string `json:"jenis_jumlah_pemeriksaan" binding:"required"`
	BtaX                      string `json:"bta_x"`
	BiakanX                   string `json:"biakan_x"`
	KlasifikasiPenyakit       string `json:"klasifikasi_penyakit"`
	KlasifikasiPenyakitLokasi string `json:"klasifikasi_penyakit_lokasi"`
	StatusHIV                 string `json:"status_hiv"`
	TipeSpesimon              string `json:"tipe_spesimon"`
	TipeLainnyaKet            string `json:"tipe_lainnya_ket"`
	VisualNanah               string `json:"visual_nanah"`
	VisualBercak              string `json:"visual_bercak"`
	VisualAirliur             string `json:"visual_airliur"`
	KdPetugasMedis            int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis          string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis          string `json:"tipe_petugas_medis" binding:"required"`
}

type PermohonanLaboratoriumTBUpdate struct {
	ID                        string `json:"id" binding:"required"`
	FasyankesNama             string `json:"fasyankes_nama" binding:"required"`
	FasyankesTelp             string `json:"fasyankes_telp" binding:"required"`
	TakNama                   string `json:"tak_nama" binding:"required"`
	NamaPasien                string `json:"nama_pasien" binding:"required"`
	NoRM                      string `json:"no_rm" binding:"required"`
	TanggalLahir              string `json:"tanggal_lahir" binding:"required"`
	Umur                      string `json:"umur" binding:"required"`
	JenisKelamin              string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi              string `json:"no_registrasi" binding:"required"`
	AlamatLengkap             string `json:"alamat_lengkap" binding:"required"`
	Kabkot                    string `json:"kabkot" binding:"required"`
	Provinsi                  string `json:"provinsi" binding:"required"`
	CategoriTB                string `json:"categori_tb" binding:"required"`
	SediaanRegSuspek          string `json:"sediaan_reg_suspek"`
	SediaanTglPengembalian    string `json:"sediaan_tgl_pengembalian"`
	SediaanTglPengiriman      string `json:"sediaan_tgl_pengiriman"`
	SediaanTtdPengambil       string `json:"sediaan_ttd_pengambil"`
	AlasanPemeriksaan         string `json:"alasan_pemeriksaan" binding:"required"`
	FollowupPengobatanBulan   string `json:"followup_pengobatan_bulan"`
	FollowupPascaBulan        string `json:"followup_pasca_bulan"`
	NoRegFasy                 string `json:"no_reg_fasy"`
	NoRegKab                  string `json:"no_reg_kab"`
	JenisJumlahPemeriksaan    string `json:"jenis_jumlah_pemeriksaan" binding:"required"`
	BtaX                      string `json:"bta_x"`
	BiakanX                   string `json:"biakan_x"`
	KlasifikasiPenyakit       string `json:"klasifikasi_penyakit"`
	KlasifikasiPenyakitLokasi string `json:"klasifikasi_penyakit_lokasi"`
	StatusHIV                 string `json:"status_hiv"`
	TipeSpesimon              string `json:"tipe_spesimon"`
	TipeLainnyaKet            string `json:"tipe_lainnya_ket"`
	VisualNanah               string `json:"visual_nanah"`
	VisualBercak              string `json:"visual_bercak"`
	VisualAirliur             string `json:"visual_airliur"`
	KdPetugasMedis            int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis          string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis          string `json:"tipe_petugas_medis" binding:"required"`
}
