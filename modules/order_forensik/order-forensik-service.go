package order_forensik_v01

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderForensikService interface {
	CreateOrderForensik(input *OrderForensikCreate) (*OrderForensik, error)
	CreateOrderForensikItems(input *OrderForensikItemsCreate) (*OrderForensikItems, error)
	GetListOrderForensik(noReg string, limit, offset, page int, search string, statusOrder string, noRm string, kdInstalasi int, kdPetugasMedis int) ([]OrderForensik, int64, error)
	GetListOrderForensikItems(noOrderForensik string, limit, offset, page int) ([]OrderForensikItems, int64, error)
	Publish(nomorOrderForensik string) error
	Update(nomorOrderForensik string, input *OrderForensikUpdate) (*OrderForensik, error)
	DeleteOrderForensikItems(id string) error
	GetOrderForensikItemByID(id string) (*OrderForensikItems, error)
	PublishTindakanForensik(nomorOrderForensik string) error
	CreateTindakanForensik(input *TindakanOrderForensikCreate) (*TindakanOrderForensik, error)
	DeleteTindakanForensik(id string) error
	GetListTindakanForensik(nomorOrder string, limit, offset, page int) ([]TindakanOrderForensik, int64, error)
	DeleteOrderForensik(nomorOrder string) error
}

type orderForensikService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderForensikService(database *gorm.DB, nc *nats.Conn) OrderForensikService {
	return &orderForensikService{
		database: database,
		nc:       nc,
	}
}

