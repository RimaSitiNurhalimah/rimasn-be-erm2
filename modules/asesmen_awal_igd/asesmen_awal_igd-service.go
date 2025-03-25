package asesmenawaligd

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalIgdService interface {
	Create(data *AsesmenAwalIgdCreate) (*AsesmenAwalIgd, error)
	Update(id string, data *AsesmenAwalIgdUpdate) (*AsesmenAwalIgd, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalIgd, int64, error)
}

type asesmenAwalIgdService struct {
	db *gorm.DB
}

func NewAsesmenAwalIgdService(db *gorm.DB) AsesmenAwalIgdService {
	return &asesmenAwalIgdService{
		db: db,
	}
}

func (s *asesmenAwalIgdService) Create(input *AsesmenAwalIgdCreate) (*AsesmenAwalIgd, error) {
	asesmen := &AsesmenAwalIgd{
		ID:                     time.Now().Format("20060102150405"),
		NoRm:                   input.NoRm,
		NoRegistrasi:           input.NoRegistrasi,
		Provokes:               input.Provokes,
		Nyeri:                  input.Nyeri,
		Kualitas:               input.Kualitas,
		Waktu:                  input.Waktu,
		SeverityMetode:         input.SeverityMetode,
		Vnps:                   input.Vnps,
		WongbakerScale:         input.WongbakerScale,
		NipsExpresiWajah:       input.NipsExpresiWajah,
		NipsTangisan:           input.NipsTangisan,
		NipsPolanapas:          input.NipsPolanapas,
		NipsTungkai:            input.NipsTungkai,
		NipsTingkatkesadaran:   input.NipsTingkatkesadaran,
		NipsKeterangan:         input.NipsKeterangan,
		CpotExpresiWajah:       input.CpotExpresiWajah,
		CpotGerakantubuh:       input.CpotGerakantubuh,
		CpotKeteganganotot:     input.CpotKeteganganotot,
		CpotKesusuaiventilator: input.CpotKesusuaiventilator,
		CpotVokalisasi:         input.CpotVokalisasi,
		CpotKeterangan:         input.CpotKeterangan,
		radiasi:                input.radiasi,
		provokes_lainnya:       input.provokes_lainnya,
		nyeri_lainnya:          input.nyeri_lainnya,
		kualitas_lainnya:       input.kualitas_lainnya,
		radiasi_lokasi:         input.radiasi_lokasi,
		severity_derajat_nyeri: input.severity_derajat_nyeri,
		sejak_kapan:            input.sejak_kapan,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalIgdService) Update(id string, input *AsesmenAwalIgdUpdate) (*AsesmenAwalIgd, error) {
	var asesmen AsesmenAwalIgd

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.Provokes = input.Provokes
	asesmen.Nyeri = input.Nyeri
	asesmen.Kualitas = input.Kualitas
	asesmen.Waktu = input.Waktu
	asesmen.SeverityMetode = input.SeverityMetode
	asesmen.Vnps = input.Vnps
	asesmen.WongbakerScale = input.WongbakerScale
	asesmen.NipsExpresiWajah = input.NipsExpresiWajah
	asesmen.NipsTangisan = input.NipsTangisan
	asesmen.NipsPolanapas = input.NipsPolanapas
	asesmen.NipsTungkai = input.NipsTungkai
	asesmen.NipsTingkatkesadaran = input.NipsTingkatkesadaran
	asesmen.NipsKeterangan = input.NipsKeterangan
	asesmen.CpotExpresiWajah = input.CpotExpresiWajah
	asesmen.CpotGerakantubuh = input.CpotGerakantubuh
	asesmen.CpotKeteganganotot = input.CpotKeteganganotot
	asesmen.CpotKesusuaiventilator = input.CpotKesusuaiventilator
	asesmen.CpotVokalisasi = input.CpotVokalisasi
	asesmen.CpotKeterangan = input.CpotKeterangan
	asesmen.radiasi = input.radiasi
	asesmen.provokes_lainnya = input.provokes_lainnya
	asesmen.nyeri_lainnya = input.nyeri_lainnya
	asesmen.kualitas_lainnya = input.kualitas_lainnya
	asesmen.radiasi_lokasi = input.radiasi_lokasi
	asesmen.severity_derajat_nyeri = input.severity_derajat_nyeri
	asesmen.sejak_kapan = input.sejak_kapan
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalIgdService) Delete(id string) error {
	if err := s.db.Delete(&AsesmenAwalIgd{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalIgdService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalIgd, int64, error) {
	var asesmenList []AsesmenAwalIgd
	var totalRow int64

	query := s.db.Model(&AsesmenAwalIgd{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&asesmenList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenList, totalRow, nil
}
