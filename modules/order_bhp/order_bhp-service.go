package orderbhp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderBhpService interface {
	CreateOrderBhp(input *OrderBhpCreate) (*OrderBhp, error)
	CreateOrderBarangBhp(input *OrderBarangBhpCreate) (*OrderBarangBhp, error)
	UpdateOrderBhp(input *OrderBhpUpdate) (*OrderBhp, error)
	UpdateOrderBarangBhp(input *OrderBarangBhpUpdate) (*OrderBarangBhp, error)
	DeleteOrderBarangBhp(input *OrderBarangBhp) (*OrderBarangBhp, error)
	GetOrderBhpBarangBhpByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderBarangBhp, int64, error)
	GetListOrderBhpBarangBhpStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderBhpWithBarangResponse, int64, error)
	GetListOrderBhpBarangBhp(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderBhpWithBarangResponse, int64, error)
	SendOrderBhp(nomorOrder string) error
	SendBillingBhp(nomorOrder string) error
	DeleteOrderBhp(nomorOrder string) error
}

type orderBhpService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewOrderBhpService(db *gorm.DB, nc *nats.Conn) OrderBhpService {
	return &orderBhpService{
		db: db,
		nc: nc,
	}
}

func (s *orderBhpService) CreateOrderBhp(input *OrderBhpCreate) (*OrderBhp, error) {
	now := time.Now()

	if input.TujuanOrder == "" {
		return nil, fmt.Errorf("tujuan order tidak boleh kosong")
	}

	if input.TipeOrder == "" {
		return nil, fmt.Errorf("tipe order tidak boleh kosong")
	}

	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}

	if input.KdPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh 0")
	}

	if input.TipeOrder == "" {
		return nil, fmt.Errorf("tipe order tidak boleh kosong")
	}

	if strings.ToLower(input.TujuanOrder) == "poli" {
		if input.KdPoli == 0 || input.NamaPoli == "" {
			return nil, fmt.Errorf("Untuk tujuan poli, KdPoli dan NamaPoli tidak boleh kosong")
		}
	} else if strings.ToLower(input.TujuanOrder) == "ruangan" {
		if input.KDRuangan == 0 || input.Ruangan == "" {
			return nil, fmt.Errorf("Untuk tujuan ruangan, KdRuangan dan Ruangan tidak boleh kosong")
		}
	}

	orderBhp := OrderBhp{
		NomorOrder:          now.Format("20060102150405"),
		NoRegistrasi:        input.NoRegistrasi,
		NoRm:                input.NoRm,
		NamaPasien:          input.NamaPasien,
		CaraBayar:           input.CaraBayar,
		KdInstalasi:         input.KdInstalasi,
		NamaInstalasi:       input.NamaInstalasi,
		KdUnitPelayanan:     input.KdUnitPelayanan,
		NamaUnitPelayanan:   input.NamaUnitPelayanan,
		KdPoli:              input.KdPoli,
		NamaPoli:            input.NamaPoli,
		TipePetugasMedis:    input.TipePetugasMedis,
		KdPetugasMedis:      input.KdPetugasMedis,
		NamaPetugasMedis:    input.NamaPetugasMedis,
		KdTujuanOrder:       input.KdTujuanOrder,
		TujuanOrder:         input.TujuanOrder,
		KDGedung:            input.KDGedung,
		Gedung:              input.Gedung,
		KDRuangan:           input.KDRuangan,
		Ruangan:             input.Ruangan,
		KDKamar:             input.KDKamar,
		Kamar:               input.Kamar,
		KDKategoriKamar:     input.KDKategoriKamar,
		KategoriKamar:       input.KategoriKamar,
		KDBed:               input.KDBed,
		Bed:                 input.Bed,
		KdPetugasApoteker:   input.KdPetugasApoteker,
		NamaPetugasApoteker: input.NamaPetugasApoteker,
		TanggalPelaksanaan:  input.TanggalPelaksanaan,
		WaktuPelaksanaan:    input.WaktuPelaksanaan,
		TanggalPengambilan:  input.TanggalPengambilan,
		WaktuPengambilan:    input.WaktuPengambilan,
		TipeOrder:           input.TipeOrder,
		NoAntrianApm:        input.NoAntrianApm,
		Asal:                "ERM",
		CreatedAt:           now,
	}

	if input.WaktuOrder == "" {
		orderBhp.WaktuOrder = now.Format("15:04:05")
	} else {
		orderBhp.WaktuOrder = input.WaktuOrder
	}

	if input.TanggalOrder == "" {
		orderBhp.TanggalOrder = now.Format("02-01-2006")
	} else {
		orderBhp.TanggalOrder = input.TanggalOrder
	}

	if err := s.db.Create(&orderBhp).Error; err != nil {
		return nil, err
	}

	return &orderBhp, nil
}