func (s *orderForensikService) CreateOrderForensik(input *OrderForensikCreate) (*OrderForensik, error) {
	// Tambah logika retry dengan delay kecil
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderForensik := OrderForensik{
			NomorOrder:            nomorOrder,
			NoRegistrasi:          input.NoRegistrasi,
			NoAntrian:             input.NoAntrian,
			TanggalRegistrasi:     input.TanggalRegistrasi,
			NoRm:                  input.NoRm,
			NamaPasien:            input.NamaPasien,
			TanggalLahir:          input.TanggalLahir,
			JenisKelamin:          input.JenisKelamin,
			KdInstalasi:           input.KdInstalasi,
			NamaInstalasi:         input.NamaInstalasi,
			KdUnitLayanan:         input.KdUnitLayanan,
			NamaUnitLayanan:       input.NamaUnitLayanan,
			TipePetugasMedis:      input.TipePetugasMedis,
			KdPetugasMedis:        input.KdPetugasMedis,
			NamaPetugasMedis:      input.NamaPetugasMedis,
			StandarPelayanan:      input.StandarPelayanan,
			Kelas:                 input.Kelas,
			KDGedung:              input.KDGedung,
			Gedung:                input.Gedung,
			KDRuangan:             input.KDRuangan,
			Ruangan:               input.Ruangan,
			KDKamar:               input.KDKamar,
			Kamar:                 input.Kamar,
			KDBed:                 input.KDBed,
			Bed:                   input.Bed,
			CaraBayar:             input.CaraBayar,
			TanggalOrder:          input.TanggalOrder,
			WaktuOrder:            input.WaktuOrder,
			TanggalPelaksanaan:    input.TanggalPelaksanaan,
			WaktuPelaksanaan:      input.WaktuPelaksanaan,
			TanggalPengambilan:    input.TanggalPengambilan,
			WaktuPengambilan:      input.WaktuPengambilan,
			StatusOrder:           "draft",
			KirimKeForensik:       now.Format("2006-01-02 15:04:05"),
			DokterReferensi:       input.DokterReferensi,
			PoliReferensi:         input.PoliReferensi,
			RencanaPeriksa:        input.RencanaPeriksa,
			TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
			StatusPemeriksaan:     input.StatusPemeriksaan,
			Diagnosa:              input.Diagnosa,
			JenisPemeriksaan:      input.JenisPemeriksaan,
		}

		if input.WaktuOrder != "" {
			orderForensik.WaktuOrder = input.WaktuOrder
		}

		if input.TanggalOrder != "" {
			orderForensik.TanggalOrder = input.TanggalOrder
		}

		err := s.database.Table("erm.order_forensik").Create(&orderForensik).Error
		if err == nil {
			return &orderForensik, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderForensik := OrderForensik{
		NomorOrder:            nomorOrder,
		NoRegistrasi:          input.NoRegistrasi,
		NoAntrian:             input.NoAntrian,
		TanggalRegistrasi:     input.TanggalRegistrasi,
		NoRm:                  input.NoRm,
		NamaPasien:            input.NamaPasien,
		TanggalLahir:          input.TanggalLahir,
		JenisKelamin:          input.JenisKelamin,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitLayanan:         input.KdUnitLayanan,
		NamaUnitLayanan:       input.NamaUnitLayanan,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdPetugasMedis:        input.KdPetugasMedis,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
		KDGedung:              input.KDGedung,
		Gedung:                input.Gedung,
		KDRuangan:             input.KDRuangan,
		Ruangan:               input.Ruangan,
		KDKamar:               input.KDKamar,
		Kamar:                 input.Kamar,
		KDBed:                 input.KDBed,
		Bed:                   input.Bed,
		CaraBayar:             input.CaraBayar,
		TanggalOrder:          input.TanggalOrder,
		WaktuOrder:            input.WaktuOrder,
		TanggalPelaksanaan:    input.TanggalPelaksanaan,
		WaktuPelaksanaan:      input.WaktuPelaksanaan,
		TanggalPengambilan:    input.TanggalPengambilan,
		WaktuPengambilan:      input.WaktuPengambilan,
		StatusOrder:           "draft",
		KirimKeForensik:       now.Format("2006-01-02 15:04:05"),
		DokterReferensi:       input.DokterReferensi,
		PoliReferensi:         input.PoliReferensi,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Diagnosa:              input.Diagnosa,
		JenisPemeriksaan:      input.JenisPemeriksaan,
	}

	if input.WaktuOrder != "" {
		orderForensik.WaktuOrder = input.WaktuOrder
	}

	if input.TanggalOrder != "" {
		orderForensik.TanggalOrder = input.TanggalOrder
	}

	if err := s.database.Table("erm.order_forensik").Create(&orderForensik).Error; err != nil {
		return nil, err
	}

	return &orderForensik, nil
}

func (s *orderForensikService) CreateOrderForensikItems(input *OrderForensikItemsCreate) (*OrderForensikItems, error) {
	// Tambah logika retry dengan delay kecil
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		id := now.Format("20060102150405")

		var orderForensik OrderForensik
		if err := s.database.Table("erm.order_forensik").
			Where("nomor_order = ?", input.NomorOrder).
			First(&orderForensik).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("order forensik dengan nomor %s tidak ditemukan", input.NomorOrder)
			}
			return nil, fmt.Errorf("gagal mencari order forensik: %v", err)
		}

		orderForensikItem := OrderForensikItems{
			ID:         id,
			IDItem:     input.IDItem,
			NomorOrder: input.NomorOrder,
			NamaItem:   input.NamaItem,
		}

		err := s.database.Table("erm.order_forensik_items").Create(&orderForensikItem).Error
		if err == nil {
			return &orderForensikItem, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	id := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	var orderForensik OrderForensik
	if err := s.database.Table("erm.order_forensik").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("order forensik dengan nomor %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari order forensik: %v", err)
	}

	orderForensikItem := OrderForensikItems{
		ID:         id,
		IDItem:     input.IDItem,
		NomorOrder: input.NomorOrder,
		NamaItem:   input.NamaItem,
	}

	if err := s.database.Table("erm.order_forensik_items").Create(&orderForensikItem).Error; err != nil {
		return nil, err
	}

	return &orderForensikItem, nil
}

