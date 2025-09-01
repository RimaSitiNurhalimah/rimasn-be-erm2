package order_radiologi

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderRadiologiService interface {
	CreateOrderRadiologi(input *OrderRadiologiCreate) (*OrderRadiologi, error)
	GetListOrderRadiologi(noReg string, limit, offset, page int, search string, statusOrder string, noRm string, kdInstalasi string) ([]OrderRadiologi, int64, error)
	UpdateOrder(input *OrderRadiologiUpdate) (*OrderRadiologi, error)
	GetListOrderRadiologiItems(noOrder string, limit, offset, page int, search string) ([]OrderRadiologiItems, int64, error)
	CreateOrderRadiologiItems(input *OrderRadiologiItemsCreate) (*OrderRadiologiItems, error)
	DeleteOrderRadiologiItems(id string) error
	PublishOrder(nomorOrder string) error
	CreateTindakanOrderRadiologi(input *TindakanOrderRadiologiCreate) (*TindakanOrderRadiologi, error)
	DeleteTindakanOrderRadiologi(id string) error
	GetListTindakanOrderRadiologi(nomorOrder string, limit, offset, page int) ([]TindakanOrderRadiologiResponse, int64, error)
	PublishBillingRadiologi(nomorOrderOrNoRegistrasi string) error
	DeleteOrderRadiologi(nomorOrder string) error
	CreateTindakanBersamaRadiologi(input *TindakanBersamaRadiologiCreate) (*TindakanBersamaRadiologi, error)
	GetListTindakanBersamaRadiologi(idTindakan string) ([]TindakanBersamaRadiologi, error)
	DeleteTindakanBersamaRadiologi(id string) error
	GetTindakanBersamaRadiologiById(id string) (*TindakanBersamaRadiologi, error)
	BukaStatusOrder(nomorOrder string) error
}

type orderRadiologiService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderRadiologiService(database *gorm.DB, nc *nats.Conn) OrderRadiologiService {
	return &orderRadiologiService{
		database: database,
		nc:       nc,
	}
}

