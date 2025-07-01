package pasien_cathlab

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

type PasienCathlabService interface {
	PublishOrder(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
	GetList(limit, offset, page int, search, noRegistrasi, statusOrder string,
		kdDokterOperator, kdDokterPengirim, kdUnitLayananDokterOperator, kdUnitLayanan,
		kdDokterAnestesi, kdRuangan, kdPerawatInstrumen, kdPerawatAsisten, kdPenataAnestesi int64, penataAnestesi string, kdInstalasi int64) ([]PasienCathlab, int64, error)
	GetListOrderCathlab(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]PasienCathlab, int64, error)
	UpdateDokterOperator(nomorOrder string, input *UpdateDokterOperator) (*PasienCathlab, error)
	UpdateCathlab(nomorOrder string, input *UpdateCathlab) (*PasienCathlab, error)
	UpdateAnestesi(nomorOrder string, input *UpdateDokterAnestesi) (*PasienCathlab, error)
	GetByNoRegistrasi(noReg string) ([]CathlabResponse, error)
	UpdateSelesai(nomorOrder string) (*PasienCathlab, error)
	GetRange(tglOperasiAwal, tglOperasiAkhir string) ([]PasienCathlab, error)
	GetOperasiByTahunBulan(tahun string, bulan string) ([]DateCount, error)
	GetOperasiByTanggal(tanggal string) ([]PasienCathlabByTanggal, error)
	GetByNomorOrder(nomorOrder string) (*PasienCathlab, error)
}

type pasienCathlabService struct {
	database *gorm.DB
	nc       *nats.Conn
	logger   *log.Logger
}

func NewPasienCathlabService(db *gorm.DB, nc *nats.Conn) PasienCathlabService {
	return &pasienCathlabService{
		database: db,
		nc:       nc,
		logger:   log.New(os.Stdout, "PASIEN-CATHLAB-SERVICE: ", log.LstdFlags),
	}
}

