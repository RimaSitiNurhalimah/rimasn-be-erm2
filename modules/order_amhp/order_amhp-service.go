package orderamhp

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderAmhpService interface {
	CreateOrderAmhp(input *OrderAmhpCreate) (*OrderAmhp, error)
	CreateOrderBarangAmhp(input *OrderBarangAmhpCreate) (*OrderBarangAmhp, error)
	UpdateOrderAmhp(input *OrderAmhpUpdate) (*OrderAmhp, error)
	UpdateOrderBarangAmhp(input *OrderBarangAmhpUpdate) (*OrderBarangAmhp, error)
	DeleteOrderBarangAmhp(input *OrderBarangAmhp) (*OrderBarangAmhp, error)
	GetOrderAmhpBarangAmhpByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderBarangAmhp, int64, error)
	GetListOrderAmhpBarangAmhp(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderAmhpWithBarangResponse, int64, error)
	GetListOrderAmhpBarangAmhpStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderAmhpWithBarangResponse, int64, error)
	SendOrderAmhp(nomorOrder string) error
	SendBillingAmhp(nomorOrder string) error
	DeleteOrderAmhp(nomorOrder string) error
}

type orderAmhpService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewOrderAmhpService(db *gorm.DB, nc *nats.Conn) OrderAmhpService {
	return &orderAmhpService{
		db: db,
		nc: nc,
	}
}

func (s *orderAmhpService) CreateOrderAmhp(input *OrderAmhpCreate) (*OrderAmhp, error) {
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

	now := time.Now()
	orderAmhp := OrderAmhp{
		NomorOrder:          now.Format("20060102150405"),
		NoRegistrasi:        input.NoRegistrasi,
		NoRm:                input.NoRm,
		NamaPasien:          input.NamaPasien,
		CaraBayar:           input.CaraBayar,
		KdInstalasi:         input.KdInstalasi,
		NamaInstalasi:       input.NamaInstalasi,
		KdUnitPelayanan:     input.KdUnitPelayanan,
		NamaUnitPelayanan:   input.NamaUnitPelayanan,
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
		orderAmhp.WaktuOrder = now.Format("15:04:05")
	} else {
		orderAmhp.WaktuOrder = input.WaktuOrder
	}

	if input.TanggalOrder == "" {
		orderAmhp.TanggalOrder = now.Format("02-01-2006")
	} else {
		orderAmhp.TanggalOrder = input.TanggalOrder
	}

	if err := s.db.Create(&orderAmhp).Error; err != nil {
		return nil, err
	}

	return &orderAmhp, nil
}

