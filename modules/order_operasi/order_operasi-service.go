package order_operasi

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

type OrderOperasiService interface {
	CreateOrderOperasi(input *OrderOperasiCreate) (*OrderOperasi, error)
	GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]OrderOperasi, int64, error)
	UpdateOrder(input *OrderOperasiUpdate) (*OrderOperasi, error)
	PublishOrder(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
}

type orderOperasiService struct {
	database *gorm.DB
	nc       *nats.Conn
	logger   *log.Logger
}

func NewOrderOperasiService(database *gorm.DB, nc *nats.Conn) OrderOperasiService {
	return &orderOperasiService{
		database: database,
		nc:       nc,
		logger:   log.New(os.Stdout, "[ORDER-OPERASI] ", log.LstdFlags),
	}
}

func (s *orderOperasiService) CreateOrderOperasi(input *OrderOperasiCreate) (*OrderOperasi, error) {
	s.logger.Printf("Memulai pembuatan order operasi untuk Pasien NoRM: %s, NoRegistrasi: %s", input.NoRm, input.NoRegistrasi)

	// Tambahan: Cek duplikasi order operasi untuk unit layanan dokter operator atau dokter operator yang sama pada tanggal operasi dan jam yang sama
	var count int64
	err := s.database.Table("erm.order_operasi").
		Where("kd_dokter_operator = ? AND tanggal_operasi = ? AND jam_mulai = ? AND jam_selesai = ? AND status_order NOT IN ('selesai', 'batal')",
			input.KdDokterOperator, input.TanggalOperasi, input.JamMulai, input.JamSelesai).
		Count(&count).Error
	if err != nil {
		return nil, fmt.Errorf("gagal cek duplikasi order operasi: %v", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("sudah ada order operasi untuk dokter operator ini pada tanggal dan jam tersebut")
	}

	if input.KdDokterOperator == 0 {
		return nil, fmt.Errorf("kd_dokter_operator harus diisi")
	}

	if input.TanggalOperasi == "" {
		return nil, fmt.Errorf("tanggal_operasi harus diisi")
	}

	if input.JamMulai == "" {
		return nil, fmt.Errorf("jam_mulai harus diisi")
	}

	if input.JamSelesai == "" {
		return nil, fmt.Errorf("jam_selesai harus diisi")
	}

	var completedOperationsCount int64
	if err := s.database.Table("erm.order_operasi").
		Where("no_rm = ? AND status_order = 'selesai'", input.NoRm).
		Count(&completedOperationsCount).Error; err != nil {
		s.logger.Printf("Gagal menghitung operasi yang selesai: %v", err)
		return nil, err
	}

	operasiKe := completedOperationsCount + 1

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderOperasi := OrderOperasi{
			NomorOrder:                    nomorOrder,
			KDUnitBpjs:                    input.KDUnitBpjs,
			NoRegistrasi:                  input.NoRegistrasi,
			TanggalRegistrasi:             input.TanggalRegistrasi,
			NoPesertaBpjs:                 input.NoPesertaBpjs,
			KodeBooking:                   input.KodeBooking,
			NoRm:                          input.NoRm,
			NamaPasien:                    input.NamaPasien,
			OperasiKe:                     operasiKe,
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
			KdDokterOperatorDua:           input.KdDokterOperatorDua,
			NamaDokterOperatorDua:         input.NamaDokterOperatorDua,
			KdDokterOperatorTiga:          input.KdDokterOperatorTiga,
			NamaDokterOperatorTiga:        input.NamaDokterOperatorTiga,
			KdDokterOperatorEmpat:         input.KdDokterOperatorEmpat,
			NamaDokterOperatorEmpat:       input.NamaDokterOperatorEmpat,
			KdDokterOperatorLima:          input.KdDokterOperatorLima,
			NamaDokterOperatorLima:        input.NamaDokterOperatorLima,
			TanggalOrder:                  now.Format("02-01-2006 15:04:05"),
		}

		err := s.database.Table("erm.order_operasi").Create(&orderOperasi).Error
		if err == nil {
			s.logger.Printf("Berhasil membuat order operasi dengan Nomor Order: %s", orderOperasi.NomorOrder)
			return &orderOperasi, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		s.logger.Printf("Terjadi duplikasi nomor order, mencoba lagi dalam 1 detik...")
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderOperasi := OrderOperasi{
		NomorOrder:                    nomorOrder,
		TanggalRegistrasi:             input.TanggalRegistrasi,
		KDUnitBpjs:                    input.KDUnitBpjs,
		NoRegistrasi:                  input.NoRegistrasi,
		NoPesertaBpjs:                 input.NoPesertaBpjs,
		KodeBooking:                   input.KodeBooking,
		NoRm:                          input.NoRm,
		NamaPasien:                    input.NamaPasien,
		OperasiKe:                     operasiKe,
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
		KdDokterOperatorDua:           input.KdDokterOperatorDua,
		NamaDokterOperatorDua:         input.NamaDokterOperatorDua,
		KdDokterOperatorTiga:          input.KdDokterOperatorTiga,
		NamaDokterOperatorTiga:        input.NamaDokterOperatorTiga,
		KdDokterOperatorEmpat:         input.KdDokterOperatorEmpat,
		NamaDokterOperatorEmpat:       input.NamaDokterOperatorEmpat,
		KdDokterOperatorLima:          input.KdDokterOperatorLima,
		NamaDokterOperatorLima:        input.NamaDokterOperatorLima,
		TanggalOrder:                  now.Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.order_operasi").Create(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal membuat order operasi: %v", err)
		return nil, err
	}

	s.logger.Printf("Berhasil membuat order operasi dengan Nomor Order: %s", orderOperasi.NomorOrder)
	return &orderOperasi, nil
}

func (s *orderOperasiService) GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]OrderOperasi, int64, error) {
	s.logger.Printf("Memulai pencarian daftar order operasi...")
	s.logger.Printf("Parameter pencarian: NoReg=%s, Limit=%d, Page=%d, Status=%s, KdDokterPengirim=%d, Search=%s",
		noReg, limit, page, statusOrder, kdDokterPengirim, search)

	// Cek terlebih dahulu apakah ada order operasi dengan no_registrasi yang diberikan
	var orderCount int64
	err := s.database.Table("erm.order_operasi").
		Where("no_registrasi = ?", noReg).
		Count(&orderCount).Error
	if err != nil {
		s.logger.Printf("Gagal mengecek order operasi: %v", err)
		return nil, 0, fmt.Errorf("gagal mengecek order operasi: %v", err)
	}

	// Jika ada order operasi dengan no_registrasi tersebut, langsung cari
	if orderCount > 0 {
		s.logger.Printf("Ditemukan order operasi dengan no_registrasi: %s", noReg)
	} else {
		s.logger.Printf("Tidak ada order operasi dengan no_registrasi: %s, mencari melalui pasien_rawat_inap dan SPRI", noReg)

		// Cek di tabel pasien_rawat_inap dengan no_registrasi tersebut
		var pasienRawatInap struct {
			NoReferensi string `json:"no_referensi"`
		}
		err := s.database.Table("erm.pasien_rawat_inap").
			Select("no_referensi").
			Where("no_registrasi = ?", noReg).
			First(&pasienRawatInap).Error
		if err != nil {
			s.logger.Printf("Gagal mencari no_referensi di pasien_rawat_inap: %v", err)
			return nil, 0, fmt.Errorf("gagal mencari no_referensi: %v", err)
		}

		if pasienRawatInap.NoReferensi == "" {
			s.logger.Printf("No referensi kosong untuk no_registrasi: %s", noReg)
			return nil, 0, fmt.Errorf("no referensi tidak ditemukan untuk no_registrasi %s", noReg)
		}

		s.logger.Printf("Ditemukan no_referensi: %s", pasienRawatInap.NoReferensi)

		// Cek di tabel SPRI dengan no_spri = no_referensi
		var spriData struct {
			NoRegistrasi string `json:"no_registrasi"`
		}
		err = s.database.Table("erm.spri").
			Select("no_registrasi").
			Where("no_spri = ?", pasienRawatInap.NoReferensi).
			First(&spriData).Error
		if err != nil {
			s.logger.Printf("Gagal mencari no_registrasi di SPRI: %v", err)
			return nil, 0, fmt.Errorf("gagal mencari no_registrasi di SPRI: %v", err)
		}

		if spriData.NoRegistrasi == "" {
			s.logger.Printf("No registrasi kosong di SPRI untuk no_spri: %s", pasienRawatInap.NoReferensi)
			return nil, 0, fmt.Errorf("no registrasi tidak ditemukan di SPRI untuk no_spri %s", pasienRawatInap.NoReferensi)
		}

		s.logger.Printf("Ditemukan no_registrasi dari SPRI: %s", spriData.NoRegistrasi)

		// Gunakan no_registrasi dari SPRI untuk mencari order operasi
		noReg = spriData.NoRegistrasi
	}

	var orders []OrderOperasi
	var totalRow int64

	query := s.database.Table("erm.order_operasi").Model(&OrderOperasi{}).Order("tanggal_operasi DESC")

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
		s.logger.Printf("Gagal mengambil data order operasi: %v", err)
		return nil, 0, err
	}

	s.logger.Printf("Berhasil mengambil data: %d records dari total %d data", len(orders), totalRow)
	if len(orders) == 0 {
		s.logger.Print("Tidak ada data yang ditemukan untuk kriteria tersebut")
	}

	return orders, totalRow, nil
}

