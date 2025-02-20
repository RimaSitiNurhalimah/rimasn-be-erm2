package pasien_rawat_jalan

import (
	"encoding/json"
	"fmt"
	"time"

	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatJalanService interface {
	GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalRegistrasi string) ([]PasienRawatJalan, int64, error)
	GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string) ([]PasienRawatJalan, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error)
	SendStatus(noRegistrasi string) error
}

type pasienRawatJalanService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRawatJalanService(db *gorm.DB, nc *nats.Conn) PasienRawatJalanService {
	return &pasienRawatJalanService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRawatJalanService) GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string, tanggalRegistrasi string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ? AND status_kedatangan = ?", false, true)

	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if KDDokter != 0 {
		query = query.Where("kd_dokter = ?", KDDokter)
	}
	if Dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+Dokter+"%")
	}
	if KDDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", KDDokterBpjs)
	}
	if KDUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", KDUnitLayanan)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instalasi = ?", KDInstansi)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&admLayanans).Error
	if err != nil {
		return nil, 0, err
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) GetListSelesaiLayanan(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string, KDUnitLayanan, KDInstansi string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ?", true)

	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if KDDokter != 0 {
		query = query.Where("kd_dokter = ?", KDDokter)
	}
	if Dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+Dokter+"%")
	}
	if KDDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", KDDokterBpjs)
	}
	if KDUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", KDUnitLayanan)
	}
	if KDInstansi != "" {
		query = query.Where("kd_instansi = ?", KDInstansi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&admLayanans).Error
	if err != nil {
		return nil, 0, err
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		Update("status_selesai_layanan", "true").
		Update("waktu_selesai_layanan", time.Now().Format("2006-01-02 15:04:05"))

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return nil
}

func (s *pasienRawatJalanService) GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error) {
	var pasien PasienRawatJalan

	if noRegistrasi == "" {
		return pasien, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	err := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		return pasien, fmt.Errorf("pasien dengan no_registrasi %s tidak ditemukan: %v", noRegistrasi, err)
	}

	return pasien, nil
}

func (s *pasienRawatJalanService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatJalan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRawatJalanStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("rawat.jalan.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.jalan.status: %v", err)
	}

	return nil
}
