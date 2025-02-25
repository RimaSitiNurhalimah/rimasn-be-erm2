package cppt

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type CpptService interface {
	GetListAll(limit int, offset int, page int) (*ListResponse, error)
	GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, TglCreated string, limit, offset, page int) ([]Cppt, int64, error)
	Create(data *CpptCreate) (*Cppt, error)
	Update(data *CpptUpdate) (*Cppt, error)
	Delete(id string) error
	SendToRmById(string) (*Cppt, error)
	RiwayatCppt(noRegistrasi, noRm string) ([]Cppt, error)
	UpdateEvaluasi(input *CpptEvaluasi) (*Cppt, error)
}

type cpptService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewCpptService(db *gorm.DB, nc *nats.Conn) CpptService {
	return &cpptService{
		db: db,
		nc: nc,
	}
}

type ListResponse struct {
	Data     []Cppt `json:"data"`
	TotalRow int64  `json:"total_row"`
}

func (s *cpptService) Create(input *CpptCreate) (*Cppt, error) {

	now := time.Now()
	cppt := &Cppt{
		ID:                       now.Format("20060102150405"),
		KDInstalasi:              input.KDInstalasi,
		NamaInstalasi:            input.NamaInstalasi,
		NoRegistrasi:             input.NoRegistrasi,
		NoRm:                     input.NoRm,
		NamaPasien:               input.NamaPasien,
		KDUnitLayanan:            input.KDUnitLayanan,
		NamaUnitLayanan:          input.NamaUnitLayanan,
		PetugasMedis:             input.PetugasMedis,
		KDPetugasMedis:           input.KDPetugasMedis,
		NIKPetugasMedis:          input.NIKPetugasMedis,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		Subjective:               input.Subjective,
		Objective:                input.Objective,
		Assesment:                input.Assesment,
		KDDiagnosaPrimer:         input.KDDiagnosaPrimer,
		DiagnosaPrimer:           input.DiagnosaPrimer,
		DiagnosaPrimerTeks:       input.DiagnosaPrimerTeks,
		KDDiagnosaSekunder:       input.KDDiagnosaSekunder,
		DiagnosaSekunder:         input.DiagnosaSekunder,
		DiagnosaSekunderTeks:     input.DiagnosaSekunderTeks,
		KDDiagnosaSekunder2:      input.KDDiagnosaSekunder2,
		DiagnosaSekunder2:        input.DiagnosaSekunder2,
		DiagnosaSekunderTeks2:    input.DiagnosaSekunderTeks2,
		KDDiagnosaSekunder3:      input.KDDiagnosaSekunder3,
		DiagnosaSekunder3:        input.DiagnosaSekunder3,
		DiagnosaSekunderTeks3:    input.DiagnosaSekunderTeks3,
		KDDiagnosaSekunder4:      input.KDDiagnosaSekunder4,
		DiagnosaSekunder4:        input.DiagnosaSekunder4,
		DiagnosaSekunderTeks4:    input.DiagnosaSekunderTeks4,
		KDDiagnosaSekunder5:      input.KDDiagnosaSekunder5,
		DiagnosaSekunder5:        input.DiagnosaSekunder5,
		DiagnosaSekunderTeks5:    input.DiagnosaSekunderTeks5,
		TanggalCppt:              input.TanggalCppt,
		WaktuCppt:                input.WaktuCppt,
		Planning:                 input.Planning,
		InstruksiTenagaKesehatan: input.InstruksiTenagaKesehatan,
		TglCreated:               now.Format("02-01-2006"),
		TglLatestModified:        now.Format("02-01-2006"),
		ObjectiveSuhuTubuh:       input.ObjectiveSuhuTubuh,
		ObjectiveFrekuensiNapas:  input.ObjectiveFrekuensiNapas,
		ObjectiveDenyutJantung:   input.ObjectiveDenyutJantung,
		ObjectiveTekananDarah:    input.ObjectiveTekananDarah,
		ObjectiveFreeText:        input.ObjectiveFreeText,
	}

	if err := s.db.Create(cppt).Error; err != nil {
		return nil, err
	}

	return cppt, nil
}

