package order_cathlab

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderCathlabService interface {
	CreateOrderCathlab(input *OrderCathlabCreate) (*OrderCathlab, error)
	GetListOrderCathlab(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]OrderCathlab, int64, error)
	UpdateOrder(input *OrderCathlabUpdate) (*OrderCathlab, error)
	PublishOrder(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
}

type orderCathlabService struct {
	database *gorm.DB
	nc       *nats.Conn
	logger   *log.Logger
}

func NewOrderCathlabService(database *gorm.DB, nc *nats.Conn) OrderCathlabService {
	return &orderCathlabService{
		database: database,
		nc:       nc,
		logger:   log.New(os.Stdout, "[ORDER-CATHLAB] ", log.LstdFlags),
	}
}

func (s *orderCathlabService) CreateOrderCathlab(input *OrderCathlabCreate) (*OrderCathlab, error) {
	s.logger.Printf("Memulai pembuatan order cathlab untuk Pasien NoRM: %s, NoRegistrasi: %s", input.NoRm, input.NoRegistrasi)

	var completedOperationsCount int64
	if err := s.database.Table("erm.order_cathlab").
		Where("no_rm = ? AND status_order = 'selesai'", input.NoRm).
		Count(&completedOperationsCount).Error; err != nil {
		s.logger.Printf("Gagal menghitung cathlab yang selesai: %v", err)
		return nil, err
	}

	cathlabKe := completedOperationsCount + 1

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderCathlab := OrderCathlab{
			NomorOrder:                    nomorOrder,
			KDUnitBpjs:                    input.KDUnitBpjs,
			NoRegistrasi:                  input.NoRegistrasi,
			NoPesertaBpjs:                 input.NoPesertaBpjs,
			KodeBooking:                   input.KodeBooking,
			NoRm:                          input.NoRm,
			NamaPasien:                    input.NamaPasien,
			CathlabKe:                     cathlabKe,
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
			TanggalCathlab:                input.TanggalCathlab,
			JamMulai:                      input.JamMulai,
			JamSelesai:                    input.JamSelesai,
			DiganosaPraBedah:              input.DiganosaPraBedah,
			GolonganCathlab:               input.GolonganCathlab,
			MacamCathlab:                  input.MacamCathlab,
			UrgensiCathlab:                input.UrgensiCathlab,
			KdGedung:                      input.KdGedung,
			Gedung:                        input.Gedung,
			KdRuangan:                     input.KdRuangan,
			Ruangan:                       input.Ruangan,
			KdKamar:                       input.KdKamar,
			Kamar:                         input.Kamar,
			TanggalOrder:                  now.Format("02-01-2006 15:04:05"),
		}

		err := s.database.Table("erm.order_cathlab").Create(&orderCathlab).Error
		if err == nil {
			s.logger.Printf("Berhasil membuat order cathlab dengan Nomor Order: %s", orderCathlab.NomorOrder)
			return &orderCathlab, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		s.logger.Printf("Terjadi duplikasi nomor order, mencoba lagi dalam 1 detik...")
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderCathlab := OrderCathlab{
		NomorOrder:                    nomorOrder,
		KDUnitBpjs:                    input.KDUnitBpjs,
		NoRegistrasi:                  input.NoRegistrasi,
		NoPesertaBpjs:                 input.NoPesertaBpjs,
		KodeBooking:                   input.KodeBooking,
		NoRm:                          input.NoRm,
		NamaPasien:                    input.NamaPasien,
		CathlabKe:                     cathlabKe,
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
		TanggalCathlab:                input.TanggalCathlab,
		JamMulai:                      input.JamMulai,
		JamSelesai:                    input.JamSelesai,
		DiganosaPraBedah:              input.DiganosaPraBedah,
		GolonganCathlab:               input.GolonganCathlab,
		MacamCathlab:                  input.MacamCathlab,
		UrgensiCathlab:                input.UrgensiCathlab,
		KdGedung:                      input.KdGedung,
		Gedung:                        input.Gedung,
		KdRuangan:                     input.KdRuangan,
		Ruangan:                       input.Ruangan,
		KdKamar:                       input.KdKamar,
		Kamar:                         input.Kamar,
		TanggalOrder:                  now.Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_cathlab").Create(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal membuat order cathlab: %v", err)
		return nil, err
	}

	s.logger.Printf("Berhasil membuat order cathlab dengan Nomor Order: %s", orderCathlab.NomorOrder)
	return &orderCathlab, nil
}

