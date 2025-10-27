package catatanpemindahanpasienantarruangan

import (
	"time"
)

type CatatanPemindahanPasienAntarRuangan struct {
	ID                         		   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama                       		   string    `json:"nama" gorm:"type:varchar(100)"`
	NoRegistrasi              		   string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NoRM                      		   string    `json:"no_rm" gorm:"type:varchar(50)"`
	TanggalLahir              		   string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	JenisKelamin              		   string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin            		   int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Tanggal                    		   string    `json:"tanggal" gorm:"type:date"`
	Jam                         	   string    `json:"jam" gorm:"type:varchar(10)"`
	TibaDiRuangDiagnosis       		   string    `json:"tiba_di_ruang_diagnosis" gorm:"type:varchar(100)"`
	DariRuang                  		   string    `json:"dari_ruang" gorm:"type:varchar(100)"`
	KdRuang                    		   int       `json:"kd_ruang" gorm:"type:int"`
	DokterYangMerawat1         		   string    `json:"dokter_yang_merawat1" gorm:"type:varchar(100)"`
	DokterYangMerawat2         		   string    `json:"dokter_yang_merawat2" gorm:"type:varchar(100)"`
	KdDokter                  		   int       `json:"kd_dokter" gorm:"type:int"`
	PasienAtauKeluargaMengetahui	   string    `json:"pasien_atau_keluarga_mengetahui" gorm:"type:text"`
	MasalahKeperawatanUtama   	       string    `json:"masalah_keperawatan_utama" gorm:"type:text"`
	InvasiveYangAkanAtauSudahDilakukan string	 `json:"invasive_yang_akan_atau_sudah_dilakukan" gorm:"type:text"`
	TanggalInvasive            		   string    `json:"tanggal_invasive" gorm:"type:date"`
	RiwayatAlergiAtauReaksiObat		   string    `json:"riwayat_alergi_atau_reaksi_obat" gorm:"type:text"`
	RiwayatReaksi              		   string    `json:"riwayat_reaksi" gorm:"type:text"`
	IntervensiMedik            		   string    `json:"intervensi_medik" gorm:"type:text"`
	HasilInvestigasiAbnormal    	   string    `json:"hasil_investigasi_abnormal" gorm:"type:text"`
	Kewaspadaan                		   string    `json:"kewaspadaan" gorm:"type:text"`
	ObservasiTerakhirPukul     		   string    `json:"observasi_terakhir_pukul" gorm:"type:varchar(10)"`
	Kesadaran                  		   string    `json:"kesadaran" gorm:"type:varchar(50)"`
	PupilReaksiCahayaKanan     		   string    `json:"pupil_reaksi_cahaya_kanan" gorm:"type:varchar(20)"`
	PupilReaksiCahayaKiri      		   string    `json:"pupil_reaksi_cahaya_kiri" gorm:"type:varchar(20)"`
	TD                         		   string    `json:"td" gorm:"type:varchar(20)"`   // Tekanan darah
	Nadi                       		   string    `json:"nadi" gorm:"type:varchar(20)"`
	Suhu                      		   string    `json:"suhu" gorm:"type:varchar(20)"`
	SkalaNyeri                		   string    `json:"skala_nyeri" gorm:"type:varchar(20)"`
	DietAtauNutrisi           		   string    `json:"diet_atau_nutrisi" gorm:"type:text"`
	BatasCairan               		   string    `json:"batas_cairan" gorm:"type:varchar(50)"`
	DietKhusus                		   string    `json:"diet_khusus" gorm:"type:text"`
	Puasa                     		   string    `json:"puasa" gorm:"type:varchar(10)"`
	MulaiPukulPuasa           		   string    `json:"mulai_pukul_puasa" gorm:"type:varchar(10)"`
	BAB                       		   string    `json:"bab" gorm:"type:varchar(20)"`
	BAK                       		   string    `json:"bak" gorm:"type:varchar(20)"`
	KateterJenis              	       string    `json:"kateter_jenis" gorm:"type:varchar(50)"`
	NoKateter                 	       string    `json:"no_kateter" gorm:"type:varchar(50)"`
	TglPemasanganKateter    	       string    `json:"tgl_pemasangan_kateter" gorm:"type:date"`
	Transfer                	       string    `json:"transfer" gorm:"type:text"`
	Mobilisasi              	       string    `json:"mobilisasi" gorm:"type:text"`
	GangguanIndera          	       string    `json:"gangguan_indera" gorm:"type:text"`
	AlatBantuYangDigunakan   	       string    `json:"alat_bantu_yang_digunakan" gorm:"type:text"`
	AlatYangTerpasangInfus      	   string    `json:"alat_yang_terpasang_infus" gorm:"type:text"`
	LokasiInfus                 	   string    `json:"lokasi_infus" gorm:"type:varchar(100)"`
	TglPemasanganInfus          	   string    `json:"tgl_pemasangan_infus" gorm:"type:date"`
	AlatYangTerpasangDrain      	   string    `json:"alat_yang_terpasang_drain" gorm:"type:text"`
	LokasiDrain                	       string    `json:"lokasi_drain" gorm:"type:varchar(100)"`
	TglPemasanganDrain          	   string    `json:"tgl_pemasangan_drain" gorm:"type:date"`
	AlatYangTerpasangTranfusi   	   string    `json:"alat_yang_terpasang_tranfusi" gorm:"type:text"`
	LokasiTranfusi              	   string    `json:"lokasi_tranfusi" gorm:"type:varchar(100)"`
	TglPemasanganTranfusi       	   string    `json:"tgl_pemasangan_tranfusi" gorm:"type:date"`
	AlatYangTerpasangKateter    	   string    `json:"alat_yang_terpasang_kateter" gorm:"type:text"`
	LokasiKateter               	   string    `json:"lokasi_kateter" gorm:"type:varchar(100)"`
	TglPemasanganKateter2      	       string    `json:"tgl_pemasangan_kateter2" gorm:"type:date"`
	AlatYangTerpasangLainnya    	   string    `json:"alat_yang_terpasang_lainnya" gorm:"type:text"`
	LokasiPemasanganLainnya     	   string    `json:"lokasi_pemasangan_lainnya" gorm:"type:varchar(100)"`
	TglPemasanganLainnya        	   string    `json:"tgl_pemasangan_lainnya" gorm:"type:date"`
	TindakanAtauKebutuhanKhusus  	   string    `json:"tindakan_atau_kebutuhan_khusus" gorm:"type:text"`
	CreatedAt						   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt						   time.Time `json:"-" gorm:"autoUpdateTime"`
}
type CatatanPemindahanPasienAntarRuanganCreate struct {
	Nama                       		   string    `json:"nama"`
	NoRegistrasi              		   string    `json:"no_registrasi"`
	NoRM                      		   string    `json:"no_rm"`
	TanggalLahir              		   string    `json:"tanggal_lahir"`
	JenisKelamin              		   string    `json:"jenis_kelamin"`
	KdJenisKelamin            		   int       `json:"kd_jenis_kelamin"`
	Tanggal                    		   string    `json:"tanggal"`
	Jam                         	   string    `json:"jam"`
	TibaDiRuangDiagnosis       		   string    `json:"tiba_di_ruang_diagnosis"`
	DariRuang                  		   string    `json:"dari_ruang"`
	KdRuang                    		   int       `json:"kd_ruang"`
	DokterYangMerawat1         		   string    `json:"dokter_yang_merawat1"`
	DokterYangMerawat2         		   string    `json:"dokter_yang_merawat2"`
	KdDokter                  		   int       `json:"kd_dokter"`
	PasienAtauKeluargaMengetahui	   string    `json:"pasien_atau_keluarga_mengetahui"`
	MasalahKeperawatanUtama   	       string    `json:"masalah_keperawatan_utama"`
	InvasiveYangAkanAtauSudahDilakukan string	 `json:"invasive_yang_akan_atau_sudah_dilakukan"`
	TanggalInvasive            		   string    `json:"tanggal_invasive"`
	RiwayatAlergiAtauReaksiObat		   string    `json:"riwayat_alergi_atau_reaksi_obat"`
	RiwayatReaksi              		   string    `json:"riwayat_reaksi"`
	IntervensiMedik            		   string    `json:"intervensi_medik"`
	HasilInvestigasiAbnormal    	   string    `json:"hasil_investigasi_abnormal"`
	Kewaspadaan                		   string    `json:"kewaspadaan"`
	ObservasiTerakhirPukul     		   string    `json:"observasi_terakhir_pukul"`
	Kesadaran                  		   string    `json:"kesadaran"`
	PupilReaksiCahayaKanan     		   string    `json:"pupil_reaksi_cahaya_kanan"`
	PupilReaksiCahayaKiri      		   string    `json:"pupil_reaksi_cahaya_kiri"`
	TD                         		   string    `json:"td"`   // Tekanan darah
	Nadi                       		   string    `json:"nadi"`
	Suhu                      		   string    `json:"suhu"`
	SkalaNyeri                		   string    `json:"skala_nyeri"`
	DietAtauNutrisi           		   string    `json:"diet_atau_nutrisi"`
	BatasCairan               		   string    `json:"batas_cairan"`
	DietKhusus                		   string    `json:"diet_khusus"`
	Puasa                     		   string    `json:"puasa"`
	MulaiPukulPuasa           		   string    `json:"mulai_pukul_puasa"`
	BAB                       		   string    `json:"bab"`
	BAK                       		   string    `json:"bak"`
	KateterJenis              	       string    `json:"kateter_jenis"`
	NoKateter                 	       string    `json:"no_kateter"`
	TglPemasanganKateter    	       string    `json:"tgl_pemasangan_kateter"`
	Transfer                	       string    `json:"transfer"`
	Mobilisasi              	       string    `json:"mobilisasi"`
	GangguanIndera          	       string    `json:"gangguan_indera"`
	AlatBantuYangDigunakan   	       string    `json:"alat_bantu_yang_digunakan"`
	AlatYangTerpasangInfus      	   string    `json:"alat_yang_terpasang_infus"`
	LokasiInfus                 	   string    `json:"lokasi_infus"`
	TglPemasanganInfus          	   string    `json:"tgl_pemasangan_infus"`
	AlatYangTerpasangDrain      	   string    `json:"alat_yang_terpasang_drain"`
	LokasiDrain                	       string    `json:"lokasi_drain"`
	TglPemasanganDrain          	   string    `json:"tgl_pemasangan_drain"`
	AlatYangTerpasangTranfusi   	   string    `json:"alat_yang_terpasang_tranfusi"`
	LokasiTranfusi              	   string    `json:"lokasi_tranfusi"`
	TglPemasanganTranfusi       	   string    `json:"tgl_pemasangan_tranfusi"`
	AlatYangTerpasangKateter    	   string    `json:"alat_yang_terpasang_kateter"`
	LokasiKateter               	   string    `json:"lokasi_kateter"`
	TglPemasanganKateter2      	       string    `json:"tgl_pemasangan_kateter2"`
	AlatYangTerpasangLainnya    	   string    `json:"alat_yang_terpasang_lainnya"`
	LokasiPemasanganLainnya     	   string    `json:"lokasi_pemasangan_lainnya"`
	TglPemasanganLainnya        	   string    `json:"tgl_pemasangan_lainnya"`
	TindakanAtauKebutuhanKhusus  	   string    `json:"tindakan_atau_kebutuhan_khusus"`
}
type CatatanPemindahanPasienAntarRuanganUpdate struct {
	ID                         		   string    `json:"id"`
	Nama                       		   string    `json:"nama"`
	NoRegistrasi              		   string    `json:"no_registrasi"`
	NoRM                      		   string    `json:"no_rm"`
	TanggalLahir              		   string    `json:"tanggal_lahir"`
	JenisKelamin              		   string    `json:"jenis_kelamin"`
	KdJenisKelamin            		   int       `json:"kd_jenis_kelamin"`
	Tanggal                    		   string    `json:"tanggal"`
	Jam                         	   string    `json:"jam"`
	TibaDiRuangDiagnosis       		   string    `json:"tiba_di_ruang_diagnosis"`
	DariRuang                  		   string    `json:"dari_ruang"`
	KdRuang                    		   int       `json:"kd_ruang"`
	DokterYangMerawat1         		   string    `json:"dokter_yang_merawat1"`
	DokterYangMerawat2         		   string    `json:"dokter_yang_merawat2"`
	KdDokter                  		   int       `json:"kd_dokter"`
	PasienAtauKeluargaMengetahui	   string    `json:"pasien_atau_keluarga_mengetahui"`
	MasalahKeperawatanUtama   	       string    `json:"masalah_keperawatan_utama"`
	InvasiveYangAkanAtauSudahDilakukan string	 `json:"invasive_yang_akan_atau_sudah_dilakukan"`
	TanggalInvasive            		   string    `json:"tanggal_invasive"`
	RiwayatAlergiAtauReaksiObat		   string    `json:"riwayat_alergi_atau_reaksi_obat"`
	RiwayatReaksi              		   string    `json:"riwayat_reaksi"`
	IntervensiMedik            		   string    `json:"intervensi_medik"`
	HasilInvestigasiAbnormal    	   string    `json:"hasil_investigasi_abnormal"`
	Kewaspadaan                		   string    `json:"kewaspadaan"`
	ObservasiTerakhirPukul     		   string    `json:"observasi_terakhir_pukul"`
	Kesadaran                  		   string    `json:"kesadaran"`
	PupilReaksiCahayaKanan     		   string    `json:"pupil_reaksi_cahaya_kanan"`
	PupilReaksiCahayaKiri      		   string    `json:"pupil_reaksi_cahaya_kiri"`
	TD                         		   string    `json:"td"`   // Tekanan darah
	Nadi                       		   string    `json:"nadi"`
	Suhu                      		   string    `json:"suhu"`
	SkalaNyeri                		   string    `json:"skala_nyeri"`
	DietAtauNutrisi           		   string    `json:"diet_atau_nutrisi"`
	BatasCairan               		   string    `json:"batas_cairan"`
	DietKhusus                		   string    `json:"diet_khusus"`
	Puasa                     		   string    `json:"puasa"`
	MulaiPukulPuasa           		   string    `json:"mulai_pukul_puasa"`
	BAB                       		   string    `json:"bab"`
	BAK                       		   string    `json:"bak"`
	KateterJenis              	       string    `json:"kateter_jenis"`
	NoKateter                 	       string    `json:"no_kateter"`
	TglPemasanganKateter    	       string    `json:"tgl_pemasangan_kateter"`
	Transfer                	       string    `json:"transfer"`
	Mobilisasi              	       string    `json:"mobilisasi"`
	GangguanIndera          	       string    `json:"gangguan_indera"`
	AlatBantuYangDigunakan   	       string    `json:"alat_bantu_yang_digunakan"`
	AlatYangTerpasangInfus      	   string    `json:"alat_yang_terpasang_infus"`
	LokasiInfus                 	   string    `json:"lokasi_infus"`
	TglPemasanganInfus          	   string    `json:"tgl_pemasangan_infus"`
	AlatYangTerpasangDrain      	   string    `json:"alat_yang_terpasang_drain"`
	LokasiDrain                	       string    `json:"lokasi_drain"`
	TglPemasanganDrain          	   string    `json:"tgl_pemasangan_drain"`
	AlatYangTerpasangTranfusi   	   string    `json:"alat_yang_terpasang_tranfusi"`
	LokasiTranfusi              	   string    `json:"lokasi_tranfusi"`
	TglPemasanganTranfusi       	   string    `json:"tgl_pemasangan_tranfusi"`
	AlatYangTerpasangKateter    	   string    `json:"alat_yang_terpasang_kateter"`
	LokasiKateter               	   string    `json:"lokasi_kateter"`
	TglPemasanganKateter2      	       string    `json:"tgl_pemasangan_kateter2"`
	AlatYangTerpasangLainnya    	   string    `json:"alat_yang_terpasang_lainnya"`
	LokasiPemasanganLainnya     	   string    `json:"lokasi_pemasangan_lainnya"`
	TglPemasanganLainnya        	   string    `json:"tgl_pemasangan_lainnya"`
	TindakanAtauKebutuhanKhusus  	   string    `json:"tindakan_atau_kebutuhan_khusus"`
}
