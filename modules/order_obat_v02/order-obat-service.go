package order_obat_v02

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

var (
	idCounter uint32
	idMutex   sync.Mutex
	lastTime  int64
)

type OrderObatService interface {
	DeleteTindakanLabRacikan(idLabRacikan string) error
	DeleteNonList(idNonList string) error
	DeleteNonRacikan(idNonRacikan string) error
	DeleteRacikan(idRacikan string) error
	CreateOrderObat(input *OrderObatCreate) (*OrderObat, error)
	CreateOrderObatNonRacikan(input *OrderObatNonRacikanCreate) (*OrderObatNonRacikan, error)
	CreateOrderObatNonList(input *OrderObatNonListCreate) (*OrderObatNonList, error)
	CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error)
	CreateTindakanLabRacikan(input *TindakanLabRacikanCreate) (*TindakanLabRacikan, error)
	GetListOrderObat(noReg string, limit, offset, page int, search string, statusOrder string, idBilling string, noRm string, tanggalOrder string) ([]OrderObat, int64, error)
	GetListOrderObatNonRacikan(noOrder string, limit, offset, page int, search string, tanggalCreated string) ([]OrderObatNonRacikan, int64, error)
	GetListOrderObatNonList(noOrder string, limit, offset, page int, search string) ([]OrderObatNonList, int64, error)
	GetListTindakanLabRacikan(idRacikan string, limit, offset, page int, search string, tanggalCreated string) ([]TindakanLabRacikan, int64, error)
	GetListOrderObatRacikan(noOrder string, limit, offset, page int, search string, tanggalCreated string) ([]RacikanWithTindakan, int64, error)
	UpdateRacikan(input *OrderObatRacikanUpdate) (*OrderObatRacikan, error)
	UpdateNonRacikan(input *OrderObatNonRacikanUpdate) (*OrderObatNonRacikan, error)
	UpdateNonList(input *OrderObatNonListUpdate) (*OrderObatNonList, error)
	PublishOrderObat(nomorResep string) error
	PublishOrderObatBilling(nomorResep string) error
	CreateBulkTindakanLabRacikan(inputs []TindakanLabRacikanCreate) ([]TindakanLabRacikan, error)
	GetListDetail(noReg string, limit, offset, page int, search string, statusOrder string, idBilling string, kdInstalasi string, kdPetugasMedis string) (map[string]interface{}, error)
	DeleteOrderObat(nomorResep string) error
	GetListResepRacikanFavorite(kdPetugasMedis string) ([]RacikanWithTindakan, error)
	GetListByKodeBooking(kodeBooking string, limit, offset, page int, search, statusOrder, idBilling string) (map[string]interface{}, error)
	GetOrderObatByNomorResep(nomorResep string) (OrderObat, error)
}

type orderObatService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatService(database *gorm.DB, nc *nats.Conn) OrderObatService {
	return &orderObatService{
		database: database,
		nc:       nc,
	}
}

func generateUniqueID() string {
	idMutex.Lock()
	defer idMutex.Unlock()

	now := time.Now()
	currentNano := now.UnixNano()

	if currentNano == atomic.LoadInt64(&lastTime) {
		counter := atomic.AddUint32(&idCounter, 1)
		// Tambahkan random number untuk keunikan (20 digit total)
		randomNum := rand.Intn(999)
		return fmt.Sprintf("%s%03d%03d", now.Format("20060102150405"), counter%1000, randomNum)
	}

	atomic.StoreUint32(&idCounter, 0)
	atomic.StoreInt64(&lastTime, currentNano)

	nanoSeconds := now.Nanosecond() / 1000000
	// Tambahkan random number untuk keunikan (20 digit total)
	randomNum := rand.Intn(999)
	return fmt.Sprintf("%s%03d%03d", now.Format("20060102150405"), nanoSeconds, randomNum)
}

func (s *orderObatService) UpdateRacikan(input *OrderObatRacikanUpdate) (*OrderObatRacikan, error) {
	var orderracikan OrderObatRacikan

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", input.IDRacikan).
		First(&orderracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id racikan %s tidak ditemukan", input.IDRacikan)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderracikan.NamaRacikan = input.NamaRacikan
	orderracikan.FrekuensiX = input.FrekuensiX
	orderracikan.FrekuensiHari = input.FrekuensiHari
	orderracikan.Catatan = input.Catatan
	orderracikan.TotalHariKonsumsi = input.TotalHariKonsumsi
	orderracikan.KdSatuanKonsumsi = input.KdSatuanKonsumsi
	orderracikan.SatuanKonsumsi = input.SatuanKonsumsi
	orderracikan.KdAturanPakai = input.KdAturanPakai
	orderracikan.AturanPakai = input.AturanPakai
	orderracikan.CaraPenggunaan = input.CaraPenggunaan
	orderracikan.CaraPenggunaanApoteker = input.CaraPenggunaanApoteker
	orderracikan.TotalJumlahObat = input.TotalJumlahObat
	orderracikan.TotalJumlahObatApoteker = input.TotalJumlahObatApoteker
	orderracikan.DibuatOleh = input.DibuatOleh
	orderracikan.CaraPenggunaan = input.CaraPenggunaan
	orderracikan.CaraPenggunaanApoteker = input.CaraPenggunaanApoteker
	orderracikan.TotalJumlahObat = input.TotalJumlahObat
	orderracikan.TotalJumlahObatApoteker = input.TotalJumlahObatApoteker
	orderracikan.StatusOrder = input.StatusOrder
	orderracikan.NamaRacikanApoteker = input.NamaRacikanApoteker
	orderracikan.FrekuensiXApoteker = input.FrekuensiXApoteker
	orderracikan.FrekuensiHariApoteker = input.FrekuensiHariApoteker
	orderracikan.KdAturanPakaiApoteker = input.KdAturanPakaiApoteker
	orderracikan.AturanPakaiApoteker = input.AturanPakaiApoteker
	orderracikan.KdSatuanKonsumsiApoteker = input.KdSatuanKonsumsiApoteker
	orderracikan.SatuanKonsumsiApoteker = input.SatuanKonsumsiApoteker
	orderracikan.TotalHariKonsumsiApoteker = input.TotalHariKonsumsiApoteker
	orderracikan.CatatanApoteker = input.CatatanApoteker

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", input.IDRacikan).
		Updates(&orderracikan).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id racikan %s: %v", input.IDRacikan, err)
	}

	return &orderracikan, nil
}

