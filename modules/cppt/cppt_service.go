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
	GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, TglCreated string, KdPetugasMedis int64, limit, offset, page int) ([]Cppt, int64, error)
	Create(data *CpptCreate) (*Cppt, error)
	Update(data *CpptUpdate) (*Cppt, error)
	UpdateDiagnosaPrimer(input *CpptEdit) (*Cppt, error)
	Delete(id string) error
	SendToRmById(string) (*Cppt, error)
	RiwayatCppt(noRegistrasi, noRm string, limit, offset, page int) ([]Cppt, int64, error)
	UpdateEvaluasi(input *CpptEvaluasi) (*Cppt, error)
	CreateDiagnosaSekunder(input *DiagnosaSekunderCreate) (*DiagnosaSekunder, error)
	CreateTindakanCpptDokter(input *TindakanCpptDokterCreate) (*TindakanCpptDokter, error)
	CreateDiagnosaSekunderPerawat(input *DiagnosaSekunderPerawatCreate) (*DiagnosaSekunderPerawat, error)
	CreateTindakanCpptPerawat(input *TindakanCpptPerawatCreate) (*TindakanCpptPerawat, error)
	DeleteDiagnosaSekunder(id string) error
	DeleteTindakanCpptDokter(id string) error
	DeleteDiagnosaSekunderPerawat(id string) error
	DeleteTindakanCpptPerawat(id string) error
	GetListDiagnosaAndTindakanDokter(noRegistrasi string) (map[string]interface{}, error)
	GetListDiagnosaAndTindakanPerawat(noRegistrasi string) (map[string]interface{}, error)
	UpdateDiagnosaSekunder(input *DiagnosaSekunderUpdate) (*DiagnosaSekunder, error)
	UpdateTindakanCpptDokter(input *TindakanCpptDokterUpdate) (*TindakanCpptDokter, error)
	UpdateDiagnosaSekunderPerawat(input *DiagnosaSekunderPerawatUpdate) (*DiagnosaSekunderPerawat, error)
	UpdateTindakanCpptPerawat(input *TindakanCpptPerawatUpdate) (*TindakanCpptPerawat, error)
	CreateDiagnosaSekunderRekamMedik(input *DiagnosaSekunderRekamMedikCreate) (*DiagnosaSekunderRekamMedik, error)
	CreateTindakanDokterRekamMedik(input *TindakanCpptDokterRekamMedikCreate) (*TindakanCpptDokterRekamMedik, error)
	UpdateDiagnosaSekunderRekamMedik(input *DiagnosaSekunderRekamMedikUpdate) (*DiagnosaSekunderRekamMedik, error)
	UpdateTindakanDokterRekamMedik(input *TindakanCpptDokterRekamMedikUpdate) (*TindakanCpptDokterRekamMedik, error)
	DeleteDiagnosaSekunderRekamMedik(id string) error
	DeleteTindakanDokterRekamMedik(id string) error
	GetListDiagnosaAndTindakanDokterRekamMedik(noRegistrasi string) (map[string]interface{}, error)
	UpdateCpptByOrderOperasi(input *UpdateCpptByOrderOperasi) (*Cppt, error)
	GetIcd10GroupedByKategoriRekamMedik(kdInstalasi string, bulan string) (map[string]interface{}, error)
	CreateDeskripsiTindakan(input *DeskripsiTindakanCreate) (*DeskripsiTindakan, error)
	GetListDeskripsiTindakan(limit, offset, page int) ([]DeskripsiTindakan, int64, error)
	GetDeskripsiTindakanByID(id string) (*DeskripsiTindakan, error)
	UpdateDeskripsiTindakan(input *DeskripsiTindakanUpdate) (*DeskripsiTindakan, error)
	DeleteDeskripsiTindakan(id string) error
	GetDeskripsiTindakanByIDTindakan(idTindakan string) ([]DeskripsiTindakan, error)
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
		TanggalPemeriksaan:       input.TanggalPemeriksaan,
		NomorOrderOperasi:        input.NomorOrderOperasi,
		Drps:                     input.Drps,
		Keterangan:               input.Keterangan,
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
		"tanggal_pemeriksaan":        input.TanggalPemeriksaan,
		"drps":                       input.Drps,
		"keterangan":                 input.Keterangan,
	}

	var cppt Cppt
	if err := s.db.Model(&Cppt{}).Where("id = ?", input.ID).Updates(updates).First(&cppt).Error; err != nil {
		return nil, err
	}

	return &cppt, nil
}