func (s *orderForensikService) Publish(nomorOrderForensik string) error {
	var orderForensik OrderForensik
	var listOrderForensikItems []OrderForensikItems
	// var listTindakanOrderForensik []TindakanOrderForensik

	if err := s.database.Table("erm.order_forensik").Where("nomor_order = ?", nomorOrderForensik).First(&orderForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order forensik tidak ditemukan: %s", nomorOrderForensik)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_forensik_items").Model(&OrderForensikItems{})
	query = query.Where("nomor_order = ?", nomorOrderForensik)
	if err2 := query.Find(&listOrderForensikItems).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	// queryTindakan := s.database.Table("erm.tindakan_order_forensik").Model(&TindakanOrderForensik{})
	// queryTindakan = queryTindakan.Where("nomor_order = ?", nomorOrderForensik)
	// if err3 := queryTindakan.Find(&listTindakanOrderForensik).Error; err3 != nil {
	// 	return fmt.Errorf("gagal mencari data di database: %v", err3)
	// }

	now := time.Now()
	payload := PayloadTindakanOrderForensik{
		OrderForensik: OrderForensik{
			NomorOrder:            nomorOrderForensik,
			NoRegistrasi:          orderForensik.NoRegistrasi,
			NoAntrian:             orderForensik.NoAntrian,
			TanggalRegistrasi:     orderForensik.TanggalRegistrasi,
			NoRm:                  orderForensik.NoRm,
			NamaPasien:            orderForensik.NamaPasien,
			TanggalLahir:          orderForensik.TanggalLahir,
			JenisKelamin:          orderForensik.JenisKelamin,
			KdInstalasi:           orderForensik.KdInstalasi,
			NamaInstalasi:         orderForensik.NamaInstalasi,
			KdUnitLayanan:         orderForensik.KdUnitLayanan,
			NamaUnitLayanan:       orderForensik.NamaUnitLayanan,
			TipePetugasMedis:      orderForensik.TipePetugasMedis,
			KdPetugasMedis:        orderForensik.KdPetugasMedis,
			NamaPetugasMedis:      orderForensik.NamaPetugasMedis,
			StandarPelayanan:      orderForensik.StandarPelayanan,
			Kelas:                 orderForensik.Kelas,
			KDGedung:              orderForensik.KDGedung,
			Gedung:                orderForensik.Gedung,
			KDRuangan:             orderForensik.KDRuangan,
			Ruangan:               orderForensik.Ruangan,
			KDKamar:               orderForensik.KDKamar,
			Kamar:                 orderForensik.Kamar,
			KDBed:                 orderForensik.KDBed,
			Bed:                   orderForensik.Bed,
			CaraBayar:             orderForensik.CaraBayar,
			TanggalOrder:          orderForensik.TanggalOrder,
			WaktuOrder:            orderForensik.WaktuOrder,
			TanggalPelaksanaan:    orderForensik.TanggalPelaksanaan,
			WaktuPelaksanaan:      orderForensik.WaktuPelaksanaan,
			TanggalPengambilan:    orderForensik.TanggalPengambilan,
			WaktuPengambilan:      orderForensik.WaktuPengambilan,
			StatusOrder:           "draft",
			KirimKeForensik:       now.Format("2006-01-02 15:04:05"),
			DokterReferensi:       orderForensik.DokterReferensi,
			PoliReferensi:         orderForensik.PoliReferensi,
			RencanaPeriksa:        orderForensik.RencanaPeriksa,
			TanggalRencanaPeriksa: orderForensik.TanggalRencanaPeriksa,
			StatusPemeriksaan:     orderForensik.StatusPemeriksaan,
			Diagnosa:              orderForensik.Diagnosa,
			JenisPemeriksaan:      orderForensik.JenisPemeriksaan,
		},
		ListOrderForensikItems: listOrderForensikItems,
		// ListTindakanOrderForensik: listTindakanOrderForensik,
	}

	logData := fmt.Sprintf(`
=== PUBLISH ORDER FORENSIK LOG ===
Nomor Order: %s
No Registrasi: %s
Nama Pasien: %s
Dokter: %s
Tanggal Order: %s
Jumlah Item: %d
===========================
`,
		payload.OrderForensik.NomorOrder,
		payload.OrderForensik.NoRegistrasi,
		payload.OrderForensik.NamaPasien,
		payload.OrderForensik.NamaPetugasMedis,
		payload.OrderForensik.TanggalOrder,
		len(payload.ListOrderForensikItems),
	)
	fmt.Println(logData)

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

	if _, err_req := s.nc.Request("order.erm.forensik", dataJson, 2*time.Second); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS dengan topic %s: %v", "order.erm.forensik", err_req)
	}
	formattedTime := time.Now().Format("02-01-2006 15:04:05")
	updateQuery := `UPDATE erm.order_forensik
          SET kirim_ke_forensik = ?,
		  status_order = 'terkirim'
          WHERE nomor_order = ?`

	if err := s.database.Exec(updateQuery,
		formattedTime,
		nomorOrderForensik).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeForensik: %v", err)
	}
	return nil
}

