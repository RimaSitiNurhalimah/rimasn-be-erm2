package pasienrawatinap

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

type PasienRawatInapService interface {
	GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatInap, int64, int64, int64, int64, int64, error)
	GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error)
	UpdateStatus(noRegistrasi string, status PasienRawatInapStatus) error
	GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, statusLayanan string) ([]PasienRawatInap, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error)
	SendStatus(noRegistrasi string) error
	GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatInap, int64, error)
	BukaLayanan(noRegistrasi string) error
	BatalLayanan(noRegistrasi string) error
	SelesaiLayanan(noRegistrasi string) error
	GetByNoReferensi(noReferensi string) (*PasienRawatInap, error)
}

type pasienRawatInapService struct {
	db    *gorm.DB
	nc    *nats.Conn
	simrs *simrs_client.Client
}

func NewPasienRawatInapService(db *gorm.DB, nc *nats.Conn, simrs *simrs_client.Client) PasienRawatInapService {
	return &pasienRawatInapService{
		db:    db,
		nc:    nc,
		simrs: simrs,
	}
}

func (s *pasienRawatInapService) GetList(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatInap, int64, int64, int64, int64, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienRawatInap{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		baseQuery = baseQuery.Where("kd_ruangan = ?", kd_ruangan)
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

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return nil, 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	todayQuery := baseQuery.Session(&gorm.Session{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	belumKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	sudahKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ?", true).Count(&sudahKonfirmasi)

	selesaiQuery := baseQuery.Session(&gorm.Session{})
	selesaiQuery.Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true).Count(&selesai)

	query := baseQuery.Session(&gorm.Session{}).
		Select(`
			pasien_rawat_inap.*,
			(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_inap.no_registrasi) as cppt,
			(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_inap.no_registrasi) as order_radiologi,
			(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_inap.no_registrasi) as order_lab,
			(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_inap.no_registrasi) as order_obat,
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_inap.no_registrasi) as diagnosa_dokter,
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_inap.no_registrasi) as diagnosa_perawat,
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_inap.no_registrasi) as tindakan_cppt_dokter,
			(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_inap.no_registrasi) as tindakan_cppt_perawat,
			(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_inap.no_registrasi) as order_bhp,
			(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_inap.no_registrasi) as order_amhp,
			(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_inap.no_registrasi) as tindakan,
			(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_inap.no_registrasi) as asesmen_awal_medis,
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi)
			) as koding
		`)

	query = query.Where("status_kedatangan = ?", true)

	// if statusSelesaiLayanan != nil {
	// 	if *statusSelesaiLayanan == true {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", true, "selesai")
	// 	} else if *statusSelesaiLayanan == false {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", false, "proses")
	// 	}
	// }

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Order("created_at ASC").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	for i := range pasienRawatInap {
		billingResp, err := s.simrs.GetBillingStatus(pasienRawatInap[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRawatInap[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRawatInap[i].StatusBilling = "lengkap"
			} else {
				pasienRawatInap[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRawatInap[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRawatInap, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRawatInapService) GetCount(kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) (int64, int64, int64, int64, int64, error) {
	var totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai int64

	baseQuery := s.db.Model(&PasienRawatInap{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		baseQuery = baseQuery.Where("kd_ruangan = ?", kd_ruangan)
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

	if tanggalRegistrasi != "" {
		baseQuery = baseQuery.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	} else if tanggalAwal != "" || tanggalAkhir != "" {
		if tanggalAwal == "" || tanggalAkhir == "" {
			return 0, 0, 0, 0, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}
		baseQuery = baseQuery.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			tanggalAwal, tanggalAkhir)
	}

	todayQuery := baseQuery.Session(&gorm.Session{})
	todayQuery.Where("tanggal_registrasi = ?", time.Now().Format("02-01-2006")).Count(&totalToday)

	belumKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	belumKonfirmasiQuery.Where("status_kedatangan = ?", false).Count(&belumKonfirmasi)

	sudahKonfirmasiQuery := baseQuery.Session(&gorm.Session{})
	sudahKonfirmasiQuery.Where("status_kedatangan = ?", true).Count(&sudahKonfirmasi)

	selesaiQuery := baseQuery.Session(&gorm.Session{})
	selesaiQuery.Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true).Count(&selesai)

	query := baseQuery.Session(&gorm.Session{}).
		Where("status_kedatangan = ?", true)

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	} else {
		query = query.Where("status_selesai_layanan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", false, "batal")
	}

	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}

	err := query.Count(&totalRow).Error
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	return totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, nil
}

func (s *pasienRawatInapService) GetListSelesaiLayanan(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, caraBayar string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, statusLayanan string) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRawatInap{}).
		Select(`
	pasien_rawat_inap.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_inap.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_inap.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_inap.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_inap.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_inap.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_inap.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_inap.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_inap.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_inap.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_inap.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_inap.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_inap.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi)
	) as koding
`).Where("(status_selesai_layanan = ? OR status_layanan = ?) AND status_kedatangan = ?", true, "selesai", true)

	if kdDokter > 0 {
		query = query.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		query = query.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if statusLayanan != "" {
		query = query.Where("status_layanan = ?", statusLayanan)
	}
	if kdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		query = query.Where("kd_ruangan = ?", kd_ruangan)
	}
	if search != "" {
		query = query.Where("LOWER(nama_pasien) LIKE LOWER(?) OR no_rm LIKE ? OR no_registrasi LIKE ? OR kode_booking LIKE ? OR LOWER(nomor_antrian_poli) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var kdUnitLayananArray []string

	if kdUnitLayanan != "" {
		// Split the KDUnitLayanan string by comma and create an array of values
		kdUnitLayananArray = strings.Split(kdUnitLayanan, ",")
		// Trim spaces from each value
		for i, v := range kdUnitLayananArray {
			kdUnitLayananArray[i] = strings.TrimSpace(v)
		}
		query = query.Where("kd_unit_layanan IN ?", kdUnitLayananArray)
	}

	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	// if statusSelesaiLayanan != nil {
	// 	if *statusSelesaiLayanan == true {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", true, "selesai")
	// 	} else if *statusSelesaiLayanan == false {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", false, "proses")
	// 	}
	// }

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

	err = query.Order("created_at asc").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRawatInap {
		billingResp, err := s.simrs.GetBillingStatus(pasienRawatInap[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRawatInap[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRawatInap[i].StatusBilling = "lengkap"
			} else {
				pasienRawatInap[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRawatInap[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) UpdateStatus(noRegistrasi string, status PasienRawatInapStatus) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if status.TanggalPulang == "" {
		return fmt.Errorf("tanggal pulang tidak boleh kosong")
	}

	// Ambil data pasien terlebih dahulu untuk mengecek waktu_selesai_layanan
	var pasien PasienRawatInap
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	// Cek apakah waktu_selesai_layanan sudah ada di database
	waktuSelesai := time.Now().Format("2006-01-02 15:04:05")
	updates := map[string]interface{}{
		"status_selesai_layanan": true,
		"tanggal_pulang":         status.TanggalPulang,
		"nomor_surat_meninggal":  status.NomorSuratMeninggal,
		"tanggal_meninggal":      status.TanggalMeninggal,
		"nomor_lp":               status.NomorLp,
		"keterangan":             status.Keterangan,
		"sebab_meninggal":        status.SebabMeninggal,
		"status_pulang":          status.StatusPulang,
		"status_layanan":         "selesai",
		"selesai_dengan":         status.SelesaiDengan,
	}

	// Hanya update waktu_selesai_layanan jika belum ada di database
	if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
		updates["waktu_selesai_layanan"] = waktuSelesai
		log.Printf("[INFO] Update waktu_selesai_layanan untuk no_registrasi %s: %s", noRegistrasi, waktuSelesai)
	} else {
		log.Printf("[INFO] Skip update waktu_selesai_layanan untuk no_registrasi %s karena sudah ada: %s", noRegistrasi, pasien.WaktuSelesaiLayanan)
	}

	result := s.db.Model(&PasienRawatInap{}).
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

func (s *pasienRawatInapService) GetByNoRegistrasi(noRegistrasi string) (*PasienRawatInap, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	err := s.db.Model(&PasienRawatInap{}).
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

func (s *pasienRawatInapService) SendStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	pasien, err := s.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	payload := PasienRawatInapStatus{
		NoRegistrasi:         pasien.NoRegistrasi,
		StatusSelesaiLayanan: pasien.StatusSelesaiLayanan,
		KdGedung:             pasien.KdGedung,
		Gedung:               pasien.Gedung,
		KdRuangan:            pasien.KdRuangan,
		Ruangan:              pasien.Ruangan,
		KdKategoriKamar:      pasien.KdKategoriKamar,
		KategoriKamar:        pasien.KategoriKamar,
		KdKamar:              pasien.KdKamar,
		Kamar:                pasien.Kamar,
		KdBed:                pasien.KdBed,
		Bed:                  pasien.Bed,
		WaktuSelesaiLayanan:  pasien.WaktuSelesaiLayanan,
		StatusLayanan:        pasien.StatusLayanan,
		TanggalPulang:        pasien.TanggalPulang,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("rawat.inap.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke rawat.inap.status: %v", err)
	}

	_, err = s.nc.Request("riwayat.kunjungan.status.pulang", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status pulang ke riwayat.kunjungan.status.pulang: %v", err)
	}

	return nil
}

func (s *pasienRawatInapService) GetListKhususCasemix(limit, offset, page int, kdDokter int64, dokter, kdDokterBpjs, search string, kd_ruangan int, kdUnitLayanan, kdInstalasi, tanggalRegistrasi string, tanggalAwal, tanggalAkhir string, statusSelesaiLayanan *bool, caraBayar string, statusLayanan string) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	baseQuery := s.db.Model(&PasienRawatInap{})
	if kdDokter > 0 {
		baseQuery = baseQuery.Where("kd_dokter = ?", kdDokter)
	}
	if dokter != "" {
		baseQuery = baseQuery.Where("dokter ILIKE ?", "%"+dokter+"%")
	}
	if kdDokterBpjs != "" {
		baseQuery = baseQuery.Where("kd_dokter_bpjs = ?", kdDokterBpjs)
	}
	if kd_ruangan > 0 {
		baseQuery = baseQuery.Where("kd_ruangan = ?", kd_ruangan)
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

	if statusLayanan != "" {
		baseQuery = baseQuery.Where("status_layanan = ?", statusLayanan)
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
			pasien_rawat_inap.*,
			GREATEST(
				(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi),
				(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_inap.no_registrasi)
			) as koding
		`)

	query = query.Where("status_kedatangan = ? AND (status_layanan != ? OR status_layanan IS NULL OR status_layanan = '' OR status_layanan = 'proses')", true, "batal")

	// if statusSelesaiLayanan != nil {
	// 	if *statusSelesaiLayanan == true {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", true, "selesai")
	// 	} else if *statusSelesaiLayanan == false {
	// 		query = query.Where("status_selesai_layanan = ? AND status_layanan = ?", false, "proses")
	// 	}
	// }

	if statusSelesaiLayanan != nil {
		query = query.Where("status_selesai_layanan = ?", *statusSelesaiLayanan)
	}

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

	err = query.Order("created_at ASC").Find(&pasienRawatInap).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range pasienRawatInap {
		billingResp, err := s.simrs.GetBillingStatus(pasienRawatInap[i].NoRegistrasi)
		if err != nil {
			log.Printf("Error getting billing status for %s: %v", pasienRawatInap[i].NoRegistrasi, err)
			continue
		}

		if len(billingResp.Data) > 0 {
			if billingResp.Data[0].KirimKasir != "" {
				pasienRawatInap[i].StatusBilling = "lengkap"
			} else {
				pasienRawatInap[i].StatusBilling = "belum lengkap"
			}
		} else {
			pasienRawatInap[i].StatusBilling = "belum lengkap"
		}
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) BukaLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(map[string]interface{}{
			"status_selesai_layanan": false,
			"status_layanan":         "proses",
		})

	if result.Error != nil {
		return fmt.Errorf("gagal membuka layanan: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return s.SendStatus(noRegistrasi)
}

func (s *pasienRawatInapService) BatalLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	response, err := s.simrs.BatalPendaftaranRawatInap(noRegistrasi)
	if err != nil {
		return fmt.Errorf("gagal membatalkan pendaftaran: %v", err)
	}

	if response == nil {
		return fmt.Errorf("response dari SIMRS kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(map[string]interface{}{
			"status_layanan":         "batal",
			"status_selesai_layanan": false,
		})

	if result.Error != nil {
		return fmt.Errorf("gagal membatalkan layanan: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return s.SendStatus(noRegistrasi)
}

func (s *pasienRawatInapService) SelesaiLayanan(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	// Cek apakah waktu_selesai_layanan sudah ada
	if pasien.WaktuSelesaiLayanan == "" || pasien.WaktuSelesaiLayanan == "0001-01-01 00:00:00" {
		return fmt.Errorf("tidak dapat menyelesaikan layanan dari sini karena belum pernah selesai layanan, ini untuk yang sudah pernah selesai layanan")
	}

	updates := map[string]interface{}{
		"status_selesai_layanan": true,
		"status_layanan":         "selesai",
	}

	result := s.db.Model(&PasienRawatInap{}).
		Where("no_registrasi = ?", noRegistrasi).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	log.Printf("[INFO] Berhasil menyelesaikan layanan untuk no_registrasi %s", noRegistrasi)
	return nil
}

func (s *pasienRawatInapService) GetByNoReferensi(noReferensi string) (*PasienRawatInap, error) {
	if noReferensi == "" {
		return nil, fmt.Errorf("no_referensi tidak boleh kosong")
	}

	var pasien PasienRawatInap
	err := s.db.Model(&PasienRawatInap{}).
		Where("no_referensi = ?", noReferensi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_referensi %s tidak ditemukan", noReferensi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}
