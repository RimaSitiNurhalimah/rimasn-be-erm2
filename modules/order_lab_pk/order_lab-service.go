package order_lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabService interface {
	CreateOrderLab(input *OrderLabCreate) (*OrderLab, error)
	CreateOrderLabItems(input *OrderLabItemsCreate) (*OrderLabItems, error)
	GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string, tipeLab string, noRm string, kdInstalasi int, kdPetugasMedis int) ([]OrderLab, int64, error)
	GetListOrderLabItems(noOrderLab string, limit, offset, page int, tipeLab string) ([]OrderLabItemsResponse, int64, error)
	Publish(nomorOrderLab string) error
	Update(nomorOrderLab string, input *OrderLabUpdate) (*OrderLab, error)
	DeleteOrderLabItems(id string) error
	GetOrderLabItemByID(id string) (*OrderLabItems, error)
	PublishTindakanLab(nomorOrderLab string) error
	CreateTindakanLab(input *TindakanLabCreate) (*TindakanLab, error)
	DeleteTindakanLab(id string) error
	GetListTindakanLab(nomorOrder string, limit, offset, page int) ([]TindakanLabResponse, int64, error)
	DeleteOrderLab(nomorOrder string) error
	CreateSample(input *SampleCreate) (*SampleLabMk, error)
	DeleteSample(id string) error
	GetListSample(nomorOrder string, limit, offset, page int) ([]SampleLabMk, int64, error)
	CreateTindakanBersamaLab(input *TindakanBersamaLabCreate) (*TindakanBersamaLab, error)
	DeleteTindakanBersamaLab(id string) error
	GetListTindakanBersamaLab(nomorOrder string, limit, offset, page int) ([]TindakanBersamaLab, int64, error)
	CreateOrderLabSubItems(input *OrderLabSubItemsCreate) (*OrderLabSubItems, error)
	DeleteOrderLabSubItems(id string) error
	GetListOrderLabSubItems(nomorOrder string, limit, offset, page int) ([]OrderLabSubItems, int64, error)
	BukaStatusOrder(nomorOrder string) error
}

type orderLabService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderLabService(database *gorm.DB, nc *nats.Conn) OrderLabService {
	return &orderLabService{
		database: database,
		nc:       nc,
	}
}