func (s *orderObatService) UpdateNonRacikan(input *OrderObatNonRacikanUpdate) (*OrderObatNonRacikan, error) {
	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
	}

	var ordernonracikan OrderObatNonRacikan

	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("id_non_racikan = ?", input.IDNonRacikan).
		First(&ordernonracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id non racikan %s tidak ditemukan", input.IDNonRacikan)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	ordernonracikan.KodeObat = input.KodeObat
	ordernonracikan.NamaObat = input.NamaObat
	ordernonracikan.JumlahObat = input.JumlahObat
	ordernonracikan.Qty = input.Qty
	ordernonracikan.FrekuensiX = input.FrekuensiX
	ordernonracikan.FrekuensiHari = input.FrekuensiHari
	ordernonracikan.KdAturanPakai = input.KdAturanPakai
	ordernonracikan.KdSatuanObat = input.KdSatuanObat
	ordernonracikan.SatuanObat = input.SatuanObat
	ordernonracikan.AturanPakai = input.AturanPakai
	ordernonracikan.KodeObatPengganti = input.KodeObatPengganti
	ordernonracikan.NamaObatPengganti = input.NamaObatPengganti
	ordernonracikan.QtyDipenuhi = input.QtyDipenuhi
	ordernonracikan.Catatan = input.Catatan
	ordernonracikan.HargaJual = input.HargaJual
	ordernonracikan.KdSatuanKonsumsi = input.KdSatuanKonsumsi
	ordernonracikan.SatuanKonsumsi = input.SatuanKonsumsi
	ordernonracikan.TotalHariKonsumsi = input.TotalHariKonsumsi
	ordernonracikan.ExpiryDate = input.ExpiryDate
	ordernonracikan.TotalJumlahObat = input.TotalJumlahObat
	ordernonracikan.CaraPenggunaan = input.CaraPenggunaan
	ordernonracikan.TotalJumlahObatApoteker = input.TotalJumlahObatApoteker
	ordernonracikan.CaraPenggunaanApoteker = input.CaraPenggunaanApoteker
	ordernonracikan.KdDokterVerifikator = input.KdDokterVerifikator
	ordernonracikan.NamaDokterVerifikator = input.NamaDokterVerifikator
	ordernonracikan.TanggalVerifikator = input.TanggalVerifikator
	ordernonracikan.StatusVerifikator = input.StatusVerifikator
	ordernonracikan.HargaJualApoteker = input.HargaJualApoteker
	ordernonracikan.JumlahObatApoteker = input.JumlahObatApoteker
	ordernonracikan.FrekuensiXApoteker = input.FrekuensiXApoteker
	ordernonracikan.FrekuensiHariApoteker = input.FrekuensiHariApoteker
	ordernonracikan.KdAturanPakaiApoteker = input.KdAturanPakaiApoteker
	ordernonracikan.AturanPakaiApoteker = input.AturanPakaiApoteker
	ordernonracikan.TotalHariKonsumsiApoteker = input.TotalHariKonsumsiApoteker
	ordernonracikan.KdSatuanKonsumsiApoteker = input.KdSatuanKonsumsiApoteker
	ordernonracikan.SatuanKonsumsiApoteker = input.SatuanKonsumsiApoteker
	ordernonracikan.CatatanApoteker = input.CatatanApoteker
	ordernonracikan.CaraBayar = input.CaraBayar

	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("id_non_racikan = ?", input.IDNonRacikan).
		Updates(&ordernonracikan).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id non racikan %s: %v", input.IDNonRacikan, err)
	}

	return &ordernonracikan, nil
}

func (s *orderObatService) UpdateNonList(input *OrderObatNonListUpdate) (*OrderObatNonList, error) {
	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
	}

	var orderobatnonlist OrderObatNonList

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id_non_list = ?", input.IDNonList).
		First(&orderobatnonlist).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id non list %s tidak ditemukan", input.IDNonList)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	orderobatnonlist.NamaObat = input.NamaObat
	orderobatnonlist.JumlahObat = input.JumlahObat
	orderobatnonlist.Qty = input.Qty
	orderobatnonlist.FrekuensiX = input.FrekuensiX
	orderobatnonlist.FrekuensiHari = input.FrekuensiHari
	orderobatnonlist.KdAturanPakai = input.KdAturanPakai
	orderobatnonlist.KdSatuanObat = input.KdSatuanObat
	orderobatnonlist.SatuanObat = input.SatuanObat
	orderobatnonlist.Catatan = input.Catatan

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id_non_list = ?", input.IDNonList).
		Updates(&orderobatnonlist).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk id non list %s: %v", input.IDNonList, err)
	}

	return &orderobatnonlist, nil
}

func (s *orderObatService) CreateOrderObat(input *OrderObatCreate) (*OrderObat, error) {
	rand.Seed(time.Now().UnixNano())

	maxRetries := 5
	var lastError error

	if input.TujuanOrder == "" {
		return nil, fmt.Errorf("tujuan order tidak boleh kosong")
	}

	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}

	if input.TipePetugasMedis == "" {
		return nil, fmt.Errorf("tipe petugas medis tidak boleh kosong")
	}

	if input.KdPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh 0")
	}

	if strings.ToLower(input.TujuanOrder) == "poli" {
		if input.KdPoliFarmasi == 0 || input.PoliFarmasi == "" {
			return nil, fmt.Errorf("Untuk tujuan poli, KdPoliFarmasi dan PoliFarmasi tidak boleh kosong")
		}
	} else if strings.ToLower(input.TujuanOrder) == "ruangan" {
		if input.KdRuanganFarmasi == 0 || input.RuanganFarmasi == "" {
			return nil, fmt.Errorf("Untuk tujuan ruangan, KdRuanganFarmasi dan RuanganFarmasi tidak boleh kosong")
		}
	}

	if input.TipeOrder == "" {
		return nil, fmt.Errorf("tipe order tidak boleh kosong")
	}

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	for i := 0; i < maxRetries; i++ {
		nomorResep := generateUniqueID()
		now := time.Now()

		var count int64
		if err := s.database.Table("erm.order_obat").Where("nomor_resep = ?", nomorResep).Count(&count).Error; err != nil {
			return nil, fmt.Errorf("gagal memeriksa nomor resep: %v", err)
		}
		if count > 0 {
			lastError = fmt.Errorf("nomor resep %s sudah ada", nomorResep)
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			continue
		}

		orderObat := OrderObat{
			NomorResep:          nomorResep,
			KodeBooking:         input.KodeBooking,
			Diagnosa:            input.Diagnosa,
			IDBilling:           input.IDBilling,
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
			NomorAntrianFarmasi: input.NomorAntrianFarmasi,
			// Daftar:              input.Daftar,
			TipeOrder:           input.TipeOrder,
			KdRuanganFarmasi:    input.KdRuanganFarmasi,
			RuanganFarmasi:      input.RuanganFarmasi,
			KdPoliFarmasi:       input.KdPoliFarmasi,
			PoliFarmasi:         input.PoliFarmasi,
			Iterasi:             input.Iterasi,
			JumlahIterasi:       input.JumlahIterasi,
			Asal:                "ERM",
			NoAntrianApm:        input.NoAntrianApm,
			CreatedAt:           now,
		}

		if input.WaktuOrder == "" {
			orderObat.WaktuOrder = now.Format("15:04")
		} else {
			orderObat.WaktuOrder = input.WaktuOrder
		}

		if input.TanggalResep == "" {
			orderObat.TanggalResep = now.Format("02-01-2006")
		} else {
			// Validasi format tanggal resep harus dd-mm-yyyy
			_, err := time.Parse("02-01-2006", input.TanggalResep)
			if err != nil {
				return nil, fmt.Errorf("format tanggal resep harus dd-mm-yyyy (contoh: 25-12-2024)")
			}
			orderObat.TanggalResep = input.TanggalResep
		}

		if input.Draf == "" {
			orderObat.Draf = now.Format("02-01-2006 15:04:05")
		} else {
			orderObat.Draf = input.Draf
		}

		err := s.database.Table("erm.order_obat").Create(&orderObat).Error
		if err == nil {
			return &orderObat, nil
		}

		lastError = err
		// Wait a small random duration before retrying
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	}

	return nil, fmt.Errorf("gagal membuat order obat setelah %d percobaan: %v", maxRetries, lastError)
}

