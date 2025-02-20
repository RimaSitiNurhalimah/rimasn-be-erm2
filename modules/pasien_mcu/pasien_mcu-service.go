package pasienmcu

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienMCUService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, tanggalRegistrasi string) ([]PasienMCU, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienMCU, error)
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

	err = query.Order("no_registrasi asc").Find(&pasienMCU).Error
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

	err = query.Order("no_registrasi asc").Find(&pasienMCU).Error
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