func (s *orderRadiologiService) CreateOrderRadiologi(input *OrderRadiologiCreate) (*OrderRadiologi, error) {

	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.KdDokter == 0 {
		return nil, fmt.Errorf("kd dokter tidak boleh kosong")
	}
	if input.NamaDokter == "" {
		return nil, fmt.Errorf("nama dokter tidak boleh kosong")
	}

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		nomorOrder := now.Format("20060102150405")

		orderRadiologi := OrderRadiologi{
			NomorOrder:            nomorOrder,
			NoRegistrasi:          input.NoRegistrasi,
			Rujukan:               input.Rujukan,
			NamaPasien:            input.NamaPasien,
			NoRm:                  input.NoRm,
			CaraBayar:             input.CaraBayar,
			KdInstalasi:           input.KdInstalasi,
			NamaInstalasi:         input.NamaInstalasi,
			KdUnitPelayanan:       input.KdUnitPelayanan,
			NamaUnitPelayanan:     input.NamaUnitPelayanan,
			TipePetugasMedis:      input.TipePetugasMedis,
			TanggalLahir:          input.TanggalLahir,
			JenisKelamin:          input.JenisKelamin,
			KdDokter:              input.KdDokter,
			NamaDokter:            input.NamaDokter,
			RencanaPeriksa:        input.RencanaPeriksa,
			TanggalPemeriksaan:    input.TanggalPemeriksaan,
			StatusPemeriksaan:     input.StatusPemeriksaan,
			Diagnosa:              input.Diagnosa,
			StandarPelayanan:      input.StandarPelayanan,
			Kelas:                 input.Kelas,
			KDGedung:              input.KDGedung,
			Gedung:                input.Gedung,
			KDRuangan:             input.KDRuangan,
			Ruangan:               input.Ruangan,
			KDKamar:               input.KDKamar,
			Kamar:                 input.Kamar,
			KDKategoriKamar:       input.KDKategoriKamar,
			KategoriKamar:         input.KategoriKamar,
			KDBed:                 input.KDBed,
			Bed:                   input.Bed,
			WaktuOrder:            input.WaktuOrder,
			KdDokterRadiologi:     input.KdDokterRadiologi,
			NamaDokterRadiologi:   input.NamaDokterRadiologi,
			TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
			Draf:                  input.Draf,
			TanggalOrder:          input.TanggalOrder,
			WaktuPemeriksaan:      input.WaktuPemeriksaan,
			TanggalHasil:          input.TanggalHasil,
			WaktuHasil:            input.WaktuHasil,
			TanggalRegistrasi:     input.TanggalRegistrasi,
			NoAntrian:             input.NoAntrian,
			AlamatIdentitas:       input.AlamatIdentitas,
			NoAntrianApm:          input.NoAntrianApm,
		}

		if input.WaktuOrder == "" {
			orderRadiologi.WaktuOrder = now.Format("15:04:05")
		}

		if input.TanggalOrder == "" {
			orderRadiologi.TanggalOrder = now.Format("2006-01-02")
		}

		if input.Draf == "" {
			orderRadiologi.Draf = now.Format("02-01-2006")
		}

		err := s.database.Table("erm.order_radiologi").Create(&orderRadiologi).Error
		if err == nil {
			return &orderRadiologi, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderRadiologi := OrderRadiologi{
		NomorOrder:            nomorOrder,
		NoRegistrasi:          input.NoRegistrasi,
		Rujukan:               input.Rujukan,
		NamaPasien:            input.NamaPasien,
		NoRm:                  input.NoRm,
		CaraBayar:             input.CaraBayar,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitPelayanan:       input.KdUnitPelayanan,
		NamaUnitPelayanan:     input.NamaUnitPelayanan,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalPemeriksaan:    input.TanggalPemeriksaan,
		StatusPemeriksaan:     input.StatusPemeriksaan,
		Diagnosa:              input.Diagnosa,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
		KDGedung:              input.KDGedung,
		Gedung:                input.Gedung,
		KDRuangan:             input.KDRuangan,
		Ruangan:               input.Ruangan,
		KDKamar:               input.KDKamar,
		Kamar:                 input.Kamar,
		KDKategoriKamar:       input.KDKategoriKamar,
		KategoriKamar:         input.KategoriKamar,
		KDBed:                 input.KDBed,
		Bed:                   input.Bed,
		WaktuOrder:            input.WaktuOrder,
		KdDokterRadiologi:     input.KdDokterRadiologi,
		NamaDokterRadiologi:   input.NamaDokterRadiologi,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		Draf:                  input.Draf,
		TanggalOrder:          input.TanggalOrder,
		WaktuPemeriksaan:      input.WaktuPemeriksaan,
		TanggalHasil:          input.TanggalHasil,
		WaktuHasil:            input.WaktuHasil,
		TanggalLahir:          input.TanggalLahir,
		JenisKelamin:          input.JenisKelamin,
		TanggalRegistrasi:     input.TanggalRegistrasi,
		NoAntrian:             input.NoAntrian,
		AlamatIdentitas:       input.AlamatIdentitas,
		NoAntrianApm:          input.NoAntrianApm,
	}

	if input.WaktuOrder == "" {
		orderRadiologi.WaktuOrder = now.Format("15:04:05")
	}

	if input.TanggalOrder == "" {
		orderRadiologi.TanggalOrder = now.Format("02-01-2006")
	}

	if input.Draf == "" {
		orderRadiologi.Draf = now.Format("02-01-2006")
	}

	if err := s.database.Table("erm.order_radiologi").Create(&orderRadiologi).Error; err != nil {
		return nil, err
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) GetListOrderRadiologi(noReg string, limit, offset, page int, search string, statusOrder string, noRm string, kdInstalasi string) ([]OrderRadiologi, int64, error) {
	var orders []OrderRadiologi
	var totalRow int64

	query := s.database.Table("erm.order_radiologi").Model(&OrderRadiologi{})

	// Selalu exclude status "dibatalkan"
	query = query.Where("status_order != ?", "dibatalkan")

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if noRm != "" {
		query = query.Where("no_rm = ? AND no_registrasi != ? AND status_order = ?", noRm, noReg, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	if search != "" {
		query = query.Where("nomor_order LIKE ?", "%"+search+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Order("created_at DESC").Error; err != nil {
		return nil, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderRadiologiService) UpdateOrder(input *OrderRadiologiUpdate) (*OrderRadiologi, error) {
	var orderRadiologi OrderRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderRadiologi.Diagnosa = input.Diagnosa
	orderRadiologi.RencanaPeriksa = input.RencanaPeriksa
	orderRadiologi.TanggalPemeriksaan = input.TanggalPemeriksaan
	orderRadiologi.StatusPemeriksaan = input.StatusPemeriksaan
	orderRadiologi.StandarPelayanan = input.StandarPelayanan
	orderRadiologi.Kelas = input.Kelas
	orderRadiologi.TanggalRencanaPeriksa = input.TanggalRencanaPeriksa
	orderRadiologi.Rujukan = input.Rujukan
	orderRadiologi.KdDokterRadiologi = input.KdDokterRadiologi
	orderRadiologi.NamaDokterRadiologi = input.NamaDokterRadiologi

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", input.NomorOrder).
		Updates(&orderRadiologi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", input.NomorOrder, err)
	}

	return &orderRadiologi, nil
}

func (s *orderRadiologiService) GetListOrderRadiologiItems(noOrder string, limit, offset, page int, search string) ([]OrderRadiologiItems, int64, error) {
	var order_radiologi []OrderRadiologiItems
	var totalRow int64

	query := s.database.Table("erm.order_radiologi_items").Model(&OrderRadiologiItems{})
	query = query.Where("nomor_order = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&order_radiologi).Error; err != nil {
		return nil, 0, err
	}

	return order_radiologi, totalRow, nil
}

func (s *orderRadiologiService) CreateOrderRadiologiItems(input *OrderRadiologiItemsCreate) (*OrderRadiologiItems, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.IDItem == 0 {
		return nil, fmt.Errorf("id item tidak boleh kosong")
	}
	if input.NamaItem == "" {
		return nil, fmt.Errorf("nama item tidak boleh kosong")
	}

	// Cek apakah sudah ada item dengan nomor order dan id item yang sama
	var existingItem OrderRadiologiItems
	err := s.database.Table("erm.order_radiologi_items").
		Where("nomor_order = ? AND id_item = ?", input.NomorOrder, input.IDItem).
		First(&existingItem).Error

	if err == nil {
		return nil, fmt.Errorf("sudah ada item %s untuk nomor order %s", input.NamaItem, input.NomorOrder)
	}

	now := time.Now()
	orderRadiologiItems := OrderRadiologiItems{
		ID:            now.Format("20060102150405"),
		NomorOrder:    input.NomorOrder,
		IDItem:        input.IDItem,
		NamaItem:      input.NamaItem,
		KategoriItem:  input.KategoriItem,
		KodeModalitas: input.KodeModalitas,
		Keterangan:    input.Keterangan,
	}

	if err := s.database.Table("erm.order_radiologi_items").Create(&orderRadiologiItems).Error; err != nil {
		return nil, err
	}

	return &orderRadiologiItems, nil
}

func (s *orderRadiologiService) DeleteOrderRadiologiItems(id string) error {
	var orderRadiologiItems OrderRadiologiItems

	if err := s.database.Table("erm.order_radiologi_items").
		Where("id = ?", id).First(&orderRadiologiItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data dengan kode order %s: %v", id, err)
	}

	if err := s.database.Table("erm.order_radiologi_items").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan kode order %s: %v", id, err)
	}

	return nil
}

func (s *orderRadiologiService) PublishOrder(nomorOrder string) error {

	var orderRadiologi OrderRadiologi
	var orderRadiologiItems []OrderRadiologiItems

	if err := s.database.Table("erm.order_radiologi").Where("nomor_order = ?", nomorOrder).First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_radiologi_items").Model(&OrderRadiologiItems{})
	query = query.Where("nomor_order = ?", nomorOrder)
	if err2 := query.Find(&orderRadiologiItems).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	// Add validation for items
	if len(orderRadiologiItems) == 0 {
		return fmt.Errorf("order radiologi harus memiliki minimal 1 item")
	}

	payload := PayloadTindakanOrderRadiologi{
		OrderRadiologi: OrderRadiologi{
			NomorOrder:            orderRadiologi.NomorOrder,
			Rujukan:               orderRadiologi.Rujukan,
			TanggalLahir:          orderRadiologi.TanggalLahir,
			JenisKelamin:          orderRadiologi.JenisKelamin,
			NoRegistrasi:          orderRadiologi.NoRegistrasi,
			NoRm:                  orderRadiologi.NoRm,
			NamaPasien:            orderRadiologi.NamaPasien,
			CaraBayar:             orderRadiologi.CaraBayar,
			KdInstalasi:           orderRadiologi.KdInstalasi,
			NamaInstalasi:         orderRadiologi.NamaInstalasi,
			KdUnitPelayanan:       orderRadiologi.KdUnitPelayanan,
			NamaUnitPelayanan:     orderRadiologi.NamaUnitPelayanan,
			TipePetugasMedis:      orderRadiologi.TipePetugasMedis,
			KdDokter:              orderRadiologi.KdDokter,
			NamaDokter:            orderRadiologi.NamaDokter,
			RencanaPeriksa:        orderRadiologi.RencanaPeriksa,
			TanggalPemeriksaan:    orderRadiologi.TanggalPemeriksaan,
			StatusPemeriksaan:     orderRadiologi.StatusPemeriksaan,
			Diagnosa:              orderRadiologi.Diagnosa,
			TanggalOrder:          orderRadiologi.TanggalOrder,
			StandarPelayanan:      orderRadiologi.StandarPelayanan,
			Kelas:                 orderRadiologi.Kelas,
			WaktuOrder:            orderRadiologi.WaktuOrder,
			KDGedung:              orderRadiologi.KDGedung,
			Gedung:                orderRadiologi.Gedung,
			KDRuangan:             orderRadiologi.KDRuangan,
			Ruangan:               orderRadiologi.Ruangan,
			KDKategoriKamar:       orderRadiologi.KDKategoriKamar,
			KategoriKamar:         orderRadiologi.KategoriKamar,
			KDKamar:               orderRadiologi.KDKamar,
			Kamar:                 orderRadiologi.Kamar,
			KDBed:                 orderRadiologi.KDBed,
			Bed:                   orderRadiologi.Bed,
			TanggalHasil:          orderRadiologi.TanggalHasil,
			WaktuHasil:            orderRadiologi.WaktuHasil,
			WaktuPemeriksaan:      orderRadiologi.WaktuPemeriksaan,
			TanggalRencanaPeriksa: orderRadiologi.TanggalRencanaPeriksa,
			TanggalRegistrasi:     orderRadiologi.TanggalRegistrasi,
			NoAntrian:             orderRadiologi.NoAntrian,
			AlamatIdentitas:       orderRadiologi.AlamatIdentitas,
			NoAntrianApm:          orderRadiologi.NoAntrianApm,
		},
		ListOrderRadiologiItems: orderRadiologiItems,
	}

	logData := fmt.Sprintf(`
	=== PUBLISH ORDER RADIOLOGI LOG ===
	Nomor Order: %s
	No Registrasi: %s
	Nama Pasien: %s
	Dokter: %s
	Tanggal Order: %s
	Jumlah Item: %d
	===========================
	`,
		payload.OrderRadiologi.NomorOrder,
		payload.OrderRadiologi.NoRegistrasi,
		payload.OrderRadiologi.NamaPasien,
		payload.OrderRadiologi.NamaDokter,
		payload.OrderRadiologi.TanggalOrder,
		len(payload.ListOrderRadiologiItems),
	)
	fmt.Println(logData)

	dataJson, err_mars := json.Marshal(payload)
	if err_mars != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err_mars)
	}

	fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

	topic := "terima.order.radiologi"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_radiologi
          SET kirim_ke_radiologi = ? , status_order = 'Terkirim ke Instalasi'
          WHERE nomor_order = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Exec(queryU, formattedTime, nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	return nil
}

func (s *orderRadiologiService) CreateTindakanOrderRadiologi(input *TindakanOrderRadiologiCreate) (*TindakanOrderRadiologi, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.KodeTindakan == 0 {
		return nil, fmt.Errorf("kode tindakan tidak boleh kosong")
	}
	if input.NamaTindakan == "" {
		return nil, fmt.Errorf("tindakan tidak boleh kosong")
	}
	if input.Qty == 0 {
		return nil, fmt.Errorf("qty tidak boleh kosong")
	}
	// if input.CaraBayar == "" {
	// 	return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	// }

	var existingTindakan TindakanOrderRadiologi
	err := s.database.Table("erm.tindakan_order_radiologi").
		Where("nomor_order = ? AND kode_tindakan = ?", input.NomorOrder, input.KodeTindakan).
		First(&existingTindakan).Error

	if err == nil {
		existingTindakan.Qty += input.Qty
		if err := s.database.Table("erm.tindakan_order_radiologi").
			Where("id_tindakan = ?", existingTindakan.IdTindakan).
			Updates(&existingTindakan).Error; err != nil {
			return nil, fmt.Errorf("gagal mengupdate qty tindakan: %v", err)
		}
		return &existingTindakan, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("gagal mencari tindakan yang sudah ada: %v", err)
	}

	maxRetries := 4
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		idTindakan := now.Format("20060102150405")

		tindakan := TindakanOrderRadiologi{
			IdTindakan:       idTindakan,
			NomorOrder:       input.NomorOrder,
			KodeTindakan:     input.KodeTindakan,
			NamaTindakan:     input.NamaTindakan,
			Biaya:            input.Biaya,
			DukunganAnestesi: input.DukunganAnestesi,
			Qty:              input.Qty,
			CaraBayar:        input.CaraBayar,
		}

		err := s.database.Table("erm.tindakan_order_radiologi").Create(&tindakan).Error
		if err == nil {
			return &tindakan, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	idTindakan := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	tindakan := TindakanOrderRadiologi{
		IdTindakan:       idTindakan,
		NomorOrder:       input.NomorOrder,
		KodeTindakan:     input.KodeTindakan,
		NamaTindakan:     input.NamaTindakan,
		Biaya:            input.Biaya,
		DukunganAnestesi: input.DukunganAnestesi,
		Qty:              input.Qty,
	}

	if err := s.database.Table("erm.tindakan_order_radiologi").Create(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat tindakan radiologi: %v", err)
	}

	return &tindakan, nil
}

func (s *orderRadiologiService) DeleteTindakanOrderRadiologi(id string) error {
	var tindakan TindakanOrderRadiologi

	if err := s.database.Table("erm.tindakan_order_radiologi").
		Where("id_tindakan = ?", id).
		First(&tindakan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("tindakan radiologi dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan radiologi: %v", err)
	}

	if err := s.database.Table("erm.tindakan_order_radiologi").
		Where("id_tindakan = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus tindakan radiologi: %v", err)
	}

	return nil
}

func (s *orderRadiologiService) GetListTindakanOrderRadiologi(nomorOrder string, limit, offset, page int) ([]TindakanOrderRadiologiResponse, int64, error) {
	var tindakans []TindakanOrderRadiologi
	var totalRow int64

	query := s.database.Table("erm.tindakan_order_radiologi").Model(&TindakanOrderRadiologi{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakans).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data tindakan radiologi: %v", err)
	}

	// Convert to response struct and get tindakan_bersama for each tindakan
	var response []TindakanOrderRadiologiResponse
	for _, tindakan := range tindakans {
		tindakanBersama, err := s.GetListTindakanBersamaRadiologi(tindakan.IdTindakan)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal mengambil data tindakan bersama: %v", err)
		}

		response = append(response, TindakanOrderRadiologiResponse{
			IdTindakan:       tindakan.IdTindakan,
			NomorOrder:       tindakan.NomorOrder,
			KodeTindakan:     tindakan.KodeTindakan,
			NamaTindakan:     tindakan.NamaTindakan,
			Biaya:            tindakan.Biaya,
			DukunganAnestesi: tindakan.DukunganAnestesi,
			Qty:              tindakan.Qty,
			CaraBayar:        tindakan.CaraBayar,
			TindakanBersama:  tindakanBersama,
		})
	}

	return response, totalRow, nil
}

func (s *orderRadiologiService) PublishBillingRadiologi(nomorOrderOrNoRegistrasi string) error {
	var orderRadiologis []OrderRadiologi
	if err := s.database.Table("erm.order_radiologi").
		Where("no_registrasi = ?", nomorOrderOrNoRegistrasi).
		Find(&orderRadiologis).Error; err != nil {
		return fmt.Errorf("gagal mencari data: %v", err)
	}

	if len(orderRadiologis) == 0 {
		if err := s.database.Table("erm.order_radiologi").
			Where("nomor_order = ?", nomorOrderOrNoRegistrasi).
			Find(&orderRadiologis).Error; err != nil {
			return fmt.Errorf("gagal mencari data: %v", err)
		}
	}

	if len(orderRadiologis) == 0 {
		return fmt.Errorf("tidak ditemukan order radiologi dengan nomor %s", nomorOrderOrNoRegistrasi)
	}

	for _, orderRadiologi := range orderRadiologis {
		var listTindakanRadiologi []TindakanOrderRadiologi
		var listOrderRadiologiItems []OrderRadiologiItems

		if err := s.database.Table("erm.tindakan_order_radiologi").
			Where("nomor_order = ?", orderRadiologi.NomorOrder).
			Find(&listTindakanRadiologi).Error; err != nil {
			return fmt.Errorf("gagal mencari data tindakan radiologi: %v", err)
		}

		// Add validation for tindakan
		if len(listTindakanRadiologi) == 0 {
			return fmt.Errorf("order radiologi dengan nomor %s harus memiliki minimal 1 tindakan", orderRadiologi.NomorOrder)
		}

		if err := s.database.Table("erm.order_radiologi_items").
			Where("nomor_order = ?", orderRadiologi.NomorOrder).
			Find(&listOrderRadiologiItems).Error; err != nil {
			return fmt.Errorf("gagal mencari data order radiologi items: %v", err)
		}

		var listTindakanBersama []TindakanBersamaRadiologi
		if err := s.database.Table("erm.tindakan_bersama_radiologi").
			Where("nomor_order = ?", orderRadiologi.NomorOrder).
			Find(&listTindakanBersama).Error; err != nil {
			return fmt.Errorf("gagal mencari data tindakan bersama radiologi: %v", err)
		}

		now := time.Now()
		payload := PayloadTindakanOrderRadiologi{
			OrderRadiologi: OrderRadiologi{
				NomorOrder:            orderRadiologi.NomorOrder,
				Rujukan:               orderRadiologi.Rujukan,
				TanggalLahir:          orderRadiologi.TanggalLahir,
				JenisKelamin:          orderRadiologi.JenisKelamin,
				NoRegistrasi:          orderRadiologi.NoRegistrasi,
				NoRm:                  orderRadiologi.NoRm,
				NamaPasien:            orderRadiologi.NamaPasien,
				CaraBayar:             orderRadiologi.CaraBayar,
				KdInstalasi:           orderRadiologi.KdInstalasi,
				NamaInstalasi:         orderRadiologi.NamaInstalasi,
				KdUnitPelayanan:       orderRadiologi.KdUnitPelayanan,
				NamaUnitPelayanan:     orderRadiologi.NamaUnitPelayanan,
				TipePetugasMedis:      orderRadiologi.TipePetugasMedis,
				KdDokter:              orderRadiologi.KdDokter,
				NamaDokter:            orderRadiologi.NamaDokter,
				RencanaPeriksa:        orderRadiologi.RencanaPeriksa,
				TanggalPemeriksaan:    orderRadiologi.TanggalPemeriksaan,
				TanggalRencanaPeriksa: orderRadiologi.TanggalRencanaPeriksa,
				StatusPemeriksaan:     orderRadiologi.StatusPemeriksaan,
				Diagnosa:              orderRadiologi.Diagnosa,
				TanggalOrder:          orderRadiologi.TanggalOrder,
				StandarPelayanan:      orderRadiologi.StandarPelayanan,
				Kelas:                 orderRadiologi.Kelas,
				WaktuOrder:            orderRadiologi.WaktuOrder,
				KDGedung:              orderRadiologi.KDGedung,
				Gedung:                orderRadiologi.Gedung,
				KDRuangan:             orderRadiologi.KDRuangan,
				Ruangan:               orderRadiologi.Ruangan,
				KDKategoriKamar:       orderRadiologi.KDKategoriKamar,
				KategoriKamar:         orderRadiologi.KategoriKamar,
				KDKamar:               orderRadiologi.KDKamar,
				Kamar:                 orderRadiologi.Kamar,
				KDBed:                 orderRadiologi.KDBed,
				Bed:                   orderRadiologi.Bed,
				KdDokterRadiologi:     orderRadiologi.KdDokterRadiologi,
				NamaDokterRadiologi:   orderRadiologi.NamaDokterRadiologi,
				TanggalHasil:          orderRadiologi.TanggalHasil,
				WaktuHasil:            orderRadiologi.WaktuHasil,
				WaktuPemeriksaan:      orderRadiologi.WaktuPemeriksaan,
				TanggalRegistrasi:     orderRadiologi.TanggalRegistrasi,
				AlamatIdentitas:       orderRadiologi.AlamatIdentitas,
				NoAntrianApm:          orderRadiologi.NoAntrianApm,
				KirimKeRadiologi:      now.Format("02-01-2006 15:04:05"),
				Diterima:              now.Format("15:04:05"),
				Selesai:               now.Format("15:04:05"),
			},
			ListTindakanRadiologi:   listTindakanRadiologi,
			ListOrderRadiologiItems: listOrderRadiologiItems,
			ListTindakanBersama:     listTindakanBersama,
		}

		logData := fmt.Sprintf(`
		=== PUBLISH BILLING RADIOLOGI LOG ===
		Nomor Order: %s
		No Registrasi: %s
		Nama Pasien: %s
		Dokter: %s
		Tanggal Order: %s
		Jumlah Item Radiologi: %d
		Jumlah Tindakan: %d
		===========================
		`,
			payload.OrderRadiologi.NomorOrder,
			payload.OrderRadiologi.NoRegistrasi,
			payload.OrderRadiologi.NamaPasien,
			payload.OrderRadiologi.NamaDokter,
			payload.OrderRadiologi.TanggalOrder,
			len(payload.ListOrderRadiologiItems),
			len(payload.ListTindakanRadiologi),
		)
		fmt.Println(logData)

		dataJson, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
		}

		fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

		topic := "terima.tindakan.billing.radiologi"
		if _, err_req := s.nc.Request(topic, dataJson, 100*time.Second); err_req != nil {
			return fmt.Errorf("gagal publish ke NATS: %v", err_req)
		}

		formattedTime := now.Format("02-01-2006 15:04:05")
		updateQuery := `UPDATE erm.order_radiologi
					   SET kirim_ke_radiologi = ?,
					   status_order = 'selesai',
					   diterima = ?,
					   selesai = ?
					   WHERE nomor_order = ?`

		if err := s.database.Exec(updateQuery, formattedTime, now.Format("15:04:05"), now.Format("15:04:05"), orderRadiologi.NomorOrder).Error; err != nil {
			return fmt.Errorf("gagal update status untuk order %s: %v", orderRadiologi.NomorOrder, err)
		}
	}

	return nil
}

func (s *orderRadiologiService) DeleteOrderRadiologi(nomorOrder string) error {
	// First check if the order exists
	var orderRadiologi OrderRadiologi
	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("order radiologi dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari order radiologi: %v", err)
	}

	// Begin transaction
	tx := s.database.Begin()

	// Delete related order radiologi items
	if err := tx.Table("erm.order_radiologi_items").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order radiologi items: %v", err)
	}

	// Delete related tindakan order radiologi
	if err := tx.Table("erm.tindakan_order_radiologi").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus tindakan order radiologi: %v", err)
	}

	// Delete the order radiologi
	if err := tx.Table("erm.order_radiologi").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order radiologi: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return nil
}