func (s *orderObatService) CreateBilling(input *OrderObatCreate) (*OrderObat, error) {
	now := time.Now()
	orderObat := OrderObat{
		NomorResep:          now.Format("20060102150405"),
		NoRegistrasi:        input.NoRegistrasi,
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
		WaktuOrder:          now.Format("15:04:05"),
		TanggalResep:        now.Format("02-01-2006"),
		Draf:                now.Format("02-01-2006 15:04:05"),
		TipeOrder:           input.TipeOrder,
		CreatedAt:           time.Now(),
	}

	if err := s.database.Table("erm.order_obat").Create(&orderObat).Error; err != nil {
		return nil, err
	}

	return &orderObat, nil
}

func (s *orderObatService) CreateOrderObatNonRacikan(input *OrderObatNonRacikanCreate) (*OrderObatNonRacikan, error) {
	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
	}

	if input.NomorResep == "" {
		return nil, fmt.Errorf("nomor resep tidak boleh kosong")
	}

	if input.KodeObat == 0 {
		return nil, fmt.Errorf("kode obat tidak boleh kosong")
	}

	if input.NamaObat == "" {
		return nil, fmt.Errorf("nama obat tidak boleh kosong")
	}

	var existingOrder OrderObatNonRacikan
	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("nomor_resep = ? AND kode_obat = ?", input.NomorResep, input.KodeObat).
		First(&existingOrder).Error; err == nil {
		return nil, fmt.Errorf("nama obat %s sudah ada dalam order ini , silahkan update qty jika ingin menambahkan obat", input.NamaObat)
	}

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	rand.Seed(time.Now().UnixNano())

	maxRetries := 5
	var lastError error

	for i := 0; i < maxRetries; i++ {
		idNonRacikan := generateUniqueID()

		orderObat := OrderObatNonRacikan{
			IDNonRacikan:              idNonRacikan,
			NomorResep:                input.NomorResep,
			KodeObat:                  input.KodeObat,
			NamaObat:                  input.NamaObat,
			JumlahObat:                input.JumlahObat,
			Qty:                       input.Qty,
			KodeObatPengganti:         input.KodeObatPengganti,
			NamaObatPengganti:         input.NamaObatPengganti,
			QtyDipenuhi:               input.QtyDipenuhi,
			FrekuensiX:                input.FrekuensiX,
			FrekuensiHari:             input.FrekuensiHari,
			KdAturanPakai:             input.KdAturanPakai,
			AturanPakai:               input.AturanPakai,
			KdSatuanObat:              input.KdSatuanObat,
			SatuanObat:                input.SatuanObat,
			Catatan:                   input.Catatan,
			HargaJual:                 input.HargaJual,
			KdSatuanKonsumsi:          input.KdSatuanKonsumsi,
			SatuanKonsumsi:            input.SatuanKonsumsi,
			TotalHariKonsumsi:         input.TotalHariKonsumsi,
			ExpiryDate:                input.ExpiryDate,
			DibuatOleh:                input.DibuatOleh,
			TotalJumlahObat:           input.TotalJumlahObat,
			CaraPenggunaan:            input.CaraPenggunaan,
			TotalJumlahObatApoteker:   input.TotalJumlahObatApoteker,
			CaraPenggunaanApoteker:    input.CaraPenggunaanApoteker,
			KdDokterVerifikator:       input.KdDokterVerifikator,
			NamaDokterVerifikator:     input.NamaDokterVerifikator,
			TanggalVerifikator:        input.TanggalVerifikator,
			StatusVerifikator:         input.StatusVerifikator,
			HargaJualApoteker:         input.HargaJualApoteker,
			JumlahObatApoteker:        input.JumlahObatApoteker,
			FrekuensiXApoteker:        input.FrekuensiXApoteker,
			FrekuensiHariApoteker:     input.FrekuensiHariApoteker,
			KdAturanPakaiApoteker:     input.KdAturanPakaiApoteker,
			AturanPakaiApoteker:       input.AturanPakaiApoteker,
			TotalHariKonsumsiApoteker: input.TotalHariKonsumsiApoteker,
			KdSatuanObatApoteker:      input.KdSatuanObatApoteker,
			SatuanObatApoteker:        input.SatuanObatApoteker,
			KdSatuanKonsumsiApoteker:  input.KdSatuanKonsumsiApoteker,
			SatuanKonsumsiApoteker:    input.SatuanKonsumsiApoteker,
			CatatanApoteker:           input.CatatanApoteker,
			CaraBayar:                 input.CaraBayar,
			CreatedAt:                 time.Now(),
		}

		err := s.database.Table("erm.order_obat_non_racikan").Create(&orderObat).Error
		if err == nil {
			return &orderObat, nil
		}

		lastError = err
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	}

	return nil, fmt.Errorf("gagal membuat order obat non racikan setelah %d percobaan: %v", maxRetries, lastError)
}