func (s *cpptService) Update(input *CpptUpdate) (*Cppt, error) {

	updates := map[string]interface{}{
		"id":                         input.ID,
		"kd_instalasi":               input.KDInstalasi,
		"nama_instalasi":             input.NamaInstalasi,
		"no_registrasi":              input.NoRegistrasi,
		"no_rm":                      input.NoRm,
		"nama_pasien":                input.NamaPasien,
		"kd_unit_layanan":            input.KDUnitLayanan,
		"nama_unit_layanan":          input.NamaUnitLayanan,
		"petugas_medis":              input.PetugasMedis,
		"kd_petugas_medis":           input.KDPetugasMedis,
		"nik_petugas_medis":          input.NIKPetugasMedis,
		"nama_petugas_medis":         input.NamaPetugasMedis,
		"subjective":                 input.Subjective,
		"objective":                  input.Objective,
		"assesment":                  input.Assesment,
		"kd_diagnosa_primer":         input.KDDiagnosaPrimer,
		"diagnosa_primer":            input.DiagnosaPrimer,
		"diagnosa_primer_teks":       input.DiagnosaPrimerTeks,
		"kd_diagnosa_sekunder":       input.KDDiagnosaSekunder,
		"diagnosa_sekunder":          input.DiagnosaSekunder,
		"diagnosa_sekunder_teks":     input.DiagnosaSekunderTeks,
		"kd_diagnosa_sekunder2":      input.KDDiagnosaSekunder2,
		"diagnosa_sekunder2":         input.DiagnosaSekunder2,
		"diagnosa_sekunder_teks2":    input.DiagnosaSekunderTeks2,
		"kd_diagnosa_sekunder3":      input.KDDiagnosaSekunder3,
		"diagnosa_sekunder3":         input.DiagnosaSekunder3,
		"diagnosa_sekunder_teks3":    input.DiagnosaSekunderTeks3,
		"kd_diagnosa_sekunder4":      input.KDDiagnosaSekunder4,
		"diagnosa_sekunder4":         input.DiagnosaSekunder4,
		"diagnosa_sekunder_teks4":    input.DiagnosaSekunderTeks4,
		"kd_diagnosa_sekunder5":      input.KDDiagnosaSekunder5,
		"diagnosa_sekunder5":         input.DiagnosaSekunder5,
		"diagnosa_sekunder_teks5":    input.DiagnosaSekunderTeks5,
		"tanggal_cppt":               input.TanggalCppt,
		"waktu_cppt":                 input.WaktuCppt,
		"planning":                   input.Planning,
		"instruksi_tenaga_kesehatan": input.InstruksiTenagaKesehatan,
		"tgl_latest_modified":        time.Now().Format("02-01-2006"),
		"objective_suhu_tubuh":       input.ObjectiveSuhuTubuh,
		"objective_frekuensi_napas":  input.ObjectiveFrekuensiNapas,
		"objective_denyut_jantung":   input.ObjectiveDenyutJantung,
		"objective_tekanan_darah":    input.ObjectiveTekananDarah,
		"objective_free_text":        input.ObjectiveFreeText,
	}

	var cppt Cppt
	if err := s.db.Model(&Cppt{}).Where("id = ?", input.ID).Updates(updates).First(&cppt).Error; err != nil {
		return nil, err
	}

	return &cppt, nil
}

func (s *cpptService) UpdateEvaluasi(input *CpptEvaluasi) (*Cppt, error) {

	updates := map[string]interface{}{
		"id":                  input.ID,
		"evaluasi":            input.Evaluasi,
		"tgl_latest_modified": time.Now().Format("02-01-2006"),
	}

	var cppt Cppt
	if err := s.db.Model(&Cppt{}).Where("id = ?", input.ID).Updates(updates).First(&cppt).Error; err != nil {
		return nil, err
	}

	return &cppt, nil
}

func (s *cpptService) Delete(id string) error {
	return s.db.Delete(&Cppt{}, "id = ?", id).Error
}

func (s *cpptService) GetListAll(limit, offset, page int) (*ListResponse, error) {
	var cppt []Cppt
	var totalRow int64

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&Cppt{}).Count(&totalRow).Error; err != nil {
		return nil, err
	}

	query := s.db.Order("id asc")
	if err := query.Limit(limit).Offset(offset).Find(&cppt).Error; err != nil {
		return nil, err
	}

	return &ListResponse{
		Data:     cppt,
		TotalRow: totalRow,
	}, nil
}

func (s *cpptService) GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, tglCreated string, limit, offset, page int) ([]Cppt, int64, error) {
	var cppts []Cppt
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&Cppt{})

	if NoRegistrasi != "" {
		query = query.Where("no_registrasi = ?", NoRegistrasi)
	}
	if NIKPetugasMedis != "" {
		query = query.Where("nik_petugas_medis = ?", NIKPetugasMedis)
	}
	if NoRm != "" {
		query = query.Where("no_rm = ?", NoRm)
	}
	if KDInstalasi != "" {
		query = query.Where("kd_instalasi = ?", KDInstalasi)
	}
	if KDUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", KDUnitLayanan)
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
		Find(&cppts).Error

	if err != nil {
		return nil, 0, err
	}

	return cppts, totalRow, nil
}

