package pasien_operasi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienOperasiService interface {
	PublishOrder(nomorOrder string) error
	DeleteOrder(nomorOrder string) error
	GetList(limit, offset, page int, search, noRegistrasi, statusOrder string,
		kdDokterOperator, kdDokterPengirim int64,
		kdDokterAnestesi, kdRuangan, kdPerawatInstrumen, kdPerawatAsisten int64,
		kdPenataAnestesi int64, kdUnitLayananDokterOperator, kdUnitLayanan, penataAnestesi string,
		kdDokterOperatorDua, kdDokterOperatorTiga, kdDokterOperatorEmpat, kdDokterOperatorLima int64,
		kdInstalasi int64, tanggalRegistrasi string) ([]PasienOperasi, int64, error)
	GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]PasienOperasi, int64, error)
	UpdateDokterOperator(nomorOrder string, input *UpdateDokterOperator) (*PasienOperasi, error)
	UpdateOperasi(nomorOrder string, input *UpdateOperasi) (*PasienOperasi, error)
	UpdateAnestesi(nomorOrder string, input *UpdateDokterAnestesi) (*PasienOperasi, error)
	GetByNoRegistrasi(noReg string) ([]OperasiResponse, error)
	UpdateSelesai(nomorOrder string) (*PasienOperasi, error)
	GetRange(tglOperasiAwal, tglOperasiAkhir string) ([]PasienOperasi, error)
	GetOperasiByTahunBulan(tahun string, bulan string) ([]DateCount, error)
	GetOperasiByTanggal(tanggal string) ([]PasienOperasiByTanggal, error)
	GetByNomorOrder(nomorOrder string) (*PasienOperasi, error)
	SendIntruksiPostOperasi(nomorOrder string, input *UpdateIntruksiPostOperasi) (*PasienOperasi, error)
	UpdateDokterOperatorDua(nomorOrder string, input *UpdateDokterOperatorDua) (*PasienOperasi, error)
	UpdateDokterOperatorTiga(nomorOrder string, input *UpdateDokterOperatorTiga) (*PasienOperasi, error)
	UpdateDokterOperatorEmpat(nomorOrder string, input *UpdateDokterOperatorEmpat) (*PasienOperasi, error)
	UpdateDokterOperatorLima(nomorOrder string, input *UpdateDokterOperatorLima) (*PasienOperasi, error)
	UpdateDokterOperatorByNumber(nomorOrder string, input *UpdateDokterOperatorByNumber) (*PasienOperasi, error)
	PublishStatusOperasi(input *PublishStatusOperasi) error
	GenerateLaporanTahunan(tahun string, limitTop int, includeDetail bool) (*LaporanTahunanOperasi, error)
	GenerateLaporanRL36(tahun, bulan, bulanAsli string) (*LaporanRL36Pembedahan, error)
}

type pasienOperasiService struct {
	database *gorm.DB
	nc       *nats.Conn
	logger   *log.Logger
}

func NewPasienOperasiService(db *gorm.DB, nc *nats.Conn) PasienOperasiService {
	return &pasienOperasiService{
		database: db,
		nc:       nc,
		logger:   log.New(os.Stdout, "PASIEN-OPERASI-SERVICE: ", log.LstdFlags),
	}
}

