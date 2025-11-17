package pasienmcu

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienMCUService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error)
	UpdateStatus(noRegistrasi string) error
	UpdateStatusKhusus(noRegistrasi string, kdUnitLayanan int) error
	SendStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienMCU, error)
	GetByNoRegistrasiWithOrderLab(noRegistrasi string) (*PasienMCUWithOrderLab, error)
	GetByNoRegistrasiKhusus(noRegistrasi string, kdUnitLayanan int) (*PasienMCUWithOrderLab, error)
}

type pasienMCUService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienMCUService(db *gorm.DB, nc *nats.Conn) PasienMCUService {
	return &pasienMCUService{
		db: db,
		nc: nc,
	}
}

func (s *pasienMCUService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error) {
	var pasienMCU []PasienMCU
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienMCU{}).
		Where("status_selesai_layanan = ?", false)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	// Count total rows with applied filters
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Execute query with limit and offset
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienMCU).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienMCU, totalRow, nil
}

func (s *pasienMCUService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error) {
	var pasienMCU []PasienMCU
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Build base query with all filters
	query := s.db.Model(&PasienMCU{}).
		Where("status_selesai_layanan = ?", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	// Count total rows with applied filters
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	// Execute query with limit and offset
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienMCU).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienMCU, totalRow, nil
}

func (s *pasienMCUService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienMCU{}).
		Where("no_registrasi = ?", noRegistrasi).
		Update("status_selesai_layanan", true).
		Update("waktu_selesai_layanan", time.Now().Format("2006-01-02 15:04:05"))

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	// Kirim status setelah update berhasil
	if err := s.SendStatus(noRegistrasi); err != nil {
		// Log error tapi tidak return error agar update status tetap berhasil
		fmt.Printf("Warning: gagal mengirim status untuk no_registrasi %s: %v\n", noRegistrasi, err)
	}

	return nil
}

func (s *pasienMCUService) UpdateStatusKhusus(noRegistrasi string, kdUnitLayanan int) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienMCU{}).
		Where("no_registrasi = ? AND kd_unit_layanan = ?", noRegistrasi, kdUnitLayanan).
		Update("status_selesai_layanan", true).
		Update("waktu_selesai_layanan", time.Now().Format("2006-01-02 15:04:05"))

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s dengan kd_unit_layanan %d tidak ditemukan", noRegistrasi, kdUnitLayanan)
	}

	// Kirim status setelah update berhasil
	if err := s.SendStatus(noRegistrasi); err != nil {
		// Log error tapi tidak return error agar update status tetap berhasil
		fmt.Printf("Warning: gagal mengirim status untuk no_registrasi %s: %v\n", noRegistrasi, err)
	}

	return nil
}