func (s *orderLabService) CreateOrderLab(input *OrderLabCreate) (*OrderLab, error) {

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

		orderLab := OrderLab{
			NomorOrder:            nomorOrder,
			TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
			TujuanOrder:           input.TujuanOrder,
			NoRegistrasi:          input.NoRegistrasi,
			NamaPasien:            input.NamaPasien,
			TanggalLahir:          input.TanggalLahir,
			JenisKelamin:          input.JenisKelamin,
			TipeLab:               input.TipeLab,
			NoRm:                  input.NoRm,
			CaraBayar:             input.CaraBayar,
			StandarPelayanan:      input.StandarPelayanan,
			Kelas:                 input.Kelas,
			KdInstalasi:           input.KdInstalasi,
			NamaInstalasi:         input.NamaInstalasi,
			KdUnitPelayanan:       input.KdUnitPelayanan,
			NamaUnitPelayanan:     input.NamaUnitPelayanan,
			TipePetugasMedis:      input.TipePetugasMedis,
			KdDokter:              input.KdDokter,
			NamaDokter:            input.NamaDokter,
			KdDokterLab:           input.KdDokterLab,
			NamaDokterLab:         input.NamaDokterLab,
			Diagnosa:              input.Diagnosa,
			RencanaPeriksa:        input.RencanaPeriksa,
			TanggalPemeriksaan:    input.TanggalPemeriksaan,
			WaktuPemeriksaan:      input.WaktuPemeriksaan,
			JenisPemeriksaan:      input.JenisPemeriksaan,
			StatusPemeriksaan:     input.StatusPemeriksaan,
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
			CaraPengambilanBahan:  input.CaraPengambilanBahan,
			Lokasi:                input.Lokasi,
			TanggalRegistrasi:     input.TanggalRegistrasi,
			NoAntrian:             input.NoAntrian,
			WaktuOrder:            now.Format("15:04:05"),
			Draf:                  now.Format("02-01-2006 15:04:05"),
			Backdate:              input.Backdate,
			TanggalOrder:          input.TanggalOrder,
			AlamatIdentitas:       input.AlamatIdentitas,
			TelpIdentitas:         input.TelpIdentitas,
			Agama:                 input.Agama,
			Bangsa:                input.Bangsa,
			Suku:                  input.Suku,
			NoAntrianApm:          input.NoAntrianApm,
		}

		if input.TanggalOrder == "" {
			orderLab.TanggalOrder = now.Format("2006-01-02")
		}

		if input.WaktuOrder != "" {
			orderLab.WaktuOrder = input.WaktuOrder
		}

		if input.Draf != "" {
			orderLab.Draf = input.Draf
		}

		err := s.database.Table("erm.order_lab").Create(&orderLab).Error
		if err == nil {
			return &orderLab, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	nomorOrder := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderLab := OrderLab{
		NomorOrder:            nomorOrder,
		TanggalRencanaPeriksa: input.TanggalRencanaPeriksa,
		TujuanOrder:           input.TujuanOrder,
		NoRegistrasi:          input.NoRegistrasi,
		NamaPasien:            input.NamaPasien,
		TanggalLahir:          input.TanggalLahir,
		JenisKelamin:          input.JenisKelamin,
		TipeLab:               input.TipeLab,
		NoRm:                  input.NoRm,
		CaraBayar:             input.CaraBayar,
		StandarPelayanan:      input.StandarPelayanan,
		Kelas:                 input.Kelas,
		KdInstalasi:           input.KdInstalasi,
		NamaInstalasi:         input.NamaInstalasi,
		KdUnitPelayanan:       input.KdUnitPelayanan,
		NamaUnitPelayanan:     input.NamaUnitPelayanan,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdDokter:              input.KdDokter,
		NamaDokter:            input.NamaDokter,
		KdDokterLab:           input.KdDokterLab,
		NamaDokterLab:         input.NamaDokterLab,
		Diagnosa:              input.Diagnosa,
		RencanaPeriksa:        input.RencanaPeriksa,
		TanggalPemeriksaan:    input.TanggalPemeriksaan,
		WaktuPemeriksaan:      input.WaktuPemeriksaan,
		JenisPemeriksaan:      input.JenisPemeriksaan,
		StatusPemeriksaan:     input.StatusPemeriksaan,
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
		CaraPengambilanBahan:  input.CaraPengambilanBahan,
		Lokasi:                input.Lokasi,
		TanggalRegistrasi:     input.TanggalRegistrasi,
		NoAntrian:             input.NoAntrian,
		WaktuOrder:            now.Format("15:04:05"),
		Draf:                  now.Format("02-01-2006 15:04:05"),
		TanggalOrder:          input.TanggalOrder,
		AlamatIdentitas:       input.AlamatIdentitas,
		TelpIdentitas:         input.TelpIdentitas,
		Agama:                 input.Agama,
		Bangsa:                input.Bangsa,
		Suku:                  input.Suku,
		NoAntrianApm:          input.NoAntrianApm,
	}

	if input.WaktuOrder != "" {
		orderLab.WaktuOrder = input.WaktuOrder
	}

	if input.TanggalOrder == "" {
		orderLab.TanggalOrder = now.Format("2006-01-02")
	}

	if input.TanggalOrder != "" {
		orderLab.TanggalOrder = input.TanggalOrder
	}

	if input.Draf != "" {
		orderLab.Draf = input.Draf
	}

	if err := s.database.Table("erm.order_lab").Create(&orderLab).Error; err != nil {
		return nil, err
	}

	return &orderLab, nil
}

func (s *orderLabService) CreateOrderLabItems(input *OrderLabItemsCreate) (*OrderLabItems, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.IDItem == 0 {
		return nil, fmt.Errorf("id item tidak boleh kosong")
	}

	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("order lab dengan nomor %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari order lab: %v", err)
	}

	var existingItem OrderLabItems
	if err := s.database.Table("erm.order_lab_items").
		Where("nomor_order = ? AND id_item = ?", input.NomorOrder, input.IDItem).
		First(&existingItem).Error; err == nil {
		return nil, fmt.Errorf("sudah ada item dengan id_item %d untuk nomor_order %s",
			input.IDItem, input.NomorOrder)
	}

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		id := now.Format("20060102150405")

		orderLabItem := OrderLabItems{
			ID:               id,
			IDItem:           input.IDItem,
			TipeLab:          orderLab.TipeLab,
			NomorOrder:       input.NomorOrder,
			NamaItem:         input.NamaItem,
			KategoriItem:     input.KategoriItem,
			Satuan:           input.Satuan,
			Metode:           input.Metode,
			NilaiRujukan:     input.NilaiRujukan,
			NilaiRujukanMax:  input.NilaiRujukanMax,
			NilaiRujukanMin:  input.NilaiRujukanMin,
			KeteranganKurang: input.KeteranganKurang,
			KeteranganNormal: input.KeteranganNormal,
			KeteranganMax:    input.KeteranganMax,
			KeteranganLebih:  input.KeteranganLebih,
			TanggalHasil:     input.TanggalHasil,
			WaktuHasil:       input.WaktuHasil,
			Topografi:        input.Topografi,
			Primer:           input.Primer,
			Morfologi:        input.Morfologi,
		}

		err := s.database.Table("erm.order_lab_items").Create(&orderLabItem).Error
		if err == nil {
			return &orderLabItem, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	id := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	orderLabItem := OrderLabItems{
		ID:               id,
		IDItem:           input.IDItem,
		TipeLab:          orderLab.TipeLab,
		NomorOrder:       input.NomorOrder,
		NamaItem:         input.NamaItem,
		KategoriItem:     input.KategoriItem,
		Satuan:           input.Satuan,
		Metode:           input.Metode,
		NilaiRujukan:     input.NilaiRujukan,
		NilaiRujukanMax:  input.NilaiRujukanMax,
		NilaiRujukanMin:  input.NilaiRujukanMin,
		KeteranganKurang: input.KeteranganKurang,
		KeteranganNormal: input.KeteranganNormal,
		KeteranganMax:    input.KeteranganMax,
		KeteranganLebih:  input.KeteranganLebih,
		TanggalHasil:     input.TanggalHasil,
		WaktuHasil:       input.WaktuHasil,
		Topografi:        input.Topografi,
		Primer:           input.Primer,
		Morfologi:        input.Morfologi,
	}

	if err := s.database.Table("erm.order_lab_items").Create(&orderLabItem).Error; err != nil {
		return nil, err
	}

	return &orderLabItem, nil
}

func (s *orderLabService) Publish(nomorOrderLab string) error {
	var orderObat OrderLab
	var listSampleLabMk []SampleLabMk
	var listOrderLabItems []OrderLabItems
	var listOrderLabSubItems []OrderLabSubItems

	if err := s.database.Table("erm.order_lab").Where("nomor_order = ?", nomorOrderLab).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order lab tidak ditemukan: %s", nomorOrderLab)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	// Get order lab items first to check if there are any items
	query := s.database.Table("erm.order_lab_items").Model(&OrderLabItems{})
	query = query.Where("nomor_order = ?", nomorOrderLab)
	if err := query.Find(&listOrderLabItems).Error; err != nil {
		return fmt.Errorf("gagal mencari data order lab items: %v", err)
	}

	if err := s.database.Table("erm.order_lab_sub_items").
		Where("nomor_order = ?", nomorOrderLab).
		Find(&listOrderLabSubItems).Error; err != nil {
		return fmt.Errorf("gagal mencari data order lab sub items: %v", err)
	}

	// Validate that there is at least one item
	if len(listOrderLabItems) == 0 {
		return fmt.Errorf("tidak dapat mengirim order lab karena tidak ada item yang dipilih")
	}

	if err := s.database.Table("erm.sample_lab_mk").Where("nomor_order = ?", nomorOrderLab).Find(&listSampleLabMk).Error; err != nil {
		return fmt.Errorf("gagal mencari data sample lab mk: %v", err)
	}

	// Validate that there is at least one sample for lab_mi
	if orderObat.TipeLab == "lab_mi" && len(listSampleLabMk) == 0 {
		return fmt.Errorf("tidak dapat mengirim order lab mi karena tidak ada sample yang dipilih")
	}

	var topic string
	switch orderObat.TipeLab {
	case "lab_pk":
		topic = "terima.order.lab.pk"
	case "lab_mi":
		topic = "terima.order.lab.mi"
	case "lab_pa":
		topic = "terima.order.lab.pa"
	default:
		return fmt.Errorf("tipe lab tidak valid: %s", orderObat.TipeLab)
	}

	now := time.Now()
	payload := PayloadTindakanLab{
		OrderLab: OrderLab{
			NomorOrder:            orderObat.NomorOrder,
			TanggalRencanaPeriksa: orderObat.TanggalRencanaPeriksa,
			TujuanOrder:           orderObat.TujuanOrder,
			NoRegistrasi:          orderObat.NoRegistrasi,
			TanggalLahir:          orderObat.TanggalLahir,
			JenisKelamin:          orderObat.JenisKelamin,
			NamaPasien:            orderObat.NamaPasien,
			TipeLab:               orderObat.TipeLab,
			NoRm:                  orderObat.NoRm,
			CaraBayar:             orderObat.CaraBayar,
			StandarPelayanan:      orderObat.StandarPelayanan,
			Kelas:                 orderObat.Kelas,
			KdInstalasi:           orderObat.KdInstalasi,
			NamaInstalasi:         orderObat.NamaInstalasi,
			KdUnitPelayanan:       orderObat.KdUnitPelayanan,
			NamaUnitPelayanan:     orderObat.NamaUnitPelayanan,
			TipePetugasMedis:      orderObat.TipePetugasMedis,
			KdDokter:              orderObat.KdDokter,
			NamaDokter:            orderObat.NamaDokter,
			RencanaPeriksa:        orderObat.RencanaPeriksa,
			TanggalPemeriksaan:    orderObat.TanggalPemeriksaan,
			Diagnosa:              orderObat.Diagnosa,
			JenisPemeriksaan:      orderObat.JenisPemeriksaan,
			StatusPemeriksaan:     orderObat.StatusPemeriksaan,
			TanggalOrder:          orderObat.TanggalOrder,
			WaktuOrder:            orderObat.WaktuOrder,
			KDGedung:              orderObat.KDGedung,
			Gedung:                orderObat.Gedung,
			KDRuangan:             orderObat.KDRuangan,
			Ruangan:               orderObat.Ruangan,
			KDKategoriKamar:       orderObat.KDKategoriKamar,
			KategoriKamar:         orderObat.KategoriKamar,
			KDKamar:               orderObat.KDKamar,
			Kamar:                 orderObat.Kamar,
			KDBed:                 orderObat.KDBed,
			Bed:                   orderObat.Bed,
			CaraPengambilanBahan:  orderObat.CaraPengambilanBahan,
			Lokasi:                orderObat.Lokasi,
			TanggalRegistrasi:     orderObat.TanggalRegistrasi,
			WaktuPemeriksaan:      orderObat.WaktuPemeriksaan,
			NoAntrian:             orderObat.NoAntrian,
			AlamatIdentitas:       orderObat.AlamatIdentitas,
			TelpIdentitas:         orderObat.TelpIdentitas,
			Agama:                 orderObat.Agama,
			Bangsa:                orderObat.Bangsa,
			Suku:                  orderObat.Suku,
			NoAntrianApm:          orderObat.NoAntrianApm,
			KirimKeLab:            now.Format("02-01-2006 15:04:05"),
		},
		ListOrderLabItems: listOrderLabItems,
		ListSampleLabMk:   listSampleLabMk,
		ListSubItems:      listOrderLabSubItems,
	}

	// Add logging before publishing
	logData := fmt.Sprintf(`
=== PUBLISH ORDER LAB LOG ===
Nomor Order: %s
No Registrasi: %s
Nama Pasien: %s
Tipe Lab: %s
Dokter: %s
Tanggal Order: %s
Jumlah Item: %d
Jumlah Sample: %d
===========================
`,
		payload.OrderLab.NomorOrder,
		payload.OrderLab.NoRegistrasi,
		payload.OrderLab.NamaPasien,
		payload.OrderLab.TipeLab,
		payload.OrderLab.NamaDokter,
		payload.OrderLab.TanggalOrder,
		len(payload.ListOrderLabItems),
		len(payload.ListSampleLabMk),
	)
	fmt.Println(logData)

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	// Log the actual JSON being sent
	fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

	if _, err_req := s.nc.Request(topic, dataJson, 2*time.Second); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS dengan topic %s: %v", topic, err_req)
	}
	formattedTime := time.Now().Format("02-01-2006 15:04:05")
	updateQuery := `UPDATE erm.order_lab
	SET status_order = 'Terkirim ke Instalasi',
          kirim_ke_lab = ?
          WHERE nomor_order = ?`

	if err := s.database.Exec(updateQuery,
		formattedTime,
		nomorOrderLab).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeLab: %v", err)
	}
	return nil
}

