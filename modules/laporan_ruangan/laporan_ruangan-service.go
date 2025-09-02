package laporanruangan

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

type laporanRuanganService struct {
	db *gorm.DB
}

func NewLaporanRuanganService(db *gorm.DB) LaporanRuanganService {
	return &laporanRuanganService{
		db: db,
	}
}

func (s *laporanRuanganService) GetLaporanRuangan(req LaporanRuanganRequest) ([]LaporanRuanganResponse, error) {
	query := `SELECT * FROM erm.pivot_umur_by_ruangan($1, $2)`

	rows, err := s.db.Raw(query, req.StartDate, req.EndDate).Rows()
	if err != nil {
		log.Printf("Error executing query: %v", err)
		return nil, fmt.Errorf("gagal mengambil data laporan ruangan: %v", err)
	}
	defer rows.Close()

	var results []LaporanRuanganResponse
	for rows.Next() {
		var row LaporanRuanganResponse
		err := rows.Scan(
			&row.KelompokUmur,
			&row.RuanganTidakDiInput,
			&row.HCU,
			&row.Hemodialisa,
			&row.ICCUICVCUVentilator,
			&row.ICCUICVCUJTLt2,
			&row.ICUDenganVentilator,
			&row.ICUVIPDenganVentilator,
			&row.KamarOperasi,
			&row.NICUDenganVentilator,
			&row.NICUTanpaVentilator,
			&row.PICUDenganVentilator,
			&row.Ponek,
			&row.RuangAnak,
			&row.RuangBedahLt1,
			&row.RuangBedahLt2,
			&row.RuangBedahLt3,
			&row.RuangHCUNeurologi,
			&row.RuangKebidanan,
			&row.RuangKhemoterapi,
			&row.RuangMata,
			&row.RuangNeurologi,
			&row.RuangParuParu,
			&row.RuangParuParuTBMDR,
			&row.RuangPelayananJantungTerpaduLt1,
			&row.RuangPenyakitDalamInfeksius,
			&row.RuangPenyakitDalamNonInfeksius,
			&row.RuangPenyakitDalamNonInfeksiusCAPD,
			&row.RuangPerawatanPinere,
			&row.RuangPerinatologi,
			&row.RuangPutriBetikHatiLtII,
			&row.RuangPutriBetikHatiLtIII,
			&row.RuangPutriBetikHatiLtIV,
			&row.RuangTHT,
			&row.RuangVIPA,
			&row.RuanganVVIP,
			&row.RujukanInternalDenganVentilator,
			&row.Total,
		)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			return nil, fmt.Errorf("gagal membaca data laporan ruangan: %v", err)
		}
		results = append(results, row)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating rows: %v", err)
		return nil, fmt.Errorf("gagal memproses data laporan ruangan: %v", err)
	}

	return results, nil
}