func (s *orderObatService) CreateOrderObatNonList(input *OrderObatNonListCreate) (*OrderObatNonList, error) {
	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
	}

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	rand.Seed(time.Now().UnixNano())

	maxRetries := 5
	var lastError error

	for i := 0; i < maxRetries; i++ {
		idNonList := generateUniqueID()
		now := time.Now()

		orderObat := OrderObatNonList{
			IDNonList:     idNonList,
			NomorResep:    input.NomorResep,
			NamaObat:      input.NamaObat,
			JumlahObat:    input.JumlahObat,
			Qty:           input.Qty,
			FrekuensiX:    input.FrekuensiX,
			FrekuensiHari: input.FrekuensiHari,
			KdAturanPakai: input.KdAturanPakai,
			AturanPakai:   input.AturanPakai,
			KdSatuanObat:  input.KdSatuanObat,
			SatuanObat:    input.SatuanObat,
			Catatan:       input.Catatan,
			CreatedAt:     now,
		}

		err := s.database.Table("erm.order_obat_non_list").Create(&orderObat).Error
		if err == nil {
			return &orderObat, nil
		}

		lastError = err
		// Wait a small random duration before retrying
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	}

	return nil, fmt.Errorf("gagal membuat order obat non list setelah %d percobaan: %v", maxRetries, lastError)
}

func (s *orderObatService) CreateOrderObatRacikan(input *OrderObatRacikanCreate) (*OrderObatRacikan, error) {

	if input.NomorResep == "" {
		return nil, fmt.Errorf("nomor resep tidak boleh kosong")
	}

	if input.NamaRacikan == "" {
		return nil, fmt.Errorf("nama racikan tidak boleh kosong")
	}

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	rand.Seed(time.Now().UnixNano())

	var existingOrder OrderObatRacikan
	if err := s.database.Table("erm.order_obat_racikan").
		Where("nomor_resep = ? AND lower(nama_racikan) = ?", input.NomorResep, strings.ToLower(input.NamaRacikan)).
		First(&existingOrder).Error; err == nil {
		return nil, fmt.Errorf("nama racikan %s sudah ada dalam order ini , silahkan update jika ada perubahan", input.NamaRacikan)
	}

	maxRetries := 5
	var lastError error

	for i := 0; i < maxRetries; i++ {
		idRacikan := generateUniqueID()
		now := time.Now()

		orderObat := OrderObatRacikan{
			IDRacikan:                 idRacikan,
			NomorResep:                input.NomorResep,
			NamaRacikan:               input.NamaRacikan,
			FrekuensiX:                input.FrekuensiX,
			FrekuensiHari:             input.FrekuensiHari,
			Catatan:                   input.Catatan,
			TotalHariKonsumsi:         input.TotalHariKonsumsi,
			KdSatuanKonsumsi:          input.KdSatuanKonsumsi,
			SatuanKonsumsi:            input.SatuanKonsumsi,
			KdAturanPakai:             input.KdAturanPakai,
			AturanPakai:               input.AturanPakai,
			DibuatOleh:                input.DibuatOleh,
			CaraPenggunaan:            input.CaraPenggunaan,
			CaraPenggunaanApoteker:    input.CaraPenggunaanApoteker,
			TotalJumlahObat:           input.TotalJumlahObat,
			TotalJumlahObatApoteker:   input.TotalJumlahObatApoteker,
			StatusOrder:               input.StatusOrder,
			NamaRacikanApoteker:       input.NamaRacikanApoteker,
			FrekuensiXApoteker:        input.FrekuensiXApoteker,
			FrekuensiHariApoteker:     input.FrekuensiHariApoteker,
			KdAturanPakaiApoteker:     input.KdAturanPakaiApoteker,
			AturanPakaiApoteker:       input.AturanPakaiApoteker,
			KdSatuanKonsumsiApoteker:  input.KdSatuanKonsumsiApoteker,
			SatuanKonsumsiApoteker:    input.SatuanKonsumsiApoteker,
			TotalHariKonsumsiApoteker: input.TotalHariKonsumsiApoteker,
			CatatanApoteker:           input.CatatanApoteker,
			CreatedAt:                 now,
		}

		err := s.database.Table("erm.order_obat_racikan").Create(&orderObat).Error
		if err == nil {
			return &orderObat, nil
		}

		lastError = err
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	}

	return nil, fmt.Errorf("gagal membuat order obat racikan setelah %d percobaan: %v", maxRetries, lastError)
}

func (s *orderObatService) CreateTindakanLabRacikan(input *TindakanLabRacikanCreate) (*TindakanLabRacikan, error) {
	if input.NomorResep == "" {
		return nil, fmt.Errorf("nomor resep tidak boleh kosong")
	}

	if input.KodeObat == 0 {
		return nil, fmt.Errorf("kode obat tidak boleh kosong")
	}

	if input.NamaObat == "" {
		return nil, fmt.Errorf("nama obat tidak boleh kosong")
	}

	if input.Qty <= 0 {
		return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
	}

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	rand.Seed(time.Now().UnixNano())

	maxRetries := 5
	var lastError error

	var existingOrder TindakanLabRacikan
	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("nomor_resep = ? AND kode_obat = ?", input.NomorResep, input.KodeObat).
		First(&existingOrder).Error; err == nil {
		return nil, fmt.Errorf("Obat %s sudah ada dalam daftar. Jika ada kesalahan input, silakan hapus dulu obat tersebut sebelum menambahkan ulang", input.NamaObat)
	}

	for i := 0; i < maxRetries; i++ {
		idLabRacikan := generateUniqueID()
		now := time.Now()

		orderObat := TindakanLabRacikan{
			IDLabRacikan:            idLabRacikan,
			IDRacikan:               input.IDRacikan,
			NomorResep:              input.NomorResep,
			KodeObat:                input.KodeObat,
			NamaObat:                input.NamaObat,
			Qty:                     input.Qty,
			QtyDipenuhi:             input.QtyDipenuhi,
			KodeObatPengganti:       input.KodeObatPengganti,
			NamaObatPengganti:       input.NamaObatPengganti,
			ExpiryDate:              input.ExpiryDate,
			KdSatuanObat:            input.KdSatuanObat,
			SatuanObat:              input.SatuanObat,
			HargaJual:               input.HargaJual,
			DosisObat:               input.DosisObat,
			DibuatOleh:              input.DibuatOleh,
			TotalJumlahObat:         input.TotalJumlahObat,
			CaraPenggunaan:          input.CaraPenggunaan,
			TotalJumlahObatApoteker: input.TotalJumlahObatApoteker,
			CaraPenggunaanApoteker:  input.CaraPenggunaanApoteker,
			KdDokterVerifikator:     input.KdDokterVerifikator,
			NamaDokterVerifikator:   input.NamaDokterVerifikator,
			TanggalVerifikator:      input.TanggalVerifikator,
			StatusVerifikator:       input.StatusVerifikator,
			HargaJualApoteker:       input.HargaJualApoteker,
			KdSatuanObatApoteker:    input.KdSatuanObatApoteker,
			SatuanObatApoteker:      input.SatuanObatApoteker,
			CatatanApoteker:         input.CatatanApoteker,
			CaraBayar:               input.CaraBayar,

			CreatedAt: now,
		}

		err := s.database.Table("erm.tindakan_lab_racikan").Create(&orderObat).Error
		if err == nil {
			return &orderObat, nil
		}

		lastError = err
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	}

	return nil, fmt.Errorf("gagal membuat tindakan lab racikan setelah %d percobaan: %v", maxRetries, lastError)
}