func (s *orderLabService) Update(nomorOrderLab string, input *OrderLabUpdate) (*OrderLab, error) {
	var orderLab OrderLab

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrderLab).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrderLab)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderLab.Diagnosa = input.Diagnosa
	orderLab.TipeLab = input.TipeLab
	orderLab.RencanaPeriksa = input.RencanaPeriksa
	orderLab.TanggalPemeriksaan = input.TanggalPemeriksaan
	orderLab.StatusPemeriksaan = input.StatusPemeriksaan
	orderLab.JenisPemeriksaan = input.JenisPemeriksaan
	orderLab.KDRuangan = input.KDRuangan
	orderLab.Ruangan = input.Ruangan
	orderLab.TujuanOrder = input.TujuanOrder
	orderLab.Lokasi = input.Lokasi
	orderLab.CaraPengambilanBahan = input.CaraPengambilanBahan
	orderLab.KdDokterLab = input.KdDokterLab
	orderLab.NamaDokterLab = input.NamaDokterLab

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrderLab).
		Updates(&orderLab).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrderLab, err)
	}

	return &orderLab, nil
}

func (s *orderLabService) DeleteOrderLabItems(ID string) error {
	var orderLabPaItems OrderLabItems

	if err := s.database.Table("erm.order_lab_items").
		Where("id = ?", ID).
		First(&orderLabPaItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", ID)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", ID, err)
	}

	if err := s.database.Table("erm.order_lab_items").
		Where("id = ?", ID).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", ID, err)
	}

	return nil
}

