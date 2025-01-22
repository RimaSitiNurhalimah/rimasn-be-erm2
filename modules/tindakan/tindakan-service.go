package tindakan

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanService interface {
	GetAllTindakan(limit, offset, page int) ([]Tindakan, int64, error)
	GetTindakanBy(noRegistrasi, nikPetugasMedis, noRm, kdInstalasi, kdUnitLayanan, tglCreated string, limit, offset, page int) ([]Tindakan, int64, error)
	CreateTindakan(input TindakanCreate) (*Tindakan, error)
	UpdateTindakan(input TindakanEdit) (*Tindakan, error)
	DeleteTindakan(id string) error
	SendToRmById(id string) (*Tindakan, error)
}

type tindakanService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanService(db *gorm.DB, nc *nats.Conn) TindakanService {
	return &tindakanService{
		db: db,
		nc: nc,
	}
}

func (s *tindakanService) GetAllTindakan(limit, offset, page int) ([]Tindakan, int64, error) {
	var tindakans []Tindakan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&Tindakan{}).Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&tindakans).Error

	if err != nil {
		return nil, 0, err
	}

	return tindakans, totalRow, nil
}

func (s *tindakanService) GetTindakanBy(noRegistrasi, nikPetugasMedis, noRm, kdInstalasi, kdUnitLayanan, tglCreated string, limit, offset, page int) ([]Tindakan, int64, error) {
	var tindakans []Tindakan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&Tindakan{})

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
		Find(&tindakans).Error

	if err != nil {
		return nil, 0, err
	}

	return tindakans, totalRow, nil
}

func (s *tindakanService) CreateTindakan(input TindakanCreate) (*Tindakan, error) {
	now := time.Now()

	if input.NikPetugasMedis != "" {
		if !regexp.MustCompile(`^\d{16}$`).MatchString(input.NikPetugasMedis) {
			return nil, fmt.Errorf("NIK harus 16 digit angka")
		}
	}
	// if input.NoRegistrasi != "" {
	// 	if !regexp.MustCompile(`^\d{18}$`).MatchString(input.NoRegistrasi) {
	// 		return nil, fmt.Errorf("no Registrasi harus 18 digit angka")
	// 	}
	// }
	status := "ada"
	tindakan := &Tindakan{
		ID:                now.Format("20060102150405"),
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		NoRegistrasi:      input.NoRegistrasi,
		NoRm:              input.NoRm,
		NamaPasien:        input.NamaPasien,
		KdUnitLayanan:     input.KdUnitLayanan,
		NamaUnitLayanan:   input.NamaUnitLayanan,
		PetugasMedis:      input.PetugasMedis,
		KdPetugasMedis:    input.KdPetugasMedis,
		NikPetugasMedis:   input.NikPetugasMedis,
		NamaPetugasMedis:  input.NamaPetugasMedis,
		KdTindakan:        input.KdTindakan,
		DeskripsiTindakan: input.DeskripsiTindakan,
		Nominal:           input.Nominal,
		StandarPelayanan:  input.StandarPelayanan,
		Kelas:             input.Kelas,
		Status:            status,
		TglCreated:        now.Format("02-01-2006"),
		TglLatestModified: now.Format("02-01-2006"),
	}

	if err := s.db.Create(tindakan).Error; err != nil {
		return nil, err
	}

	return tindakan, nil
}

func (s *tindakanService) UpdateTindakan(input TindakanEdit) (*Tindakan, error) {
	if input.NikPetugasMedis != "" {
		if !regexp.MustCompile(`^\d{16}$`).MatchString(input.NikPetugasMedis) {
			return nil, fmt.Errorf("NIK harus 16 digit angka")
		}
	}
	// if input.NoRegistrasi != "" {
	// 	if !regexp.MustCompile(`^\d{18}$`).MatchString(input.NoRegistrasi) {
	// 		return nil, fmt.Errorf("no Registrasi harus 18 digit angka")
	// 	}
	// }

	now := time.Now()

	updates := map[string]interface{}{
		"kd_instalasi":        input.KdInstalasi,
		"nama_instalasi":      input.NamaInstalasi,
		"no_registrasi":       input.NoRegistrasi,
		"no_rm":               input.NoRm,
		"nama_pasien":         input.NamaPasien,
		"kd_unit_layanan":     input.KdUnitLayanan,
		"nama_unit_layanan":   input.NamaUnitLayanan,
		"petugas_medis":       input.PetugasMedis,
		"kd_petugas_medis":    input.KdPetugasMedis,
		"nik_petugas_medis":   input.NikPetugasMedis,
		"nama_petugas_medis":  input.NamaPetugasMedis,
		"kd_tindakan":         input.KdTindakan,
		"deskripsi_tindakan":  input.DeskripsiTindakan,
		"nominal":             input.Nominal,
		"standar_pelayanan":   input.StandarPelayanan,
		"kelas":               input.Kelas,
		"tgl_latest_modified": now.Format("02-01-2006"),
	}

	var tindakan Tindakan
	if err := s.db.Model(&Tindakan{}).Where("id = ?", input.ID).Updates(updates).First(&tindakan).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *tindakanService) DeleteTindakan(id string) error {
	return s.db.Delete(&Tindakan{}, "id = ?", id).Error
}

func (s *tindakanService) SendToRmById(id string) (*Tindakan, error) {
	var tindakan Tindakan
	if err := s.db.Where("id = ?", id).First(&tindakan).Error; err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"id":                 tindakan.ID,
		"kd_instalasi":       tindakan.KdInstalasi,
		"nama_instalasi":     tindakan.NamaInstalasi,
		"no_registrasi":      tindakan.NoRegistrasi,
		"no_rm":              tindakan.NoRm,
		"nama_pasien":        tindakan.NamaPasien,
		"kd_unit_layanan":    tindakan.KdUnitLayanan,
		"nama_unit_layanan":  tindakan.NamaUnitLayanan,
		"petugas_medis":      tindakan.PetugasMedis,
		"kd_petugas_medis":   tindakan.KdPetugasMedis,
		"nik_petugas_medis":  tindakan.NikPetugasMedis,
		"nama_petugas_medis": tindakan.NamaPetugasMedis,
		"kd_tindakan":        tindakan.KdTindakan,
		"deskripsi_tindakan": tindakan.DeskripsiTindakan,
		"nominal":            tindakan.Nominal,
		"standar_pelayanan":  tindakan.StandarPelayanan,
		"kelas":              tindakan.Kelas,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("erm-tindakan", dataJson, 500*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("gagal publish data ke NATS JetStream: %v", err)
	}

	now := time.Now()
	if err := s.db.Model(&tindakan).Updates(map[string]interface{}{
		"rm_published":        now.Format("02-01-2006"),
		"tgl_latest_modified": now.Format("02-01-2006"),
	}).Error; err != nil {
		return nil, fmt.Errorf("gagal update status publish: %v", err)
	}

	if err := s.db.Where("id = ?", id).First(&tindakan).Error; err != nil {
		return nil, err
	}

	log.Printf("Berhasil publish tindakan untuk ID: %s", id)
	return &tindakan, nil
}
