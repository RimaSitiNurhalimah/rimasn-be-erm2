package laporanruangan

import (
	"github.com/gin-gonic/gin"
)

type LaporanRuanganRequest struct {
	StartDate string `json:"start_date" validate:"required"`
	EndDate   string `json:"end_date" validate:"required"`
}

type LaporanRuanganResponse struct {
	KelompokUmur                       string `json:"kelompok_umur"`
	RuanganTidakDiInput                int    `json:"ruangan_tidak_di_input"`
	HCU                                int    `json:"hcu"`
	Hemodialisa                        int    `json:"hemodialisa"`
	ICCUICVCUVentilator                int    `json:"iccu_icvcu_ventilator"`
	ICCUICVCUJTLt2                     int    `json:"iccu_icvcu_jt_lt_2"`
	ICUDenganVentilator                int    `json:"icu_dengan_ventilator"`
	ICUVIPDenganVentilator             int    `json:"icu_vip_dengan_ventilator"`
	KamarOperasi                       int    `json:"kamar_operasi"`
	NICUDenganVentilator               int    `json:"nicu_dengan_ventilator"`
	NICUTanpaVentilator                int    `json:"nicu_tanpa_ventilator"`
	PICUDenganVentilator               int    `json:"picu_dengan_ventilator"`
	Ponek                              int    `json:"ponek"`
	RuangAnak                          int    `json:"ruang_anak"`
	RuangBedahLt1                      int    `json:"ruang_bedah_lt_1"`
	RuangBedahLt2                      int    `json:"ruang_bedah_lt_2"`
	RuangBedahLt3                      int    `json:"ruang_bedah_lt_3"`
	RuangHCUNeurologi                  int    `json:"ruang_hcu_neurologi"`
	RuangKebidanan                     int    `json:"ruang_kebidanan"`
	RuangKhemoterapi                   int    `json:"ruang_khemoterapi"`
	RuangMata                          int    `json:"ruang_mata"`
	RuangNeurologi                     int    `json:"ruang_neurologi"`
	RuangParuParu                      int    `json:"ruang_paru_paru"`
	RuangParuParuTBMDR                 int    `json:"ruang_paru_paru_tbmdr"`
	RuangPelayananJantungTerpaduLt1    int    `json:"ruang_pelayanan_jantung_terpadu_lt_1"`
	RuangPenyakitDalamInfeksius        int    `json:"ruang_penyakit_dalam_infeksius"`
	RuangPenyakitDalamNonInfeksius     int    `json:"ruang_penyakit_dalam_non_infeksius"`
	RuangPenyakitDalamNonInfeksiusCAPD int    `json:"ruang_penyakit_dalam_non_infeksius_capd"`
	RuangPerawatanPinere               int    `json:"ruang_perawatan_pinere"`
	RuangPerinatologi                  int    `json:"ruang_perinatologi"`
	RuangPutriBetikHatiLtII            int    `json:"ruang_putri_betik_hati_lt_ii"`
	RuangPutriBetikHatiLtIII           int    `json:"ruang_putri_betik_hati_lt_iii"`
	RuangPutriBetikHatiLtIV            int    `json:"ruang_putri_betik_hati_lt_iv"`
	RuangTHT                           int    `json:"ruang_tht"`
	RuangVIPA                          int    `json:"ruang_vip_a"`
	RuanganVVIP                        int    `json:"ruangan_vvip"`
	RujukanInternalDenganVentilator    int    `json:"rujukan_internal_dengan_ventilator"`
	Total                              int    `json:"total"`
}

type LaporanRuanganService interface {
	GetLaporanRuangan(req LaporanRuanganRequest) ([]LaporanRuanganResponse, error)
}

type LaporanRuanganController interface {
	GetLaporanRuangan(c *gin.Context)
}

type LaporanRuanganServer interface {
	Init()
}
