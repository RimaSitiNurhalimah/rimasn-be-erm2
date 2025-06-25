package spri

import (
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type SpriService interface {
	Create(spri *Spri) error
	GetByNoSpri(noSpri string) (*Spri, error)
	GetList(TglRencanaKontrol string) ([]Spri, int64, error)
	GetByNoRm(noRm string) ([]Spri, error)
	Update(spri *Spri) error
	GetLastSpri(prefix string) (*Spri, error)
	GetByNoRegistrasi(noRegistrasi string) (*Spri, error)
	Delete(noSpri string) error
}

type spriService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewSpriService(db *gorm.DB, nc *nats.Conn) SpriService {
	return &spriService{
		db: db,
		nc: nc,
	}
}

func (s *spriService) Create(spri *Spri) error {
	var exists Spri
	if err := s.db.Where("no_registrasi = ?", spri.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", spri.NoRegistrasi)
	}

	if err := s.db.Create(spri).Error; err != nil {
		return fmt.Errorf("gagal menyimpan SPRI: %v", err)
	}
	return nil
}

func (s *spriService) GetByNoSpri(noSpri string) (*Spri, error) {
	var spri Spri

	cleanNoSpri := strings.TrimSpace(noSpri)

	if err := s.db.Where("TRIM(no_spri) LIKE TRIM(?)", cleanNoSpri).First(&spri).Error; err != nil {
		return nil, fmt.Errorf("SPRI tidak ditemukan")
	}
	return &spri, nil
}

func (s *spriService) GetByNoRm(noRm string) ([]Spri, error) {
	var spris []Spri

	cleanNoRm := strings.TrimSpace(noRm)

	if err := s.db.Where("TRIM(no_rm) LIKE TRIM(?)", cleanNoRm).Find(&spris).Error; err != nil {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	if len(spris) == 0 {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	return spris, nil
}

func (s *spriService) GetList(TglRencanaKontrol string) ([]Spri, int64, error) {
	var spris []Spri
	var totalRow int64
	query := s.db.Model(&Spri{})

	if TglRencanaKontrol != "" {
		tgls := strings.Split(TglRencanaKontrol, ",")
		for i := range tgls {
			tgls[i] = strings.TrimSpace(tgls[i])
		}
		query = query.Where("tgl_rencana_kontrol IN ?", tgls)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := query.Order("tgl_spri DESC").Find(&spris).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return spris, totalRow, nil
}

func (s *spriService) Update(spri *Spri) error {
	if err := s.db.Model(&Spri{}).Where("no_registrasi = ?", spri.NoRegistrasi).Updates(spri).Error; err != nil {
		return fmt.Errorf("gagal memperbarui SPRI: %v", err)
	}
	return nil
}

func (s *spriService) GetLastSpri(prefix string) (*Spri, error) {
	var spri Spri
	err := s.db.Where("no_spri LIKE ?", prefix+"%").Order("no_spri DESC").First(&spri).Error
	if err != nil {
		return nil, err
	}
	return &spri, nil
}

func (s *spriService) GetByNoRegistrasi(noRegistrasi string) (*Spri, error) {
	var spri Spri
	cleanNoRegistrasi := strings.TrimSpace(noRegistrasi)

	if err := s.db.Where("TRIM(no_registrasi) LIKE TRIM(?)", cleanNoRegistrasi).First(&spri).Error; err != nil {
		return nil, fmt.Errorf("nomor registrasi tidak ditemukan")
	}
	return &spri, nil
}

func (s *spriService) Delete(noSpri string) error {
	var spri Spri
	cleanNoSpri := strings.TrimSpace(noSpri)

	if err := s.db.Where("TRIM(no_spri) LIKE TRIM(?)", cleanNoSpri).Delete(&spri).Error; err != nil {
		return fmt.Errorf("gagal menghapus SPRI: %v", err)
	}
	return nil
}