func (s *orderObatService) CreateBulkTindakanLabRacikan(inputs []TindakanLabRacikanCreate) ([]TindakanLabRacikan, error) {
	var results []TindakanLabRacikan

	// Tambahkan sleep di awal fungsi
	time.Sleep(1 * time.Second)

	tx := s.database.Begin()

	for _, input := range inputs {
		if input.Qty <= 0 {
			tx.Rollback()
			return nil, fmt.Errorf("qty tidak boleh 0 atau kurang dari 0")
		}

		now := time.Now()
		tindakan := TindakanLabRacikan{
			IDLabRacikan:          now.Format("20060102150405"),
			IDRacikan:             input.IDRacikan,
			NomorResep:            input.NomorResep,
			KodeObat:              input.KodeObat,
			NamaObat:              input.NamaObat,
			Qty:                   input.Qty,
			KodeObatPengganti:     input.KodeObatPengganti,
			NamaObatPengganti:     input.NamaObatPengganti,
			QtyDipenuhi:           input.QtyDipenuhi,
			KdSatuanObat:          input.KdSatuanObat,
			SatuanObat:            input.SatuanObat,
			HargaJual:             input.HargaJual,
			DosisObat:             input.DosisObat,
			DibuatOleh:            input.DibuatOleh,
			KdDokterVerifikator:   input.KdDokterVerifikator,
			NamaDokterVerifikator: input.NamaDokterVerifikator,
			TanggalVerifikator:    input.TanggalVerifikator,
			StatusVerifikator:     input.StatusVerifikator,
			HargaJualApoteker:     input.HargaJualApoteker,
			KdSatuanObatApoteker:  input.KdSatuanObatApoteker,
			SatuanObatApoteker:    input.SatuanObatApoteker,
			CatatanApoteker:       input.CatatanApoteker,
			CreatedAt:             now,
		}

		if err := tx.Table("erm.tindakan_lab_racikan").Create(&tindakan).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal menyimpan tindakan: %v", err)
		}

		results = append(results, tindakan)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("gagal commit transaction: %v", err)
	}

	return results, nil
}

func (s *orderObatService) GetListOrderObat(noReg string, limit, offset, page int, search string, statusOrder string, idBilling string, noRm string, tanggalOrder string) ([]OrderObat, int64, error) {
	var orders []OrderObat
	var totalRow int64

	query := s.database.Table("erm.order_obat").Model(&OrderObat{})

	if noRm != "" {
		query = query.Where("no_rm = ? AND no_registrasi != ? AND status_order = ?", noRm, noReg, "selesai")
	} else {
		query = query.Where("no_registrasi = ?", noReg)
	}

	// Kondisi khusus untuk status "farmasi" - hanya tampilkan order dengan status "diterima", "selesai", atau "disesuaikan"
	if statusOrder == "farmasi" {
		query = query.Where("status_order IN (?)", []string{"diterima", "selesai", "disesuaikan"})
	} else if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if idBilling != "" {
		query = query.Where("id_billing = ?", idBilling)
	}

	if search != "" {
		query = query.Where("nomor_resep ILIKE ?", "%"+search+"%")
	}

	if tanggalOrder != "" {
		query = query.Where("tanggal_order = ?", tanggalOrder)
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

func (s *orderObatService) GetListOrderObatNonRacikan(noOrder string, limit, offset, page int, search string, tanggalCreated string) ([]OrderObatNonRacikan, int64, error) {
	var tindakan_nonracikan []OrderObatNonRacikan
	var totalRow int64

	query := s.database.Table("erm.order_obat_non_racikan").Model(&OrderObatNonRacikan{})
	query = query.Where("nomor_resep = ?", noOrder)

	if tanggalCreated != "" {
		query = query.Where("DATE(created_at) = ?", tanggalCreated)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakan_nonracikan).Error; err != nil {
		return nil, 0, err
	}

	return tindakan_nonracikan, totalRow, nil
}

func (s *orderObatService) GetListOrderObatNonList(noOrder string, limit, offset, page int, search string) ([]OrderObatNonList, int64, error) {
	var tindakan_nonlist []OrderObatNonList
	var totalRow int64

	query := s.database.Table("erm.order_obat_non_list").Model(&OrderObatNonList{})
	query = query.Where("nomor_resep = ?", noOrder)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&tindakan_nonlist).Error; err != nil {
		return nil, 0, err
	}

	return tindakan_nonlist, totalRow, nil
}

func (s *orderObatService) GetListOrderObatRacikan(noOrder string, limit, offset, page int, search string, tanggalCreated string) ([]RacikanWithTindakan, int64, error) {
	var racikans []OrderObatRacikan
	var total int64
	var result []RacikanWithTindakan

	query := s.database.Model(&OrderObatRacikan{}).Where("nomor_resep = ?", noOrder)

	if search != "" {
		query = query.Where("nama_racikan ILIKE ?", "%"+search+"%")
	}

	if tanggalCreated != "" {
		query = query.Where("DATE(created_at) = ?", tanggalCreated)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Find(&racikans).Error
	if err != nil {
		return nil, 0, err
	}

	// Get tindakan lab for each racikan
	for _, racikan := range racikans {
		var tindakanLabs []TindakanLabRacikan
		err := s.database.Where("id_racikan = ?", racikan.IDRacikan).Find(&tindakanLabs).Error
		if err != nil {
			return nil, 0, err
		}

		result = append(result, RacikanWithTindakan{
			OrderObatRacikan: racikan,
			TindakanLab:      tindakanLabs,
		})
	}

	return result, total, nil
}

func (s *orderObatService) GetListTindakanLabRacikan(idRacikan string, limit, offset, page int, search string, tanggalCreated string) ([]TindakanLabRacikan, int64, error) {
	var lab_racikan []TindakanLabRacikan
	var totalRow int64

	query := s.database.Table("erm.tindakan_lab_racikan").Model(&TindakanLabRacikan{})
	query = query.Where("id_racikan = ?", idRacikan)

	if tanggalCreated != "" {
		query = query.Where("DATE(created_at) = ?", tanggalCreated)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&lab_racikan).Error; err != nil {
		return nil, 0, err
	}

	return lab_racikan, totalRow, nil
}

func (s *orderObatService) PublishOrderObat(nomorResep string) error {
	var orderObat OrderObat
	var listOrderObatRacikan []OrderObatRacikan
	var listOrderObatNonRacikan []OrderObatNonRacikan
	var listTindakanLabRacikan []TindakanLabRacikan

	if err := s.database.Table("erm.order_obat").
		Where("nomor_resep = ?", nomorResep).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor resep tidak ditemukan: %s", nomorResep)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	if err := s.database.Table("erm.order_obat_racikan").
		Where("nomor_resep = ?", nomorResep).
		Find(&listOrderObatRacikan).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data racikan: %v", err)
	}

	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("nomor_resep = ?", nomorResep).
		Find(&listOrderObatNonRacikan).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data non racikan: %v", err)
	}

	for _, racikan := range listOrderObatRacikan {
		var tindakanLab []TindakanLabRacikan
		if err := s.database.Table("erm.tindakan_lab_racikan").
			Where("id_racikan = ?", racikan.IDRacikan).
			Find(&tindakanLab).Error; err != nil {
			return fmt.Errorf("gagal mendapatkan data tindakan lab racikan: %v", err)
		}
		listTindakanLabRacikan = append(listTindakanLabRacikan, tindakanLab...)
	}

	// Check if there's at least one item among the three types
	if len(listOrderObatRacikan) == 0 && len(listOrderObatNonRacikan) == 0 && len(listTindakanLabRacikan) == 0 {
		return fmt.Errorf("tidak dapat mengirim order obat ke farmasi karena tidak ada item (racikan, non-racikan, atau tindakan lab racikan)")
	}

	now := time.Now()
	formattedTime := now.Format("02-01-2006 15:04:05")

	queryU := `UPDATE erm.order_obat
		SET kirim_ke_farmasi = ?,
			status_order = ?
		WHERE nomor_resep = ?`

	if err := s.database.Exec(queryU,
		formattedTime,
		"Terkirim ke farmasi",
		nomorResep).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	if err := s.database.Table("erm.order_obat").
		Where("nomor_resep = ?", nomorResep).
		First(&orderObat).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data order yang diupdate: %v", err)
	}

	payload := PayloadOrderObat{
		OrderObat:               orderObat,
		OrderObatRacikanList:    listOrderObatRacikan,
		OrderObatNonRacikanList: listOrderObatNonRacikan,
		TindakanLabRacikanList:  listTindakanLabRacikan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	fmt.Println("Data JSON yang akan dikirim:", string(dataJson))

	if _, err := s.nc.Request("terima.order.farmasi", dataJson, 5*time.Second); err != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err)
	}

	return nil
}