func (s *orderAmhpService) CreateOrderBarangAmhp(input *OrderBarangAmhpCreate) (*OrderBarangAmhp, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	var existingOrder OrderBarangAmhp
	if err := s.db.Table("erm.order_barang_amhp").
		Where("nomor_order = ? AND kode_barang = ?", input.NomorOrder, input.KodeBarang).
		First(&existingOrder).Error; err == nil {
		return nil, fmt.Errorf("nama barang %s sudah ada dalam order ini , silahkan update jumlah barang jika ingin menambahkan barang", input.NamaBarang)
	}

	now := time.Now()
	orderBarangAmhp := OrderBarangAmhp{
		IDBarangAmhp:          now.Format("20060102150405"),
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
		DibuatOleh:            input.DibuatOleh,
		HargaJualApoteker:     input.HargaJualApoteker,
		FrekuensiHariApoteker: input.FrekuensiHariApoteker,
		KdAturanPakaiApoteker: input.KdAturanPakaiApoteker,
		AturanPakaiApoteker:   input.AturanPakaiApoteker,
		KdSatuanApoteker:      input.KdSatuanApoteker,
		SatuanApoteker:        input.SatuanApoteker,
		CatatanApoteker:       input.CatatanApoteker,
		CaraBayar:             input.CaraBayar,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.db.Create(&orderBarangAmhp).Error; err != nil {
		return nil, err
	}

	return &orderBarangAmhp, nil
}

func (s *orderAmhpService) UpdateOrderAmhp(input *OrderAmhpUpdate) (*OrderAmhp, error) {
	var orderAmhp OrderAmhp

	if err := s.db.Table("erm.order_amhp").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderAmhp.NoRegistrasi = input.NoRegistrasi
	orderAmhp.NamaPasien = input.NamaPasien
	orderAmhp.CaraBayar = input.CaraBayar
	orderAmhp.KdInstalasi = input.KdInstalasi
	orderAmhp.NamaInstalasi = input.NamaInstalasi
	orderAmhp.KdUnitPelayanan = input.KdUnitPelayanan
	orderAmhp.NamaUnitPelayanan = input.NamaUnitPelayanan
	orderAmhp.TipePetugasMedis = input.TipePetugasMedis
	orderAmhp.KdPetugasMedis = input.KdPetugasMedis
	orderAmhp.KdTujuanOrder = input.KdTujuanOrder
	orderAmhp.TujuanOrder = input.TujuanOrder
	orderAmhp.KDGedung = input.KDGedung
	orderAmhp.Gedung = input.Gedung
	orderAmhp.KDRuangan = input.KDRuangan
	orderAmhp.Ruangan = input.Ruangan
	orderAmhp.KDKamar = input.KDKamar
	orderAmhp.Kamar = input.Kamar
	orderAmhp.KDKategoriKamar = input.KDKategoriKamar
	orderAmhp.KategoriKamar = input.KategoriKamar
	orderAmhp.KDBed = input.KDBed
	orderAmhp.Bed = input.Bed
	orderAmhp.TipeOrder = input.TipeOrder
	orderAmhp.UpdatedAt = time.Now()

	if err := s.db.Save(&orderAmhp).Error; err != nil {
		return nil, err
	}

	return &orderAmhp, nil
}

func (s *orderAmhpService) UpdateOrderBarangAmhp(input *OrderBarangAmhpUpdate) (*OrderBarangAmhp, error) {
	var orderBarangAmhp OrderBarangAmhp

	if err := s.db.Table("erm.order_barang_amhp").
		Where("id_barang_amhp = ?", input.IDBarangAmhp).
		First(&orderBarangAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id barang amhp %s tidak ditemukan", input.IDBarangAmhp)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderBarangAmhp.NomorOrder = input.NomorOrder
	orderBarangAmhp.KodeBarang = input.KodeBarang
	orderBarangAmhp.KodeBarangPengganti = input.KodeBarangPengganti
	orderBarangAmhp.NamaBarang = input.NamaBarang
	orderBarangAmhp.NamaBarangPengganti = input.NamaBarangPengganti
	orderBarangAmhp.JumlahBarang = input.JumlahBarang
	orderBarangAmhp.JumlahBarangDipenuhi = input.JumlahBarangDipenuhi
	orderBarangAmhp.HargaJual = input.HargaJual
	orderBarangAmhp.FrekuensiHari = input.FrekuensiHari
	orderBarangAmhp.KdAturanPakai = input.KdAturanPakai
	orderBarangAmhp.AturanPakai = input.AturanPakai
	orderBarangAmhp.KdSatuan = input.KdSatuan
	orderBarangAmhp.Satuan = input.Satuan
	orderBarangAmhp.Catatan = input.Catatan
	orderBarangAmhp.DibuatOleh = input.DibuatOleh
	orderBarangAmhp.HargaJualApoteker = input.HargaJualApoteker
	orderBarangAmhp.FrekuensiHariApoteker = input.FrekuensiHariApoteker
	orderBarangAmhp.KdAturanPakaiApoteker = input.KdAturanPakaiApoteker
	orderBarangAmhp.AturanPakaiApoteker = input.AturanPakaiApoteker
	orderBarangAmhp.KdSatuanApoteker = input.KdSatuanApoteker
	orderBarangAmhp.SatuanApoteker = input.SatuanApoteker
	orderBarangAmhp.CatatanApoteker = input.CatatanApoteker
	orderBarangAmhp.CaraBayar = input.CaraBayar
	orderBarangAmhp.UpdatedAt = time.Now()

	if err := s.db.Save(&orderBarangAmhp).Error; err != nil {
		return nil, err
	}

	return &orderBarangAmhp, nil

}

func (s *orderAmhpService) DeleteOrderBarangAmhp(input *OrderBarangAmhp) (*OrderBarangAmhp, error) {
	var orderBarangAmhp OrderBarangAmhp

	if err := s.db.Table("erm.order_barang_amhp").
		Where("id_barang_amhp = ?", input.IDBarangAmhp).
		First(&orderBarangAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id barang amhp %s tidak ditemukan", input.IDBarangAmhp)
		}
		return nil, fmt.Errorf("gagal mencari data dengan id barang amhp %s: %v", input.IDBarangAmhp, err)
	}

	if err := s.db.Table("erm.order_barang_amhp").
		Where("id_barang_amhp = ?", input.IDBarangAmhp).
		Delete(nil).Error; err != nil {
		return nil, fmt.Errorf("gagal menghapus data dengan barang amhp %s: %v", input.IDBarangAmhp, err)
	}

	return &orderBarangAmhp, nil
}

func (s *orderAmhpService) GetOrderAmhpBarangAmhpByNomorOrder(nomorOrder string, limit, offset, page int, search string) ([]OrderBarangAmhp, int64, error) {
	var orders []OrderBarangAmhp
	var totalRow int64

	query := s.db.Table("erm.order_barang_amhp").Model(&OrderBarangAmhp{})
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

func (s *orderAmhpService) GetListOrderAmhpBarangAmhp(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderAmhpWithBarangResponse, int64, error) {
	var orders []OrderAmhp
	var totalRow int64
	var result []OrderAmhpWithBarangResponse

	query := s.db.Table("erm.order_amhp").Model(&OrderAmhp{})

	if noReg != "" {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if noRm != "" {
		query = query.Or("no_registrasi != ? AND no_rm = ? AND status_order = ?", noReg, noRm, "selesai")
	}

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
		var barangList []OrderBarangAmhp
		if err := s.db.Table("erm.order_barang_amhp").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&barangList).Error; err != nil {
			return nil, 0, err
		}

		orderWithBarang := OrderAmhpWithBarangResponse{
			OrderAmhp:      order,
			ListBarangAmhp: barangList,
		}
		result = append(result, orderWithBarang)
	}

	return result, totalRow, nil
}

func (s *orderAmhpService) GetListOrderAmhpBarangAmhpStatus(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderAmhpWithBarangResponse, int64, error) {
	var orders []OrderAmhp
	var totalRow int64
	var result []OrderAmhpWithBarangResponse

	query := s.db.Table("erm.order_amhp").Model(&OrderAmhp{})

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
		var barangList []OrderBarangAmhp
		if err := s.db.Table("erm.order_barang_amhp").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&barangList).Error; err != nil {
			return nil, 0, err
		}

		orderWithBarang := OrderAmhpWithBarangResponse{
			OrderAmhp:      order,
			ListBarangAmhp: barangList,
		}
		result = append(result, orderWithBarang)
	}

	return result, totalRow, nil
}