func (s *orderOperasiService) UpdateOrder(input *OrderOperasiUpdate) (*OrderOperasi, error) {
	s.logger.Printf("Memulai update order operasi dengan Nomor Order: %s", input.NomorOrder)
	var orderOperasi OrderOperasi

	if err := s.database.Table("erm.order_operasi").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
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
	orderOperasi.DiganosaPraBedah = input.DiganosaPraBedah
	orderOperasi.GolonganOperasi = input.GolonganOperasi
	orderOperasi.MacamOperasi = input.MacamOperasi
	orderOperasi.UrgensiOperasi = input.UrgensiOperasi
	orderOperasi.KdUnitLayananDokterOperator = input.KdUnitLayananDokterOperator
	orderOperasi.NamaUnitLayananDokterOperator = input.NamaUnitLayananDokterOperator
	orderOperasi.KdDokterOperatorDua = input.KdDokterOperatorDua
	orderOperasi.NamaDokterOperatorDua = input.NamaDokterOperatorDua
	orderOperasi.KdDokterOperatorTiga = input.KdDokterOperatorTiga
	orderOperasi.NamaDokterOperatorTiga = input.NamaDokterOperatorTiga
	orderOperasi.KdDokterOperatorEmpat = input.KdDokterOperatorEmpat
	orderOperasi.NamaDokterOperatorEmpat = input.NamaDokterOperatorEmpat
	orderOperasi.KdDokterOperatorLima = input.KdDokterOperatorLima
	orderOperasi.NamaDokterOperatorLima = input.NamaDokterOperatorLima

	if err := s.database.Table("erm.order_operasi").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan order operasi: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}
	s.logger.Printf("Berhasil mengupdate order operasi dengan Nomor Order: %s", input.NomorOrder)
	return &orderOperasi, nil
}