func (s *orderLabService) GetListOrderLab(noReg string, limit, offset, page int, search string, statusOrder string, tipeLab string, noRm string, kdInstalasi int, kdPetugasMedis int) ([]OrderLab, int64, error) {
	var orders []OrderLab
	var totalRow int64

	query := s.database.Table("erm.order_lab").Model(&OrderLab{})

	// Selalu exclude status "dibatalkan"
	query = query.Where("status_order != ?", "dibatalkan")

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

	if tipeLab != "" {
		query = query.Where("tipe_lab = ?", tipeLab)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Order("created_at DESC").
		Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, totalRow, nil
}

func (s *orderLabService) GetListOrderLabItems(noOrderLab string, limit, offset, page int, tipeLab string) ([]OrderLabItemsResponse, int64, error) {
	var orders []OrderLabItems
	var totalRow int64

	// Get tipe_lab from order_lab first
	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", noOrderLab).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, fmt.Errorf("order lab dengan nomor %s tidak ditemukan", noOrderLab)
		}
		return nil, 0, fmt.Errorf("gagal mencari order lab: %v", err)
	}

	// Update items with empty tipe_lab
	updateQuery := `UPDATE erm.order_lab_items 
				   SET tipe_lab = ? 
				   WHERE nomor_order = ? AND (tipe_lab IS NULL OR tipe_lab = '')`
	if err := s.database.Exec(updateQuery, orderLab.TipeLab, noOrderLab).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal update tipe lab: %v", err)
	}

	query := s.database.Table("erm.order_lab_items").Model(&OrderLabItems{})
	query = query.Where("nomor_order = ?", noOrderLab)

	if tipeLab != "" {
		query = query.Where("tipe_lab = ?", tipeLab)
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

	// Konversi ke response format
	var response []OrderLabItemsResponse
	for _, order := range orders {
		var subItems []OrderLabSubItems
		if err := s.database.Table("erm.order_lab_sub_items").
			Where("id_order_items = ?", order.ID).
			Find(&subItems).Error; err != nil {
			return nil, 0, fmt.Errorf("gagal mengambil sub items: %v", err)
		}

		// Konversi sub items ke format response
		var subItemResults []OrderLabSubItems
		for _, subItem := range subItems {
			subItemResult := OrderLabSubItems{
				ID:                      subItem.ID,
				IDOrderItems:            subItem.IDOrderItems,
				KdInduk:                 subItem.KdInduk,
				IDItem:                  subItem.IDItem,
				NamaItem:                subItem.NamaItem,
				KategoriItem:            subItem.KategoriItem,
				Hasil:                   subItem.Hasil,
				Satuan:                  subItem.Satuan,
				NilaiRujukan:            subItem.NilaiRujukan,
				NilaiRujukanMax:         subItem.NilaiRujukanMax,
				NilaiRujukanMin:         subItem.NilaiRujukanMin,
				KeteranganKurang:        subItem.KeteranganKurang,
				KeteranganNormal:        subItem.KeteranganNormal,
				KeteranganLebih:         subItem.KeteranganLebih,
				Metode:                  subItem.Metode,
				IDItemDisesuaikan:       subItem.IDItemDisesuaikan,
				NamaItemDisesuaikan:     subItem.NamaItemDisesuaikan,
				KategoriItemDisesuaikan: subItem.KategoriItemDisesuaikan,
				HasilFoto:               subItem.HasilFoto,
				FotoHasilTindakan:       subItem.FotoHasilTindakan,
				FotoUrlHasilTindakan:    subItem.FotoUrlHasilTindakan,
				TanggalHasil:            subItem.TanggalHasil,
				WaktuHasil:              subItem.WaktuHasil,
			}
			subItemResults = append(subItemResults, subItemResult)
		}

		orderResponse := OrderLabItemsResponse{
			ID:               order.ID,
			IDItem:           order.IDItem,
			TipeLab:          order.TipeLab,
			NomorOrder:       order.NomorOrder,
			NamaItem:         order.NamaItem,
			KategoriItem:     order.KategoriItem,
			Satuan:           order.Satuan,
			Metode:           order.Metode,
			NilaiRujukan:     order.NilaiRujukan,
			NilaiRujukanMax:  order.NilaiRujukanMax,
			NilaiRujukanMin:  order.NilaiRujukanMin,
			KeteranganKurang: order.KeteranganKurang,
			KeteranganNormal: order.KeteranganNormal,
			KeteranganMax:    order.KeteranganMax,
			KeteranganLebih:  order.KeteranganLebih,
			TanggalHasil:     order.TanggalHasil,
			WaktuHasil:       order.WaktuHasil,
			Topografi:        order.Topografi,
			Primer:           order.Primer,
			Morfologi:        order.Morfologi,
			SubItems:         subItemResults,
		}
		response = append(response, orderResponse)
	}

	return response, totalRow, nil
}

func (s *orderLabService) GetOrderLabItemByID(id string) (*OrderLabItems, error) {
	var orderLabItem OrderLabItems

	// Get the item first to get nomor_order
	if err := s.database.Table("erm.order_lab_items").
		Where("id = ?", id).
		First(&orderLabItem).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mencari data: %v", err)
	}

	// If tipe_lab is empty, get it from order_lab and update
	if orderLabItem.TipeLab == "" {
		var orderLab OrderLab
		if err := s.database.Table("erm.order_lab").
			Where("nomor_order = ?", orderLabItem.NomorOrder).
			First(&orderLab).Error; err != nil {
			return nil, fmt.Errorf("gagal mencari order lab: %v", err)
		}

		// Update the item's tipe_lab
		updateQuery := `UPDATE erm.order_lab_items 
					   SET tipe_lab = ? 
					   WHERE id = ?`
		if err := s.database.Exec(updateQuery, orderLab.TipeLab, id).Error; err != nil {
			return nil, fmt.Errorf("gagal update tipe lab: %v", err)
		}

		// Get updated item
		if err := s.database.Table("erm.order_lab_items").
			Where("id = ?", id).
			First(&orderLabItem).Error; err != nil {
			return nil, fmt.Errorf("gagal mengambil data terupdate: %v", err)
		}
	}

	return &orderLabItem, nil
}