func (s *cpptService) SendToRmById(id string) (*Cppt, error) {
	var cppt Cppt
	if err := s.db.Where("id = ?", id).First(&cppt).Error; err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"id":                         cppt.ID,
		"kd_instalasi":               cppt.KDInstalasi,
		"nama_instalasi":             cppt.NamaInstalasi,
		"no_registrasi":              cppt.NoRegistrasi,
		"no_rm":                      cppt.NoRm,
		"nama_pasien":                cppt.NamaPasien,
		"kd_unit_layanan":            cppt.KDUnitLayanan,
		"nama_unit_layanan":          cppt.NamaUnitLayanan,
		"petugas_medis":              cppt.PetugasMedis,
		"kd_petugas_medis":           cppt.KDPetugasMedis,
		"nik_petugas_medis":          cppt.NIKPetugasMedis,
		"nama_petugas_medis":         cppt.NamaPetugasMedis,
		"subjective":                 cppt.Subjective,
		"objective":                  cppt.Objective,
		"assesment":                  cppt.Assesment,
		"kd_diagnosa_primer":         cppt.KDDiagnosaPrimer,
		"diagnosa_primer":            cppt.DiagnosaPrimer,
		"kd_diagnosa_sekunder":       cppt.KDDiagnosaSekunder,
		"diagnosa_sekunder":          cppt.DiagnosaSekunder,
		"diagnosa_sekunder_teks":     cppt.DiagnosaSekunderTeks,
		"kd_diagnosa_sekunder2":      cppt.KDDiagnosaSekunder2,
		"diagnosa_sekunder2":         cppt.DiagnosaSekunder2,
		"diagnosa_sekunder_teks2":    cppt.DiagnosaSekunderTeks2,
		"kd_diagnosa_sekunder3":      cppt.KDDiagnosaSekunder3,
		"diagnosa_sekunder3":         cppt.DiagnosaSekunder3,
		"diagnosa_sekunder_teks3":    cppt.DiagnosaSekunderTeks3,
		"kd_diagnosa_sekunder4":      cppt.KDDiagnosaSekunder4,
		"diagnosa_sekunder4":         cppt.DiagnosaSekunder4,
		"diagnosa_sekunder_teks4":    cppt.DiagnosaSekunderTeks4,
		"kd_diagnosa_sekunder5":      cppt.KDDiagnosaSekunder5,
		"diagnosa_sekunder5":         cppt.DiagnosaSekunder5,
		"diagnosa_sekunder_teks5":    cppt.DiagnosaSekunderTeks5,
		"planning":                   cppt.Planning,
		"instruksi_tenaga_kesehatan": cppt.InstruksiTenagaKesehatan,
		"evaluasi":                   cppt.Evaluasi,
		"tanggal_cppt":               cppt.TanggalCppt,
		"waktu_cppt":                 cppt.WaktuCppt,
		"objective_suhu_tubuh":       cppt.ObjectiveSuhuTubuh,
		"objective_frekuensi_napas":  cppt.ObjectiveFrekuensiNapas,
		"objective_denyut_jantung":   cppt.ObjectiveDenyutJantung,
		"objective_tekanan_darah":    cppt.ObjectiveTekananDarah,
		"objective_free_text":        cppt.ObjectiveFreeText,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err_req := s.nc.Request("erm-cppt", dataJson, 500*time.Millisecond)
	if err_req != nil {
		return nil, fmt.Errorf("gagal update status publish: %v", err_req)
	}

	now := time.Now()
	if err := s.db.Model(&cppt).Updates(map[string]interface{}{
		"rm_published":        now.Format("02-01-2006"),
		"tgl_latest_modified": now.Format("02-01-2006"),
	}).Error; err != nil {
		return nil, fmt.Errorf("gagal update status publish: %v", err)
	}

	if err := s.db.Where("id = ?", id).First(&cppt).Error; err != nil {
		return nil, err
	}

	log.Printf("Berhasil publish cppt untuk ID: %s", id)
	return &cppt, nil
}

func (s *cpptService) RiwayatCppt(noRegistrasi, noRm string) ([]Cppt, error) {
	var cppts []Cppt

	// Cek apakah no_registrasi ada di database
	var exists bool
	if err := s.db.Model(&Cppt{}).
		Select("count(*) > 0").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&exists).Error; err != nil {
		return []Cppt{}, nil // Return array kosong jika terjadi error
	}

	if exists {
		// Jika no_registrasi ditemukan, ambil data dengan no_rm yang sama kecuali no_registrasi ini
		if err := s.db.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi).
			Order("tanggal_cppt DESC, waktu_cppt DESC").
			Find(&cppts).Error; err != nil {
			return []Cppt{}, nil // Return array kosong jika terjadi error
		}
	} else {
		// Jika no_registrasi tidak ditemukan, ambil semua data dengan no_rm tersebut
		if err := s.db.Where("no_rm = ?", noRm).
			Order("tanggal_cppt DESC, waktu_cppt DESC").
			Find(&cppts).Error; err != nil {
			return []Cppt{}, nil // Return array kosong jika terjadi error
		}
	}

	return cppts, nil
}