func (s *orderRadiologiService) CreateTindakanBersamaRadiologi(input *TindakanBersamaRadiologiCreate) (*TindakanBersamaRadiologi, error) {
	now := time.Now()
	idTindakan := now.Format("20060102150405")
	if input.IdTindakan == "" {
		return nil, fmt.Errorf("id tindakan tidak boleh kosong")
	}
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.TipePetugasMedis == "" {
		return nil, fmt.Errorf("tipe petugas medis tidak boleh kosong")
	}
	if input.KdPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh kosong")
	}
	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}

	tindakanBersama := &TindakanBersamaRadiologi{
		Id:               idTindakan,
		IdTindakan:       input.IdTindakan,
		NomorOrder:       input.NomorOrder,
		TipePetugasMedis: input.TipePetugasMedis,
		KdPetugasMedis:   input.KdPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.database.Table("erm.tindakan_bersama_radiologi").Create(tindakanBersama).Error; err != nil {
		return nil, err
	}

	return tindakanBersama, nil
}

func (s *orderRadiologiService) GetListTindakanBersamaRadiologi(idTindakan string) ([]TindakanBersamaRadiologi, error) {
	var tindakanBersama []TindakanBersamaRadiologi
	err := s.database.Table("erm.tindakan_bersama_radiologi").
		Where("id_tindakan = ?", idTindakan).
		Find(&tindakanBersama).Error
	if err != nil {
		return nil, err
	}

	return tindakanBersama, nil
}