func (s *orderLabService) PublishTindakanLab(nomorOrderOrNoRegistrasi string) error {
	// Check if input is a registration number
	var orderLabs []OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("no_registrasi = ?", nomorOrderOrNoRegistrasi).
		Find(&orderLabs).Error; err != nil {
		return fmt.Errorf("gagal mencari data: %v", err)
	}

	// If no orders found with registration number, try as order number
	if len(orderLabs) == 0 {
		if err := s.database.Table("erm.order_lab").
			Where("nomor_order = ?", nomorOrderOrNoRegistrasi).
			Find(&orderLabs).Error; err != nil {
			return fmt.Errorf("gagal mencari data: %v", err)
		}
	}

	if len(orderLabs) == 0 {
		return fmt.Errorf("tidak ditemukan order lab dengan nomor %s", nomorOrderOrNoRegistrasi)
	}

	// Process each order
	for _, orderLab := range orderLabs {
		var listTindakanLab []TindakanLab
		var listOrderLabItems []OrderLabItems
		var listSampleLabMk []SampleLabMk
		var listTindakanBersama []TindakanBersamaLab
		var listOrderLabSubItems []OrderLabSubItems

		// Get tindakan lab
		if err := s.database.Table("erm.tindakan_lab").
			Where("nomor_order = ?", orderLab.NomorOrder).
			Find(&listTindakanLab).Error; err != nil {
			return fmt.Errorf("gagal mencari data tindakan lab: %v", err)
		}

		// Add validation for tindakan
		if len(listTindakanLab) == 0 {
			return fmt.Errorf("order lab dengan nomor %s harus memiliki minimal 1 tindakan", orderLab.NomorOrder)
		}

		// Get order lab items
		if err := s.database.Table("erm.order_lab_items").
			Where("nomor_order = ?", orderLab.NomorOrder).
			Find(&listOrderLabItems).Error; err != nil {
			return fmt.Errorf("gagal mencari data order lab items: %v", err)
		}

		// Get tindakan bersama lab
		if err := s.database.Table("erm.tindakan_bersama_lab").
			Where("nomor_order = ?", orderLab.NomorOrder).
			Find(&listTindakanBersama).Error; err != nil {
			return fmt.Errorf("gagal mencari data tindakan bersama lab: %v", err)
		}

		// Get sample lab mk
		if err := s.database.Table("erm.sample_lab_mk").
			Where("nomor_order = ?", orderLab.NomorOrder).
			Find(&listSampleLabMk).Error; err != nil {
			return fmt.Errorf("gagal mencari data sample lab mk: %v", err)
		}

		if err := s.database.Table("erm.order_lab_sub_items").
			Where("nomor_order = ?", orderLab.NomorOrder).
			Find(&listOrderLabSubItems).Error; err != nil {
			return fmt.Errorf("gagal mencari data order lab sub items: %v", err)
		}

		var topic string
		switch orderLab.TipeLab {
		case "lab_pk":
			topic = "terima.tindakan.billing.lab.pk"
		case "lab_mi":
			topic = "terima.tindakan.billing.lab.mi"
		case "lab_pa":
			topic = "terima.tindakan.billing.lab.pa"
		default:
			return fmt.Errorf("tipe lab tidak valid: %s", orderLab.TipeLab)
		}

		now := time.Now()
		payload := PayloadTindakanLab{
			OrderLab: OrderLab{
				NomorOrder:            orderLab.NomorOrder,
				TanggalRencanaPeriksa: orderLab.TanggalRencanaPeriksa,
				TujuanOrder:           orderLab.TujuanOrder,
				TanggalLahir:          orderLab.TanggalLahir,
				JenisKelamin:          orderLab.JenisKelamin,
				NoRegistrasi:          orderLab.NoRegistrasi,
				NamaPasien:            orderLab.NamaPasien,
				TipeLab:               orderLab.TipeLab,
				NoRm:                  orderLab.NoRm,
				CaraBayar:             orderLab.CaraBayar,
				StandarPelayanan:      orderLab.StandarPelayanan,
				Kelas:                 orderLab.Kelas,
				KdInstalasi:           orderLab.KdInstalasi,
				NamaInstalasi:         orderLab.NamaInstalasi,
				KdUnitPelayanan:       orderLab.KdUnitPelayanan,
				NamaUnitPelayanan:     orderLab.NamaUnitPelayanan,
				TipePetugasMedis:      orderLab.TipePetugasMedis,
				KdDokter:              orderLab.KdDokter,
				NamaDokter:            orderLab.NamaDokter,
				RencanaPeriksa:        orderLab.RencanaPeriksa,
				TanggalPemeriksaan:    orderLab.TanggalPemeriksaan,
				Diagnosa:              orderLab.Diagnosa,
				JenisPemeriksaan:      orderLab.JenisPemeriksaan,
				StatusPemeriksaan:     orderLab.StatusPemeriksaan,
				TanggalOrder:          orderLab.TanggalOrder,
				WaktuOrder:            orderLab.WaktuOrder,
				KDGedung:              orderLab.KDGedung,
				Gedung:                orderLab.Gedung,
				KDRuangan:             orderLab.KDRuangan,
				Ruangan:               orderLab.Ruangan,
				KDKategoriKamar:       orderLab.KDKategoriKamar,
				KategoriKamar:         orderLab.KategoriKamar,
				KDKamar:               orderLab.KDKamar,
				Kamar:                 orderLab.Kamar,
				KDBed:                 orderLab.KDBed,
				Bed:                   orderLab.Bed,
				CaraPengambilanBahan:  orderLab.CaraPengambilanBahan,
				Lokasi:                orderLab.Lokasi,
				KdDokterLab:           orderLab.KdDokterLab,
				NamaDokterLab:         orderLab.NamaDokterLab,
				WaktuPemeriksaan:      orderLab.WaktuPemeriksaan,
				TanggalRegistrasi:     orderLab.TanggalRegistrasi,
				AlamatIdentitas:       orderLab.AlamatIdentitas,
				TelpIdentitas:         orderLab.TelpIdentitas,
				Agama:                 orderLab.Agama,
				Bangsa:                orderLab.Bangsa,
				Suku:                  orderLab.Suku,
				NoAntrianApm:          orderLab.NoAntrianApm,
				KirimKeLab:            now.Format("02-01-2006 15:04:05"),
				Diterima:              now.Format("15:04:05"),
				Selesai:               now.Format("15:04:05"),
			},
			ListTindakanLab:     listTindakanLab,
			ListOrderLabItems:   listOrderLabItems,
			ListSampleLabMk:     listSampleLabMk,
			ListTindakanBersama: listTindakanBersama,
			ListSubItems:        listOrderLabSubItems,
		}

		logData := fmt.Sprintf(`
		=== PUBLISH TINDAKAN LAB LOG ===
		Nomor Order: %s
		No Registrasi: %s
		Nama Pasien: %s
		Tipe Lab: %s
		Dokter: %s
		Tanggal Order: %s
		Jumlah Item Lab: %d
		Jumlah Tindakan: %d
		===========================
		`,
			payload.OrderLab.NomorOrder,
			payload.OrderLab.NoRegistrasi,
			payload.OrderLab.NamaPasien,
			payload.OrderLab.TipeLab,
			payload.OrderLab.NamaDokter,
			payload.OrderLab.TanggalOrder,
			len(payload.ListOrderLabItems),
			len(payload.ListTindakanLab),
			len(payload.ListSampleLabMk),
		)
		fmt.Println(logData)

		dataJson, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
		}

		fmt.Printf("Data JSON yang dikirim ke NATS:\n%s\n", string(dataJson))

		if _, err_req := s.nc.Request(topic, dataJson, 100*time.Second); err_req != nil {
			return fmt.Errorf("gagal publish ke NATS dengan topic %s: %v", topic, err_req)
		}

		// Update status for this order
		formattedTime := time.Now().Format("02-01-2006 15:04:05")
		updateLabQuery := `UPDATE erm.order_lab
						  SET kirim_ke_lab = ?,
						  status_order = 'selesai',
						  diterima = ?,
						  selesai = ?
						  WHERE nomor_order = ?`

		if err := s.database.Exec(updateLabQuery, formattedTime, now.Format("15:04:05"), now.Format("15:04:05"), orderLab.NomorOrder).Error; err != nil {
			return fmt.Errorf("gagal update status KirimKeLab untuk order %s: %v", orderLab.NomorOrder, err)
		}
	}

	return nil
}