func (s *orderAmhpService) SendOrderAmhp(nomorOrder string) error {
	var orderAmhp OrderAmhp
	var listOrderBarangAmhp []OrderBarangAmhp

	if err := s.db.Table("erm.order_amhp").Where("nomor_order = ?", nomorOrder).First(&orderAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order amhp tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.db.Table("erm.order_barang_amhp").Model(&OrderBarangAmhp{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err := query.Find(&listOrderBarangAmhp).Error; err != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := PayloadOrderAmhp{
		OrderAmhp:           orderAmhp,
		OrderBarangAmhpList: listOrderBarangAmhp,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.amhp"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_amhp
		  SET status_order = 'dikirim',
			  kirim_ke_farmasi = ? 
		  WHERE nomor_order = ?`
	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.db.Exec(query2, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status kirim ke farmasi: %v", err)
	}

	return nil
}

func (s *orderAmhpService) SendBillingAmhp(nomorOrder string) error {
	var orderAmhp OrderAmhp
	var listOrderBarangAmhp []OrderBarangAmhp

	if err := s.db.Table("erm.order_amhp").Where("nomor_order = ?", nomorOrder).First(&orderAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order amhp tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.db.Table("erm.order_barang_amhp").Model(&OrderBarangAmhp{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err := query.Find(&listOrderBarangAmhp).Error; err != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}
	now := time.Now()

	payload := PayloadOrderAmhp{
		OrderAmhp: OrderAmhp{
			NomorOrder:          orderAmhp.NomorOrder,
			NoRegistrasi:        orderAmhp.NoRegistrasi,
			NoRm:                orderAmhp.NoRm,
			NamaPasien:          orderAmhp.NamaPasien,
			CaraBayar:           orderAmhp.CaraBayar,
			KdInstalasi:         orderAmhp.KdInstalasi,
			NamaInstalasi:       orderAmhp.NamaInstalasi,
			KdUnitPelayanan:     orderAmhp.KdUnitPelayanan,
			NamaUnitPelayanan:   orderAmhp.NamaUnitPelayanan,
			TipePetugasMedis:    orderAmhp.TipePetugasMedis,
			KdPetugasMedis:      orderAmhp.KdPetugasMedis,
			NamaPetugasMedis:    orderAmhp.NamaPetugasMedis,
			KdTujuanOrder:       orderAmhp.KdTujuanOrder,
			TujuanOrder:         orderAmhp.TujuanOrder,
			TanggalOrder:        orderAmhp.TanggalOrder,
			WaktuOrder:          orderAmhp.WaktuOrder,
			KDGedung:            orderAmhp.KDGedung,
			Gedung:              orderAmhp.Gedung,
			KDRuangan:           orderAmhp.KDRuangan,
			Ruangan:             orderAmhp.Ruangan,
			KDKamar:             orderAmhp.KDKamar,
			Kamar:               orderAmhp.Kamar,
			KDKategoriKamar:     orderAmhp.KDKategoriKamar,
			KategoriKamar:       orderAmhp.KategoriKamar,
			KDBed:               orderAmhp.KDBed,
			Bed:                 orderAmhp.Bed,
			KdPetugasApoteker:   orderAmhp.KdPetugasApoteker,
			NamaPetugasApoteker: orderAmhp.NamaPetugasApoteker,
			TanggalPelaksanaan:  orderAmhp.TanggalPelaksanaan,
			WaktuPelaksanaan:    orderAmhp.WaktuPelaksanaan,
			TanggalPengambilan:  orderAmhp.TanggalPengambilan,
			WaktuPengambilan:    orderAmhp.WaktuPengambilan,
			TipeOrder:           orderAmhp.TipeOrder,
			NoAntrianApm:        orderAmhp.NoAntrianApm,
			Asal:                "ERM",
			Diterima:            now.Format("15:04:05"),
			Selesai:             now.Format("15:04:05"),
			KirimKeFarmasi:      now.Format("02-01-2006 15:04:05"),
			// StatusOrder:         orderAmhp.StatusOrder,
		},
		OrderBarangAmhpList: listOrderBarangAmhp,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "terima.order.billing.amhp"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	query2 := `UPDATE erm.order_amhp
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

func (s *orderAmhpService) DeleteOrderAmhp(nomorOrder string) error {
	var orderAmhp OrderAmhp

	if err := s.db.Table("erm.order_amhp").
		Where("nomor_order = ?", nomorOrder).
		First(&orderAmhp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_barang_amhp").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	if err := s.db.Table("erm.order_amhp").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor order %s: %v", nomorOrder, err)
	}

	return nil
}

func (s *orderAmhpService) GetListOrderAmhpBarangBhp(noReg string, limit, offset, page int, search string, statusOrder string, noRm string) ([]OrderAmhpWithBarangResponse, int64, error) {
	var orders []OrderAmhp
	var totalRow int64
	var result []OrderAmhpWithBarangResponse

	query := s.db.Table("erm.order_amhp").Model(&OrderAmhp{})

	// noReg is mandatory
	query = query.Where("no_registrasi = ?", noReg)

	// If noRm is provided, get additional orders with same noRm
	if noRm != "" {
		query = query.Or("no_registrasi != ? AND no_rm = ? AND status_order != ?", noReg, noRm, "selesai")
	}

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
		var barangList []OrderBarangAmhp
		if err := s.db.Table("erm.order_barang_amhp").
			Where("nomor_order = ?", order.NomorOrder).
			Find(&barangList).Error; err != nil {
			return nil, 0, err
		}

		orderWithBarang := OrderAmhpWithBarangResponse{
			OrderAmhp:      order,
			ListBarangAmhp: barangList,
		}
		result = append(result, orderWithBarang)
	}

	return result, totalRow, nil
}