func (s *orderObatService) PublishOrderObatBilling(nomorResep string) error {
	now := time.Now()
	var orderObat OrderObat
	var listOrderObatRacikan []OrderObatRacikan
	var listOrderObatNonRacikan []OrderObatNonRacikan
	var listTindakanLabRacikan []TindakanLabRacikan

	if err := s.database.Table("erm.order_obat").Where("nomor_resep = ?", nomorResep).First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor resep tidak ditemukan: %s", nomorResep)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	query := s.database.Table("erm.order_obat_racikan").Model(&OrderObatRacikan{})
	if err2 := query.Where("nomor_resep = ?", nomorResep).Find(&listOrderObatRacikan).Error; err2 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err2)
	}

	query2 := s.database.Table("erm.order_obat_non_racikan").Model(&OrderObatNonRacikan{})
	if err3 := query2.Where("nomor_resep = ?", nomorResep).Find(&listOrderObatNonRacikan).Error; err3 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err3)
	}

	query4 := s.database.Table("erm.tindakan_lab_racikan").Model(&TindakanLabRacikan{})
	if err5 := query4.Where("nomor_resep = ?", nomorResep).Find(&listTindakanLabRacikan).Error; err5 != nil {
		return fmt.Errorf("gagal mencari data di database: %v", err5)
	}

	payload := PayloadOrderObat{
		OrderObat: OrderObat{
			NomorResep:          orderObat.NomorResep,
			Diagnosa:            orderObat.Diagnosa,
			NoRegistrasi:        orderObat.NoRegistrasi,
			KodeBooking:         orderObat.KodeBooking,
			NoRm:                orderObat.NoRm,
			NamaPasien:          orderObat.NamaPasien,
			CaraBayar:           orderObat.CaraBayar,
			KdInstalasi:         orderObat.KdInstalasi,
			NamaInstalasi:       orderObat.NamaInstalasi,
			KdUnitPelayanan:     orderObat.KdUnitPelayanan,
			NamaUnitPelayanan:   orderObat.NamaUnitPelayanan,
			TipePetugasMedis:    orderObat.TipePetugasMedis,
			KdPetugasMedis:      orderObat.KdPetugasMedis,
			NamaPetugasMedis:    orderObat.NamaPetugasMedis,
			TanggalResep:        orderObat.TanggalResep,
			TujuanOrder:         orderObat.TujuanOrder,
			WaktuOrder:          orderObat.WaktuOrder,
			KDGedung:            orderObat.KDGedung,
			Gedung:              orderObat.Gedung,
			KDRuangan:           orderObat.KDRuangan,
			Ruangan:             orderObat.Ruangan,
			KDKategoriKamar:     orderObat.KDKategoriKamar,
			KategoriKamar:       orderObat.KategoriKamar,
			KDKamar:             orderObat.KDKamar,
			Kamar:               orderObat.Kamar,
			KDBed:               orderObat.KDBed,
			Bed:                 orderObat.Bed,
			KdPetugasApoteker:   orderObat.KdPetugasApoteker,
			NamaPetugasApoteker: orderObat.NamaPetugasApoteker,
			TanggalPelaksanaan:  orderObat.TanggalPelaksanaan,
			WaktuPelaksanaan:    orderObat.WaktuPelaksanaan,
			TanggalPengambilan:  orderObat.TanggalPengambilan,
			WaktuPengambilan:    orderObat.WaktuPengambilan,
			// Daftar:              orderObat.Daftar,
			TipeOrder:           orderObat.TipeOrder,
			KdRuanganFarmasi:    orderObat.KdRuanganFarmasi,
			RuanganFarmasi:      orderObat.RuanganFarmasi,
			KdPoliFarmasi:       orderObat.KdPoliFarmasi,
			PoliFarmasi:         orderObat.PoliFarmasi,
			Iterasi:             orderObat.Iterasi,
			JumlahIterasi:       orderObat.JumlahIterasi,
			NoAntrianApm:        orderObat.NoAntrianApm,
			Asal:                "ERM",
			Selesai:             now.Format("15:04:05"),
			Diterima:            now.Format("15:04:05"),
		},
		OrderObatRacikanList:    listOrderObatRacikan,
		OrderObatNonRacikanList: listOrderObatNonRacikan,
		TindakanLabRacikanList:  listTindakanLabRacikan,
	}

	dataJson, err_mars := json.Marshal(payload)
	if err_mars != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err_mars)
	}

	if len(listOrderObatRacikan) == 0 && len(listOrderObatNonRacikan) == 0 && len(listTindakanLabRacikan) == 0 {
		return fmt.Errorf("tidak dapat mengirim order obat ke farmasi karena tidak ada item (racikan, non-racikan, atau tindakan lab racikan)")
	}

	fmt.Println("Data JSON yang akan dikirim:", string(dataJson))

	if _, err_req := s.nc.Request("terima.order.billing.farmasi", dataJson, 500*time.Millisecond); err_req != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err_req)
	}

	queryU := `UPDATE erm.order_obat
          SET kirim_ke_farmasi = ?,
              status_order = 'selesai',
              selesai = ?,
              diterima = ?
          WHERE nomor_resep = ?`

	formattedTime := time.Now().Format("02-01-2006 15:04:05")
	if err := s.database.Exec(queryU,
		formattedTime,
		now.Format("15:04:05"),
		now.Format("15:04:05"),
		nomorResep).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeFarmasi order obat: %v", err)
	}

	// update status order obat

	return nil
}

