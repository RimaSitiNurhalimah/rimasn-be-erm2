package pasien_rawat_jalan

import (
	"fmt"
	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatJalanService interface {
	GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string) ([]PasienRawatJalan, int64, error)
	GetListSelesaiLayanan(limit, offset, page int, search string) ([]PasienRawatJalan, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetByNoRegistrasi(noRegistrasi string) (PasienRawatJalan, error)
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

func (s *pasienRawatJalanService) GetList(limit, offset, page int, search string, KDDokter int64, Dokter, KDDokterBpjs string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	err := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ?", false).Error
	if err != nil {
		return nil, 0, err
	}

	baseQuery := s.db.Session(&gorm.Session{NewDB: true}).Table("erm.pasien_rawat_jalan").Model(&PasienRawatJalan{})
	if err := baseQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	query1 := s.db.Session(&gorm.Session{NewDB: true}).Table("erm.pasien_rawat_jalan").Model(&PasienRawatJalan{})

	if search != "" {
		query1 = query1.Where("no_registrasi LIKE ? OR nama_pasien LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if KDDokter != 0 {
		query1 = query1.Where("kd_dokter = ?", KDDokter)
	}
	if Dokter != "" {
		query1 = query1.Where("dokter LIKE ?", "%"+Dokter+"%")
	}
	if KDDokterBpjs != "" {
		query1 = query1.Where("kd_dokter_bpjs = ?", KDDokterBpjs)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query1.Limit(limit).Offset(offset).Find(&admLayanans).Error; err != nil {
		return nil, 0, err
	}

	return admLayanans, totalRow, nil
}

func (s *pasienRawatJalanService) GetListSelesaiLayanan(limit, offset, page int, search string) ([]PasienRawatJalan, int64, error) {
	var admLayanans []PasienRawatJalan
	var totalRow int64

	err := s.db.Model(&PasienRawatJalan{}).
		Where("status_selesai_layanan = ?", true).Error
	if err != nil {
		return nil, 0, err
	}

	baseQuery := s.db.Session(&gorm.Session{NewDB: true}).Table("erm.pasien_rawat_jalan").Model(&PasienRawatJalan{})
	if err := baseQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	query1 := s.db.Session(&gorm.Session{NewDB: true}).Table("erm.pasien_rawat_jalan").Model(&PasienRawatJalan{})
	if search != "" {
		query1 = query1.Where("no_registrasi LIKE ? OR nama_pasien LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query1.Where("status_selesai_layanan = ?", true).Limit(limit).Offset(offset).Find(&admLayanans).Error; err != nil {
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
		Update("status_selesai_layanan", "true")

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
