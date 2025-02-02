package pasienigd

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PasienIGDService interface {
	GetList(limit, offset, page int, kd_dokter *int, tanggal_registrasi, search, kdUnitLayanan, kdInstalasi string) ([]PasienIgd, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
	GetListPasienSelesai(limit, offset, page int, tanggal_registrasi, search, kdUnitLayanan, kdInstalasi string) ([]PasienIgd, int64, error)
	GetListByNoRegistrasi(no_registrasi string) (*PasienIgd, error)
}

type pasienIGDService struct {
	conn *gorm.DB
}

func NewPasienIGDService(db *gorm.DB) PasienIGDService {
	return &pasienIGDService{
		conn: db,
	}
}

func (service *pasienIGDService) GetList(limit, offset, page int, kd_dokter *int, tanggal_registrasi, search, kdUnitLayanan, kdInstalasi string) ([]PasienIgd, int64, error) {
	var pasienIgd []PasienIgd
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := service.conn.Model(&PasienIgd{}).
		Where("erm.pasien_igd.status_selesai_layanan = ? AND erm.pasien_igd.status_kedatangan = ?", false, true)

	if kd_dokter != nil {
		query = query.Where("erm.pasien_igd.kd_dokter = ?", *kd_dokter)
	}
	if tanggal_registrasi != "" {
		query = query.Where("erm.pasien_igd.tanggal_registrasi = ?", tanggal_registrasi)
	}
	if search != "" {
		query = query.Where("erm.pasien_igd.no_registrasi ILIKE ? OR erm.pasien_igd.nama_pasien ILIKE ? OR erm.pasien_igd.no_rm ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("erm.pasien_igd.kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("erm.pasien_igd.kd_instalasi = ?", kdInstalasi)
	}

	// Count total rows with applied filters
	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error menghitung total data: %v", err)
	}

	// Execute query with limit and offset
	err = query.Limit(limit).Offset(offset).Order("erm.pasien_igd.no_registrasi asc").Find(&pasienIgd).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error mengambil data: %v", err)
	}

	return pasienIgd, totalRow, nil
}

func (service *pasienIGDService) GetListPasienSelesai(limit, offset, page int, tanggal_registrasi, search, kdUnitLayanan, kdInstalasi string) ([]PasienIgd, int64, error) {
	var pasienIgd []PasienIgd
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := service.conn.Model(&PasienIgd{}).
		Where("erm.pasien_igd.status_selesai_layanan = ?", true)

	if tanggal_registrasi != "" {
		query = query.Where("erm.pasien_igd.tanggal_registrasi = ?", tanggal_registrasi)
	}

	if search != "" {
		query = query.Where("erm.pasien_igd.no_registrasi ILIKE ? OR erm.pasien_igd.nama_pasien ILIKE ? OR erm.pasien_igd.no_rm ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("erm.pasien_igd.kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("erm.pasien_igd.kd_instalasi = ?", kdInstalasi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error menghitung total data: %v", err)
	}

	err = query.Limit(limit).Offset(offset).Order("erm.pasien_igd.no_registrasi asc").Find(&pasienIgd).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error mengambil data: %v", err)
	}

	return pasienIgd, totalRow, nil
}

func (service *pasienIGDService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienIgd{}).
		Where("no_registrasi = ?", no_registrasi).
		Update("status_selesai_layanan", true).
		Update("waktu_selesai_layanan", time.Now().Format("2006-01-02 15:04:05"))

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", no_registrasi)
	}

	return nil
}

func (service *pasienIGDService) GetListByNoRegistrasi(no_registrasi string) (*PasienIgd, error) {
	var pasienIgd PasienIgd

	if no_registrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	err := service.conn.Model(&PasienIgd{}).
		Where("erm.pasien_igd.no_registrasi = ?", no_registrasi).
		First(&pasienIgd).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("pasien dengan no_registrasi %s tidak ditemukan", no_registrasi)
		}
		return nil, fmt.Errorf("error mengambil data pasien: %v", err)
	}

	return &pasienIgd, nil
}