func (s *orderObatService) DeleteNonRacikan(idNonRacikan string) error {
	var orderobatnonracikan OrderObatNonRacikan

	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("id_non_racikan = ?", idNonRacikan).
		First(&orderobatnonracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id non racikan %s tidak ditemukan", idNonRacikan)
		}
		return fmt.Errorf("gagal mencari data dengan id non racikan %s: %v", idNonRacikan, err)
	}
	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("id_non_racikan = ?", idNonRacikan).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id non racikan  %s: %v", idNonRacikan, err)
	}

	return nil
}

func (s *orderObatService) DeleteNonList(idNonList string) error {
	var orderobatnonlist OrderObatNonList

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id_non_list = ?", idNonList).
		First(&orderobatnonlist).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id non list %s tidak ditemukan", idNonList)
		}
		return fmt.Errorf("gagal mencari data dengan id non list %s: %v", idNonList, err)
	}

	if err := s.database.Table("erm.order_obat_non_list").
		Where("id_non_list = ?", idNonList).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id non list  %s: %v", idNonList, err)
	}

	return nil
}

func (s *orderObatService) DeleteRacikan(idRacikan string) error {
	var existsCheck int64
	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", idRacikan).
		Count(&existsCheck).Error; err != nil {
		return fmt.Errorf("gagal memeriksa data dengan id racikan %s: %v", idRacikan, err)
	}

	if existsCheck == 0 {
		return fmt.Errorf("data dengan id racikan %s tidak ditemukan", idRacikan)
	}

	result := s.database.Table("erm.tindakan_lab_racikan").
		Where("id_racikan = ?", idRacikan).
		Delete(nil)
	if result.Error != nil {
		return fmt.Errorf("gagal menghapus data tindakan lab dengan id racikan %s: %v", idRacikan, result.Error)
	}
	log.Printf("Berhasil menghapus %d data tindakan lab untuk id racikan %s", result.RowsAffected, idRacikan)

	if err := s.database.Table("erm.order_obat_racikan").
		Where("id_racikan = ?", idRacikan).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan id racikan %s: %v", idRacikan, err)
	}

	log.Printf("Data dengan id racikan %s berhasil dihapus", idRacikan)
	return nil
}

func (s *orderObatService) DeleteTindakanLabRacikan(idLabRacikan string) error {
	var tindakanlabracikan TindakanLabRacikan

	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("id_lab_racikan = ?", idLabRacikan).
		First(&tindakanlabracikan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan id tindakan %s tidak ditemukan", idLabRacikan)
		}
		return fmt.Errorf("gagal mencari data dengan id tindakan %s: %v", idLabRacikan, err)
	}

	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("id_lab_racikan = ?", idLabRacikan).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan tindakan %s: %v", idLabRacikan, err)
	}

	return nil
}