func (s *orderForensikService) Update(nomorOrderForensik string, input *OrderForensikUpdate) (*OrderForensik, error) {
	var orderForensik OrderForensik

	if err := s.database.Table("erm.order_forensik").
		Where("nomor_order = ?", nomorOrderForensik).
		First(&orderForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderForensik)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderForensik.NomorOrder = nomorOrderForensik
	orderForensik.NoRegistrasi = input.NoRegistrasi
	orderForensik.NoAntrian = input.NoAntrian
	orderForensik.TanggalRegistrasi = input.TanggalRegistrasi
	orderForensik.NoRm = input.NoRm
	orderForensik.NamaPasien = input.NamaPasien
	orderForensik.TanggalLahir = input.TanggalLahir
	orderForensik.JenisKelamin = input.JenisKelamin
	orderForensik.KdInstalasi = input.KdInstalasi
	orderForensik.NamaInstalasi = input.NamaInstalasi
	orderForensik.KdUnitLayanan = input.KdUnitLayanan
	orderForensik.NamaUnitLayanan = input.NamaUnitLayanan
	orderForensik.TipePetugasMedis = input.TipePetugasMedis
	orderForensik.KdPetugasMedis = input.KdPetugasMedis
	orderForensik.NamaPetugasMedis = input.NamaPetugasMedis
	orderForensik.StandarPelayanan = input.StandarPelayanan
	orderForensik.Kelas = input.Kelas
	orderForensik.KDGedung = input.KDGedung
	orderForensik.Gedung = input.Gedung
	orderForensik.KDRuangan = input.KDRuangan
	orderForensik.Ruangan = input.Ruangan
	orderForensik.KDKamar = input.KDKamar
	orderForensik.Kamar = input.Kamar
	orderForensik.KDBed = input.KDBed
	orderForensik.Bed = input.Bed
	orderForensik.CaraBayar = input.CaraBayar
	orderForensik.TanggalOrder = input.TanggalOrder
	orderForensik.WaktuOrder = input.WaktuOrder
	orderForensik.TanggalPelaksanaan = input.TanggalPelaksanaan
	orderForensik.WaktuPelaksanaan = input.WaktuPelaksanaan
	orderForensik.TanggalPengambilan = input.TanggalPengambilan
	orderForensik.WaktuPengambilan = input.WaktuPengambilan
	orderForensik.StatusOrder = "draft"
	orderForensik.KirimKeForensik = time.Now().Format("2006-01-02 15:04:05")
	orderForensik.DokterReferensi = input.DokterReferensi
	orderForensik.PoliReferensi = input.PoliReferensi
	orderForensik.RencanaPeriksa = input.RencanaPeriksa
	orderForensik.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderForensik.StatusPemeriksaan = input.StatusPemeriksaan
	orderForensik.Diagnosa = input.Diagnosa
	orderForensik.JenisPemeriksaan = input.JenisPemeriksaan

	if err := s.database.Table("erm.order_forensik").
		Where("nomor_order = ?", nomorOrderForensik).
		Updates(&orderForensik).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderForensik, err)
	}

	return &orderForensik, nil
}