func (s *pasienMCUService) GetByNoRegistrasi(noRegistrasi string) (*PasienMCU, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienMCU
	err := s.db.Model(&PasienMCU{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}

func (s *pasienMCUService) GetByNoRegistrasiWithOrderLab(noRegistrasi string) (*PasienMCUWithOrderLab, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienMCU
	err := s.db.Model(&PasienMCU{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	// Ambil data item MCU berdasarkan no_registrasi dan dokter yang sama
	var orderLabItems []map[string]interface{}

	// Debug: log nilai yang akan digunakan
	fmt.Printf("Debug - noRegistrasi: %s, KDDokter: %d\n", noRegistrasi, pasien.KDDokter)

	// Query untuk mengambil SEMUA item MCU berdasarkan no_registrasi
	// Langsung join antara order_mcu dan order_mcu_items
	query := `
		SELECT 
			omi.id,
			omi.nomor_order,
			omi.id_item,
			omi.nama_item,
			omi.tipe_item,
			omi.tipe_petugas_medis,
			omi.kd_petugas_medis,
			omi.nama_petugas_medis,
			omi.kd_unit_layanan,
			omi.unit_layanan,
			omi.harga_item
		FROM erm.order_mcu_items omi
		INNER JOIN erm.order_mcu om ON omi.nomor_order = om.nomor_order
		WHERE om.no_registrasi = ?
	`

	err = s.db.Raw(query,
		noRegistrasi,
	).Scan(&orderLabItems).Error

	fmt.Printf("Debug - Found %d items\n", len(orderLabItems))

	if err != nil {
		// Jika error, tetap return data pasien tapi tanpa orderlab
		return &PasienMCUWithOrderLab{
			NoRegistrasi:         pasien.NoRegistrasi,
			TanggalRegistrasi:    pasien.TanggalRegistrasi,
			JamMasuk:             pasien.JamMasuk,
			NoPesertaBpjs:        pasien.NoPesertaBpjs,
			CaraBayar:            pasien.CaraBayar,
			NoRm:                 pasien.NoRm,
			NoSep:                pasien.NoSep,
			NamaPasien:           pasien.NamaPasien,
			JenisKelamin:         pasien.JenisKelamin,
			KdUnitLayanan:        pasien.KdUnitLayanan,
			KdInstalasi:          pasien.KdInstalasi,
			NamaInstalasi:        pasien.NamaInstalasi,
			UnitLayanan:          pasien.UnitLayanan,
			Kelas:                pasien.Kelas,
			KdUnitBpjs:           pasien.KdUnitBpjs,
			StandarPelayanan:     pasien.StandarPelayanan,
			FotoURLPasien:        pasien.FotoURLPasien,
			FotoURLIdentitas:     pasien.FotoURLIdentitas,
			FotoPasien:           pasien.FotoPasien,
			FotoIdentitas:        pasien.FotoIdentitas,
			KDDokter:             pasien.KDDokter,
			Dokter:               pasien.Dokter,
			KDDokterBpjs:         pasien.KDDokterBpjs,
			TipePetugasMedis:     pasien.TipePetugasMedis,
			StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
			WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
			StatusKedatangan:     pasien.StatusKedatangan,
			TanggalLahir:         pasien.TanggalLahir,
			OrderLab:             []map[string]interface{}{},
		}, nil
	}

	// Pastikan OrderLab selalu array, bukan nil
	if orderLabItems == nil {
		orderLabItems = []map[string]interface{}{}
	}

	result := &PasienMCUWithOrderLab{
		NoRegistrasi:         pasien.NoRegistrasi,
		TanggalRegistrasi:    pasien.TanggalRegistrasi,
		JamMasuk:             pasien.JamMasuk,
		NoPesertaBpjs:        pasien.NoPesertaBpjs,
		CaraBayar:            pasien.CaraBayar,
		NoRm:                 pasien.NoRm,
		NoSep:                pasien.NoSep,
		NamaPasien:           pasien.NamaPasien,
		JenisKelamin:         pasien.JenisKelamin,
		KdUnitLayanan:        pasien.KdUnitLayanan,
		KdInstalasi:          pasien.KdInstalasi,
		NamaInstalasi:        pasien.NamaInstalasi,
		UnitLayanan:          pasien.UnitLayanan,
		Kelas:                pasien.Kelas,
		KdUnitBpjs:           pasien.KdUnitBpjs,
		StandarPelayanan:     pasien.StandarPelayanan,
		FotoURLPasien:        pasien.FotoURLPasien,
		FotoURLIdentitas:     pasien.FotoURLIdentitas,
		FotoPasien:           pasien.FotoPasien,
		FotoIdentitas:        pasien.FotoIdentitas,
		KDDokter:             pasien.KDDokter,
		Dokter:               pasien.Dokter,
		KDDokterBpjs:         pasien.KDDokterBpjs,
		TipePetugasMedis:     pasien.TipePetugasMedis,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusKedatangan:     pasien.StatusKedatangan,
		TanggalLahir:         pasien.TanggalLahir,
		OrderLab:             orderLabItems,
	}

	return result, nil
}

// PasienMCUStatus untuk payload status MCU
type PasienMCUStatus struct {
	NoRegistrasi         string `json:"no_registrasi"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan"`
	StatusKedatangan     bool   `json:"status_kedatangan"`
}

func (s *pasienMCUService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienMCU
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienMCUStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusKedatangan:     pasien.StatusKedatangan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	// _, err = s.nc.Request("mcu.status", dataJson, 500*time.Millisecond)
	// if err != nil {
	// 	return fmt.Errorf("gagal mengirim status ke mcu.status: %v", err)
	// }

	_, err = s.nc.Request("rawat.jalan.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.jalan.status: %v", err)
	}

	return nil
}

func (s *pasienMCUService) GetByNoRegistrasiKhusus(noRegistrasi string, kdUnitLayanan int) (*PasienMCUWithOrderLab, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienMCU
	err := s.db.Model(&PasienMCU{}).
		Where("no_registrasi = ? AND kd_unit_layanan = ?", noRegistrasi, kdUnitLayanan).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s dengan kd_unit_layanan %d tidak ditemukan", noRegistrasi, kdUnitLayanan)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	// Ambil data item MCU berdasarkan no_registrasi dan kd_unit_layanan
	var orderLabItems []map[string]interface{}

	// Debug: log nilai yang akan digunakan
	fmt.Printf("Debug - noRegistrasi: %s, kdUnitLayanan: %d\n", noRegistrasi, kdUnitLayanan)

	// Query untuk mengambil item MCU berdasarkan no_registrasi dan kd_unit_layanan
	query := `
		SELECT 
			omi.id,
			omi.nomor_order,
			omi.id_item,
			omi.nama_item,
			omi.tipe_item,
			omi.tipe_petugas_medis,
			omi.kd_petugas_medis,
			omi.nama_petugas_medis,
			omi.kd_unit_layanan,
			omi.unit_layanan,
			omi.harga_item
		FROM erm.order_mcu_items omi
		INNER JOIN erm.order_mcu om ON omi.nomor_order = om.nomor_order
		WHERE om.no_registrasi = ? 
		AND omi.kd_unit_layanan = ?
	`

	err = s.db.Raw(query,
		noRegistrasi,
		kdUnitLayanan,
	).Scan(&orderLabItems).Error

	fmt.Printf("Debug - Found %d items\n", len(orderLabItems))

	if err != nil {
		// Jika error, tetap return data pasien tapi tanpa orderlab
		return &PasienMCUWithOrderLab{
			NoRegistrasi:         pasien.NoRegistrasi,
			TanggalRegistrasi:    pasien.TanggalRegistrasi,
			JamMasuk:             pasien.JamMasuk,
			NoPesertaBpjs:        pasien.NoPesertaBpjs,
			CaraBayar:            pasien.CaraBayar,
			NoRm:                 pasien.NoRm,
			NoSep:                pasien.NoSep,
			NamaPasien:           pasien.NamaPasien,
			JenisKelamin:         pasien.JenisKelamin,
			KdUnitLayanan:        pasien.KdUnitLayanan,
			KdInstalasi:          pasien.KdInstalasi,
			NamaInstalasi:        pasien.NamaInstalasi,
			UnitLayanan:          pasien.UnitLayanan,
			Kelas:                pasien.Kelas,
			KdUnitBpjs:           pasien.KdUnitBpjs,
			StandarPelayanan:     pasien.StandarPelayanan,
			FotoURLPasien:        pasien.FotoURLPasien,
			FotoURLIdentitas:     pasien.FotoURLIdentitas,
			FotoPasien:           pasien.FotoPasien,
			FotoIdentitas:        pasien.FotoIdentitas,
			KDDokter:             pasien.KDDokter,
			Dokter:               pasien.Dokter,
			KDDokterBpjs:         pasien.KDDokterBpjs,
			TipePetugasMedis:     pasien.TipePetugasMedis,
			StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
			WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
			StatusKedatangan:     pasien.StatusKedatangan,
			TanggalLahir:         pasien.TanggalLahir,
			OrderLab:             []map[string]interface{}{},
		}, nil
	}

	// Pastikan OrderLab selalu array, bukan nil
	if orderLabItems == nil {
		orderLabItems = []map[string]interface{}{}
	}

	result := &PasienMCUWithOrderLab{
		NoRegistrasi:         pasien.NoRegistrasi,
		TanggalRegistrasi:    pasien.TanggalRegistrasi,
		JamMasuk:             pasien.JamMasuk,
		NoPesertaBpjs:        pasien.NoPesertaBpjs,
		CaraBayar:            pasien.CaraBayar,
		NoRm:                 pasien.NoRm,
		NoSep:                pasien.NoSep,
		NamaPasien:           pasien.NamaPasien,
		JenisKelamin:         pasien.JenisKelamin,
		KdUnitLayanan:        pasien.KdUnitLayanan,
		KdInstalasi:          pasien.KdInstalasi,
		NamaInstalasi:        pasien.NamaInstalasi,
		UnitLayanan:          pasien.UnitLayanan,
		Kelas:                pasien.Kelas,
		KdUnitBpjs:           pasien.KdUnitBpjs,
		StandarPelayanan:     pasien.StandarPelayanan,
		FotoURLPasien:        pasien.FotoURLPasien,
		FotoURLIdentitas:     pasien.FotoURLIdentitas,
		FotoPasien:           pasien.FotoPasien,
		FotoIdentitas:        pasien.FotoIdentitas,
		KDDokter:             pasien.KDDokter,
		Dokter:               pasien.Dokter,
		KDDokterBpjs:         pasien.KDDokterBpjs,
		TipePetugasMedis:     pasien.TipePetugasMedis,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusKedatangan:     pasien.StatusKedatangan,
		TanggalLahir:         pasien.TanggalLahir,
		OrderLab:             orderLabItems,
	}

	return result, nil
}