func (s *cpptService) UpdateDiagnosaPrimer(input *CpptEdit) (*Cppt, error) {
	updates := map[string]interface{}{
		"no_registrasi":        input.NoRegistrasi,
		"kd_diagnosa_primer":   input.KDDiagnosaPrimer,
		"diagnosa_primer":      input.DiagnosaPrimer,
		"diagnosa_primer_teks": input.DiagnosaPrimerTeks,
	}

	var cppt Cppt
	if err := s.db.Model(&Cppt{}).Where("no_registrasi = ?", input.NoRegistrasi).Updates(updates).First(&cppt).Error; err != nil {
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

	query := s.db.Order("id desc")
	if err := query.Limit(limit).Offset(offset).Find(&cppt).Error; err != nil {
		return nil, err
	}

	return &ListResponse{
		Data:     cppt,
		TotalRow: totalRow,
	}, nil
}

func (s *cpptService) GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, tglCreated string, KdPetugasMedis int64, limit, offset, page int) ([]Cppt, int64, error) {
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
		query = query.Where("tanggal_cppt = ?", tglCreated)
	}
	if KdPetugasMedis != 0 {
		query = query.Where("kd_petugas_medis = ?", KdPetugasMedis)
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
		"nomor_order_operasi":        cppt.NomorOrderOperasi,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err_req := s.nc.Request("cppt.update", dataJson, 500*time.Millisecond)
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

func (s *cpptService) RiwayatCppt(noRegistrasi, noRm string, limit, offset, page int) ([]Cppt, int64, error) {
	var cppts []Cppt
	var total int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	var exists bool
	if err := s.db.Model(&Cppt{}).
		Select("count(*) > 0").
		Where("no_registrasi = ?", noRegistrasi).
		Find(&exists).Error; err != nil {
		return []Cppt{}, 0, nil
	}

	var countQuery *gorm.DB
	if exists {
		countQuery = s.db.Model(&Cppt{}).Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else {
		countQuery = s.db.Model(&Cppt{}).Where("no_rm = ?", noRm)
	}

	if err := countQuery.Count(&total).Error; err != nil {
		return []Cppt{}, 0, nil
	}

	var dataQuery *gorm.DB
	if exists {
		dataQuery = s.db.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else {
		dataQuery = s.db.Where("no_rm = ?", noRm)
	}

	if err := dataQuery.Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&cppts).Error; err != nil {
		return []Cppt{}, 0, nil
	}

	return cppts, total, nil
}

func (s *cpptService) CreateDiagnosaSekunder(input *DiagnosaSekunderCreate) (*DiagnosaSekunder, error) {
	if input.Kategori == "primer" {
		var existing DiagnosaSekunder
		result := s.db.Where("noregistrasi = ? AND kategori = 'primer'", input.Noregistrasi).First(&existing)

		if result.Error == nil {
			updates := map[string]interface{}{
				"kd_icd_10":   input.KdICD_10,
				"nama_icd_10": input.NamaICD_10,
				"deskripsi":   input.Deskripsi,
			}

			if err := s.db.Model(&existing).Updates(updates).Error; err != nil {
				return nil, err
			}
			return &existing, nil
		}
	}

	now := time.Now()
	diagnosaSekunder := &DiagnosaSekunder{
		Id:           now.Format("20060102150405"),
		Noregistrasi: input.Noregistrasi,
		KdICD_10:     input.KdICD_10,
		NamaICD_10:   input.NamaICD_10,
		Deskripsi:    input.Deskripsi,
		Kategori:     input.Kategori,
	}

	if err := s.db.Create(diagnosaSekunder).Error; err != nil {
		return nil, err
	}

	return diagnosaSekunder, nil
}

func (s *cpptService) CreateTindakanCpptDokter(input *TindakanCpptDokterCreate) (*TindakanCpptDokter, error) {
	now := time.Now()
	tindakan := &TindakanCpptDokter{
		Id:           now.Format("20060102150405"),
		Noregistrasi: input.Noregistrasi,
		KdICD_9:      input.KdICD_9,
		NamaICD_9:    input.NamaICD_9,
		Deskripsi:    input.Deskripsi,
		Kategori:     input.Kategori,
	}

	if err := s.db.Create(tindakan).Error; err != nil {
		return nil, err
	}

	return tindakan, nil
}

func (s *cpptService) CreateDiagnosaSekunderPerawat(input *DiagnosaSekunderPerawatCreate) (*DiagnosaSekunderPerawat, error) {
	if input.Kategori == "primer" {
		var existing DiagnosaSekunderPerawat
		result := s.db.Where("noregistrasi = ? AND kategori = 'primer'", input.Noregistrasi).First(&existing)

		if result.Error == nil {
			updates := map[string]interface{}{
				"kd_skdi":   input.KdSkdi,
				"nama_skdi": input.NamaSkdi,
				"deskripsi": input.Deskripsi,
			}

			if err := s.db.Model(&existing).Updates(updates).Error; err != nil {
				return nil, err
			}
			return &existing, nil
		}
	}

	now := time.Now()
	diagnosaSekunderPerawat := &DiagnosaSekunderPerawat{
		Id:           now.Format("20060102150405"),
		Noregistrasi: input.Noregistrasi,
		KdSkdi:       input.KdSkdi,
		NamaSkdi:     input.NamaSkdi,
		Deskripsi:    input.Deskripsi,
		Kategori:     input.Kategori,
	}

	if err := s.db.Create(diagnosaSekunderPerawat).Error; err != nil {
		return nil, err
	}

	return diagnosaSekunderPerawat, nil
}

func (s *cpptService) CreateTindakanCpptPerawat(input *TindakanCpptPerawatCreate) (*TindakanCpptPerawat, error) {
	now := time.Now()
	tindakanPerawat := &TindakanCpptPerawat{
		Id:           now.Format("20060102150405"),
		Noregistrasi: input.Noregistrasi,
		KdSkdi:       input.KdSkdi,
		NamaSkdi:     input.NamaSkdi,
		Deskripsi:    input.Deskripsi,
	}

	if err := s.db.Create(tindakanPerawat).Error; err != nil {
		return nil, err
	}

	return tindakanPerawat, nil
}

func (s *cpptService) DeleteDiagnosaSekunder(id string) error {
	result := s.db.Exec("DELETE FROM erm.diagnosa_sekunder WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) DeleteTindakanCpptDokter(id string) error {
	result := s.db.Exec("DELETE FROM erm.tindakan_cppt_dokter WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) DeleteDiagnosaSekunderPerawat(id string) error {
	result := s.db.Exec("DELETE FROM erm.diagnosa_sekunder_perawat WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) DeleteTindakanCpptPerawat(id string) error {
	result := s.db.Exec("DELETE FROM erm.tindakan_cppt_perawat WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) GetListDiagnosaAndTindakanDokter(noRegistrasi string) (map[string]interface{}, error) {
	var diagnosa []DiagnosaSekunder
	var tindakan []TindakanCpptDokter

	if err := s.db.Where("noregistrasi = ?", noRegistrasi).Find(&diagnosa).Error; err != nil {
		return nil, err
	}

	if err := s.db.Where("noregistrasi = ?", noRegistrasi).Find(&tindakan).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"diagnosa_sekunder": diagnosa,
		"tindakan":          tindakan,
	}, nil
}

func (s *cpptService) GetListDiagnosaAndTindakanPerawat(noRegistrasi string) (map[string]interface{}, error) {
	var diagnosa []DiagnosaSekunderPerawat
	var tindakan []TindakanCpptPerawat

	if err := s.db.Where("noregistrasi = ?", noRegistrasi).Find(&diagnosa).Error; err != nil {
		return nil, err
	}

	if err := s.db.Where("noregistrasi = ?", noRegistrasi).Find(&tindakan).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"diagnosa_sekunder": diagnosa,
		"tindakan":          tindakan,
	}, nil
}

func (s *cpptService) UpdateDiagnosaSekunder(input *DiagnosaSekunderUpdate) (*DiagnosaSekunder, error) {
	var diagnosa DiagnosaSekunder
	if err := s.db.Where("id = ?", input.Id).First(&diagnosa).Error; err != nil {
		return nil, fmt.Errorf("diagnosa not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_icd_10":   input.KdICD_10,
		"nama_icd_10": input.NamaICD_10,
		"deskripsi":   input.Deskripsi,
		"kategori":    input.Kategori,
	}

	if err := s.db.Model(&diagnosa).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &diagnosa, nil
}

func (s *cpptService) UpdateTindakanCpptDokter(input *TindakanCpptDokterUpdate) (*TindakanCpptDokter, error) {
	var tindakan TindakanCpptDokter
	if err := s.db.Where("id = ?", input.Id).First(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("tindakan not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_icd_9":   input.KdICD_9,
		"nama_icd_9": input.NamaICD_9,
		"deskripsi":  input.Deskripsi,
		"kategori":   input.Kategori,
	}

	if err := s.db.Model(&tindakan).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *cpptService) UpdateDiagnosaSekunderPerawat(input *DiagnosaSekunderPerawatUpdate) (*DiagnosaSekunderPerawat, error) {
	var diagnosa DiagnosaSekunderPerawat
	if err := s.db.Where("id = ?", input.Id).First(&diagnosa).Error; err != nil {
		return nil, fmt.Errorf("diagnosa not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_skdi":   input.KdSkdi,
		"nama_skdi": input.NamaSkdi,
		"deskripsi": input.Deskripsi,
		"kategori":  input.Kategori,
	}

	if err := s.db.Model(&diagnosa).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &diagnosa, nil
}

func (s *cpptService) UpdateTindakanCpptPerawat(input *TindakanCpptPerawatUpdate) (*TindakanCpptPerawat, error) {
	var tindakan TindakanCpptPerawat
	if err := s.db.Where("id = ?", input.Id).First(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("tindakan not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_skdi":   input.KdSkdi,
		"nama_skdi": input.NamaSkdi,
		"deskripsi": input.Deskripsi,
	}

	if err := s.db.Model(&tindakan).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *cpptService) CreateDiagnosaSekunderRekamMedik(input *DiagnosaSekunderRekamMedikCreate) (*DiagnosaSekunderRekamMedik, error) {
	now := time.Now()
	diagnosaSekunder := &DiagnosaSekunderRekamMedik{
		Id:           now.Format("20060102150405"),
		NoRegistrasi: input.NoRegistrasi,
		KdICD_10:     input.KdICD_10,
		NamaICD_10:   input.NamaICD_10,
		Deskripsi:    input.Deskripsi,
		Kategori:     input.Kategori,
	}

	if err := s.db.Create(diagnosaSekunder).Error; err != nil {
		return nil, err
	}

	return diagnosaSekunder, nil
}

func (s *cpptService) CreateTindakanDokterRekamMedik(input *TindakanCpptDokterRekamMedikCreate) (*TindakanCpptDokterRekamMedik, error) {
	now := time.Now()
	tindakan := &TindakanCpptDokterRekamMedik{
		Id:           now.Format("20060102150405"),
		NoRegistrasi: input.NoRegistrasi,
		KdICD_9:      input.KdICD_9,
		NamaICD_9:    input.NamaICD_9,
		Deskripsi:    input.Deskripsi,
		Kategori:     input.Kategori,
	}

	if err := s.db.Create(tindakan).Error; err != nil {
		return nil, err
	}

	return tindakan, nil
}

func (s *cpptService) UpdateDiagnosaSekunderRekamMedik(input *DiagnosaSekunderRekamMedikUpdate) (*DiagnosaSekunderRekamMedik, error) {
	var diagnosa DiagnosaSekunderRekamMedik
	if err := s.db.Where("id = ?", input.Id).First(&diagnosa).Error; err != nil {
		return nil, fmt.Errorf("diagnosa not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_icd_10":   input.KdICD_10,
		"nama_icd_10": input.NamaICD_10,
		"deskripsi":   input.Deskripsi,
		"kategori":    input.Kategori,
	}

	if err := s.db.Model(&diagnosa).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &diagnosa, nil
}

func (s *cpptService) UpdateTindakanDokterRekamMedik(input *TindakanCpptDokterRekamMedikUpdate) (*TindakanCpptDokterRekamMedik, error) {
	var tindakan TindakanCpptDokterRekamMedik
	if err := s.db.Where("id = ?", input.Id).First(&tindakan).Error; err != nil {
		return nil, fmt.Errorf("tindakan not found: %v", err)
	}

	updates := map[string]interface{}{
		"kd_icd_9":   input.KdICD_9,
		"nama_icd_9": input.NamaICD_9,
		"deskripsi":  input.Deskripsi,
		"kategori":   input.Kategori,
	}

	if err := s.db.Model(&tindakan).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *cpptService) DeleteDiagnosaSekunderRekamMedik(id string) error {
	result := s.db.Exec("DELETE FROM erm.diagnosa_sekunder_rekam_medik WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) DeleteTindakanDokterRekamMedik(id string) error {
	result := s.db.Exec("DELETE FROM erm.tindakan_cppt_dokter_rekam_medik WHERE id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with id: %s", id)
	}
	return nil
}

func (s *cpptService) GetListDiagnosaAndTindakanDokterRekamMedik(noRegistrasi string) (map[string]interface{}, error) {
	var diagnosa []DiagnosaSekunderRekamMedik
	var tindakan []TindakanCpptDokterRekamMedik

	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&diagnosa).Error; err != nil {
		return nil, err
	}

	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&tindakan).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"diagnosa_sekunder": diagnosa,
		"tindakan":          tindakan,
	}, nil
}

func (s *cpptService) UpdateCpptByOrderOperasi(input *UpdateCpptByOrderOperasi) (*Cppt, error) {
	updates := map[string]interface{}{
		"planning":            input.Planning,
		"tgl_latest_modified": time.Now().Format("02-01-2006"),
	}

	var cppt Cppt
	if err := s.db.Model(&Cppt{}).Where("nomor_order_operasi = ?", input.NomorOrderOperasi).Updates(updates).First(&cppt).Error; err != nil {
		return nil, err
	}

	return &cppt, nil
}

func (s *cpptService) GetIcd10GroupedByKategoriRekamMedik(kdInstalasi string, bulan string) (map[string]interface{}, error) {
	var diagnosaRekamMedik []DiagnosaSekunderRekamMedik

	query := s.db.Model(&DiagnosaSekunderRekamMedik{})

	if kdInstalasi == "1" {
		query = query.Joins(`
			JOIN erm.cppt ON erm.diagnosa_sekunder_rekam_medik.no_registrasi = erm.cppt.no_registrasi
			LEFT JOIN erm.pasien_rawat_jalan prj ON erm.cppt.no_registrasi = prj.no_registrasi
			LEFT JOIN erm.pasien_hemodialisa ph ON erm.cppt.no_registrasi = ph.no_registrasi
			LEFT JOIN erm.pasien_kemoterapi pk ON erm.cppt.no_registrasi = pk.no_registrasi
			LEFT JOIN erm.pasien_rehabilitasi_medis prm ON erm.cppt.no_registrasi = prm.no_registrasi
			LEFT JOIN erm.pasien_radioterapi pr ON erm.cppt.no_registrasi = pr.no_registrasi
			LEFT JOIN erm.pasien_igd pig ON erm.cppt.no_registrasi = pig.no_registrasi
		`)
		query = query.Where("erm.cppt.kd_instalasi = ?", kdInstalasi)
	} else if kdInstalasi == "2" {
		query = query.Joins(`
			JOIN erm.cppt ON erm.diagnosa_sekunder_rekam_medik.no_registrasi = erm.cppt.no_registrasi
			LEFT JOIN erm.pasien_rawat_inap pri ON erm.cppt.no_registrasi = pri.no_registrasi
		`)
		query = query.Where("erm.cppt.kd_instalasi = ?", kdInstalasi)
	} else {
		query = query.Joins("JOIN erm.cppt ON erm.diagnosa_sekunder_rekam_medik.no_registrasi = erm.cppt.no_registrasi")
		if kdInstalasi != "" {
			query = query.Where("erm.cppt.kd_instalasi = ?", kdInstalasi)
		}
	}

	if bulan != "" {
		if kdInstalasi == "1" {
			query = query.Where(`
				(SUBSTRING(prj.tanggal_registrasi, 4, 7) = ? OR 
				 SUBSTRING(ph.tanggal_registrasi, 4, 7) = ? OR 
				 SUBSTRING(pk.tanggal_registrasi, 4, 7) = ? OR 
				 SUBSTRING(prm.tanggal_registrasi, 4, 7) = ? OR 
				 SUBSTRING(pr.tanggal_registrasi, 4, 7) = ? OR 
				 SUBSTRING(pig.tanggal_registrasi, 4, 7) = ?)`,
				bulan, bulan, bulan, bulan, bulan, bulan)
		} else if kdInstalasi == "2" {
			query = query.Where("SUBSTRING(pri.tanggal_registrasi, 4, 7) = ?", bulan)
		} else {
			query = query.Where("SUBSTRING(erm.cppt.tanggal_cppt, 4, 7) = ?", bulan)
		}
	}

	if err := query.Find(&diagnosaRekamMedik).Error; err != nil {
		return nil, err
	}

	uniqueIcd10 := make(map[string]bool)

	for _, diagnosa := range diagnosaRekamMedik {
		if diagnosa.KdICD_10 != "" {
			uniqueIcd10[diagnosa.KdICD_10] = true
		}
	}

	var allIcd10 []string
	for icd10 := range uniqueIcd10 {
		allIcd10 = append(allIcd10, icd10)
	}

	return map[string]interface{}{
		"kd_icd_10": allIcd10,
	}, nil
}

func (s *cpptService) CreateDeskripsiTindakan(input *DeskripsiTindakanCreate) (*DeskripsiTindakan, error) {
	now := time.Now()
	deskripsiTindakan := &DeskripsiTindakan{
		Id:           now.Format("20060102150405"),
		Deskripsi:    input.Deskripsi,
		IDTindakan:   input.IDTindakan,
		NoRegistrasi: input.NoRegistrasi,
	}

	if err := s.db.Create(deskripsiTindakan).Error; err != nil {
		return nil, err
	}

	return deskripsiTindakan, nil
}

func (s *cpptService) GetListDeskripsiTindakan(limit, offset, page int) ([]DeskripsiTindakan, int64, error) {
	var deskripsiTindakan []DeskripsiTindakan
	var total int64

	if err := s.db.Model(&DeskripsiTindakan{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.Limit(limit).Offset(offset).Find(&deskripsiTindakan).Error; err != nil {
		return nil, 0, err
	}

	return deskripsiTindakan, total, nil
}

func (s *cpptService) GetDeskripsiTindakanByID(id string) (*DeskripsiTindakan, error) {
	var deskripsiTindakan DeskripsiTindakan

	if err := s.db.Where("id = ?", id).First(&deskripsiTindakan).Error; err != nil {
		return nil, err
	}

	return &deskripsiTindakan, nil
}

func (s *cpptService) UpdateDeskripsiTindakan(input *DeskripsiTindakanUpdate) (*DeskripsiTindakan, error) {
	var deskripsiTindakan DeskripsiTindakan

	if err := s.db.Where("id = ?", input.Id).First(&deskripsiTindakan).Error; err != nil {
		return nil, err
	}

	deskripsiTindakan.Deskripsi = input.Deskripsi
	deskripsiTindakan.IDTindakan = input.IDTindakan
	deskripsiTindakan.NoRegistrasi = input.NoRegistrasi

	if err := s.db.Updates(&deskripsiTindakan).Error; err != nil {
		return nil, err
	}

	return &deskripsiTindakan, nil
}

func (s *cpptService) DeleteDeskripsiTindakan(id string) error {
	return s.db.Where("id = ?", id).Delete(&DeskripsiTindakan{}).Error
}

func (s *cpptService) GetDeskripsiTindakanByIDTindakan(idTindakan string) ([]DeskripsiTindakan, error) {
	var deskripsiTindakan []DeskripsiTindakan

	if err := s.db.Where("id_tindakan = ?", idTindakan).Find(&deskripsiTindakan).Error; err != nil {
		return nil, err
	}

	return deskripsiTindakan, nil
}
