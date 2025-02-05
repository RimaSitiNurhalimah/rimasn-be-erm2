package pasienrawatinap

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatInapService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi string) ([]PasienRawatInap, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi string) ([]PasienRawatInap, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error)
}

type pasienRawatInapService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRawatInapService(db *gorm.DB, nc *nats.Conn) PasienRawatInapService {
	return &pasienRawatInapService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRawatInapService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi string) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatInap{}).
		Where("status_selesai_layanan = ? AND status_kedatangan = ?", false, true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		query = query.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi string) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Build base query with all filters
	query := s.db.Model(&PasienRawatInap{}).
		Where("status_selesai_layanan = ?", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		query = query.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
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

	err = query.Order("no_registrasi asc").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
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

func (s *pasienRawatInapService) GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	err := s.db.Model(&PasienRawatInap{}).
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
