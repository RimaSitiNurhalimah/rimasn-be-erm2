package pasienhemodialisa

import (
	"be-erm/modules/simrs_client"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienHemodialisaService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string) ([]PasienHemodialisa, int64, int64, int64, int64, int64, error)
	UpdateStatus(noRegistrasi string, status PasienHemodialisaStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string) ([]PasienHemodialisa, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienHemodialisa, error)
	SendStatus(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string) ([]PasienHemodialisa, int64, int64, int64, int64, int64, error)
}

type pasienHemodialisaService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienHemodialisaService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienHemodialisaService {
	return &pasienHemodialisaService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienHemodialisaService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string) ([]PasienHemodialisa, int64, int64, int64, int64, int64, error) {
	var pasienHemodialisa []PasienHemodialisa
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Base query for all counts
	baseQuery := s.db.Model(&PasienHemodialisa{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if search != "" {
		baseQuery = baseQuery.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string
	if kdUnitLayanan != "" {
		// Split the kdUnitLayanan string by comma and create an array of values
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		// Trim spaces from each value
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		baseQuery = baseQuery.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}
	if kdInstalasi != "" {
		baseQuery = baseQuery.Where("kd_instalasi = ?", kdInstalasi)
	}

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	// Handle date filtering
	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	// Count today's total
	todayQuery := baseQuery.Session(&gorm.Session{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	// Count belum konfirmasi
	belumKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	// Count sudah konfirmasi
	sudahKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ?", true).Count(&sudahKonfirmasi)

	// Count selesai
	selesaiQuery := baseQuery.Session(&gorm.Session{})
	selesaiQuery.Where("status_selesai_layanan = ? AND status_kedatangan = ?", true, true).Count(&selesai)

	// Main query for list
	query := baseQuery.Session(&gorm.Session{}).
		Select(`
	erm.pasien_hemodialisa.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi)
	) as koding
`).
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ?", false)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienHemodialisa).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	for i := range pasienHemodialisa {
		billingResp, err := s.simrs.GetBillingStatus(pasienHemodialisa[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienHemodialisa[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienHemodialisa[i].StatusBilling = "lengkap"
			} else {
				pasienHemodialisa[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienHemodialisa[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienHemodialisa, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienHemodialisaService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string) ([]PasienHemodialisa, int64, error) {
	var pasienHemodialisa []PasienHemodialisa
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Build base query with all filters
	query := s.db.Model(&PasienHemodialisa{}).
		Select(`
	erm.pasien_hemodialisa.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi)
	) as koding
`).Where("status_selesai_layanan = ?", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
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
	if caraBayar != "" {
		query = query.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("no_registrasi asc").Find(&pasienHemodialisa).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienHemodialisa {
		billingResp, err := s.simrs.GetBillingStatus(pasienHemodialisa[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienHemodialisa[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienHemodialisa[i].StatusBilling = "lengkap"
			} else {
				pasienHemodialisa[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienHemodialisa[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienHemodialisa, totalRow, nil
}

func (s *pasienHemodialisaService) UpdateStatus(noRegistrasi string, status PasienHemodialisaStatus) error {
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

	result := s.db.Model(&PasienHemodialisa{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}
	return nil
}

func (s *pasienHemodialisaService) GetByNoRegistrasi(noRegistrasi string) (*PasienHemodialisa, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienHemodialisa
	err := s.db.Model(&PasienHemodialisa{}).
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

func (s *pasienHemodialisaService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienHemodialisa
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienHemodialisaStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("pasien.hemodialisa.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke pasien.hemodialisa.status: %v", err)
	}

	return nil
}

func (s *pasienHemodialisaService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string) ([]PasienHemodialisa, int64, int64, int64, int64, int64, error) {
	var pasienHemodialisa []PasienHemodialisa
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	// Base query for all counts
	baseQuery := s.db.Model(&PasienHemodialisa{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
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

	if caraBayar != "" {
		baseQuery = baseQuery.Where("LOWER(cara_bayar) = ?", strings.ToLower(caraBayar))
	}

	// Handle date filtering
	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	// Count today's total
	todayQuery := baseQuery.Session(&gorm.Session{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	// Count belum konfirmasi
	belumKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	// Count sudah konfirmasi
	sudahKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ?", true).Count(&sudahKonfirmasi)

	// Count selesai
	selesaiQuery := baseQuery.Session(&gorm.Session{})
	selesaiQuery.Where("status_selesai_layanan = ? AND status_kedatangan = ?", true, true).Count(&selesai)

	// Main query for list
	query := baseQuery.Session(&gorm.Session{}).
		Select(`
	erm.pasien_hemodialisa.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = erm.pasien_hemodialisa.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = erm.pasien_hemodialisa.no_registrasi)
	) as koding
`).
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("tanggal_registrasi asc, jam_masuk asc").Find(&pasienHemodialisa).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	for i := range pasienHemodialisa {
		billingResp, err := s.simrs.GetBillingStatus(pasienHemodialisa[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienHemodialisa[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienHemodialisa[i].StatusBilling = "lengkap"
			} else {
				pasienHemodialisa[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienHemodialisa[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienHemodialisa, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}
