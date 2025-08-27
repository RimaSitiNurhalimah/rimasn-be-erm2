package hasil_pemeriksaan_laboratorium

import "time"

type HasilPemeriksaanLaboratorium struct {
	ID                    string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NamaPasien            string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                  string    `json:"no_rm" gorm:"type:varchar(20)"`
	TanggalLahir          string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	Umur                  string    `json:"umur" gorm:"type:varchar(10)"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	NoRegLab              string    `json:"no_reg_lab" gorm:"type:varchar(20)"`
	BTASewaktu1Tanggal    string    `json:"bta_sewaktu1_tanggal" gorm:"type:varchar(20)"`
	BTASewaktu1Hasil      string    `json:"bta_sewaktu1_hasil" gorm:"type:varchar(50)"`
	BTAPagiTanggal        string    `json:"bta_pagi_tanggal" gorm:"type:varchar(20)"`
	BTAPagiHasil          string    `json:"bta_pagi_hasil" gorm:"type:varchar(50)"`
	BTASewaktu2Tanggal    string    `json:"bta_sewaktu2_tanggal" gorm:"type:varchar(20)"`
	BTASewaktu2Hasil      string    `json:"bta_sewaktu2_hasil" gorm:"type:varchar(50)"`
	XpertSewaktuTanggal   string    `json:"xpert_sewaktu_tanggal" gorm:"type:varchar(20)"`
	XpertSewaktuHasil     string    `json:"xpert_sewaktu_hasil" gorm:"type:varchar(50)"`
	LPATanggal            string    `json:"lpa_tanggal" gorm:"type:varchar(20)"`
	LpaINH                string    `json:"lpa_inh" gorm:"type:varchar(10)"`
	LpaRIF                string    `json:"lpa_rif" gorm:"type:varchar(10)"`
	LpaNeg                string    `json:"lpa_neg" gorm:"type:varchar(10)"`
	CultureSewaktuTanggal string    `json:"culture_sewaktu_tanggal" gorm:"type:varchar(20)"`
	CultureSewaktuHasil   string    `json:"culture_sewaktu_hasil" gorm:"type:varchar(50)"`
	DstTanggal            string    `json:"dst_tanggal" gorm:"type:varchar(20)"`
	DstH                  string    `json:"dst_h" gorm:"type:varchar(10)"`
	DstR                  string    `json:"dst_r" gorm:"type:varchar(10)"`
	DstE                  string    `json:"dst_e" gorm:"type:varchar(10)"`
	DstS                  string    `json:"dst_s" gorm:"type:varchar(10)"`
	DstKm                 string    `json:"dst_km" gorm:"type:varchar(10)"`
	DstAmk                string    `json:"dst_amk" gorm:"type:varchar(10)"`
	DstCfx                string    `json:"dst_cfx" gorm:"type:varchar(10)"`
	KriteriaSuspekMDR     string    `json:"kriteria_suspek_mdr" gorm:"type:varchar(100)"`
	KdPetugasMedis        int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis      string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	CreatedAt             time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanLaboratoriumCreate struct {
	NamaPasien            string `json:"nama_pasien" binding:"required"`
	NoRM                  string `json:"no_rm" binding:"required"`
	TanggalLahir          string `json:"tanggal_lahir" binding:"required"`
	Umur                  string `json:"umur" binding:"required"`
	JenisKelamin          string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi          string `json:"no_registrasi" binding:"required"`
	NoRegLab              string `json:"no_reg_lab" binding:"required"`
	BTASewaktu1Tanggal    string `json:"bta_sewaktu1_tanggal"`
	BTASewaktu1Hasil      string `json:"bta_sewaktu1_hasil"`
	BTAPagiTanggal        string `json:"bta_pagi_tanggal"`
	BTAPagiHasil          string `json:"bta_pagi_hasil"`
	BTASewaktu2Tanggal    string `json:"bta_sewaktu2_tanggal"`
	BTASewaktu2Hasil      string `json:"bta_sewaktu2_hasil"`
	XpertSewaktuTanggal   string `json:"xpert_sewaktu_tanggal"`
	XpertSewaktuHasil     string `json:"xpert_sewaktu_hasil"`
	LPATanggal            string `json:"lpa_tanggal"`
	LpaINH                string `json:"lpa_inh"`
	LpaRIF                string `json:"lpa_rif"`
	LpaNeg                string `json:"lpa_neg"`
	CultureSewaktuTanggal string `json:"culture_sewaktu_tanggal"`
	CultureSewaktuHasil   string `json:"culture_sewaktu_hasil"`
	DstTanggal            string `json:"dst_tanggal"`
	DstH                  string `json:"dst_h"`
	DstR                  string `json:"dst_r"`
	DstE                  string `json:"dst_e"`
	DstS                  string `json:"dst_s"`
	DstKm                 string `json:"dst_km"`
	DstAmk                string `json:"dst_amk"`
	DstCfx                string `json:"dst_cfx"`
	KriteriaSuspekMDR     string `json:"kriteria_suspek_mdr"`
	KdPetugasMedis        int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis      string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis      string `json:"tipe_petugas_medis" binding:"required"`
}

type HasilPemeriksaanLaboratoriumUpdate struct {
	ID                    string `json:"id" binding:"required"`
	NamaPasien            string `json:"nama_pasien" binding:"required"`
	NoRM                  string `json:"no_rm" binding:"required"`
	TanggalLahir          string `json:"tanggal_lahir" binding:"required"`
	Umur                  string `json:"umur" binding:"required"`
	JenisKelamin          string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi          string `json:"no_registrasi" binding:"required"`
	NoRegLab              string `json:"no_reg_lab" binding:"required"`
	BTASewaktu1Tanggal    string `json:"bta_sewaktu1_tanggal"`
	BTASewaktu1Hasil      string `json:"bta_sewaktu1_hasil"`
	BTAPagiTanggal        string `json:"bta_pagi_tanggal"`
	BTAPagiHasil          string `json:"bta_pagi_hasil"`
	BTASewaktu2Tanggal    string `json:"bta_sewaktu2_tanggal"`
	BTASewaktu2Hasil      string `json:"bta_sewaktu2_hasil"`
	XpertSewaktuTanggal   string `json:"xpert_sewaktu_tanggal"`
	XpertSewaktuHasil     string `json:"xpert_sewaktu_hasil"`
	LPATanggal            string `json:"lpa_tanggal"`
	LpaINH                string `json:"lpa_inh"`
	LpaRIF                string `json:"lpa_rif"`
	LpaNeg                string `json:"lpa_neg"`
	CultureSewaktuTanggal string `json:"culture_sewaktu_tanggal"`
	CultureSewaktuHasil   string `json:"culture_sewaktu_hasil"`
	DstTanggal            string `json:"dst_tanggal"`
	DstH                  string `json:"dst_h"`
	DstR                  string `json:"dst_r"`
	DstE                  string `json:"dst_e"`
	DstS                  string `json:"dst_s"`
	DstKm                 string `json:"dst_km"`
	DstAmk                string `json:"dst_amk"`
	DstCfx                string `json:"dst_cfx"`
	KriteriaSuspekMDR     string `json:"kriteria_suspek_mdr"`
	KdPetugasMedis        int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis      string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis      string `json:"tipe_petugas_medis" binding:"required"`
}