func (s *orderLabService) CreateTindakanLab(input *TindakanLabCreate) (*TindakanLab, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.KodeTindakan == 0 {
		return nil, fmt.Errorf("kode tindakan tidak boleh kosong")
	}
	if input.NamaTindakan == "" {
		return nil, fmt.Errorf("tindakan tidak boleh kosong")
	}

	// if input.CaraBayar == "" {
	// 	return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	// }

	// Cek tipe lab
	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderLab).Error; err != nil {
		return nil, fmt.Errorf("gagal mencari order lab: %v", err)
	}

	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh kosong atau 0 untuk tipe lab %s", orderLab.TipeLab)
	}

	var existingTindakan TindakanLab
	if err := s.database.Table("erm.tindakan_lab").
		Where("nomor_order = ? AND kode_tindakan = ?", input.NomorOrder, input.KodeTindakan).
		First(&existingTindakan).Error; err == nil {

		totalQty := existingTindakan.Qty + input.Qty
		updateQuery := `UPDATE erm.tindakan_lab SET qty = ? WHERE id_tindakan_lab = ?`
		if err := s.database.Exec(updateQuery, totalQty, existingTindakan.IdTindakanLab).Error; err != nil {
			return nil, fmt.Errorf("gagal update qty: %v", err)
		}
		if err := s.database.Table("erm.tindakan_lab").
			Where("id_tindakan_lab = ?", existingTindakan.IdTindakanLab).
			First(&existingTindakan).Error; err != nil {
			return nil, fmt.Errorf("gagal mengambil data terupdate: %v", err)
		}
		return &existingTindakan, nil
		return nil, fmt.Errorf("sudah ada tindakan %s untuk nomor order %s", input.NamaTindakan, input.NomorOrder)
	}

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		idTindakanLab := now.Format("20060102150405")

		tindakan := TindakanLab{
			IdTindakanLab:    idTindakanLab,
			NomorOrder:       input.NomorOrder,
			KodeTindakan:     input.KodeTindakan,
			NamaTindakan:     input.NamaTindakan,
			Biaya:            input.Biaya,
			DukunganAnestesi: input.DukunganAnestesi,
			Qty:              input.Qty,
			CaraBayar:        input.CaraBayar,
		}

		err := s.database.Table("erm.tindakan_lab").Create(&tindakan).Error
		if err == nil {
			return &tindakan, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	idTindakanLab := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	tindakan := TindakanLab{
		IdTindakanLab: idTindakanLab,
		NomorOrder:    input.NomorOrder,
		KodeTindakan:  input.KodeTindakan,
		NamaTindakan:  input.NamaTindakan,
		Biaya:         input.Biaya,
		Qty:           input.Qty,
		CaraBayar:     input.CaraBayar,
	}

	if err := s.database.Table("erm.tindakan_lab").Create(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat tindakan lab: %v", err)
	}

	return &tindakan, nil
}

func (s *orderLabService) DeleteTindakanLab(id string) error {
	var tindakanLab TindakanLab

	if err := s.database.Table("erm.tindakan_lab").
		Where("id_tindakan_lab = ?", id).
		First(&tindakanLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("tindakan lab dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan lab: %v", err)
	}

	if err := s.database.Table("erm.tindakan_lab").
		Where("id_tindakan_lab = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus tindakan lab: %v", err)
	}

	return nil
}

