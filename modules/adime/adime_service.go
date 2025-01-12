package adime

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type AdimeService interface {
	GetListAll(limit int, offset int, page int) (*ListResponse, error)
	GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, TglCreated string, limit, offset, page int) ([]Adime, int64, error)
	Create(data *AdimeCreate) (*Adime, error)
	Update(data *AdimeUpdate) (*Adime, error)
	Delete(id string) error
	SendToRmById(string) (*Adime, error)
}

type adimeService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewAdimeService(db *gorm.DB, nc *nats.Conn) AdimeService {
	return &adimeService{
		db: db,
		nc: nc,
	}
}

type ListResponse struct {
	Data     []Adime `json:"data"`
	TotalRow int64   `json:"total_row"`
}

func (s *adimeService) Create(input *AdimeCreate) (*Adime, error) {
	if input.NIKPetugasMedis != "" && !regexp.MustCompile(`^\d{16}$`).MatchString(input.NIKPetugasMedis) {
		return nil, fmt.Errorf("NIK harus 16 digit angka")
	}
	// if input.NoRegistrasi != "" && !regexp.MustCompile(`^\d{18}$`).MatchString(input.NoRegistrasi) {
	// 	return nil, fmt.Errorf("no registrasi harus 18 digit angka")
	// }

	now := time.Now()
	adime := &Adime{
		ID:                now.Format("20060102150405"),
		KDInstalasi:       input.KDInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		NoRegistrasi:      input.NoRegistrasi,
		NoRm:              input.NoRm,
		NamaPasien:        input.NamaPasien,
		KDUnitLayanan:     input.KDUnitLayanan,
		NamaUnitLayanan:   input.NamaUnitLayanan,
		PetugasMedis:      input.PetugasMedis,
		KDPetugasMedis:    input.KDPetugasMedis,
		NIKPetugasMedis:   input.NIKPetugasMedis,
		NamaPetugasMedis:  input.NamaPetugasMedis,
		Assesment:         input.Assesment,
		Diagnosis:         input.Diagnosis,
		Intervensi:        input.Intervensi,
		Monitoring:        input.Monitoring,
		Evaluasi:          input.Evaluasi,
		TglCreated:        now.Format("02-01-2006"),
		TglLatestModified: now.Format("02-01-2006"),
	}

	if err := s.db.Create(adime).Error; err != nil {
		return nil, err
	}

	return adime, nil
}

func (s *adimeService) Update(input *AdimeUpdate) (*Adime, error) {
	if input.NIKPetugasMedis != "" && !regexp.MustCompile(`^\d{16}$`).MatchString(input.NIKPetugasMedis) {
		return nil, fmt.Errorf("NIK harus 16 digit angka")
	}
	// if input.NoRegistrasi != "" && !regexp.MustCompile(`^\d{18}$`).MatchString(input.NoRegistrasi) {
	// 	return nil, fmt.Errorf("no registrasi harus 18 digit angka")
	// }

	updates := map[string]interface{}{
		"id":                  input.ID,
		"kd_instalasi":        input.KDInstalasi,
		"nama_instalasi":      input.NamaInstalasi,
		"no_registrasi":       input.NoRegistrasi,
		"no_rm":               input.NoRm,
		"nama_pasien":         input.NamaPasien,
		"kd_unit_layanan":     input.KDUnitLayanan,
		"nama_unit_layanan":   input.NamaUnitLayanan,
		"petugas_medis":       input.PetugasMedis,
		"kd_petugas_medis":    input.KDPetugasMedis,
		"nik_petugas_medis":   input.NIKPetugasMedis,
		"nama_petugas_medis":  input.NamaPetugasMedis,
		"assesment":           input.Assesment,
		"diagnosis":           input.Diagnosis,
		"intervensi":          input.Intervensi,
		"monitoring":          input.Monitoring,
		"evaluasi":            input.Evaluasi,
		"tgl_latest_modified": time.Now().Format("02-01-2006"),
	}

	var adime Adime
	if err := s.db.Model(&Adime{}).Where("id = ?", input.ID).Updates(updates).First(&adime).Error; err != nil {
		return nil, err
	}

	return &adime, nil
}

func (s *adimeService) Delete(id string) error {
	return s.db.Delete(&Adime{}, "id = ?", id).Error
}

func (s *adimeService) GetListAll(limit, offset, page int) (*ListResponse, error) {
	var adime []Adime
	var totalRow int64

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&Adime{}).Count(&totalRow).Error; err != nil {
		return nil, err
	}

	query := s.db.Order("id asc")
	if err := query.Limit(limit).Offset(offset).Find(&adime).Error; err != nil {
		return nil, err
	}

	return &ListResponse{
		Data:     adime,
		TotalRow: totalRow,
	}, nil
}

func (s *adimeService) GetListBy(noRegistrasi, nikPetugasMedis, noRm, kdInstalasi, kdUnitLayanan, tglCreated string, limit, offset, page int) ([]Adime, int64, error) {
	var adimes []Adime
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&Adime{})

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if nikPetugasMedis != "" {
		query = query.Where("nik_petugas_medis = ?", nikPetugasMedis)
	}
	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if tglCreated != "" {
		query = query.Where("tgl_created = ?", tglCreated)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&adimes).Error

	if err != nil {
		return nil, 0, err
	}

	return adimes, totalRow, nil
}

func (s *adimeService) SendToRmById(id string) (*Adime, error) {
	var adime Adime
	if err := s.db.Where("id = ?", id).First(&adime).Error; err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"id":                 adime.ID,
		"kd_instalasi":       adime.KDInstalasi,
		"nama_instalasi":     adime.NamaInstalasi,
		"no_registrasi":      adime.NoRegistrasi,
		"no_rm":              adime.NoRm,
		"nama_pasien":        adime.NamaPasien,
		"kd_unit_layanan":    adime.KDUnitLayanan,
		"nama_unit_layanan":  adime.NamaUnitLayanan,
		"petugas_medis":      adime.PetugasMedis,
		"kd_petugas_medis":   adime.KDPetugasMedis,
		"nik_petugas_medis":  adime.NIKPetugasMedis,
		"nama_petugas_medis": adime.NamaPetugasMedis,
		"assesment":          adime.Assesment,
		"diagnosis":          adime.Diagnosis,
		"intervensi":         adime.Intervensi,
		"monitoring":         adime.Monitoring,
		"evaluasi":           adime.Evaluasi,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err_req := s.nc.Request("erm-adime", dataJson, 500*time.Millisecond)

	if err_req != nil {
		return nil, fmt.Errorf("gagal update status publish: %v", err_req)

	}

	now := time.Now()
	if err := s.db.Model(&adime).Updates(map[string]interface{}{
		"rm_published":        now.Format("02-01-2006"),
		"tgl_latest_modified": now.Format("02-01-2006"),
	}).Error; err != nil {
		return nil, fmt.Errorf("gagal update status publish: %v", err)
	}

	if err := s.db.Where("id = ?", id).First(&adime).Error; err != nil {
		return nil, err
	}

	log.Printf("Berhasil publish adime untuk ID: %s", id)
	return &adime, nil
}
