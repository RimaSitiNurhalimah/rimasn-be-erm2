package order_operasi

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderOperasiService interface {
	CreateOrderOperasi(input *OrderOperasiCreate) (*OrderOperasi, error)
	GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64) ([]OrderOperasi, int64, error)
	UpdateOrder(input *OrderOperasiUpdate) (*OrderOperasi, error)
	PublishOrder(nomorOrder string) error
}

type orderOperasiService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderOperasiService(database *gorm.DB, nc *nats.Conn) OrderOperasiService {
	return &orderOperasiService{
		database: database,
		nc:       nc,
	}
}

func (s *orderOperasiService) CreateOrderOperasi(input *OrderOperasiCreate) (*OrderOperasi, error) {
	now := time.Now()

	orderOperasi := OrderOperasi{
		NomorOrder:                    now.Format("20060102150405"),
		NoRegistrasi:                  input.NoRegistrasi,
		NoRm:                          input.NoRm,
		NamaPasien:                    input.NamaPasien,
		CaraBayar:                     input.CaraBayar,
		JenisKelamin:                  input.JenisKelamin,
		TanggalLahir:                  input.TanggalLahir,
		KdInstalasi:                   input.KdInstalasi,
		NamaInstalasi:                 input.NamaInstalasi,
		KdUnitLayanan:                 input.KdUnitLayanan,
		NamaUnitLayanan:               input.NamaUnitLayanan,
		KdUnitLayananDokterOperator:   input.KdUnitLayananDokterOperator,
		NamaUnitLayananDokterOperator: input.NamaUnitLayananDokterOperator,
		KdDokterPengirim:              input.KdDokterPengirim,
		NamaDokterPengirim:            input.NamaDokterPengirim,
		KdDokterOperator:              input.KdDokterOperator,
		NamaDokterOperator:            input.NamaDokterOperator,
		TanggalOperasi:                input.TanggalOperasi,
		JamMulai:                      input.JamMulai,
		JamSelesai:                    input.JamSelesai,
		DiganosaPraBedah:              input.DiganosaPraBedah,
		GolonganOperasi:               input.GolonganOperasi,
		MacamOperasi:                  input.MacamOperasi,
		UrgensiOperasi:                input.UrgensiOperasi,
		KdGedung:                      input.KdGedung,
		Gedung:                        input.Gedung,
		KdRuangan:                     input.KdRuangan,
		Ruangan:                       input.Ruangan,
		KdKamar:                       input.KdKamar,
		Kamar:                         input.Kamar,
		TanggalOrder:                  now.Format("02-01-2006 12:29:01"),
	}

	fmt.Printf("Order Operasi: %+v\n", orderOperasi)

	if err := s.database.Table("erm.order_operasi").Create(&orderOperasi).Error; err != nil {
		return nil, err
	}
	return &orderOperasi, nil
}

func (s *orderOperasiService) GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64) ([]OrderOperasi, int64, error) {
	var orders []OrderOperasi
	var totalRow int64

	query := s.database.Table("erm.order_operasi").Model(&OrderOperasi{})
	query = query.Where("no_registrasi = ?", noReg)

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if kdDokterPengirim != 0 {
		query = query.Where("kd_dokter_pengirim = ?", kdDokterPengirim)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderOperasiService) UpdateOrder(input *OrderOperasiUpdate) (*OrderOperasi, error) {
	var orderOperasi OrderOperasi

	if err := s.database.Table("erm.order_operasi").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderOperasi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderOperasi.KdDokterOperator = input.KdDokterOperator
	orderOperasi.NamaDokterOperator = input.NamaDokterOperator
	orderOperasi.TanggalOperasi = input.TanggalOperasi
	orderOperasi.JamMulai = input.JamMulai
	orderOperasi.JamSelesai = input.JamSelesai

	if err := s.database.Table("erm.order_operasi").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}

	return &orderOperasi, nil
}

func (s *orderOperasiService) PublishOrder(nomorOrder string) error {
	var orderOperasi OrderOperasi

	if err := s.database.Table("erm.order_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := OrderOperasi{
		NomorOrder:         orderOperasi.NomorOrder,
		NoRegistrasi:       orderOperasi.NoRegistrasi,
		CaraBayar:          orderOperasi.CaraBayar,
		KdInstalasi:        orderOperasi.KdInstalasi,
		NamaInstalasi:      orderOperasi.NamaInstalasi,
		KdDokterPengirim:   orderOperasi.KdDokterPengirim,
		NamaDokterPengirim: orderOperasi.NamaDokterPengirim,
		KdDokterOperator:   orderOperasi.KdDokterOperator,
		NamaDokterOperator: orderOperasi.NamaDokterOperator,
		TanggalOperasi:     orderOperasi.TanggalOperasi,
		TanggalOrder:       orderOperasi.TanggalOrder,
		JamMulai:           orderOperasi.JamMulai,
		JamSelesai:         orderOperasi.JamSelesai,
		DiganosaPraBedah:   orderOperasi.DiganosaPraBedah,
		GolonganOperasi:    orderOperasi.GolonganOperasi,
		MacamOperasi:       orderOperasi.MacamOperasi,
		UrgensiOperasi:     orderOperasi.UrgensiOperasi,
		KdGedung:           orderOperasi.KdGedung,
		Gedung:             orderOperasi.Gedung,
		KdRuangan:          orderOperasi.KdRuangan,
		Ruangan:            orderOperasi.Ruangan,
		KdKamar:            orderOperasi.KdKamar,
		Kamar:              orderOperasi.Kamar,
		StatusOrder:        "diajukan",
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.operasi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_operasi 
          SET status_order = 'diajukan', diajukan = ? 
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status Kirim Ke Operasi: %v", err)
	}

	return nil
}