func (s *orderLabService) GetListTindakanLab(nomorOrder string, limit, offset, page int) ([]TindakanLabResponse, int64, error) {
	var tindakans []TindakanLab
	var totalRow int64

	query := s.database.Table("erm.tindakan_lab").Model(&TindakanLab{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakans).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data tindakan lab: %v", err)
	}

	// Create response with tindakan_bersama
	var responses []TindakanLabResponse
	for _, tindakan := range tindakans {
		var tindakanBersama []TindakanBersamaLab
		if err := s.database.Table("erm.tindakan_bersama_lab").
			Where("id_tindakan_lab = ?", tindakan.IdTindakanLab).
			Find(&tindakanBersama).Error; err != nil {
			return nil, 0, fmt.Errorf("gagal mengambil data tindakan bersama: %v", err)
		}

		response := TindakanLabResponse{
			IdTindakanLab:    tindakan.IdTindakanLab,
			NomorOrder:       tindakan.NomorOrder,
			KodeTindakan:     tindakan.KodeTindakan,
			NamaTindakan:     tindakan.NamaTindakan,
			Biaya:            tindakan.Biaya,
			DukunganAnestesi: tindakan.DukunganAnestesi,
			Qty:              tindakan.Qty,
			CaraBayar:        tindakan.CaraBayar,
			TindakanBersama:  tindakanBersama,
		}
		responses = append(responses, response)
	}

	return responses, totalRow, nil
}

type PayloadTindakanLab struct {
	OrderLab            OrderLab             `json:"order_lab"`
	ListTindakanLab     []TindakanLab        `json:"list_tindakan_lab"`
	ListOrderLabItems   []OrderLabItems      `json:"list_order_lab_items"`
	ListSampleLabMk     []SampleLabMk        `json:"list_sample_lab_mk"`
	ListTindakanBersama []TindakanBersamaLab `json:"list_tindakan_bersama"`
	ListSubItems        []OrderLabSubItems   `json:"list_sub_items"`
}

func (s *orderLabService) DeleteOrderLab(nomorOrder string) error {
	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("order lab dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari order lab: %v", err)
	}

	tx := s.database.Begin()

	if err := tx.Table("erm.order_lab_items").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order lab items: %v", err)
	}

	if err := tx.Table("erm.tindakan_lab").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus tindakan lab: %v", err)
	}

	if err := tx.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrder).
		Delete(nil).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus order lab: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return nil
}

func (s *orderLabService) CreateSample(input *SampleCreate) (*SampleLabMk, error) {
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.IDSample == 0 {
		return nil, fmt.Errorf("id sample tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama sample tidak boleh kosong")
	}

	// Check for duplicate nomor_order and id_sample combination
	var existingSample SampleLabMk
	if err := s.database.Table("erm.sample_lab_mk").
		Where("nomor_order = ? AND id_sample = ?", input.NomorOrder, input.IDSample).
		First(&existingSample).Error; err == nil {
		return nil, fmt.Errorf("sudah ada sample %s untuk nomor order %s", input.Nama, input.NomorOrder)
	}

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		id := now.Format("20060102150405")

		sample := SampleLabMk{
			ID:                     id,
			NomorOrder:             input.NomorOrder,
			IDSample:               input.IDSample,
			Nama:                   input.Nama,
			Specimen:               input.Specimen,
			WaktuPengambilanSample: input.WaktuPengambilanSample,
		}

		err := s.database.Table("erm.sample_lab_mk").Create(&sample).Error
		if err == nil {
			return &sample, nil
		}

		// Jika duplikat, tunggu sebentar sebelum mencoba lagi
		time.Sleep(time.Second)
	}

	// Jika semua retry gagal, buat dengan tambahan milidetik
	now := time.Now()
	id := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	sample := SampleLabMk{
		ID:                     id,
		NomorOrder:             input.NomorOrder,
		IDSample:               input.IDSample,
		Nama:                   input.Nama,
		Specimen:               input.Specimen,
		WaktuPengambilanSample: input.WaktuPengambilanSample,
	}

	if err := s.database.Table("erm.sample_lab_mk").Create(&sample).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat sample lab mk: %v", err)
	}

	return &sample, nil
}

func (s *orderLabService) DeleteSample(id string) error {
	var sample SampleLabMk
	if err := s.database.Table("erm.sample_lab_mk").
		Where("id = ?", id).
		First(&sample).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("sample lab mk dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari sample lab mk: %v", err)
	}

	if err := s.database.Table("erm.sample_lab_mk").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus sample lab mk: %v", err)
	}

	return nil
}

func (s *orderLabService) GetListSample(nomorOrder string, limit, offset, page int) ([]SampleLabMk, int64, error) {
	var samples []SampleLabMk
	var totalRow int64

	query := s.database.Table("erm.sample_lab_mk").Model(&SampleLabMk{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&samples).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data sample lab mk: %v", err)
	}

	return samples, totalRow, nil
}

func (s *orderLabService) CreateTindakanBersamaLab(input *TindakanBersamaLabCreate) (*TindakanBersamaLab, error) {
	if input.IdTindakanLab == "" {
		return nil, fmt.Errorf("id tindakan lab tidak boleh kosong")
	}
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.KDPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh kosong")
	}
	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}
	if input.TipePetugasMedis == "" {
		return nil, fmt.Errorf("tipe petugas medis tidak boleh kosong")
	}

	// Check for duplicate id_tindakan_lab and kd_petugas_medis combination
	var existingTindakanBersama TindakanBersamaLab
	if err := s.database.Table("erm.tindakan_bersama_lab").
		Where("id_tindakan_lab = ? AND kd_petugas_medis = ?", input.IdTindakanLab, input.KDPetugasMedis).
		First(&existingTindakanBersama).Error; err == nil {
		return nil, fmt.Errorf("sudah ada tindakan bersama %s untuk tindakan lab %s", input.NamaPetugasMedis, input.IdTindakanLab)
	}

	now := time.Now()
	tindakanBersama := TindakanBersamaLab{
		Id:               now.Format("20060102150405"),
		IdTindakanLab:    input.IdTindakanLab,
		NomorOrder:       input.NomorOrder,
		KDPetugasMedis:   input.KDPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if input.IdTindakanLab == "" {
		return nil, fmt.Errorf("id tindakan lab tidak boleh kosong")
	}

	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	if err := s.database.Table("erm.tindakan_bersama_lab").Create(&tindakanBersama).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat tindakan bersama lab: %v", err)
	}

	return &tindakanBersama, nil
}

func (s *orderLabService) DeleteTindakanBersamaLab(id string) error {
	var tindakanBersama TindakanBersamaLab

	if err := s.database.Table("erm.tindakan_bersama_lab").
		Where("id = ?", id).
		First(&tindakanBersama).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("tindakan bersama lab dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan bersama lab: %v", err)
	}

	if err := s.database.Table("erm.tindakan_bersama_lab").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus tindakan bersama lab: %v", err)
	}

	return nil
}