func (s *orderObatService) GetListDetail(noReg string, limit, offset, page int, search string, statusOrder string, idBilling string, kdInstalasi string, kdPetugasMedis string) (map[string]interface{}, error) {
	var orders []OrderObat
	var totalRow int64

	query := s.database.Table("erm.order_obat").Model(&OrderObat{}).Where("status_order != ?", "dibatalkan")

	log.Printf("GetListDetail params - noReg: %s, search: %s, statusOrder: %s", noReg, search, statusOrder)

	// Kondisi khusus untuk status "farmasi" - hanya tampilkan order dengan status "diterima", "selesai", atau "disesuaikan"
	if statusOrder == "farmasi" {
		query = query.Where("status_order IN (?)", []string{"diterima", "selesai", "disesuaikan"})
	} else if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if noReg != "" {
		query = query.Where("no_registrasi = ?", noReg)
	}

	if kdPetugasMedis != "" {
		query = query.Where("kd_petugas_medis = ?", kdPetugasMedis)
	}

	if search != "" {
		query = query.Where("nomor_resep LIKE ?", "%"+search+"%")
	}

	if kdPetugasMedis != "" {
		query = query.Where("kd_petugas_medis = ?", kdPetugasMedis)
	}

	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	if idBilling != "" {
		query = query.Where("id_billing = ?", idBilling)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, fmt.Errorf("failed to count orders: %v", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("failed to get orders: %v", err)
	}

	log.Printf("Found %d orders", len(orders))

	var allDetails []map[string]interface{}

	for _, order := range orders {
		nomorResep := order.NomorResep
		log.Printf("Processing nomor resep: %s", nomorResep)

		nonRacikan, _, err := s.GetListOrderObatNonRacikan(nomorResep, 100, 0, 0, "", "")
		if err != nil {
			return nil, fmt.Errorf("failed to get non-racikan orders: %v", err)
		}

		racikan, _, err := s.GetListOrderObatRacikan(nomorResep, 100, 0, 0, "", "")
		if err != nil {
			return nil, fmt.Errorf("failed to get racikan orders: %v", err)
		}

		nonList, _, err := s.GetListOrderObatNonList(nomorResep, 100, 0, 0, "")
		if err != nil {
			return nil, fmt.Errorf("failed to get non-list orders: %v", err)
		}

		var allLabRacikan []TindakanLabRacikan
		for _, r := range racikan {
			labRacikan, _, err := s.GetListTindakanLabRacikan(r.IDRacikan, 100, 0, 0, "", "")
			if err != nil {
				return nil, fmt.Errorf("failed to get lab racikan: %v", err)
			}
			allLabRacikan = append(allLabRacikan, labRacikan...)
		}

		orderDetail := map[string]interface{}{
			"order_obat":                order,
			"list_obat_non_racikan":     nonRacikan,
			"list_obat_racikan":         racikan,
			"list_obat_non_list":        nonList,
			"list_tindakan_lab_racikan": allLabRacikan,
		}

		allDetails = append(allDetails, orderDetail)
	}

	result := map[string]interface{}{
		"total_row": totalRow,
		"data":      allDetails,
	}

	log.Printf("Returning %d total details", len(allDetails))

	return result, nil
}

func (s *orderObatService) DeleteOrderObat(nomorResep string) error {
	var orderObat OrderObat

	if err := s.database.Table("erm.order_obat").
		Where("nomor_resep = ?", nomorResep).
		First(&orderObat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan nomor resep %s tidak ditemukan", nomorResep)
		}
		return fmt.Errorf("gagal mencari data dengan nomor resep %s: %v", nomorResep, err)
	}

	if err := s.database.Table("erm.order_obat").
		Where("nomor_resep = ?", nomorResep).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor resep %s: %v", nomorResep, err)
	}

	if err := s.database.Table("erm.order_obat_racikan").
		Where("nomor_resep = ?", nomorResep).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor resep %s: %v", nomorResep, err)
	}

	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("nomor_resep = ?", nomorResep).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor resep %s: %v", nomorResep, err)
	}

	if err := s.database.Table("erm.tindakan_lab_racikan").
		Where("nomor_resep = ?", nomorResep).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan nomor resep %s: %v", nomorResep, err)
	}

	return nil
}

type RacikanWithTindakan struct {
	OrderObatRacikan
	TindakanLab []TindakanLabRacikan `json:"tindakan_lab_racikan"`
}

func (s *orderObatService) GetListResepRacikanFavorite(kdPetugasMedis string) ([]RacikanWithTindakan, error) {
	var racikanList []OrderObatRacikan
	var result []RacikanWithTindakan

	log.Printf("Mencari resep racikan favorit untuk petugas medis: %s", kdPetugasMedis)

	// Query untuk mendapatkan racikan terbaru untuk setiap nama racikan yang unik
	query := s.database.Table("erm.order_obat_racikan as r")
	query = query.Select(`DISTINCT ON (r.nama_racikan) r.*`)
	query = query.Joins("JOIN erm.order_obat o ON o.nomor_resep = r.nomor_resep")
	query = query.Where("o.kd_petugas_medis = ?", kdPetugasMedis)
	query = query.Order("r.nama_racikan, r.created_at DESC")

	if err := query.Find(&racikanList).Error; err != nil {
		log.Printf("Terjadi kesalahan saat mengambil data racikan: %v", err)
		return nil, fmt.Errorf("gagal mendapatkan data resep racikan: %v", err)
	}

	log.Printf("Ditemukan %d resep racikan favorit", len(racikanList))

	for _, racikan := range racikanList {
		var tindakanList []TindakanLabRacikan

		// Mengambil data tindakan lab yang terkait
		if err := s.database.Table("erm.tindakan_lab_racikan").
			Where("id_racikan = ?", racikan.IDRacikan).
			Find(&tindakanList).Error; err != nil {
			log.Printf("Terjadi kesalahan saat mengambil tindakan lab untuk racikan %s: %v",
				racikan.IDRacikan, err)
			continue // Lanjutkan ke racikan berikutnya jika terjadi error
		}

		racikanWithTindakan := RacikanWithTindakan{
			OrderObatRacikan: racikan,
			TindakanLab:      tindakanList,
		}

		result = append(result, racikanWithTindakan)
	}

	return result, nil
}

func (s *orderObatService) GetListByKodeBooking(kodeBooking string, limit, offset, page int, search, statusOrder, idBilling string) (map[string]interface{}, error) {
	var order OrderObat

	if err := s.database.Table("erm.order_obat").
		Where("kode_booking = ?", kodeBooking).
		First(&order).Error; err != nil {
		return nil, fmt.Errorf("failed to get order: %v", err)
	}

	// Check if non-racikan exists
	var nonRacikanCount int64
	if err := s.database.Table("erm.order_obat_non_racikan").
		Where("nomor_resep = ?", order.NomorResep).
		Count(&nonRacikanCount).Error; err != nil {
		return nil, fmt.Errorf("failed to check non-racikan: %v", err)
	}

	// Check if racikan exists
	var racikanCount int64
	if err := s.database.Table("erm.order_obat_racikan").
		Where("nomor_resep = ?", order.NomorResep).
		Count(&racikanCount).Error; err != nil {
		return nil, fmt.Errorf("failed to check racikan: %v", err)
	}

	result := map[string]interface{}{
		"kode_booking":          order.KodeBooking,
		"tanggal_resep":         order.TanggalResep,
		"waktu_order":           order.WaktuOrder,
		"nomor_resep":           order.NomorResep,
		"no_registrasi":         order.NoRegistrasi,
		"nomor_antrian_farmasi": order.NomorAntrianFarmasi,
		"racikan":               racikanCount > 0,
		"non_racikan":           nonRacikanCount > 0,
	}

	return result, nil
}

func (s *orderObatService) GetOrderObatByNomorResep(nomorResep string) (OrderObat, error) {
	var orderObat OrderObat
	if err := s.database.Table("erm.order_obat").
		Where("nomor_resep = ?", nomorResep).
		First(&orderObat).Error; err != nil {
		return OrderObat{}, fmt.Errorf("gagal mendapatkan data order: %v", err)
	}
	return orderObat, nil
}
