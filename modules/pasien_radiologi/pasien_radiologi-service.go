package pasienradiologi

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadiologiService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string) ([]PasienRadiologi, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string) ([]PasienRadiologi, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRadiologi, error)
	SendStatus(noRegistrasi string) error
}

type pasienRadiologiService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRadiologiService(db *gorm.DB, nc *nats.Conn) PasienRadiologiService {
	return &pasienRadiologiService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRadiologiService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string) ([]PasienRadiologi, int64, error) {
	var pasienRadiologi []PasienRadiologi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRadiologi{}).
		Select(`
		pasien_radiologi.*,
		(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_radiologi.no_registrasi) as cppt,
		(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_radiologi.no_registrasi) as order_radiologi,
		(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_radiologi.no_registrasi) as order_lab,
		(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_radiologi.no_registrasi) as order_obat,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_radiologi.no_registrasi) as diagnosa_dokter,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_radiologi.no_registrasi) as diagnosa_perawat,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_radiologi.no_registrasi) as tindakan_cppt_dokter,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_radiologi.no_registrasi) as tindakan_cppt_perawat,
		(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_radiologi.no_registrasi) as order_bhp,
		(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_radiologi.no_registrasi) as order_amhp,
		(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_radiologi.no_registrasi) as tindakan,
		GREATEST(
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_radiologi.no_registrasi),
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_radiologi.no_registrasi)
		) as koding

	`).
		Where("status_selesai_layanan = ? AND status_kedatangan = ?", false, true)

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
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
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

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienRadiologi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadiologi, totalRow, nil
}

func (s *pasienRadiologiService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string) ([]PasienRadiologi, int64, error) {
	var pasienRadiologi []PasienRadiologi
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Build base query with all filters
	query := s.db.Model(&PasienRadiologi{}).
		Select(`
	pasien_radiologi.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_radiologi.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_radiologi.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_radiologi.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_radiologi.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_radiologi.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_radiologi.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_radiologi.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_radiologi.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_radiologi.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_radiologi.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_radiologi.no_registrasi) as tindakan,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_radiologi.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_radiologi.no_registrasi)
	) as koding

`).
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
	if kdUnitLayanan != "" {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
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

	err = query.Order("no_registrasi asc").Find(&pasienRadiologi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadiologi, totalRow, nil
}

func (s *pasienRadiologiService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRadiologi{}).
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

func (s *pasienRadiologiService) GetByNoRegistrasi(noRegistrasi string) (*PasienRadiologi, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadiologi
	err := s.db.Model(&PasienRadiologi{}).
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

func (s *pasienRadiologiService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadiologi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRadiologiStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("pasien.radiologi.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.radiologi.status: %v", err)
	}

	return nil
}
