package asesmenulangpenatalaksanaannyeri

import (
	"time"
)

type AsesmenUlangPenatalaksanaanNyeri struct {
	ID            	    string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama          	    string 	  `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi        string	  `json:"no_registrasi" gorm:"type:varchar(50)"`
	NoRM          	    string	  `json:"no_rm" gorm:"type:varchar(50)"`
	TanggalLahir  	    string 	  `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	JenisKelamin  	    string	  `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin      int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Parameter     	    string	  `json:"parameter" gorm:"type:text"`
	Penilaian     	    string	  `json:"penilaian" gorm:"type:text"`
	Penatalaksanaan	    string	  `json:"penatalaksanaan" gorm:"type:text"`
	TtdPerawat    	    string	  `json:"ttd_perawat" gorm:"type:varchar(100)"`
	TglPaliatif         string	  `json:"tgl_paliatif" gorm:"type:varchar(20)"`
	ShiftPagiJam        string	  `json:"shift_pagi_jam" gorm:"type:varchar(20)"`
	ShiftPagiQuality    string	  `json:"shift_pagi_quality" gorm:"type:text"`
	ShiftPagiRegion     string	  `json:"shift_pagi_region" gorm:"type:text"`
	ShiftPagiSeverty    string    `json:"shift_pagi_severty" gorm:"type:varchar(20)"`
	ShiftPagiTime       string    `json:"shift_pagi_time" gorm:"type:text"`
	ShiftSoreJam        string    `json:"shift_sore_jam" gorm:"type:varchar(20)"`
	ShiftSorePaliatif   string    `json:"shift_sore_paliatif" gorm:"type:text"`
	ShiftSoreQuality    string    `json:"shift_sore_quality" gorm:"type:text"`
	ShiftSoreRegion     string    `json:"shift_sore_region" gorm:"type:text"`
	ShiftSoreSeverty    string    `json:"shift_sore_severty" gorm:"type:varchar(20)"`
	ShiftSoreTime       string 	  `json:"shift_sore_time" gorm:"type:text"`
	ShiftMalamJam       string 	  `json:"shift_malam_jam" gorm:"type:varchar(20)"`
	ShiftMalamPaliatif  string 	  `json:"shift_malam_paliatif" gorm:"type:text"`
	ShiftMalamQuality   string 	  `json:"shift_malam_quality" gorm:"type:text"`
	ShiftMalamRegion    string 	  `json:"shift_malam_region" gorm:"type:text"`
	ShiftMalamSeverty   string 	  `json:"shift_malam_severty" gorm:"type:varchar(20)"`
	ShiftMalamTime      string 	  `json:"shift_malam_time" gorm:"type:text"`
	CreatedAt 		    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt 			time.Time `json:"-" gorm:"autoUpdateTime"`
}
type AsesmenUlangPenatalaksanaanNyeriCreate struct {
	Nama               string `json:"nama"`
	NoRegistrasi       string `json:"no_registrasi"`
	NoRM               string `json:"no_rm"`
	TanggalLahir       string `json:"tanggal_lahir"`
	JenisKelamin       string `json:"jenis_kelamin"`
	KdJenisKelamin     int    `json:"kd_jenis_kelamin"`
	Parameter          string `json:"parameter"`
	Penilaian          string `json:"penilaian"`
	Penatalaksanaan    string `json:"penatalaksanaan"`
	TtdPerawat         string `json:"ttd_perawat"`
	TglPaliatif        string `json:"tgl_paliatif"`
	ShiftPagiJam       string `json:"shift_pagi_jam"`
	ShiftPagiQuality   string `json:"shift_pagi_quality"`
	ShiftPagiRegion    string `json:"shift_pagi_region"`
	ShiftPagiSeverty   string `json:"shift_pagi_severty"`
	ShiftPagiTime      string `json:"shift_pagi_time"`
	ShiftSoreJam       string `json:"shift_sore_jam"`
	ShiftSorePaliatif  string `json:"shift_sore_paliatif"`
	ShiftSoreQuality   string `json:"shift_sore_quality"`
	ShiftSoreRegion    string `json:"shift_sore_region"`
	ShiftSoreSeverty   string `json:"shift_sore_severty"`
	ShiftSoreTime      string `json:"shift_sore_time"`
	ShiftMalamJam      string `json:"shift_malam_jam"`
	ShiftMalamPaliatif string `json:"shift_malam_paliatif"`
	ShiftMalamQuality  string `json:"shift_malam_quality"`
	ShiftMalamRegion   string `json:"shift_malam_region"`
	ShiftMalamSeverty  string `json:"shift_malam_severty"`
	ShiftMalamTime     string `json:"shift_malam_time"`
}
type AsesmenUlangPenatalaksanaanNyeriUpdate struct {
	ID                 string `json:"id"`
	Nama               string `json:"nama"`
	NoRegistrasi       string `json:"no_registrasi"`
	NoRM               string `json:"no_rm"`
	TanggalLahir       string `json:"tanggal_lahir"`
	JenisKelamin       string `json:"jenis_kelamin"`
	KdJenisKelamin     int    `json:"kd_jenis_kelamin"`
	Parameter          string `json:"parameter"`
	Penilaian          string `json:"penilaian"`
	Penatalaksanaan    string `json:"penatalaksanaan"`
	TtdPerawat         string `json:"ttd_perawat"`
	TglPaliatif        string `json:"tgl_paliatif"`
	ShiftPagiJam       string `json:"shift_pagi_jam"`
	ShiftPagiQuality   string `json:"shift_pagi_quality"`
	ShiftPagiRegion    string `json:"shift_pagi_region"`
	ShiftPagiSeverty   string `json:"shift_pagi_severty"`
	ShiftPagiTime      string `json:"shift_pagi_time"`
	ShiftSoreJam       string `json:"shift_sore_jam"`
	ShiftSorePaliatif  string `json:"shift_sore_paliatif"`
	ShiftSoreQuality   string `json:"shift_sore_quality"`
	ShiftSoreRegion    string `json:"shift_sore_region"`
	ShiftSoreSeverty   string `json:"shift_sore_severty"`
	ShiftSoreTime      string `json:"shift_sore_time"`
	ShiftMalamJam      string `json:"shift_malam_jam"`
	ShiftMalamPaliatif string `json:"shift_malam_paliatif"`
	ShiftMalamQuality  string `json:"shift_malam_quality"`
	ShiftMalamRegion   string `json:"shift_malam_region"`
	ShiftMalamSeverty  string `json:"shift_malam_severty"`
	ShiftMalamTime     string `json:"shift_malam_time"`
}