func (s *orderBhpService) CreateOrderBarangBhp(input *OrderBarangBhpCreate) (*OrderBarangBhp, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	var existingOrder OrderBarangBhp
	if err := s.db.Table("erm.order_barang_bhp").
		Where("nomor_order = ? AND kode_barang = ?", input.NomorOrder, input.KodeBarang).
		First(&existingOrder).Error; err == nil {
		return nil, fmt.Errorf("nama barang %s sudah ada dalam order ini , silahkan update jumlah barang jika ingin menambahkan barang", input.NamaBarang)
	}

	now := time.Now()
	orderBarangBhp := OrderBarangBhp{
		IDBarangBhp:           now.Format("20060102150405"),
		NomorOrder:            input.NomorOrder,
		KodeBarang:            input.KodeBarang,
		NamaBarang:            input.NamaBarang,
		KodeBarangPengganti:   input.KodeBarangPengganti,
		NamaBarangPengganti:   input.NamaBarangPengganti,
		JumlahBarang:          input.JumlahBarang,
		JumlahBarangDipenuhi:  input.JumlahBarangDipenuhi,
		HargaJual:             input.HargaJual,
		FrekuensiHari:         input.FrekuensiHari,
		KdAturanPakai:         input.KdAturanPakai,
		AturanPakai:           input.AturanPakai,
		KdSatuan:              input.KdSatuan,
		Satuan:                input.Satuan,
		Catatan:               input.Catatan,
		HargaJualApoteker:     input.HargaJualApoteker,
		FrekuensiHariApoteker: input.FrekuensiHariApoteker,
		KdAturanPakaiApoteker: input.KdAturanPakaiApoteker,
		AturanPakaiApoteker:   input.AturanPakaiApoteker,
		KdSatuanApoteker:      input.KdSatuanApoteker,
		SatuanApoteker:        input.SatuanApoteker,
		CatatanApoteker:       input.CatatanApoteker,
		DibuatOleh:            input.DibuatOleh,
		CaraBayar:             input.CaraBayar,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.db.Create(&orderBarangBhp).Error; err != nil {
		return nil, err
	}

	return &orderBarangBhp, nil
}

func (s *orderBhpService) UpdateOrderBhp(input *OrderBhpUpdate) (*OrderBhp, error) {
	var orderBhp OrderBhp

	if err := s.db.Table("erm.order_bhp").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderBhp.NoRegistrasi = input.NoRegistrasi
	orderBhp.NamaPasien = input.NamaPasien
	orderBhp.CaraBayar = input.CaraBayar
	orderBhp.KdInstalasi = input.KdInstalasi
	orderBhp.NamaInstalasi = input.NamaInstalasi
	orderBhp.KdUnitPelayanan = input.KdUnitPelayanan
	orderBhp.NamaUnitPelayanan = input.NamaUnitPelayanan
	orderBhp.TipePetugasMedis = input.TipePetugasMedis
	orderBhp.KdPetugasMedis = input.KdPetugasMedis
	orderBhp.KdTujuanOrder = input.KdTujuanOrder
	orderBhp.TujuanOrder = input.TujuanOrder
	orderBhp.KDGedung = input.KDGedung
	orderBhp.Gedung = input.Gedung
	orderBhp.KDRuangan = input.KDRuangan
	orderBhp.Ruangan = input.Ruangan
	orderBhp.KDKamar = input.KDKamar
	orderBhp.Kamar = input.Kamar
	orderBhp.KDKategoriKamar = input.KDKategoriKamar
	orderBhp.KategoriKamar = input.KategoriKamar
	orderBhp.KDBed = input.KDBed
	orderBhp.Bed = input.Bed
	orderBhp.TipeOrder = input.TipeOrder
	orderBhp.UpdatedAt = time.Now()

	if err := s.db.Save(&orderBhp).Error; err != nil {
		return nil, err
	}

	return &orderBhp, nil
}

func (s *orderBhpService) UpdateOrderBarangBhp(input *OrderBarangBhpUpdate) (*OrderBarangBhp, error) {
	var orderBarangBhp OrderBarangBhp

	if err := s.db.Table("erm.order_barang_bhp").
		Where("id_barang_bhp = ?", input.IDBarangBhp).
		First(&orderBarangBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id barang bhp %s tidak ditemukan", input.IDBarangBhp)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderBarangBhp.NomorOrder = input.NomorOrder
	orderBarangBhp.KodeBarang = input.KodeBarang
	orderBarangBhp.NamaBarang = input.NamaBarang
	orderBarangBhp.KodeBarangPengganti = input.KodeBarangPengganti
	orderBarangBhp.NamaBarangPengganti = input.NamaBarangPengganti
	orderBarangBhp.JumlahBarang = input.JumlahBarang
	orderBarangBhp.JumlahBarangDipenuhi = input.JumlahBarangDipenuhi
	orderBarangBhp.HargaJual = input.HargaJual
	orderBarangBhp.FrekuensiHari = input.FrekuensiHari
	orderBarangBhp.KdAturanPakai = input.KdAturanPakai
	orderBarangBhp.AturanPakai = input.AturanPakai
	orderBarangBhp.KdSatuan = input.KdSatuan
	orderBarangBhp.Satuan = input.Satuan
	orderBarangBhp.Catatan = input.Catatan
	orderBarangBhp.HargaJualApoteker = input.HargaJualApoteker
	orderBarangBhp.FrekuensiHariApoteker = input.FrekuensiHariApoteker
	orderBarangBhp.KdAturanPakaiApoteker = input.KdAturanPakaiApoteker
	orderBarangBhp.AturanPakaiApoteker = input.AturanPakaiApoteker
	orderBarangBhp.KdSatuanApoteker = input.KdSatuanApoteker
	orderBarangBhp.SatuanApoteker = input.SatuanApoteker
	orderBarangBhp.CatatanApoteker = input.CatatanApoteker
	orderBarangBhp.DibuatOleh = input.DibuatOleh
	orderBarangBhp.CaraBayar = input.CaraBayar
	orderBarangBhp.UpdatedAt = time.Now()

	if err := s.db.Save(&orderBarangBhp).Error; err != nil {
		return nil, err
	}

	return &orderBarangBhp, nil

}

func (s *orderBhpService) DeleteOrderBarangBhp(input *OrderBarangBhp) (*OrderBarangBhp, error) {
	var orderBarangBhp OrderBarangBhp

	if err := s.db.Table("erm.order_barang_bhp").
		Where("id_barang_bhp = ?", input.IDBarangBhp).
		First(&orderBarangBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id barang bhp %s tidak ditemukan", input.IDBarangBhp)
		}
		return nil, fmt.Errorf("gagal mencari data dengan id barang bhp %s: %v", input.IDBarangBhp, err)
	}

	if err := s.db.Table("erm.order_barang_bhp").
		Where("id_barang_bhp = ?", input.IDBarangBhp).
		Delete(nil).Error; err != nil {
		return nil, fmt.Errorf("gagal menghapus data dengan barang bhp %s: %v", input.IDBarangBhp, err)
	}

	return &orderBarangBhp, nil
}

func (s *orderBhpService) GetOrderBhpBarangBhpByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderBarangBhp, int64, error) {
	var orders []OrderBarangBhp
	var totalRow int64

	query := s.db.Table("erm.order_barang_bhp").Model(&OrderBarangBhp{})
	query = query.Where("nomor_order = ?", nomorOrder)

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

func (s *orderBhpService) GetListOrderBhpBarangBhp(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderBhpWithBarangResponse, int64, error) {
	var orders []OrderBhp
	var totalRow int64
	var result []OrderBhpWithBarangResponse

	query := s.db.Table("erm.order_bhp").Model(&OrderBhp{})

	query = query.Where("no_registrasi = ?", noReg)

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if search != "" {
		query = query.Where("nomor_order ILIKE ?", "%"+search+"%")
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

	for _, order := range orders {
		var barangList []OrderBarangBhp
		if err := s.db.Table("erm.order_barang_bhp").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&barangList).Error; err != nil {
			return nil, 0, err
		}

		orderWithBarang := OrderBhpWithBarangResponse{
			OrderBhp:      order,
			ListBarangBhp: barangList,
		}
		result = append(result, orderWithBarang)
	}

	return result, totalRow, nil
}

func (s *orderBhpService) GetListOrderBhpBarangBhpStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderBhpWithBarangResponse, int64, error) {
	var orders []OrderBhp
	var totalRow int64
	var result []OrderBhpWithBarangResponse

	query := s.db.Table("erm.order_bhp").Model(&OrderBhp{})

	if noRm != "" {
		query = query.Where("no_rm = ? AND no_registrasi != ? AND status_order = ?", noRm, noReg, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	} else {
		query = query.Where("status_order != ?", "selesai")
	}

	if search != "" {
		query = query.Where("nomor_order ILIKE ?", "%"+search+"%")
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

	for _, order := range orders {
		var barangList []OrderBarangBhp
		if err := s.db.Table("erm.order_barang_bhp").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&barangList).Error; err != nil {
			return nil, 0, err
		}

		orderWithBarang := OrderBhpWithBarangResponse{
			OrderBhp:      order,
			ListBarangBhp: barangList,
		}
		result = append(result, orderWithBarang)
	}

	return result, totalRow, nil
}

func (s *orderBhpService) SendOrderBhp(nomorOrder string) error {
	var orderBhp OrderBhp
	var listOrderBarangBhp []OrderBarangBhp

	if err := s.db.Table("erm.order_bhp").Where("nomor_order = ?", nomorOrder).First(&orderBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order bhp tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.db.Table("erm.order_barang_bhp").Model(&OrderBarangBhp{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err := query.Find(&listOrderBarangBhp).Error; err != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := PayloadOrderBhp{
		OrderBhp: OrderBhp{
			NomorOrder:         orderBhp.NomorOrder,
			NoRegistrasi:       orderBhp.NoRegistrasi,
			NoRm:               orderBhp.NoRm,
			NamaPasien:         orderBhp.NamaPasien,
			KdPoli:             orderBhp.KdPoli,
			NamaPoli:           orderBhp.NamaPoli,
			CaraBayar:          orderBhp.CaraBayar,
			KdInstalasi:        orderBhp.KdInstalasi,
			NamaInstalasi:      orderBhp.NamaInstalasi,
			KdUnitPelayanan:    orderBhp.KdUnitPelayanan,
			NamaUnitPelayanan:  orderBhp.NamaUnitPelayanan,
			TipePetugasMedis:   orderBhp.TipePetugasMedis,
			KdPetugasMedis:     orderBhp.KdPetugasMedis,
			NamaPetugasMedis:   orderBhp.NamaPetugasMedis,
			KdTujuanOrder:      orderBhp.KdTujuanOrder,
			TujuanOrder:        orderBhp.TujuanOrder,
			TanggalOrder:       orderBhp.TanggalOrder,
			WaktuOrder:         orderBhp.WaktuOrder,
			KDGedung:           orderBhp.KDGedung,
			Gedung:             orderBhp.Gedung,
			KDRuangan:          orderBhp.KDRuangan,
			Ruangan:            orderBhp.Ruangan,
			KDKamar:            orderBhp.KDKamar,
			Kamar:              orderBhp.Kamar,
			KDKategoriKamar:    orderBhp.KDKategoriKamar,
			KategoriKamar:      orderBhp.KategoriKamar,
			KDBed:              orderBhp.KDBed,
			Bed:                orderBhp.Bed,
			TanggalPelaksanaan: orderBhp.TanggalPelaksanaan,
			WaktuPelaksanaan:   orderBhp.WaktuPelaksanaan,
			TanggalPengambilan: orderBhp.TanggalPengambilan,
			WaktuPengambilan:   orderBhp.WaktuPengambilan,
			TipeOrder:          orderBhp.TipeOrder,
			NoAntrianApm:       orderBhp.NoAntrianApm,
			Asal:               "ERM",
		},
		OrderBarangBhpList: listOrderBarangBhp,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.bhp"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_bhp
		  SET status_order = 'dikirim',
			  kirim_ke_farmasi = ? 
		  WHERE nomor_order = ?`
	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.db.Exec(query2, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status kirim ke farmasi: %v", err)
	}

	return nil
}

func (s *orderBhpService) SendBillingBhp(nomorOrder string) error {
	var orderBhp OrderBhp
	var listOrderBarangBhp []OrderBarangBhp

	if err := s.db.Table("erm.order_bhp").Where("nomor_order = ?", nomorOrder).First(&orderBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order bhp tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.db.Table("erm.order_barang_bhp").Model(&OrderBarangBhp{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err := query.Find(&listOrderBarangBhp).Error; err != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}
	now := time.Now()

	payload := PayloadOrderBhp{
		OrderBhp: OrderBhp{
			NomorOrder:          orderBhp.NomorOrder,
			NoRegistrasi:        orderBhp.NoRegistrasi,
			KdPoli:              orderBhp.KdPoli,
			NamaPoli:            orderBhp.NamaPoli,
			NamaPasien:          orderBhp.NamaPasien,
			CaraBayar:           orderBhp.CaraBayar,
			KdInstalasi:         orderBhp.KdInstalasi,
			NamaInstalasi:       orderBhp.NamaInstalasi,
			KdUnitPelayanan:     orderBhp.KdUnitPelayanan,
			NamaUnitPelayanan:   orderBhp.NamaUnitPelayanan,
			TipePetugasMedis:    orderBhp.TipePetugasMedis,
			KdPetugasMedis:      orderBhp.KdPetugasMedis,
			NamaPetugasMedis:    orderBhp.NamaPetugasMedis,
			KdTujuanOrder:       orderBhp.KdTujuanOrder,
			TujuanOrder:         orderBhp.TujuanOrder,
			TanggalOrder:        orderBhp.TanggalOrder,
			WaktuOrder:          orderBhp.WaktuOrder,
			KDGedung:            orderBhp.KDGedung,
			Gedung:              orderBhp.Gedung,
			KDRuangan:           orderBhp.KDRuangan,
			Ruangan:             orderBhp.Ruangan,
			KDKamar:             orderBhp.KDKamar,
			Kamar:               orderBhp.Kamar,
			KDKategoriKamar:     orderBhp.KDKategoriKamar,
			KategoriKamar:       orderBhp.KategoriKamar,
			KDBed:               orderBhp.KDBed,
			Bed:                 orderBhp.Bed,
			KdPetugasApoteker:   orderBhp.KdPetugasApoteker,
			NamaPetugasApoteker: orderBhp.NamaPetugasApoteker,
			NoRm:                orderBhp.NoRm,
			TanggalPelaksanaan:  orderBhp.TanggalPelaksanaan,
			WaktuPelaksanaan:    orderBhp.WaktuPelaksanaan,
			TanggalPengambilan:  orderBhp.TanggalPengambilan,
			WaktuPengambilan:    orderBhp.WaktuPengambilan,
			TipeOrder:           orderBhp.TipeOrder,
			NoAntrianApm:        orderBhp.NoAntrianApm,
			Asal:                "ERM",
			Diterima:            now.Format("15:04:05"),
			Selesai:             now.Format("15:04:05"),
			KirimKeFarmasi:      now.Format("02-01-2006 15:04:05"),
		},
		OrderBarangBhpList: listOrderBarangBhp,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.billing.bhp"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_bhp
		  SET status_order = 'selesai',
			  kirim_ke_farmasi = ?,
			  diterima = ?,
			  selesai = ?
		  WHERE nomor_order = ?`
	formattedTime := now.Format("02-01-2006 15:04:05")
	formattedTimeShort := now.Format("15:04:05")

	if err := s.db.Exec(query2, formattedTime, formattedTimeShort, formattedTimeShort, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status selesai: %v", err)
	}
	return nil
}

func (s *orderBhpService) DeleteOrderBhp(nomorOrder string) error {
	var orderBhp OrderBhp

	if err := s.db.Table("erm.order_bhp").
		Where("nomor_order = ?", nomorOrder).
		First(&orderBhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_barang_bhp").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_bhp").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	return nil
}