func (s *orderRadiologiService) DeleteTindakanBersamaRadiologi(id string) error {
	// Validate input
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	// Check if record exists first
	var tindakanBersama TindakanBersamaRadiologi
	if err := s.database.Table("erm.tindakan_bersama_radiologi").
		Where("id = ?", id).
		First(&tindakanBersama).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("tindakan bersama radiologi dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan bersama radiologi: %w", err)
	}

	// Begin transaction
	tx := s.database.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete the record within transaction
	if err := tx.Table("erm.tindakan_bersama_radiologi").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus tindakan bersama radiologi: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return nil
}

func (s *orderRadiologiService) GetTindakanBersamaRadiologiById(id string) (*TindakanBersamaRadiologi, error) {
	var tindakanBersama TindakanBersamaRadiologi
	err := s.database.Table("erm.tindakan_bersama_radiologi").
		Where("id = ?", id).
		First(&tindakanBersama).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("tindakan bersama radiologi dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari tindakan bersama radiologi: %w", err)
	}

	return &tindakanBersama, nil
}

func (s *orderRadiologiService) BukaStatusOrder(nomorOrder string) error {
	var orderRadiologi OrderRadiologi
	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderRadiologi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("order radiologi dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari order radiologi: %v", err)
	}

	// Update field status_order, kirim_ke_radiologi, diterima, dan selesai menjadi kosong
	updates := map[string]interface{}{
		"status_order":       "",
		"kirim_ke_radiologi": "",
		"diterima":           "",
		"selesai":            "",
	}

	if err := s.database.Table("erm.order_radiologi").
		Where("nomor_order = ?", nomorOrder).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("gagal mengupdate status order: %v", err)
	}

	return nil
}