func (s *orderOperasiService) PublishOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses publish order operasi dengan Nomor Order: %s", nomorOrder)
	var orderOperasi OrderOperasi

	if err := s.database.Table("erm.order_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	now := time.Now()
	payload := OrderOperasi{
		NomorOrder:                    orderOperasi.NomorOrder,
		NoPesertaBpjs:                 orderOperasi.NoPesertaBpjs,
		KodeBooking:                   orderOperasi.KodeBooking,
		NoRm:                          orderOperasi.NoRm,
		NamaPasien:                    orderOperasi.NamaPasien,
		NoRegistrasi:                  orderOperasi.NoRegistrasi,
		CaraBayar:                     orderOperasi.CaraBayar,
		JenisKelamin:                  orderOperasi.JenisKelamin,
		TanggalLahir:                  orderOperasi.TanggalLahir,
		KdInstalasi:                   orderOperasi.KdInstalasi,
		NamaInstalasi:                 orderOperasi.NamaInstalasi,
		KdUnitLayanan:                 orderOperasi.KdUnitLayanan,
		NamaUnitLayanan:               orderOperasi.NamaUnitLayanan,
		KdUnitLayananDokterOperator:   orderOperasi.KdUnitLayananDokterOperator,
		NamaUnitLayananDokterOperator: orderOperasi.NamaUnitLayananDokterOperator,
		KdDokterPengirim:              orderOperasi.KdDokterPengirim,
		NamaDokterPengirim:            orderOperasi.NamaDokterPengirim,
		KdDokterOperator:              orderOperasi.KdDokterOperator,
		NamaDokterOperator:            orderOperasi.NamaDokterOperator,
		TanggalOperasi:                orderOperasi.TanggalOperasi,
		JamMulai:                      orderOperasi.JamMulai,
		JamSelesai:                    orderOperasi.JamSelesai,
		DiganosaPraBedah:              orderOperasi.DiganosaPraBedah,
		GolonganOperasi:               orderOperasi.GolonganOperasi,
		MacamOperasi:                  orderOperasi.MacamOperasi,
		UrgensiOperasi:                orderOperasi.UrgensiOperasi,
		KdGedung:                      orderOperasi.KdGedung,
		Gedung:                        orderOperasi.Gedung,
		KdRuangan:                     orderOperasi.KdRuangan,
		Ruangan:                       orderOperasi.Ruangan,
		KdKamar:                       orderOperasi.KdKamar,
		Kamar:                         orderOperasi.Kamar,
		TanggalOrder:                  orderOperasi.TanggalOrder,
		KDUnitBpjs:                    orderOperasi.KDUnitBpjs,
		OperasiKe:                     orderOperasi.OperasiKe,
		KdDokterOperatorDua:           orderOperasi.KdDokterOperatorDua,
		NamaDokterOperatorDua:         orderOperasi.NamaDokterOperatorDua,
		KdDokterOperatorTiga:          orderOperasi.KdDokterOperatorTiga,
		NamaDokterOperatorTiga:        orderOperasi.NamaDokterOperatorTiga,
		KdDokterOperatorEmpat:         orderOperasi.KdDokterOperatorEmpat,
		NamaDokterOperatorEmpat:       orderOperasi.NamaDokterOperatorEmpat,
		KdDokterOperatorLima:          orderOperasi.KdDokterOperatorLima,
		NamaDokterOperatorLima:        orderOperasi.NamaDokterOperatorLima,
		TanggalRegistrasi:             orderOperasi.TanggalRegistrasi,
		StatusOrder:                   "diajukan",
		Diajukan:                      now.Format("02-01-2006 15:04:05"),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.operasi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		s.logger.Printf("Gagal publish ke NATS: %v", err_req)
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_operasi 
          SET status_order = 'diajukan', diajukan = ? 
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		s.logger.Printf("Gagal mengupdate status Kirim Ke Operasi: %v", err)
		return fmt.Errorf("gagal update status Kirim Ke Operasi: %v", err)
	}

	s.logger.Printf("Berhasil publish order operasi dengan Nomor Order: %s", nomorOrder)
	return nil
}

func (s *orderOperasiService) DeleteOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses penghapusan order operasi dengan Nomor Order: %s", nomorOrder)

	if err := s.database.Table("erm.order_operasi").Where("nomor_order = ?", nomorOrder).Delete(&OrderOperasi{}).Error; err != nil {
		s.logger.Printf("Gagal menghapus data order operasi: %v", err)
		return fmt.Errorf("gagal menghapus data order operasi: %v", err)
	}

	s.logger.Printf("Berhasil menghapus data order operasi dengan Nomor Order: %s", nomorOrder)
	return nil
}