func (s *orderCathlabService) GetListOrderCathlab(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]OrderCathlab, int64, error) {
	s.logger.Printf("Memulai pencarian daftar order cathlab...")
	s.logger.Printf("Parameter pencarian: NoReg=%s, Limit=%d, Page=%d, Status=%s, KdDokterPengirim=%d, Search=%s",
		noReg, limit, page, statusOrder, kdDokterPengirim, search)

	var orders []OrderCathlab
	var totalRow int64

	query := s.database.Table("erm.order_cathlab").Model(&OrderCathlab{}).Order("tanggal_cathlab DESC")

	if noRm != "" && noReg == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noReg != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ? AND status_order = ?", noRm, noReg, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if statusOrder != "" {
		s.logger.Printf("Menerapkan filter status order: %s", statusOrder)
		query = query.Where("status_order = ?", statusOrder)
	}

	if kdDokterPengirim > 0 {
		s.logger.Printf("Menerapkan filter dokter pengirim: %d", kdDokterPengirim)
		query = query.Where("kd_dokter_pengirim = ?", kdDokterPengirim)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		s.logger.Printf("Gagal menghitung total data: %v", err)
		return nil, 0, err
	}
	s.logger.Printf("Total data ditemukan: %d", totalRow)

	if page > 0 {
		offset = (page - 1) * limit
		s.logger.Printf("Menggunakan paginasi: page=%d, offset=%d, limit=%d", page, offset, limit)
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		s.logger.Printf("Gagal mengambil data order cathlab: %v", err)
		return nil, 0, err
	}

	s.logger.Printf("Berhasil mengambil data: %d records dari total %d data", len(orders), totalRow)
	if len(orders) == 0 {
		s.logger.Print("Tidak ada data yang ditemukan untuk kriteria tersebut")
	}

	return orders, totalRow, nil
}

func (s *orderCathlabService) UpdateOrder(input *OrderCathlabUpdate) (*OrderCathlab, error) {
	s.logger.Printf("Memulai update order cathlab dengan Nomor Order: %s", input.NomorOrder)
	var orderCathlab OrderCathlab

	if err := s.database.Table("erm.order_cathlab").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menemukan order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderCathlab.KdDokterOperator = input.KdDokterOperator
	orderCathlab.NamaDokterOperator = input.NamaDokterOperator
	orderCathlab.TanggalCathlab = input.TanggalCathlab
	orderCathlab.JamMulai = input.JamMulai
	orderCathlab.JamSelesai = input.JamSelesai
	orderCathlab.DiganosaPraBedah = input.DiganosaPraBedah
	orderCathlab.GolonganCathlab = input.GolonganCathlab
	orderCathlab.MacamCathlab = input.MacamCathlab
	orderCathlab.UrgensiCathlab = input.UrgensiCathlab
	orderCathlab.KdUnitLayananDokterOperator = input.KdUnitLayananDokterOperator
	orderCathlab.NamaUnitLayananDokterOperator = input.NamaUnitLayananDokterOperator

	if err := s.database.Table("erm.order_cathlab").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan order cathlab: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}
	s.logger.Printf("Berhasil mengupdate order cathlab dengan Nomor Order: %s", input.NomorOrder)
	return &orderCathlab, nil
}

