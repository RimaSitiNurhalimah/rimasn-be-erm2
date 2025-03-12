package assesmenawalmedis

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalMedisService interface {
	Create(data *AsesmenAwalMedisCreate) (*AsesmenAwalMedis, error)
	Update(id string, data *AsesmenAwalMedisUpdate) (*AsesmenAwalMedis, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string) ([]AsesmenAwalMedis, int64, error)
}

type asesmenAwalMedisService struct {
	db *gorm.DB
}

func NewAsesmenAwalMedisService(db *gorm.DB) AsesmenAwalMedisService {
	return &asesmenAwalMedisService{
		db: db,
	}
}

func (s *asesmenAwalMedisService) Create(input *AsesmenAwalMedisCreate) (*AsesmenAwalMedis, error) {
	now := time.Now()
	asesmen := &AsesmenAwalMedis{
		ID:                     now.Format("20060102150405"),
		NoRegistrasi:           input.NoRegistrasi,
		KebutuhanUtama:         input.KebutuhanUtama,
		TingkatKesadaran:       input.TingkatKesadaran,
		Gcs:                    input.Gcs,
		GcsE:                   input.GcsE,
		GcsV:                   input.GcsV,
		GcsM:                   input.GcsM,
		TekananDarah:           input.TekananDarah,
		Temperatur:             input.Temperatur,
		DenyutNadi:             input.DenyutNadi,
		Pernafasan:             input.Pernafasan,
		Saturasi:               input.Saturasi,
		Ekg:                    input.Ekg,
		Radiologi:              input.Radiologi,
		Laboratorium:           input.Laboratorium,
		Airway:                 input.Airway,
		Breathing:              input.Breathing,
		CirculationNadi:        input.CirculationNadi,
		CirculationCrt:         input.CirculationCrt,
		CirculationWarnaKulit:  input.CirculationWarnaKulit,
		CirculationPendarahan:  input.CirculationPendarahan,
		CirculationTurgorKulit: input.CirculationTurgorKulit,
		DisabilityPupil:        input.DisabilityPupil,
		DisabilityReflekCahaya: input.DisabilityReflekCahaya,
		KeteranganKepala:       input.KeteranganKepala,
		KeteranganMulut:        input.KeteranganMulut,
		KeteranganThoraks:      input.KeteranganThoraks,
		KeteranganAbdomen:      input.KeteranganAbdomen,
		KeteranganGenetalia:    input.KeteranganGenetalia,
		KeteranganEksremitas:   input.KeteranganEksremitas,
		DiagnosaUtama:          input.DiagnosaUtama,
		DiagnosaSekunder:       input.DiagnosaSekunder,
		DisabilityRespons:      input.DisabilityRespons,
		Pupil:                  input.Pupil,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalMedisService) Update(id string, input *AsesmenAwalMedisUpdate) (*AsesmenAwalMedis, error) {
	var asesmen AsesmenAwalMedis

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.KebutuhanUtama = input.KebutuhanUtama
	asesmen.TingkatKesadaran = input.TingkatKesadaran
	asesmen.Gcs = input.Gcs
	asesmen.GcsE = input.GcsE
	asesmen.GcsV = input.GcsV
	asesmen.GcsM = input.GcsM
	asesmen.TekananDarah = input.TekananDarah
	asesmen.Temperatur = input.Temperatur
	asesmen.DenyutNadi = input.DenyutNadi
	asesmen.Pernafasan = input.Pernafasan
	asesmen.Saturasi = input.Saturasi
	asesmen.Ekg = input.Ekg
	asesmen.Radiologi = input.Radiologi
	asesmen.Laboratorium = input.Laboratorium
	asesmen.Airway = input.Airway
	asesmen.Breathing = input.Breathing
	asesmen.CirculationNadi = input.CirculationNadi
	asesmen.CirculationCrt = input.CirculationCrt
	asesmen.CirculationWarnaKulit = input.CirculationWarnaKulit
	asesmen.CirculationPendarahan = input.CirculationPendarahan
	asesmen.CirculationTurgorKulit = input.CirculationTurgorKulit
	asesmen.DisabilityPupil = input.DisabilityPupil
	asesmen.DisabilityReflekCahaya = input.DisabilityReflekCahaya
	asesmen.KeteranganKepala = input.KeteranganKepala
	asesmen.KeteranganMulut = input.KeteranganMulut
	asesmen.KeteranganThoraks = input.KeteranganThoraks
	asesmen.KeteranganAbdomen = input.KeteranganAbdomen
	asesmen.KeteranganGenetalia = input.KeteranganGenetalia
	asesmen.KeteranganEksremitas = input.KeteranganEksremitas
	asesmen.DiagnosaUtama = input.DiagnosaUtama
	asesmen.DiagnosaSekunder = input.DiagnosaSekunder
	asesmen.DisabilityRespons = input.DisabilityRespons
	asesmen.Pupil = input.Pupil
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalMedisService) Delete(id string) error {
	if err := s.db.Delete(&AsesmenAwalMedis{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalMedisService) GetList(limit, offset, page int, noRegistrasi string, search string) ([]AsesmenAwalMedis, int64, error) {
	var asesmenList []AsesmenAwalMedis
	var totalRow int64

	query := s.db.Model(&AsesmenAwalMedis{})

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ?", "%"+strings.ToLower(search)+"%")
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&asesmenList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenList, totalRow, nil
}
