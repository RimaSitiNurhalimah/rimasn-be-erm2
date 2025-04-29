package pasieninsentivecare

import (
	"be-erm/modules/simrs_client"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienInsentiveCareService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, kdDokterInsentifCare int64, kdDokterDpjpInsentifCare string) ([]PasienInsentiveCare, int64, error)
	UpdateStatus(noRegistrasi string, status PasienInsentiveCareStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, kdDokterInsentifCare int64, kdDokterDpjpInsentifCare string) ([]PasienInsentiveCare, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienInsentiveCare, error)
	SendStatus(noRegistrasi string) error
}

type pasienInsentiveCareService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienInsentiveCareService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienInsentiveCareService {
	return &pasienInsentiveCareService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienInsentiveCareService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, kdDokterInsentifCare int64, kdDokterDpjpInsentifCare string) ([]PasienInsentiveCare, int64, error) {
	var pasienInsentiveCare []PasienInsentiveCare
	var totalRow int64

	baseQuery := s.db.Model(&PasienInsentiveCare{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdDokterInsentifCare > 0 {
		baseQuery = baseQuery.Where("kd_dokter_insentif_care = ?", kdDokterInsentifCare)
	}
	if kdDokterDpjpInsentifCare != "" {
		baseQuery = baseQuery.Where("kd_dokter_dpjp_insentif_care = ?", kdDokterDpjpInsentifCare)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("kd_instalasi = ?", kdInstalasi)
	}

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
		pasien_insentive_care.*,
		(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_insentive_care.no_registrasi) as cppt,
		(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_insentive_care.no_registrasi) as order_radiologi,
		(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_insentive_care.no_registrasi) as order_lab,
		(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_insentive_care.no_registrasi) as order_obat,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_insentive_care.no_registrasi) as diagnosa_dokter,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_insentive_care.no_registrasi) as diagnosa_perawat,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_insentive_care.no_registrasi) as tindakan_cppt_dokter,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_insentive_care.no_registrasi) as tindakan_cppt_perawat,
		(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_insentive_care.no_registrasi) as order_bhp,
		(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_insentive_care.no_registrasi) as order_amhp,
		(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_insentive_care.no_registrasi) as tindakan,
		(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_insentive_care.no_registrasi) as asesmen_awal_medis,
		GREATEST(
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_insentive_care.no_registrasi),
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_insentive_care.no_registrasi)
		) as koding
		`).
		Where("status_selesai_layanan = ?", false)

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienInsentiveCare).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienInsentiveCare, totalRow, nil
}

func (s *pasienInsentiveCareService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, kdDokterInsentifCare int64, kdDokterDpjpInsentifCare string) ([]PasienInsentiveCare, int64, error) {
	var pasienInsentiveCare []PasienInsentiveCare
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienInsentiveCare{}).
		Select(`
	pasien_insentive_care.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_insentive_care.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_insentive_care.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_insentive_care.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_insentive_care.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_insentive_care.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_insentive_care.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_insentive_care.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_insentive_care.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_insentive_care.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_insentive_care.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_insentive_care.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_insentive_care.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_insentive_care.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_insentive_care.no_registrasi)
	) as koding
	`).Where("status_selesai_layanan = ?", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter = ?", dokter)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kdDokterInsentifCare > 0 {
		query = query.Where("kd_dokter_insentif_care = ?", kdDokterInsentifCare)
	}
	if kdDokterDpjpInsentifCare != "" {
		query = query.Where("kd_dokter_dpjp_insentif_care = ?", kdDokterDpjpInsentifCare)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienInsentiveCare).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienInsentiveCare, totalRow, nil
}

func (s *pasienInsentiveCareService) UpdateStatus(noRegistrasi string, status PasienInsentiveCareStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	updates := map[string]interface{}{
		"status_selesai_layanan": true,
		"waktu_selesai_layanan":  time.Now().Format("2006-01-02 15:04:05"),
		"tanggal_pulang":         status.TanggalPulang,
		"nomor_surat_meninggal":  status.NomorSuratMeninggal,
		"tanggal_meninggal":      status.TanggalMeninggal,
		"nomor_lp":               status.NomorLp,
		"keterangan":             status.Keterangan,
		"sebab_meninggal":        status.SebabMeninggal,
		"status_pulang":          status.StatusPulang,
	}

	result := s.db.Model(&PasienInsentiveCare{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status pasien_insentive_care: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan di pasien_insentive_care", noRegistrasi)
	}

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_hemodialisa",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_radioterapi",
		"erm.pasien_igd",
		"erm.pasien_mcu",
		"erm.pasien_konsul",
	}

	for _, table := range tables {
		result := s.db.Table(table).
			Where("no_registrasi = ?", noRegistrasi).
			Updates(map[string]interface{}{
				"status_selesai_layanan": true,
				"waktu_selesai_layanan":  time.Now().Format("2006-01-02 15:04:05"),
				"tanggal_pulang":         status.TanggalPulang,
				"nomor_surat_meninggal":  status.NomorSuratMeninggal,
				"tanggal_meninggal":      status.TanggalMeninggal,
				"nomor_lp":               status.NomorLp,
				"keterangan":             status.Keterangan,
				"sebab_meninggal":        status.SebabMeninggal,
				"status_pulang":          status.StatusPulang,
			})

		if result.Error != nil {
			return fmt.Errorf("gagal mengupdate status di tabel %s: %v", table, result.Error)
		}
	}

	return nil
}

func (s *pasienInsentiveCareService) GetByNoRegistrasi(noRegistrasi string) (*PasienInsentiveCare, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienInsentiveCare
	err := s.db.Model(&PasienInsentiveCare{}).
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

func (s *pasienInsentiveCareService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienInsentiveCare
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienInsentiveCareStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("pasien.insentive.care.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.insentive.care.status: %v", err)
	}

	return nil
}