func (s *orderCathlabService) PublishOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses publish order cathlab dengan Nomor Order: %s", nomorOrder)
	var orderCathlab OrderCathlab

	if err := s.database.Table("erm.order_cathlab").Where("nomor_order = ?", nomorOrder).First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal mencari data order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	now := time.Now()
	payload := OrderCathlab{
		NomorOrder:                    orderCathlab.NomorOrder,
		NoPesertaBpjs:                 orderCathlab.NoPesertaBpjs,
		KodeBooking:                   orderCathlab.KodeBooking,
		NoRm:                          orderCathlab.NoRm,
		NamaPasien:                    orderCathlab.NamaPasien,
		NoRegistrasi:                  orderCathlab.NoRegistrasi,
		CaraBayar:                     orderCathlab.CaraBayar,
		JenisKelamin:                  orderCathlab.JenisKelamin,
		TanggalLahir:                  orderCathlab.TanggalLahir,
		KdInstalasi:                   orderCathlab.KdInstalasi,
		NamaInstalasi:                 orderCathlab.NamaInstalasi,
		KdUnitLayanan:                 orderCathlab.KdUnitLayanan,
		NamaUnitLayanan:               orderCathlab.NamaUnitLayanan,
		KdUnitLayananDokterOperator:   orderCathlab.KdUnitLayananDokterOperator,
		NamaUnitLayananDokterOperator: orderCathlab.NamaUnitLayananDokterOperator,
		KdDokterPengirim:              orderCathlab.KdDokterPengirim,
		NamaDokterPengirim:            orderCathlab.NamaDokterPengirim,
		KdDokterOperator:              orderCathlab.KdDokterOperator,
		NamaDokterOperator:            orderCathlab.NamaDokterOperator,
		TanggalCathlab:                orderCathlab.TanggalCathlab,
		JamMulai:                      orderCathlab.JamMulai,
		JamSelesai:                    orderCathlab.JamSelesai,
		DiganosaPraBedah:              orderCathlab.DiganosaPraBedah,
		GolonganCathlab:               orderCathlab.GolonganCathlab,
		MacamCathlab:                  orderCathlab.MacamCathlab,
		UrgensiCathlab:                orderCathlab.UrgensiCathlab,
		KdGedung:                      orderCathlab.KdGedung,
		Gedung:                        orderCathlab.Gedung,
		KdRuangan:                     orderCathlab.KdRuangan,
		Ruangan:                       orderCathlab.Ruangan,
		KdKamar:                       orderCathlab.KdKamar,
		Kamar:                         orderCathlab.Kamar,
		TanggalOrder:                  orderCathlab.TanggalOrder,
		KDUnitBpjs:                    orderCathlab.KDUnitBpjs,
		CathlabKe:                     orderCathlab.CathlabKe,
		StatusOrder:                   "diajukan",
		Diajukan:                      now.Format("02-01-2006 15:04:05"),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.cathlab"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		s.logger.Printf("Gagal publish ke NATS: %v", err_req)
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_cathlab 
          SET status_order = 'diajukan', diajukan = ? 
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		s.logger.Printf("Gagal mengupdate status Kirim Ke Cathlab: %v", err)
		return fmt.Errorf("gagal update status Kirim Ke Cathlab: %v", err)
	}

	s.logger.Printf("Berhasil publish order cathlab dengan Nomor Order: %s", nomorOrder)
	return nil
}

func (s *orderCathlabService) DeleteOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses penghapusan order cathlab dengan Nomor Order: %s", nomorOrder)

	if err := s.database.Table("erm.order_cathlab").Where("nomor_order = ?", nomorOrder).Delete(&OrderCathlab{}).Error; err != nil {
		s.logger.Printf("Gagal menghapus data order cathlab: %v", err)
		return fmt.Errorf("gagal menghapus data order cathlab: %v", err)
	}

	s.logger.Printf("Berhasil menghapus data order cathlab dengan Nomor Order: %s", nomorOrder)
	return nil
}