func (s *orderForensikService) DeleteOrderForensikItems(ID string) error {
	var orderForensikItems OrderForensikItems

	if err := s.database.Table("erm.order_forensik_items").
		Where("id = ?", ID).
		First(&orderForensikItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_forensik_items").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (s *orderForensikService) GetListOrderForensik(noReg string, limit, offset, page int, search string, statusOrder string, noRm string, kdInstalasi int, kdPetugasMedis int) ([]OrderForensik, int64, error) {
	var orders []OrderForensik
	var totalRow int64

	query := s.database.Table("erm.order_forensik").Model(&OrderForensik{})

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if kdInstalasi != 0 {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	if kdPetugasMedis != 0 {
		query = query.Where("kd_dokter = ?", kdPetugasMedis)
	}

	if noRm != "" {
		query = query.Where("no_registrasi != ? AND no_rm = ? AND status_order = ?", noReg, noRm, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return []OrderForensik{}, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Order("created_at DESC").
		Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return []OrderForensik{}, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderForensikService) GetListOrderForensikItems(noOrderForensik string, limit, offset, page int) ([]OrderForensikItems, int64, error) {
	var orders []OrderForensikItems
	var totalRow int64

	var orderForensik OrderForensik
	if err := s.database.Table("erm.order_forensik").
		Where("nomor_order = ?", noOrderForensik).
		First(&orderForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []OrderForensikItems{}, 0, nil
		}
		return []OrderForensikItems{}, 0, fmt.Errorf("gagal mencari order forensik: %v", err)
	}

	query := s.database.Table("erm.order_forensik_items").Model(&OrderForensikItems{})
	query = query.Where("nomor_order = ?", noOrderForensik)

	if err := query.Count(&totalRow).Error; err != nil {
		return []OrderForensikItems{}, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return []OrderForensikItems{}, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderForensikService) GetOrderForensikItemByID(id string) (*OrderForensikItems, error) {
	var orderForensikItem OrderForensikItems

	// Get the item first to get nomor_order
	if err := s.database.Table("erm.order_forensik_items").
		Where("id = ?", id).
		First(&orderForensikItem).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari data: %v", err)
	}

	// Get updated item
	if err := s.database.Table("erm.order_forensik_items").
		Where("id = ?", id).
		First(&orderForensikItem).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data terupdate: %v", err)
	}

	return &orderForensikItem, nil
}

func (s *orderForensikService) PublishTindakanForensik(nomorOrderOrNoRegistrasi string) error {
	// Check if input is a registration number
	var orderForensiks []OrderForensik
	if err := s.database.Table("erm.order_forensik").
		Where("no_registrasi = ?", nomorOrderOrNoRegistrasi).
		Find(&orderForensiks).Error; err != nil {
		return fmt.Errorf("gagal mencari data: %v", err)
	}

	// If no orders found with registration number, try as order number
	if len(orderForensiks) == 0 {
		if err := s.database.Table("erm.order_forensik").
			Where("nomor_order = ?", nomorOrderOrNoRegistrasi).
			Find(&orderForensiks).Error; err != nil {
			return fmt.Errorf("gagal mencari data: %v", err)
		}
	}

	if len(orderForensiks) == 0 {
		return fmt.Errorf("tidak ditemukan order forensik dengan nomor %s", nomorOrderOrNoRegistrasi)
	}

	// Process each order
	for _, orderForensik := range orderForensiks {
		var listTindakanForensik []TindakanOrderForensik
		var listOrderForensikItems []OrderForensikItems

		if err := s.database.Table("erm.tindakan_order_forensik").
			Where("nomor_order = ?", orderForensik.NomorOrder).
			Find(&listTindakanForensik).Error; err != nil {
			return fmt.Errorf("gagal mencari data tindakan forensik: %v", err)
		}

		// Get order forensik items
		if err := s.database.Table("erm.order_forensik_items").
			Where("nomor_order = ?", orderForensik.NomorOrder).
			Find(&listOrderForensikItems).Error; err != nil {
			return fmt.Errorf("gagal mencari data order forensik items: %v", err)
		}

		now := time.Now()
		payload := PayloadTindakanOrderForensik{
			OrderForensik: OrderForensik{
				NomorOrder:         orderForensik.NomorOrder,
				NoRegistrasi:       orderForensik.NoRegistrasi,
				NoAntrian:          orderForensik.NoAntrian,
				TanggalRegistrasi:  orderForensik.TanggalRegistrasi,
				NoRm:               orderForensik.NoRm,
				NamaPasien:         orderForensik.NamaPasien,
				TanggalLahir:       orderForensik.TanggalLahir,
				JenisKelamin:       orderForensik.JenisKelamin,
				KdInstalasi:        orderForensik.KdInstalasi,
				NamaInstalasi:      orderForensik.NamaInstalasi,
				KdUnitLayanan:      orderForensik.KdUnitLayanan,
				NamaUnitLayanan:    orderForensik.NamaUnitLayanan,
				TipePetugasMedis:   orderForensik.TipePetugasMedis,
				KdPetugasMedis:     orderForensik.KdPetugasMedis,
				NamaPetugasMedis:   orderForensik.NamaPetugasMedis,
				StandarPelayanan:   orderForensik.StandarPelayanan,
				Kelas:              orderForensik.Kelas,
				KDGedung:           orderForensik.KDGedung,
				Gedung:             orderForensik.Gedung,
				KDRuangan:          orderForensik.KDRuangan,
				Ruangan:            orderForensik.Ruangan,
				KDKamar:            orderForensik.KDKamar,
				Kamar:              orderForensik.Kamar,
				KDBed:              orderForensik.KDBed,
				Bed:                orderForensik.Bed,
				CaraBayar:          orderForensik.CaraBayar,
				TanggalOrder:       orderForensik.TanggalOrder,
				WaktuOrder:         orderForensik.WaktuOrder,
				TanggalPelaksanaan: orderForensik.TanggalPelaksanaan,
				WaktuPelaksanaan:   orderForensik.WaktuPelaksanaan,
				TanggalPengambilan: orderForensik.TanggalPengambilan,
				WaktuPengambilan:   orderForensik.WaktuPengambilan,
				StatusOrder:        "draft",
				KirimKeForensik:    now.Format("2006-01-02 15:04:05"),
				DokterReferensi:    orderForensik.DokterReferensi,
				PoliReferensi:      orderForensik.PoliReferensi,
			},
			ListTindakanOrderForensik: listTindakanForensik,
			ListOrderForensikItems:    listOrderForensikItems,
		}

		logData := fmt.Sprintf(`
		=== PUBLISH TINDAKAN FORENSIK LOG ===
		Nomor Order: %s
		No Registrasi: %s
		Nama Pasien: %s
		Dokter: %s
		Tanggal Order: %s
		Jumlah Item Forensik: %d
		Jumlah Tindakan: %d
		===========================
		`,
			payload.OrderForensik.NomorOrder,
			payload.OrderForensik.NoRegistrasi,
			payload.OrderForensik.NamaPasien,
			payload.OrderForensik.NamaPetugasMedis,
			payload.OrderForensik.TanggalOrder,
			len(payload.ListOrderForensikItems),
			len(payload.ListTindakanOrderForensik),
		)
		fmt.Println(logData)

		dataJson, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
		}

		fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

		if _, err_req := s.nc.Request("terima.tindakan.forensik", dataJson, 100*time.Second); err_req != nil {
			return fmt.Errorf("gagal publish ke NATS dengan topic %s: %v", "terima.tindakan.forensik", err_req)
		}

		// Update status for this order
		formattedTime := time.Now().Format("02-01-2006 15:04:05")
		updateForensikQuery := `UPDATE erm.order_forensik
						  SET kirim_ke_forensik = ?,
						  status_order = 'selesai',
						  diterima = ?,
						  selesai = ?
						  WHERE nomor_order = ?`

		if err := s.database.Exec(updateForensikQuery, formattedTime, now.Format("15:04:05"), now.Format("15:04:05"), orderForensik.NomorOrder).Error; err != nil {
			return fmt.Errorf("gagal update status KirimKeForensik untuk order %s: %v", orderForensik.NomorOrder, err)
		}
	}

	return nil
}

func (s *orderForensikService) CreateTindakanForensik(input *TindakanOrderForensikCreate) (*TindakanOrderForensik, error) {
	// Tambah logika retry dengan delay kecil
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		idTindakanForensik := now.Format("20060102150405")

		tindakan := TindakanOrderForensik{
			IdTindakanForensik: idTindakanForensik,
			NomorOrder:         input.NomorOrder,
			KodeTindakan:       input.KodeTindakan,
			NamaTindakan:       input.NamaTindakan,
			Biaya:              input.Biaya,
		}

		err := s.database.Table("erm.tindakan_order_forensik").Create(&tindakan).Error
		if err == nil {
			return &tindakan, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	idTindakanForensik := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	tindakan := TindakanOrderForensik{
		IdTindakanForensik: idTindakanForensik,
		NomorOrder:         input.NomorOrder,
		KodeTindakan:       input.KodeTindakan,
		NamaTindakan:       input.NamaTindakan,
		Biaya:              input.Biaya,
	}

	if err := s.database.Table("erm.tindakan_order_forensik").Create(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat tindakan forensik: %v", err)
	}

	return &tindakan, nil
}

func (s *orderForensikService) DeleteTindakanForensik(id string) error {
	var tindakanForensik TindakanOrderForensik

	if err := s.database.Table("erm.tindakan_order_forensik").
		Where("id_tindakan_forensik = ?", id).
		First(&tindakanForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("tindakan forensik dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan forensik: %v", err)
	}

	if err := s.database.Table("erm.tindakan_order_forensik").
		Where("id_tindakan_forensik = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus tindakan forensik: %v", err)
	}

	return nil
}

func (s *orderForensikService) GetListTindakanForensik(nomorOrder string, limit, offset, page int) ([]TindakanOrderForensik, int64, error) {
	var tindakans []TindakanOrderForensik
	var totalRow int64

	query := s.database.Table("erm.tindakan_order_forensik").Model(&TindakanOrderForensik{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return []TindakanOrderForensik{}, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakans).Error; err != nil {
		return []TindakanOrderForensik{}, 0, fmt.Errorf("gagal mengambil data tindakan forensik: %v", err)
	}

	return tindakans, totalRow, nil
}

func (s *orderForensikService) DeleteOrderForensik(nomorOrder string) error {
	var orderForensik OrderForensik
	if err := s.database.Table("erm.order_forensik").
		Where("nomor_order = ?", nomorOrder).
		First(&orderForensik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("order forensik dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari order forensik: %v", err)
	}

	tx := s.database.Begin()

	if err := tx.Table("erm.order_forensik_items").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order forensik items: %v", err)
	}

	// if err := tx.Table("erm.tindakan_order_forensik").
	// 	Where("nomor_order = ?", nomorOrder).
	// 	Delete(nil).Error; err != nil {
	// 	tx.Rollback()
	// 	return fmt.Errorf("gagal menghapus tindakan forensik: %v", err)
	// }

	if err := tx.Table("erm.order_forensik").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order forensik: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return nil
}