func (s *pasienOperasiService) GetListOrderOperasi(noReg string, limit, offset, page int, search string, statusOrder string, kdDokterPengirim int64, noRm string) ([]PasienOperasi, int64, error) {
	s.logger.Printf("Memulai pencarian daftar order operasi...")
	s.logger.Printf("Parameter pencarian: NoReg=%s, Limit=%d, Page=%d, Status=%s, KdDokterPengirim=%d, Search=%s",
		noReg, limit, page, statusOrder, kdDokterPengirim, search)

	var orders []PasienOperasi
	var totalRow int64

	query := s.database.Table("erm.pasien_operasi").Model(&PasienOperasi{})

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

func (s *pasienOperasiService) PublishOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses publish order operasi dengan Nomor Order: %s", nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.order_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	payload := PasienOperasi{
		NomorOrder:                    orderOperasi.NomorOrder,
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
		StatusOrder:                   "diajukan",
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

	queryU := `UPDATE erm.pasien_operasi 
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

func (s *pasienOperasiService) DeleteOrder(nomorOrder string) error {
	s.logger.Printf("Memulai proses penghapusan order operasi dengan Nomor Order: %s", nomorOrder)

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).Delete(&PasienOperasi{}).Error; err != nil {
		s.logger.Printf("Gagal menghapus data order operasi: %v", err)
		return fmt.Errorf("gagal menghapus data order operasi: %v", err)
	}

	s.logger.Printf("Berhasil menghapus data order operasi dengan Nomor Order: %s", nomorOrder)
	return nil
}

func (s *pasienOperasiService) GetList(limit, offset, page int, search, noRegistrasi, statusOrder string,
	kdDokterOperator, kdDokterPengirim int64,
	kdDokterAnestesi, kdRuangan, kdPerawatInstrumen, kdPerawatAsisten int64,
	kdPenataAnestesi int64, kdUnitLayananDokterOperator, kdUnitLayanan, penataAnestesi string,
	kdDokterOperatorDua, kdDokterOperatorTiga, kdDokterOperatorEmpat, kdDokterOperatorLima int64,
	kdInstalasi int64, tanggalRegistrasi string) ([]PasienOperasi, int64, error) {

	var orders []PasienOperasi
	var totalRow int64

	query := s.database.Table("erm.pasien_operasi").Model(&PasienOperasi{})

	if search != "" {
		query = query.Where(
			"nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%",
		)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	if statusOrder != "" {
		query = query.Where("status_order = ?", statusOrder)
	}

	if kdDokterOperator > 0 {
		query = query.Where("kd_dokter_operator = ? OR kd_dokter_operator_dua = ? OR kd_dokter_operator_tiga = ? OR kd_dokter_operator_empat = ? OR kd_dokter_operator_lima = ?", kdDokterOperator, kdDokterOperator, kdDokterOperator, kdDokterOperator, kdDokterOperator)
	}

	if kdDokterPengirim > 0 {
		query = query.Where("kd_dokter_pengirim = ?", kdDokterPengirim)
	}

	if kdUnitLayananDokterOperator != "" {
		kdUnitLayananDokterOperatorArray := strings.Split(kdUnitLayananDokterOperator, ",")
		for i, v := range kdUnitLayananDokterOperatorArray {
			kdUnitLayananDokterOperatorArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kd_unit_layanan_dokter_operator IN ?", kdUnitLayananDokterOperatorArray)
	}

	if kdUnitLayanan != "" {
		kdUnitLayananArray := strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if kdDokterAnestesi > 0 {
		query = query.Where("kd_dokter_anestesi = ?", kdDokterAnestesi)
	}

	if kdRuangan > 0 {
		query = query.Where("kd_ruangan = ?", kdRuangan)
	}

	if kdPerawatInstrumen > 0 {
		query = query.Where("kd_perawat_instrumen = ?", kdPerawatInstrumen)
	}

	if kdPerawatAsisten > 0 {
		query = query.Where("kd_perawat_asisten = ?", kdPerawatAsisten)
	}

	if kdPenataAnestesi > 0 {
		query = query.Where("kd_penata_anestesi = ?", kdPenataAnestesi)
	}

	if penataAnestesi != "" {
		query = query.Where("penata_anestesi = ?", penataAnestesi)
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

	if err := query.Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		s.logger.Printf("Gagal mengambil data pasien operasi: %v", err)
		return nil, 0, err
	}

	s.logger.Printf("Berhasil mengambil data: %d records dari total %d data", len(orders), totalRow)
	return orders, totalRow, nil
}

func (s *pasienOperasiService) UpdateOperasi(nomorOrder string, input *UpdateOperasi) (*PasienOperasi, error) {
	s.logger.Printf("Memulai update operasi dengan Nomor Order: %s", nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderOperasi.SignIn = input.SignIn
	orderOperasi.SignOut = input.SignOut
	orderOperasi.TimeOut = input.TimeOut
	orderOperasi.SelesaiOperasi = input.SelesaiOperasi
	orderOperasi.DiagnosaPascaBedah = input.DiagnosaPascaBedah
	orderOperasi.Induksi = input.Induksi
	orderOperasi.Extubasi = input.Extubasi
	orderOperasi.PosisiPasien = input.PosisiPasien
	orderOperasi.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
	orderOperasi.UraianPembedahan = input.UraianPembedahan
	orderOperasi.InstruksiPostOperasi = input.InstruksiPostOperasi
	orderOperasi.AnestesiPremedikasi = input.AnestesiPremedikasi
	orderOperasi.AnestesiJenis = input.AnestesiJenis
	orderOperasi.AnestesiBahan = input.AnestesiBahan
	orderOperasi.TindakanOperasi = input.TindakanOperasi
	orderOperasi.Icd9 = input.Icd9
	orderOperasi.Icd10 = input.Icd10
	orderOperasi.TransfusiDarah = input.TransfusiDarah
	orderOperasi.JumlahLabuDarah = input.JumlahLabuDarah
	orderOperasi.PA = input.PA
	orderOperasi.UraianPembedahanOperatorDua = input.UraianPembedahanOperatorDua
	orderOperasi.UraianPembedahanOperatorTiga = input.UraianPembedahanOperatorTiga
	orderOperasi.UraianPembedahanOperatorEmpat = input.UraianPembedahanOperatorEmpat
	orderOperasi.UraianPembedahanOperatorLima = input.UraianPembedahanOperatorLima
	orderOperasi.UraianPembedahanKeteranganOperatorDua = input.UraianPembedahanKeteranganOperatorDua
	orderOperasi.UraianPembedahanKeteranganOperatorTiga = input.UraianPembedahanKeteranganOperatorTiga
	orderOperasi.UraianPembedahanKeteranganOperatorEmpat = input.UraianPembedahanKeteranganOperatorEmpat
	orderOperasi.UraianPembedahanKeteranganOperatorLima = input.UraianPembedahanKeteranganOperatorLima
	orderOperasi.TindakanOperasiOperatorDua = input.TindakanOperasiOperatorDua
	orderOperasi.TindakanOperasiOperatorTiga = input.TindakanOperasiOperatorTiga
	orderOperasi.TindakanOperasiOperatorEmpat = input.TindakanOperasiOperatorEmpat
	orderOperasi.TindakanOperasiOperatorLima = input.TindakanOperasiOperatorLima

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan order operasi: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate order operasi dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperator(nomorOrder string, input *UpdateDokterOperator) (*PasienOperasi, error) {
	s.logger.Printf("Memulai update dokter operator dengan Nomor Order: %s", nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderOperasi.SignIn = input.SignIn
	orderOperasi.SignOut = input.SignOut
	orderOperasi.TimeOut = input.TimeOut
	orderOperasi.SelesaiOperasi = input.SelesaiOperasi
	orderOperasi.DiagnosaPascaBedah = input.DiagnosaPascaBedah
	orderOperasi.Induksi = input.Induksi
	orderOperasi.Extubasi = input.Extubasi
	orderOperasi.PosisiPasien = input.PosisiPasien
	orderOperasi.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
	orderOperasi.UraianPembedahan = input.UraianPembedahan
	orderOperasi.InstruksiPostOperasi = input.InstruksiPostOperasi
	orderOperasi.UraianPembedahanKeterangan = input.UraianPembedahanKeterangan
	orderOperasi.TindakanOperasi = input.TindakanOperasi
	orderOperasi.Icd9 = input.Icd9
	orderOperasi.Icd10 = input.Icd10
	orderOperasi.TransfusiDarah = input.TransfusiDarah
	orderOperasi.JumlahLabuDarah = input.JumlahLabuDarah
	orderOperasi.PA = input.PA

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate dokter operator dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateAnestesi(nomorOrder string, input *UpdateDokterAnestesi) (*PasienOperasi, error) {
	s.logger.Printf("Memulai update anestesi dengan Nomor Order: %s", nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update fields
	orderOperasi.AnestesiPremedikasi = input.AnestesiPremedikasi
	orderOperasi.AnestesiJenis = input.AnestesiJenis
	orderOperasi.AnestesiBahan = input.AnestesiBahan

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan anestesi: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	// Get updated data
	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate anestesi dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

type OperasiResponse struct {
	KodeBooking    string `json:"kodebooking"`
	NoPesertaBpjs  string `json:"no_peserta_bpjs"`
	TanggalOperasi string `json:"tanggaloperasi"`
	JenisTindakan  string `json:"jenistindakan"`
	KodePoli       string `json:"kodepoli"`
	NamaPoli       string `json:"namapoli"`
	Terlaksana     int    `json:"terlaksana"`
	StatusOrder    string `json:"statusorder"`
}

func (s *pasienOperasiService) GetByNoRegistrasi(noReg string) ([]OperasiResponse, error) {
	s.logger.Printf("Mencari data pasien operasi dengan No Registrasi: %s", noReg)

	var pasienOperasiList []PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").
		Where("no_peserta_bpjs = ?", noReg).
		Find(&pasienOperasiList).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		return []OperasiResponse{}, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	if len(pasienOperasiList) == 0 {
		s.logger.Print("Tidak ada data yang ditemukan")
		return []OperasiResponse{}, nil
	}

	var totalTerlaksana int
	for _, op := range pasienOperasiList {
		if op.StatusOrder == "selesai" {
			totalTerlaksana++
		}
	}

	var response []OperasiResponse
	for _, pasienOperasi := range pasienOperasiList {
		operasiResp := OperasiResponse{
			KodeBooking:    pasienOperasi.KodeBooking,
			NoPesertaBpjs:  pasienOperasi.NoPesertaBpjs,
			TanggalOperasi: pasienOperasi.TanggalOperasi,
			JenisTindakan:  pasienOperasi.MacamOperasi,
			KodePoli:       pasienOperasi.KDUnitBpjs,
			NamaPoli:       pasienOperasi.NamaUnitLayanan,
			Terlaksana:     totalTerlaksana,
			StatusOrder:    pasienOperasi.StatusOrder,
		}

		response = append(response, operasiResp)
	}

	s.logger.Printf("Berhasil mendapatkan %d data operasi dengan %d operasi selesai",
		len(response), totalTerlaksana)
	return response, nil
}

func (s *pasienOperasiService) UpdateSelesai(nomorOrder string) (*PasienOperasi, error) {
	s.logger.Printf("Memulai update status selesai untuk nomor order: %s", nomorOrder)

	tx := s.database.Begin()

	var pasienOperasi PasienOperasi
	if err := tx.Where("nomor_order = ?", nomorOrder).First(&pasienOperasi).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat mencari pasien operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("pasien operasi dengan nomor %s tidak ditemukan", nomorOrder)
		}
		return nil, err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status_order": "selesai",
		"selesai":      now.Format("15:04:05"),
	}

	if err := tx.Model(&pasienOperasi).Where("nomor_order = ?", nomorOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat update status pasien operasi: %v", err)
		return nil, fmt.Errorf("gagal mengupdate status pasien operasi: %v", err)
	}
	if err := tx.Table("erm.order_operasi").Where("nomor_order = ?", nomorOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat update status order operasi: %v", err)
		return nil, fmt.Errorf("gagal mengupdate status order operasi: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		s.logger.Printf("Error saat commit transaction: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	if err := s.database.Where("nomor_order = ?", nomorOrder).First(&pasienOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil update status selesai untuk nomor order: %s di semua tabel termasuk all_pasien", nomorOrder)
	return &pasienOperasi, nil
}

func (s *pasienOperasiService) GetRange(tglOperasiAwal, tglOperasiAkhir string) ([]PasienOperasi, error) {
	s.logger.Printf("Mencari data operasi dari tanggal %s sampai %s", tglOperasiAwal, tglOperasiAkhir)

	var operasi []PasienOperasi

	query := s.database.Table("erm.pasien_operasi")
	query = query.Where("tanggal_operasi BETWEEN ? AND ?", tglOperasiAwal, tglOperasiAkhir)

	if err := query.Find(&operasi).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan %d data operasi", len(operasi))
	return operasi, nil
}

func (s *pasienOperasiService) GetOperasiByTahunBulan(tahun string, bulan string) ([]DateCount, error) {
	s.logger.Printf("Mencari data operasi untuk tahun %s bulan %s", tahun, bulan)

	var results []DateCount

	query := `
		SELECT 
			tanggal_operasi_disetujui as date,
			COUNT(*) as total_operasi
		FROM erm.pasien_operasi
		WHERE tanggal_operasi_disetujui LIKE $1
		GROUP BY tanggal_operasi_disetujui
		ORDER BY tanggal_operasi_disetujui ASC
	`

	searchPattern := tahun + "-" + bulan + "-%"

	if err := s.database.Raw(query, searchPattern).Scan(&results).Error; err != nil {
		s.logger.Printf("Error saat mengambil data: %v", err)
		return nil, fmt.Errorf("error getting operasi by tahun bulan: %v", err)
	}

	if len(results) == 0 {
		return []DateCount{{
			Date:         "",
			TotalOperasi: 0,
		}}, nil
	}

	s.logger.Printf("Berhasil mendapatkan data operasi: %d records", len(results))
	return results, nil
}

func (s *pasienOperasiService) GetOperasiByTanggal(tanggal string) ([]PasienOperasiByTanggal, error) {
	s.logger.Printf("Mencari data operasi untuk tanggal %s", tanggal)

	var results []PasienOperasiByTanggal

	query := `
		SELECT 
			tanggal_operasi,
			tanggal_operasi_disetujui,
			status_order,
			jam_mulai,
			jam_selesai,
			jam_mulai_disetujui,
			jam_selesai_disetujui
		FROM erm.pasien_operasi
		WHERE tanggal_operasi_disetujui = $1
		ORDER BY tanggal_operasi_disetujui ASC
	`

	if err := s.database.Raw(query, tanggal).Scan(&results).Error; err != nil {
		s.logger.Printf("Error saat mengambil data: %v", err)
		return nil, fmt.Errorf("error getting operasi by tanggal: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan data operasi: %d records", len(results))
	return results, nil
}

func (s *pasienOperasiService) GetByNomorOrder(nomorOrder string) (*PasienOperasi, error) {
	s.logger.Printf("Mencari data pasien operasi dengan Nomor Order: %s", nomorOrder)

	var pasienOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&pasienOperasi).Error; err != nil {
		s.logger.Printf("Error saat mencari data: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mendapatkan data: %v", err)
	}

	s.logger.Printf("Berhasil mendapatkan data pasien operasi dengan Nomor Order: %s", nomorOrder)
	return &pasienOperasi, nil
}

func (s *pasienOperasiService) SendIntruksiPostOperasi(nomorOrder string, input *UpdateIntruksiPostOperasi) (*PasienOperasi, error) {
	s.logger.Printf("Memulai proses send instruksi post operasi dengan Nomor Order: %s", nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}

	orderOperasi.InstruksiPostOperasi = input.InstruksiPostOperasi

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan instruksi post operasi: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	payload := PasienOperasi{
		NomorOrder:                    orderOperasi.NomorOrder,
		KDUnitBpjs:                    orderOperasi.KDUnitBpjs,
		NoPesertaBpjs:                 orderOperasi.NoPesertaBpjs,
		KodeBooking:                   orderOperasi.KodeBooking,
		NoRegistrasi:                  orderOperasi.NoRegistrasi,
		NoRm:                          orderOperasi.NoRm,
		NamaPasien:                    orderOperasi.NamaPasien,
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
		JamMulaiDisetujui:             orderOperasi.JamMulaiDisetujui,
		JamSelesai:                    orderOperasi.JamSelesai,
		JamSelesaiDisetujui:           orderOperasi.JamSelesaiDisetujui,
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
		Diajukan:                      orderOperasi.Diajukan,
		TanggalOrder:                  orderOperasi.TanggalOrder,
		Diterima:                      orderOperasi.Diterima,
		Selesai:                       orderOperasi.Selesai,
		KdPerawatAsisten:              orderOperasi.KdPerawatAsisten,
		NamaPerawatAsisten:            orderOperasi.NamaPerawatAsisten,
		KdPerawatIntrumen:             orderOperasi.KdPerawatIntrumen,
		NamaPerawatIntrumen:           orderOperasi.NamaPerawatIntrumen,
		NamaPetugasSirkolator:         orderOperasi.NamaPetugasSirkolator,
		KdDokterAnestesi:              orderOperasi.KdDokterAnestesi,
		NamaDokterAnestesi:            orderOperasi.NamaDokterAnestesi,
		TanggalOperasiDisetujui:       orderOperasi.TanggalOperasiDisetujui,
		StatusOrder:                   orderOperasi.StatusOrder,
		KamarOperasi:                  orderOperasi.KamarOperasi,
		OperasiKe:                     orderOperasi.OperasiKe,
		KdKamarOperasi:                orderOperasi.KdKamarOperasi,
		KdRuanganOperasi:              orderOperasi.KdRuanganOperasi,
		NamaRuanganOperasi:            orderOperasi.NamaRuanganOperasi,
		KdGedungOperasi:               orderOperasi.KdGedungOperasi,
		NamaGedungOperasi:             orderOperasi.NamaGedungOperasi,
		MutasiRuangan:                 orderOperasi.MutasiRuangan,
		SignIn:                        orderOperasi.SignIn,
		SignOut:                       orderOperasi.SignOut,
		TimeOut:                       orderOperasi.TimeOut,
		SelesaiOperasi:                orderOperasi.SelesaiOperasi,
		DiagnosaPascaBedah:            orderOperasi.DiagnosaPascaBedah,
		Induksi:                       orderOperasi.Induksi,
		Extubasi:                      orderOperasi.Extubasi,
		PosisiPasien:                  orderOperasi.PosisiPasien,
		JumlahPendarahanDanTransfusi:  orderOperasi.JumlahPendarahanDanTransfusi,
		UraianPembedahan:              orderOperasi.UraianPembedahan,
		InstruksiPostOperasi:          orderOperasi.InstruksiPostOperasi,
		UraianPembedahanKeterangan:    orderOperasi.UraianPembedahanKeterangan,
		PenataAnestesi:                orderOperasi.PenataAnestesi,
		TindakanOperasi:               orderOperasi.TindakanOperasi,
		Icd9:                          orderOperasi.Icd9,
		Icd10:                         orderOperasi.Icd10,
		TransfusiDarah:                orderOperasi.TransfusiDarah,
		JumlahLabuDarah:               orderOperasi.JumlahLabuDarah,
		PA:                            orderOperasi.PA,
		AnestesiPremedikasi:           orderOperasi.AnestesiPremedikasi,
		AnestesiJenis:                 orderOperasi.AnestesiJenis,
		AnestesiBahan:                 orderOperasi.AnestesiBahan,
		KdPenataAnestesi:              orderOperasi.KdPenataAnestesi,
		KdDokterOperatorDua:           orderOperasi.KdDokterOperatorDua,
		NamaDokterOperatorDua:         orderOperasi.NamaDokterOperatorDua,
		KdDokterOperatorTiga:          orderOperasi.KdDokterOperatorTiga,
		NamaDokterOperatorTiga:        orderOperasi.NamaDokterOperatorTiga,
		KdDokterOperatorEmpat:         orderOperasi.KdDokterOperatorEmpat,
		NamaDokterOperatorEmpat:       orderOperasi.NamaDokterOperatorEmpat,
		KdDokterOperatorLima:          orderOperasi.KdDokterOperatorLima,
		NamaDokterOperatorLima:        orderOperasi.NamaDokterOperatorLima,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	topic := "cppt.create.update"
	if _, err_req := s.nc.Request(topic, dataJson, 500*time.Millisecond); err_req != nil {
		s.logger.Printf("Gagal publish instruksi post operasi ke NATS: %v", err_req)
		return nil, fmt.Errorf("gagal publish instruksi post operasi ke NATS: %v", err_req)
	}

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil send instruksi post operasi dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperatorDua(nomorOrder string, input *UpdateDokterOperatorDua) (*PasienOperasi, error) {
	s.logger.Printf("Memulai proses update dokter operator dua dengan Nomor Order: %s", nomorOrder)

	var orderOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}

	orderOperasi.UraianPembedahanOperatorDua = input.UraianPembedahanOperatorDua
	orderOperasi.TindakanOperasiOperatorDua = input.TindakanOperasiOperatorDua
	orderOperasi.UraianPembedahanKeteranganOperatorDua = input.UraianPembedahanKeteranganOperatorDua

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator dua: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	s.logger.Printf("Berhasil update dokter operator dua dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperatorTiga(nomorOrder string, input *UpdateDokterOperatorTiga) (*PasienOperasi, error) {
	s.logger.Printf("Memulai proses update dokter operator tiga dengan Nomor Order: %s", nomorOrder)

	var orderOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}

	orderOperasi.UraianPembedahanOperatorTiga = input.UraianPembedahanOperatorTiga
	orderOperasi.TindakanOperasiOperatorTiga = input.TindakanOperasiOperatorTiga
	orderOperasi.UraianPembedahanKeteranganOperatorTiga = input.UraianPembedahanKeteranganOperatorTiga

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator tiga: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	s.logger.Printf("Berhasil update dokter operator tiga dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperatorEmpat(nomorOrder string, input *UpdateDokterOperatorEmpat) (*PasienOperasi, error) {
	s.logger.Printf("Memulai proses update dokter operator empat dengan Nomor Order: %s", nomorOrder)

	var orderOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}

	orderOperasi.UraianPembedahanOperatorEmpat = input.UraianPembedahanOperatorEmpat
	orderOperasi.TindakanOperasiOperatorEmpat = input.TindakanOperasiOperatorEmpat
	orderOperasi.UraianPembedahanKeteranganOperatorEmpat = input.UraianPembedahanKeteranganOperatorEmpat

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator empat: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	s.logger.Printf("Berhasil update dokter operator empat dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperatorLima(nomorOrder string, input *UpdateDokterOperatorLima) (*PasienOperasi, error) {
	s.logger.Printf("Memulai proses update dokter operator lima dengan Nomor Order: %s", nomorOrder)

	var orderOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal mencari data order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("kode order tidak ditemukan: %s", nomorOrder)
		}
		return nil, fmt.Errorf("gagal mencari data di database: %v", err)
	}
	orderOperasi.UraianPembedahanOperatorLima = input.UraianPembedahanOperatorLima
	orderOperasi.TindakanOperasiOperatorLima = input.TindakanOperasiOperatorLima
	orderOperasi.UraianPembedahanKeteranganOperatorLima = input.UraianPembedahanKeteranganOperatorLima

	if err := s.database.Table("erm.pasien_operasi").Where("nomor_order = ?", nomorOrder).Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator lima: %v", err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	s.logger.Printf("Berhasil update dokter operator lima dengan Nomor Order: %s", nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) UpdateDokterOperatorByNumber(nomorOrder string, input *UpdateDokterOperatorByNumber) (*PasienOperasi, error) {
	s.logger.Printf("Memulai update dokter operator %d dengan Nomor Order: %s", input.DokterOperator, nomorOrder)
	var orderOperasi PasienOperasi

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan kode order %s tidak ditemukan", nomorOrder)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	switch input.DokterOperator {
	case "satu":
		orderOperasi.SignIn = input.SignIn
		orderOperasi.SignOut = input.SignOut
		orderOperasi.TimeOut = input.TimeOut
		orderOperasi.SelesaiOperasi = input.SelesaiOperasi
		orderOperasi.DiagnosaPascaBedah = input.DiagnosaPascaBedah
		orderOperasi.Induksi = input.Induksi
		orderOperasi.Extubasi = input.Extubasi
		orderOperasi.PosisiPasien = input.PosisiPasien
		orderOperasi.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
		orderOperasi.UraianPembedahan = input.UraianPembedahan
		orderOperasi.InstruksiPostOperasi = input.InstruksiPostOperasi
		orderOperasi.UraianPembedahanKeterangan = input.UraianPembedahanKeterangan
		orderOperasi.TindakanOperasi = input.TindakanOperasi
		orderOperasi.Icd9 = input.Icd9
		orderOperasi.Icd10 = input.Icd10
		orderOperasi.TransfusiDarah = input.TransfusiDarah
		orderOperasi.JumlahLabuDarah = input.JumlahLabuDarah
		orderOperasi.PA = input.PA
	case "dua":
		orderOperasi.UraianPembedahanOperatorDua = input.UraianPembedahanOperatorDua
		orderOperasi.TindakanOperasiOperatorDua = input.TindakanOperasiOperatorDua
		orderOperasi.UraianPembedahanKeteranganOperatorDua = input.UraianPembedahanKeteranganOperatorDua
	case "tiga":
		orderOperasi.UraianPembedahanOperatorTiga = input.UraianPembedahanOperatorTiga
		orderOperasi.TindakanOperasiOperatorTiga = input.TindakanOperasiOperatorTiga
		orderOperasi.UraianPembedahanKeteranganOperatorTiga = input.UraianPembedahanKeteranganOperatorTiga
	case "empat":
		orderOperasi.UraianPembedahanOperatorEmpat = input.UraianPembedahanOperatorEmpat
		orderOperasi.TindakanOperasiOperatorEmpat = input.TindakanOperasiOperatorEmpat
		orderOperasi.UraianPembedahanKeteranganOperatorEmpat = input.UraianPembedahanKeteranganOperatorEmpat
	case "lima":
		orderOperasi.UraianPembedahanOperatorLima = input.UraianPembedahanOperatorLima
		orderOperasi.TindakanOperasiOperatorLima = input.TindakanOperasiOperatorLima
		orderOperasi.UraianPembedahanKeteranganOperatorLima = input.UraianPembedahanKeteranganOperatorLima
	case "":
		orderOperasi.SignIn = input.SignIn
		orderOperasi.SignOut = input.SignOut
		orderOperasi.TimeOut = input.TimeOut
		orderOperasi.SelesaiOperasi = input.SelesaiOperasi
		orderOperasi.DiagnosaPascaBedah = input.DiagnosaPascaBedah
		orderOperasi.Induksi = input.Induksi
		orderOperasi.Extubasi = input.Extubasi
		orderOperasi.PosisiPasien = input.PosisiPasien
		orderOperasi.JumlahPendarahanDanTransfusi = input.JumlahPendarahanDanTransfusi
		orderOperasi.UraianPembedahan = input.UraianPembedahan
		orderOperasi.InstruksiPostOperasi = input.InstruksiPostOperasi
		orderOperasi.UraianPembedahanKeterangan = input.UraianPembedahanKeterangan
		orderOperasi.TindakanOperasi = input.TindakanOperasi
		orderOperasi.Icd9 = input.Icd9
		orderOperasi.Icd10 = input.Icd10
		orderOperasi.TransfusiDarah = input.TransfusiDarah
		orderOperasi.JumlahLabuDarah = input.JumlahLabuDarah
		orderOperasi.PA = input.PA
		orderOperasi.UraianPembedahanOperatorDua = input.UraianPembedahanOperatorDua
		orderOperasi.TindakanOperasiOperatorDua = input.TindakanOperasiOperatorDua
		orderOperasi.UraianPembedahanKeteranganOperatorDua = input.UraianPembedahanKeteranganOperatorDua
		orderOperasi.UraianPembedahanOperatorTiga = input.UraianPembedahanOperatorTiga
		orderOperasi.TindakanOperasiOperatorTiga = input.TindakanOperasiOperatorTiga
		orderOperasi.UraianPembedahanKeteranganOperatorTiga = input.UraianPembedahanKeteranganOperatorTiga
		orderOperasi.UraianPembedahanOperatorEmpat = input.UraianPembedahanOperatorEmpat
		orderOperasi.TindakanOperasiOperatorEmpat = input.TindakanOperasiOperatorEmpat
		orderOperasi.UraianPembedahanKeteranganOperatorEmpat = input.UraianPembedahanKeteranganOperatorEmpat
		orderOperasi.UraianPembedahanOperatorLima = input.UraianPembedahanOperatorLima
		orderOperasi.TindakanOperasiOperatorLima = input.TindakanOperasiOperatorLima
		orderOperasi.UraianPembedahanKeteranganOperatorLima = input.UraianPembedahanKeteranganOperatorLima

	default:
		return nil, fmt.Errorf("nomor dokter operator tidak valid. Harus 1, 2, 3, 4, 5")
	}

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		Updates(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menyimpan perubahan dokter operator %d: %v", input.DokterOperator, err)
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk kode order %s: %v", nomorOrder, err)
	}

	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", nomorOrder).
		First(&orderOperasi).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %v", err)
	}

	s.logger.Printf("Berhasil mengupdate dokter operator %d dengan Nomor Order: %s", input.DokterOperator, nomorOrder)
	return &orderOperasi, nil
}

func (s *pasienOperasiService) PublishStatusOperasi(input *PublishStatusOperasi) error {
	s.logger.Printf("Memulai proses publish status operasi dengan Nomor Order: %s", input.NomorOrder)

	var orderOperasi PasienOperasi
	if err := s.database.Table("erm.pasien_operasi").
		Where("nomor_order = ?", input.NomorOrder).
		First(&orderOperasi).Error; err != nil {
		s.logger.Printf("Gagal menemukan order operasi: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan kode order %s tidak ditemukan", input.NomorOrder)
		}
		return fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Buat map data untuk publish ke NATS
	statusData := map[string]interface{}{
		"nomor_order":            input.NomorOrder,
		"no_registrasi":          orderOperasi.NoRegistrasi,
		"status_layanan":         "selesai",
		"waktu_selesai_layanan":  time.Now().Format("02-01-2006 15:04:05"),
		"status_selesai_layanan": true,
		"timestamp":              time.Now().Format(time.RFC3339),
	}

	statusJSON, err := json.Marshal(statusData)
	if err != nil {
		s.logger.Printf("Gagal marshaling data status: %v", err)
		return fmt.Errorf("gagal marshaling data status: %v", err)
	}

	if err := s.nc.Publish("operasi.status.layanan", statusJSON); err != nil {
		s.logger.Printf("Gagal publish status ke NATS: %v", err)
		return fmt.Errorf("gagal publish status ke NATS: %v", err)
	}

	s.logger.Printf("Berhasil publish status operasi dengan Nomor Order: %s", input.NomorOrder)
	return nil
}

func (s *pasienOperasiService) GenerateLaporanTahunan(tahun string, limitTop int, includeDetail bool) (*LaporanTahunanOperasi, error) {
	s.logger.Printf("Memulai generate laporan tahunan untuk tahun: %s", tahun)

	if limitTop <= 0 {
		limitTop = 20
	}

	var totalOperasi int64
	if err := s.database.Table("erm.pasien_operasi").
		Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ?", tahun).
		Count(&totalOperasi).Error; err != nil {
		s.logger.Printf("Error menghitung total operasi: %v", err)
		return nil, fmt.Errorf("gagal menghitung total operasi: %v", err)
	}

	dataPerBulan := []DataOperasiPerBulan{}
	if includeDetail {
		bulanNames := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
			"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

		for i, bulanName := range bulanNames {
			var bulanData DataOperasiPerBulan
			bulanData.Bulan = bulanName

			if err := s.database.Table("erm.pasien_operasi").
				Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ?",
					tahun, i+1).
				Count(&bulanData.TotalOperasi).Error; err != nil {
				s.logger.Printf("Error menghitung operasi bulan %s: %v", bulanName, err)
				continue
			}

			if err := s.database.Table("erm.pasien_operasi").
				Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND selesai_operasi IS NOT NULL AND selesai_operasi != ''",
					tahun, i+1).
				Count(&bulanData.OperasiSelesai).Error; err != nil {
				s.logger.Printf("Error menghitung operasi selesai bulan %s: %v", bulanName, err)
			}

			if err := s.database.Table("erm.pasien_operasi").
				Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND diterima IS NOT NULL AND diterima != '' AND (selesai_operasi IS NULL OR selesai_operasi = '')",
					tahun, i+1).
				Count(&bulanData.OperasiDiterima).Error; err != nil {
				s.logger.Printf("Error menghitung operasi diterima bulan %s: %v", bulanName, err)
			}

			if err := s.database.Table("erm.pasien_operasi").
				Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND status_order = ?",
					tahun, i+1, "batal").
				Count(&bulanData.OperasiBatal).Error; err != nil {
				s.logger.Printf("Error menghitung operasi batal bulan %s: %v", bulanName, err)
			}

			dataPerBulan = append(dataPerBulan, bulanData)
		}
	}

	topOperasi := []TopJenisOperasi{}
	query := `
		SELECT 
			macam_operasi as jenis_operasi,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 1 THEN 1 ELSE 0 END) as januari,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 2 THEN 1 ELSE 0 END) as februari,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 3 THEN 1 ELSE 0 END) as maret,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 4 THEN 1 ELSE 0 END) as april,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 5 THEN 1 ELSE 0 END) as mei,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 6 THEN 1 ELSE 0 END) as juni,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 7 THEN 1 ELSE 0 END) as juli,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 8 THEN 1 ELSE 0 END) as agustus,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 9 THEN 1 ELSE 0 END) as september,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 10 THEN 1 ELSE 0 END) as oktober,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 11 THEN 1 ELSE 0 END) as november,
			SUM(CASE WHEN EXTRACT(MONTH FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = 12 THEN 1 ELSE 0 END) as desember,
			COUNT(*) as jumlah
		FROM erm.pasien_operasi
		WHERE EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ?
		GROUP BY macam_operasi
		ORDER BY jumlah DESC
		LIMIT ?
	`

	rows, err := s.database.Raw(query, tahun, limitTop).Rows()
	if err != nil {
		s.logger.Printf("Error mengambil data top operasi: %v", err)
		return nil, fmt.Errorf("gagal mengambil data top operasi: %v", err)
	}
	defer rows.Close()

	no := 1
	for rows.Next() {
		var top TopJenisOperasi
		if err := rows.Scan(
			&top.JenisOperasi,
			&top.Januari, &top.Februari, &top.Maret, &top.April, &top.Mei, &top.Juni,
			&top.Juli, &top.Agustus, &top.September, &top.Oktober, &top.November, &top.Desember,
			&top.Jumlah,
		); err != nil {
			s.logger.Printf("Error scan data top operasi: %v", err)
			continue
		}

		top.No = no
		if totalOperasi > 0 {
			top.Presentase = float64(top.Jumlah) / float64(totalOperasi) * 100
		}

		topOperasi = append(topOperasi, top)
		no++
	}

	summary := SummaryLaporanTahunan{
		TotalOperasiTahun: totalOperasi,
		RataRataPerBulan:  float64(totalOperasi) / 12,
	}

	if len(topOperasi) > 0 {
		summary.OperasiTerbanyak = topOperasi[0].JenisOperasi
		summary.JumlahOperasiTerbanyak = topOperasi[0].Jumlah
	}

	var operasiSelesai, operasiDiterima, operasiBatal int64
	if err := s.database.Table("erm.pasien_operasi").
		Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND selesai_operasi IS NOT NULL AND selesai_operasi != ''", tahun).
		Count(&operasiSelesai).Error; err == nil && totalOperasi > 0 {
		summary.PersentaseSelesai = float64(operasiSelesai) / float64(totalOperasi) * 100
	}

	if err := s.database.Table("erm.pasien_operasi").
		Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND diterima IS NOT NULL AND diterima != '' AND (selesai_operasi IS NULL OR selesai_operasi = '')", tahun).
		Count(&operasiDiterima).Error; err == nil && totalOperasi > 0 {
		summary.PersentaseDiterima = float64(operasiDiterima) / float64(totalOperasi) * 100
	}

	if err := s.database.Table("erm.pasien_operasi").
		Where("EXTRACT(YEAR FROM TO_DATE(tanggal_operasi_disetujui, 'YYYY-MM-DD')) = ? AND status_order = ?", tahun, "batal").
		Count(&operasiBatal).Error; err == nil && totalOperasi > 0 {
		summary.PersentaseBatal = float64(operasiBatal) / float64(totalOperasi) * 100
	}

	if includeDetail && len(dataPerBulan) > 0 {
		maxOperasi := dataPerBulan[0].TotalOperasi
		minOperasi := dataPerBulan[0].TotalOperasi
		summary.BulanPalingSibuk = dataPerBulan[0].Bulan
		summary.BulanPalingSepi = dataPerBulan[0].Bulan

		for _, bulan := range dataPerBulan {
			if bulan.TotalOperasi > maxOperasi {
				maxOperasi = bulan.TotalOperasi
				summary.BulanPalingSibuk = bulan.Bulan
			}
			if bulan.TotalOperasi < minOperasi {
				minOperasi = bulan.TotalOperasi
				summary.BulanPalingSepi = bulan.Bulan
			}
		}
	}

	laporan := &LaporanTahunanOperasi{
		Tahun:        tahun,
		TotalOperasi: totalOperasi,
		DataPerBulan: dataPerBulan,
		TopOperasi:   topOperasi,
		Summary:      summary,
		GeneratedAt:  time.Now(),
	}

	s.logger.Printf("Berhasil generate laporan tahunan untuk tahun %s: %d operasi, %d jenis operasi",
		tahun, totalOperasi, len(topOperasi))

	return laporan, nil
}

func (s *pasienOperasiService) GenerateLaporanRL36(tahun, bulan, bulanAsli string) (*LaporanRL36Pembedahan, error) {
	startTime := time.Now()
	s.logger.Printf("Memulai generate laporan RL 3.6 Pembedahan untuk tahun: %s, bulan: %s (%s)", tahun, bulanAsli, bulan)

	// Mapping spesialisasi berdasarkan nama unit layanan atau dokter operator
	spesialisasiMap := map[string]string{
		"BEDAH":            "Bedah",
		"OBSTETRI":         "Obstetrik & Ginekologi",
		"GYNEKOLOGI":       "Obstetrik & Ginekologi",
		"SARAF":            "Bedah Saraf",
		"NEURO":            "Bedah Saraf",
		"THT":              "THT",
		"MATA":             "Mata",
		"GIGI":             "Gigi & Mulut",
		"ORAL":             "Gigi & Mulut",
		"ANAK":             "Bedah Anak",
		"PEDIATRI":         "Bedah Anak",
		"JANTUNG":          "Kardiovaskuler",
		"CARDIO":           "Kardiovaskuler",
		"ORTHOPEDI":        "Bedah Orthopedi",
		"ORTOPEDI":         "Bedah Orthopedi",
		"THORAK":           "Thorak",
		"THORAX":           "Thorak",
		"GASTRO":           "Digestive",
		"GASTROENTEROLOGI": "Digestive",
		"UROLOGI":          "Urologi",
		"UROLOGY":          "Urologi",
	}

	// Query yang dioptimasi untuk performa lebih cepat
	// Menggunakan nama_unit_layanan sebagai sumber data spesialisasi
	query := `
		SELECT 
			nama_unit_layanan as spesialisasi,
			golongan_operasi,
			COUNT(*) as jumlah
		FROM erm.pasien_operasi
		WHERE tanggal_operasi_disetujui LIKE ?
		AND status_order != ''
		AND tanggal_operasi_disetujui IS NOT NULL
		AND golongan_operasi IS NOT NULL
		AND nama_unit_layanan IS NOT NULL
		GROUP BY nama_unit_layanan, golongan_operasi
		ORDER BY spesialisasi, golongan_operasi
	`

	// Format parameter untuk LIKE query (YYYY-MM-%)
	likeFilter := tahun + "-" + bulan + "-%"
	rows, err := s.database.Raw(query, likeFilter).Rows()
	if err != nil {
		s.logger.Printf("Error mengambil data operasi: %v", err)
		return nil, fmt.Errorf("gagal mengambil data operasi: %v", err)
	}
	defer rows.Close()

	// Map untuk menyimpan data per spesialisasi dengan pre-allocated capacity
	dataMap := make(map[string]*DataSpesialisasiRL36, 15) // Pre-allocate untuk ~15 spesialisasi

	for rows.Next() {
		var spesialisasi, golonganOperasi string
		var jumlah int64

		if err := rows.Scan(&spesialisasi, &golonganOperasi, &jumlah); err != nil {
			s.logger.Printf("Error scan data: %v", err)
			continue
		}

		// Normalisasi nama spesialisasi
		normalizedSpesialisasi := spesialisasi // Gunakan nama asli jika tidak ada mapping
		for key, value := range spesialisasiMap {
			if strings.Contains(strings.ToUpper(spesialisasi), key) {
				normalizedSpesialisasi = value
				break
			}
		}

		// Inisialisasi data jika belum ada
		if _, exists := dataMap[normalizedSpesialisasi]; !exists {
			dataMap[normalizedSpesialisasi] = &DataSpesialisasiRL36{
				JenisSpesialisasi: normalizedSpesialisasi,
			}
		}

		// Tambahkan ke golongan operasi yang sesuai
		switch strings.ToUpper(golonganOperasi) {
		case "KHUSUS":
			dataMap[normalizedSpesialisasi].Khusus += jumlah
		case "BESAR":
			dataMap[normalizedSpesialisasi].Besar += jumlah
		case "SEDANG":
			dataMap[normalizedSpesialisasi].Sedang += jumlah
		case "KECIL":
			dataMap[normalizedSpesialisasi].Kecil += jumlah
		default:
			// Jika golongan operasi tidak dikenali, masukkan ke khusus
			dataMap[normalizedSpesialisasi].Khusus += jumlah
		}

		dataMap[normalizedSpesialisasi].Total += jumlah
	}

	// Konversi map ke slice dengan optimasi memory
	dataSpesialisasi := make([]DataSpesialisasiRL36, 0, len(dataMap))

	no := 1
	for _, data := range dataMap {
		data.No = no
		dataSpesialisasi = append(dataSpesialisasi, *data)
		no++
	}

	// Urutkan berdasarkan total operasi (descending) dengan sort.Slice yang lebih efisien
	sort.Slice(dataSpesialisasi, func(i, j int) bool {
		return dataSpesialisasi[i].Total > dataSpesialisasi[j].Total
	})

	// Update nomor urut setelah sorting
	for i := range dataSpesialisasi {
		dataSpesialisasi[i].No = i + 1
	}

	laporan := &LaporanRL36Pembedahan{
		DataSpesialisasi: dataSpesialisasi,
	}

	elapsed := time.Since(startTime)
	s.logger.Printf("Berhasil generate laporan RL 3.6 untuk tahun %s bulan %s: %d spesialisasi (waktu: %v)",
		tahun, bulan, len(dataSpesialisasi), elapsed)

	return laporan, nil
}