func (s *pasienCathlabService) GetListOrderCathlab(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]PasienCathlab, int64, error) {
	s.logger.Printf("Memulai pencarian daftar order cathlab...")
	s.logger.Printf("Parameter pencarian: NoReg=%s, Limit=%d, Page=%d, Status=%s, KdDokterPengirim=%d, Search=%s",
		noReg, limit, page, statusOrder, kdDokterPengirim, search)

	var orders []PasienCathlab
	var totalRow int64

	query := s.database.Table("erm.pasien_cathlab").Model(&PasienCathlab{})

	if noRm != "" {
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

	if err := query.Order("created_at ASC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		s.logger.Printf("Gagal mengambil data order cathlab: %v", err)
		return nil, 0, err
	}

	s.logger.Printf("Berhasil mengambil data: %d records dari total %d data", len(orders), totalRow)
	if len(orders) == 0 {
		s.logger.Print("Tidak ada data yang ditemukan untuk kriteria tersebut")
	}

	return orders, totalRow, nil
}

func (s *pasienCathlabService) PublishOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses publish order cathlab dengan Nomor Order: %s", nomorOrder)
	var orderCathlab PasienCathlab

	if err := s.database.Table("erm.order_cathlab").Where("nomor_order = ?", nomorOrder).First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal mencari data order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := PasienCathlab{
		NomorOrder:                    orderCathlab.NomorOrder,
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
		StatusOrder:                   "diajukan",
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

	queryU := `UPDATE erm.pasien_cathlab 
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

func (s *pasienCathlabService) DeleteOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses penghapusan order cathlab dengan Nomor Order: %s", nomorOrder)

	if err := s.database.Table("erm.pasien_cathlab").Where("nomor_order = ?", nomorOrder).Delete(&PasienCathlab{}).Error; err != nil {
		s.logger.Printf("Gagal menghapus data order cathlab: %v", err)
		return fmt.Errorf("gagal menghapus data order cathlab: %v", err)
	}

	s.logger.Printf("Berhasil menghapus data order cathlab dengan Nomor Order: %s", nomorOrder)
	return nil
}

func (s *pasienCathlabService) GetList(limit, offset, page int, search, noRegistrasi, statusOrder string,
	kdDokterOperator, kdDokterPengirim, kdUnitLayananDokterOperator, kdUnitLayanan,
	kdDokterAnestesi, kdRuangan, kdPerawatInstrumen, kdPerawatAsisten, kdPenataAnestesi int64, penataAnestesi string, kdInstalasi int64) ([]PasienCathlab, int64, error) {
	s.logger.Printf("Memulai pencarian daftar pasien cathlab...")
	s.logger.Printf("Parameter pencarian: Limit=%d, Page=%d, Search=%s, NoReg=%s, Status=%s, KdDokterOperator=%d, KdDokterPengirim=%d, KdUnitLayananDokterOperator=%d, KdUnitLayanan=%d, KdDokterAnestesi=%d, KdRuangan=%d, KdPerawatInstrumen=%d, KdPerawatAsisten=%d, KdPenataAnestesi=%d, PenataAnestesi=%s, KdInstalasi=%d",
		limit, page, search, noRegistrasi, statusOrder, kdDokterOperator, kdDokterPengirim, kdUnitLayananDokterOperator, kdUnitLayanan, kdDokterAnestesi, kdRuangan, kdPerawatInstrumen, kdPerawatAsisten, kdPenataAnestesi, penataAnestesi, kdInstalasi)

	var orders []PasienCathlab
	var totalRow int64

	query := s.database.Table("erm.pasien_cathlab").Model(&PasienCathlab{})

	if search != "" {
		query = query.Where(
			"nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%",
		)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if kdDokterOperator > 0 {
		query = query.Where("kd_dokter_operator = ?", kdDokterOperator)
	}

	if kdDokterPengirim > 0 {
		query = query.Where("kd_dokter_pengirim = ?", kdDokterPengirim)
	}

	if kdUnitLayananDokterOperator > 0 {
		query = query.Where("kd_unit_layanan_dokter_operator = ?", kdUnitLayananDokterOperator)
	}

	if penataAnestesi != "" {
		query = query.Where("penata_anestesi = ?", penataAnestesi)
	}

	if kdUnitLayanan > 0 {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}

	if kdPenataAnestesi > 0 {
		query = query.Where("kd_penata_anestesi = ?", kdPenataAnestesi)
	}

	if kdDokterAnestesi > 0 {
		query = query.Where("kd_dokter_anestesi = ?", kdDokterAnestesi)
	}

	if kdPerawatInstrumen > 0 {
		query = query.Where("kd_perawat_instrumen = ?", kdPerawatInstrumen)
	}

	if kdPerawatAsisten > 0 {
		query = query.Where("kd_perawat_asisten = ?", kdPerawatAsisten)
	}
	if kdRuangan > 0 {
		query = query.Where("kd_ruangan = ?", kdRuangan)
	}
	if kdInstalasi > 0 {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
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

	if err := query.Order("created_at ASC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		s.logger.Printf("Gagal mengambil data pasien cathlab: %v", err)
		return nil, 0, err
	}

	s.logger.Printf("Berhasil mengambil data: %d records dari total %d data", len(orders), totalRow)
	return orders, totalRow, nil
}

func (s *pasienCathlabService) UpdateCathlab(nomorOrder string, input *UpdateCathlab) (*PasienCathlab, error) {
	s.logger.Printf("Memulai update cathlab dengan Nomor Order: %s", nomorOrder)
	var orderCathlab PasienCathlab

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menemukan order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderCathlab.SignIn = input.SignIn
	orderCathlab.SignOut = input.SignOut
	orderCathlab.TimeOut = input.TimeOut
	orderCathlab.Selesai = input.Selesai
	orderCathlab.DiagnosaPascaBedah = input.DiagnosaPascaBedah
	orderCathlab.Induksi = input.Induksi
	orderCathlab.Extubasi = input.Extubasi
	orderCathlab.PosisiPasien = input.PosisiPasien
	orderCathlab.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
	orderCathlab.UraianPembedahan = input.UraianPembedahan
	orderCathlab.InstruksiPostCathlab = input.InstruksiPostCathlab
	orderCathlab.AnestesiPremedikasi = input.AnestesiPremedikasi
	orderCathlab.AnestesiJenis = input.AnestesiJenis
	orderCathlab.AnestesiBahan = input.AnestesiBahan
	orderCathlab.TindakanCathlab = input.TindakanCathlab
	orderCathlab.Icd9 = input.Icd9
	orderCathlab.Icd10 = input.Icd10
	orderCathlab.TransfusiDarah = input.TransfusiDarah
	orderCathlab.JumlahLabuDarah = input.JumlahLabuDarah
	orderCathlab.PA = input.PA

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan order cathlab: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate order cathlab dengan Nomor Order: %s", nomorOrder)
	return &orderCathlab, nil
}

func (s *pasienCathlabService) UpdateDokterOperator(nomorOrder string, input *UpdateDokterOperator) (*PasienCathlab, error) {
	s.logger.Printf("Memulai update dokter operator dengan Nomor Order: %s", nomorOrder)
	var orderCathlab PasienCathlab

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menemukan order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderCathlab.SignIn = input.SignIn
	orderCathlab.SignOut = input.SignOut
	orderCathlab.TimeOut = input.TimeOut
	orderCathlab.Selesai = input.Selesai
	orderCathlab.DiagnosaPascaBedah = input.DiagnosaPascaBedah
	orderCathlab.Induksi = input.Induksi
	orderCathlab.Extubasi = input.Extubasi
	orderCathlab.PosisiPasien = input.PosisiPasien
	orderCathlab.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
	orderCathlab.UraianPembedahan = input.UraianPembedahan
	orderCathlab.InstruksiPostCathlab = input.InstruksiPostCathlab
	orderCathlab.UraianPembedahanKeterangan = input.UraianPembedahanKeterangan
	orderCathlab.TindakanCathlab = input.TindakanCathlab
	orderCathlab.Icd9 = input.Icd9
	orderCathlab.Icd10 = input.Icd10
	orderCathlab.TransfusiDarah = input.TransfusiDarah
	orderCathlab.JumlahLabuDarah = input.JumlahLabuDarah
	orderCathlab.PA = input.PA

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate dokter operator dengan Nomor Order: %s", nomorOrder)
	return &orderCathlab, nil
}

func (s *pasienCathlabService) UpdateAnestesi(nomorOrder string, input *UpdateDokterAnestesi) (*PasienCathlab, error) {
	s.logger.Printf("Memulai update anestesi dengan Nomor Order: %s", nomorOrder)
	var orderCathlab PasienCathlab

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menemukan order cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderCathlab.AnestesiPremedikasi = input.AnestesiPremedikasi
	orderCathlab.AnestesiJenis = input.AnestesiJenis
	orderCathlab.AnestesiBahan = input.AnestesiBahan

	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderCathlab).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan anestesi: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&orderCathlab).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate anestesi dengan Nomor Order: %s", nomorOrder)
	return &orderCathlab, nil
}

type CathlabResponse struct {
	KodeBooking    string `json:"kodebooking"`
	NoPesertaBpjs  string `json:"no_peserta_bpjs"`
	TanggalCathlab string `json:"tanggalcathlab"`
	JenisTindakan  string `json:"jenistindakan"`
	KodePoli       string `json:"kodepoli"`
	NamaPoli       string `json:"namapoli"`
	Terlaksana     int    `json:"terlaksana"`
	StatusOrder    string `json:"statusorder"`
}

func (s *pasienCathlabService) GetByNoRegistrasi(noReg string) ([]CathlabResponse, error) {
	s.logger.Printf("Mencari data pasien cathlab dengan No Registrasi: %s", noReg)

	var pasienCathlabList []PasienCathlab
	if err := s.database.Table("erm.pasien_cathlab").
		Where("no_peserta_bpjs = ?", noReg).
		Find(&pasienCathlabList).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		return []CathlabResponse{}, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	if len(pasienCathlabList) == 0 {
		s.logger.Print("Tidak ada data yang ditemukan")
		return []CathlabResponse{}, nil
	}

	var totalTerlaksana int
	for _, op := range pasienCathlabList {
		if op.StatusOrder == "selesai" {
			totalTerlaksana++
		}
	}

	var response []CathlabResponse
	for _, pasienCathlab := range pasienCathlabList {
		cathlabResp := CathlabResponse{
			KodeBooking:    pasienCathlab.KodeBooking,
			NoPesertaBpjs:  pasienCathlab.NoPesertaBpjs,
			TanggalCathlab: pasienCathlab.TanggalCathlab,
			JenisTindakan:  pasienCathlab.MacamCathlab,
			KodePoli:       pasienCathlab.KDUnitBpjs,
			NamaPoli:       pasienCathlab.NamaUnitLayanan,
			Terlaksana:     totalTerlaksana,
			StatusOrder:    pasienCathlab.StatusOrder,
		}

		response = append(response, cathlabResp)
	}

	s.logger.Printf("Berhasil mendapatkan %d data cathlab dengan %d cathlab selesai",
		len(response), totalTerlaksana)
	return response, nil
}

func (s *pasienCathlabService) UpdateSelesai(nomorOrder string) (*PasienCathlab, error) {
	s.logger.Printf("Memulai update status selesai untuk nomor order: %s", nomorOrder)

	tx := s.database.Begin()

	var pasienCathlab PasienCathlab
	if err := tx.Where("nomor_order = ?", nomorOrder).First(&pasienCathlab).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat mencari pasien cathlab: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("pasien cathlab dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return nil, err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status_order": "selesai",
		"selesai":      now.Format("15:04:05"),
	}

	if err := tx.Model(&pasienCathlab).Where("nomor_order = ?", nomorOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat update status pasien cathlab: %v", err)
		return nil, fmt.Errorf("gagal mengupdate status pasien cathlab: %v", err)
	}
	if err := tx.Table("erm.order_cathlab").Where("nomor_order = ?", nomorOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat update status order cathlab: %v", err)
		return nil, fmt.Errorf("gagal mengupdate status order cathlab: %v", err)
	}

	if err := tx.Table("adm_layanan.pasien_cathlab").Where("nomor_order = ?", nomorOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat update status order cathlab di adm_layanan: %v", err)
		return nil, fmt.Errorf("gagal mengupdate status order cathlab di adm_layanan: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat commit transaction: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	if err := s.database.Where("nomor_order = ?", nomorOrder).First(&pasienCathlab).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil update status selesai untuk nomor order: %s di semua tabel", nomorOrder)
	return &pasienCathlab, nil
}

func (s *pasienCathlabService) GetRange(tglCathlabAwal, tglCathlabAkhir string) ([]PasienCathlab, error) {
	s.logger.Printf("Mencari data cathlab dari tanggal %s sampai %s", tglCathlabAwal, tglCathlabAkhir)

	var cathlab []PasienCathlab

	query := s.database.Table("erm.pasien_cathlab")
	query = query.Where("tanggal_cathlab BETWEEN ? AND ?", tglCathlabAwal, tglCathlabAkhir)

	if err := query.Order("created_at ASC").Find(&cathlab).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan %d data cathlab", len(cathlab))
	return cathlab, nil
}

func (s *pasienCathlabService) GetOperasiByTahunBulan(tahun string, bulan string) ([]DateCount, error) {
	s.logger.Printf("Mencari data cathlab untuk tahun %s bulan %s", tahun, bulan)

	var results []DateCount

	query := `
		SELECT 
			tanggal_cathlab_disetujui as date,
			COUNT(*) as total_cathlab
		FROM erm.pasien_cathlab
		WHERE tanggal_cathlab_disetujui LIKE $1
		GROUP BY tanggal_cathlab_disetujui
		ORDER BY tanggal_cathlab_disetujui ASC
	`

	searchPattern := tahun + "-" + bulan + "-%"

	if err := s.database.Raw(query, searchPattern).Scan(&results).Error; err != nil {
		s.logger.Printf("Error saat mengambil data: %v", err)
		return nil, fmt.Errorf("error getting cathlab by tahun bulan: %v", err)
	}

	if len(results) == 0 {
		return []DateCount{{
			Date:         "",
			TotalCathlab: 0,
		}}, nil
	}

	s.logger.Printf("Berhasil mendapatkan data cathlab: %d records", len(results))
	return results, nil
}

func (s *pasienCathlabService) GetOperasiByTanggal(tanggal string) ([]PasienCathlabByTanggal, error) {
	s.logger.Printf("Mencari data cathlab untuk tanggal %s", tanggal)

	var results []PasienCathlabByTanggal

	query := `
		SELECT 
			tanggal_cathlab,
			tanggal_cathlab_disetujui,
			status_order,
			jam_mulai,
			jam_selesai,
			jam_mulai_disetujui,
			jam_selesai_disetujui
		FROM erm.pasien_cathlab
		WHERE tanggal_cathlab_disetujui = $1
		ORDER BY tanggal_cathlab_disetujui ASC
	`

	if err := s.database.Raw(query, tanggal).Scan(&results).Error; err != nil {
		s.logger.Printf("Error saat mengambil data: %v", err)
		return nil, fmt.Errorf("error getting cathlab by tanggal: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan data cathlab: %d records", len(results))
	return results, nil
}

func (s *pasienCathlabService) GetByNomorOrder(nomorOrder string) (*PasienCathlab, error) {
	s.logger.Printf("Mencari data pasien cathlab dengan Nomor Order: %s", nomorOrder)

	var pasienCathlab PasienCathlab
	if err := s.database.Table("erm.pasien_cathlab").
		Where("nomor_order = ?", nomorOrder).
		First(&pasienCathlab).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan data pasien cathlab dengan Nomor Order: %s", nomorOrder)
	return &pasienCathlab, nil
}