func (s *orderLabService) GetListTindakanBersamaLab(nomorOrder string, limit, offset, page int) ([]TindakanBersamaLab, int64, error) {
	var tindakans []TindakanBersamaLab
	var totalRow int64

	query := s.database.Table("erm.tindakan_bersama_lab").Model(&TindakanBersamaLab{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakans).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data tindakan bersama lab: %v", err)
	}

	return tindakans, totalRow, nil
}

func (s *orderLabService) CreateOrderLabSubItems(input *OrderLabSubItemsCreate) (*OrderLabSubItems, error) {
	if input.IDOrderItems == "" {
		return nil, fmt.Errorf("id order items tidak boleh kosong")
	}

	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}

	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		now := time.Now().Add(time.Duration(i) * time.Second)
		id := now.Format("20060102150405")

		var orderLab OrderLab
		if err := s.database.Table("erm.order_lab").
			Where("nomor_order = ?", input.NomorOrder).
			First(&orderLab).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("order lab dengan nomor %s tidak ditemukan", input.NomorOrder)
			}
			return nil, fmt.Errorf("gagal mencari order lab: %v", err)
		}

		orderLabItem := OrderLabSubItems{
			ID:                         id,
			NomorOrder:                 input.NomorOrder,
			TipeLab:                    orderLab.TipeLab,
			IDOrderItems:               input.IDOrderItems,
			KdInduk:                    input.KdInduk,
			IDItem:                     input.IDItem,
			NamaItem:                   input.NamaItem,
			KategoriItem:               input.KategoriItem,
			Hasil:                      input.Hasil,
			Satuan:                     input.Satuan,
			NilaiRujukan:               input.NilaiRujukan,
			NilaiRujukanMax:            input.NilaiRujukanMax,
			NilaiRujukanMin:            input.NilaiRujukanMin,
			KeteranganKurang:           input.KeteranganKurang,
			KeteranganNormal:           input.KeteranganNormal,
			KeteranganLebih:            input.KeteranganLebih,
			Metode:                     input.Metode,
			IDItemDisesuaikan:          input.IDItemDisesuaikan,
			NamaItemDisesuaikan:        input.NamaItemDisesuaikan,
			KategoriItemDisesuaikan:    input.KategoriItemDisesuaikan,
			PencatatanHasilPemeriksaan: input.PencatatanHasilPemeriksaan,
			HasilFoto:                  input.HasilFoto,
			FotoHasilTindakan:          input.FotoHasilTindakan,
			FotoUrlHasilTindakan:       input.FotoUrlHasilTindakan,
			TanggalHasil:               input.TanggalHasil,
			WaktuHasil:                 input.WaktuHasil,
		}

		err := s.database.Table("erm.order_lab_sub_items").Create(&orderLabItem).Error
		if err == nil {
			return &orderLabItem, nil
		}

		time.Sleep(time.Second)
	}

	now := time.Now()
	id := now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6)

	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("order lab dengan nomor %s tidak ditemukan", input.NomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari order lab: %v", err)
	}

	orderLabItem := OrderLabSubItems{
		ID:                         id,
		NomorOrder:                 input.NomorOrder,
		TipeLab:                    orderLab.TipeLab,
		IDOrderItems:               input.IDOrderItems,
		KdInduk:                    input.KdInduk,
		IDItem:                     input.IDItem,
		NamaItem:                   input.NamaItem,
		KategoriItem:               input.KategoriItem,
		Hasil:                      input.Hasil,
		Satuan:                     input.Satuan,
		NilaiRujukan:               input.NilaiRujukan,
		NilaiRujukanMax:            input.NilaiRujukanMax,
		NilaiRujukanMin:            input.NilaiRujukanMin,
		KeteranganKurang:           input.KeteranganKurang,
		KeteranganNormal:           input.KeteranganNormal,
		KeteranganLebih:            input.KeteranganLebih,
		Metode:                     input.Metode,
		IDItemDisesuaikan:          input.IDItemDisesuaikan,
		NamaItemDisesuaikan:        input.NamaItemDisesuaikan,
		KategoriItemDisesuaikan:    input.KategoriItemDisesuaikan,
		PencatatanHasilPemeriksaan: input.PencatatanHasilPemeriksaan,
		HasilFoto:                  input.HasilFoto,
		FotoHasilTindakan:          input.FotoHasilTindakan,
		FotoUrlHasilTindakan:       input.FotoUrlHasilTindakan,
		TanggalHasil:               input.TanggalHasil,
		WaktuHasil:                 input.WaktuHasil,
	}

	if err := s.database.Table("erm.order_lab_sub_items").Create(&orderLabItem).Error; err != nil {
		return nil, err
	}

	return &orderLabItem, nil
}

func (s *orderLabService) DeleteOrderLabSubItems(id string) error {
	var orderLabSubItems OrderLabSubItems

	if err := s.database.Table("erm.order_lab_sub_items").
		Where("id = ?", id).
		First(&orderLabSubItems).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data dengan id %s: %v", id, err)
	}

	if err := s.database.Table("erm.order_lab_sub_items").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id %s: %v", id, err)
	}

	return nil
}

func (s *orderLabService) GetListOrderLabSubItems(nomorOrder string, limit, offset, page int) ([]OrderLabSubItems, int64, error) {
	var orders []OrderLabSubItems
	var totalRow int64

	query := s.database.Table("erm.order_lab_sub_items").Model(&OrderLabSubItems{})
	query = query.Where("nomor_order = ?", nomorOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data order lab sub items: %v", err)
	}

	return orders, totalRow, nil
}

func (s *orderLabService) BukaStatusOrder(nomorOrder string) error {
	var orderLab OrderLab
	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderLab).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("order lab dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari order lab: %v", err)
	}

	// Update field status_order, kirim_ke_lab, diterima, dan selesai menjadi kosong
	updates := map[string]interface{}{
		"status_order": "",
		"kirim_ke_lab": "",
		"diterima":     "",
		"selesai":      "",
	}

	if err := s.database.Table("erm.order_lab").
		Where("nomor_order = ?", nomorOrder).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("gagal mengupdate status order: %v", err)
	}

	return nil
}
