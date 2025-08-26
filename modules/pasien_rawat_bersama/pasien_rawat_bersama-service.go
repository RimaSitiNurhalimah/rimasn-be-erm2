package pasienrawatbersama

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatBersamaService interface {
	CreatePasienRawatBersama(input *PasienRawatBersamaCreate) (*PasienRawatBersama, error)
	GetListPasienRawatBersamaPengirim(params ListPasienRawatBersamaParams) ([]PasienRawatBersama, int64, error)
	GetListPasienRawatBersamaPenerima(params ListPasienRawatBersamaParams) ([]PasienRawatBersama, int64, error)
	KirimPasienRawatBersama(id string) error
	UpdatePasienRawatBersamaPengirim(input *PasienRawatBersamaUpdate) (*PasienRawatBersama, error)
	DeletePasienRawatBersama(id string) error
	UpdateStatusSelesaiLayanan(id string) error
	GetPasienRawatBersamaById(id string) (*PasienRawatBersama, error)
	GetPasienRawatBersamaByNoRegistrasi(noRegistrasi string) (*PasienRawatBersama, error)
	SendPasienRawatBersama(id string) error
	SendAllData(id string) error
}

type ListPasienRawatBersamaParams struct {
	NoRegistrasi        string
	TanggalRegistrasi   string
	KdInstalasi         int
	KdUnitLayanan       []int
	KdDokter            int
	KdDokterBpjs        string
	KdUnitBpjs          string
	KdUnitBpjsTujuan    string
	KdUnitLayananTujuan []int
	KdInstalasiTujuan   int
	KdDokterTujuan      int
	KdDokterBpjsTujuan  string
	KdRuangan           int
	Limit               int
	Offset              int
	Page                int
	Search              string
	TanggalAwal         string
	TanggalAkhir        string
}

type pasienRawatBersamaService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewPasienRawatBersamaService(database *gorm.DB, nc *nats.Conn) PasienRawatBersamaService {
	return &pasienRawatBersamaService{
		database: database,
		nc:       nc,
	}
}

func (s *pasienRawatBersamaService) CreatePasienRawatBersama(input *PasienRawatBersamaCreate) (*PasienRawatBersama, error) {
	var pasienData PasienRawatInap
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if err := s.database.Model(PasienRawatInap{}).
		Where("no_registrasi = ?", input.NoRegistrasi).
		First(&pasienData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien dengan no_registrasi %s tidak ditemukan di pasien_rawat_inap", input.NoRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien: %v", err)
	}

	now := time.Now()
	pasienRawatBersama := PasienRawatBersama{
		ID:                   now.Format("20060102150405"),
		NoRegistrasi:         input.NoRegistrasi,
		Diagnosa:             input.Diagnosa,
		NoRm:                 pasienData.NoRm,
		NamaPasien:           pasienData.NamaPasien,
		JenisKelamin:         pasienData.JenisKelamin,
		StandarPelayanan:     pasienData.StandarPelayanan,
		Kelas:                pasienData.Kelas,
		CaraBayar:            pasienData.CaraBayar,
		NoSep:                pasienData.NoSep,
		FotoUrlPasien:        pasienData.FotoUrlPasien,
		FotoUrlIdentitas:     pasienData.FotoUrlIdentitas,
		FotoPasien:           pasienData.FotoPasien,
		FotoIdentitas:        pasienData.FotoIdentitas,
		NoPesertaBpjs:        pasienData.NoPesertaBpjs,
		TanggalRegistrasi:    pasienData.TanggalRegistrasi,
		JamMasuk:             pasienData.JamMasuk,
		NoReferensi:          pasienData.NoReferensi,
		Referensi:            pasienData.Referensi,
		KdGedung:             pasienData.KdGedung,
		Gedung:               pasienData.Gedung,
		KdRuangan:            pasienData.KdRuangan,
		Ruangan:              pasienData.Ruangan,
		KdKategoriKamar:      pasienData.KdKategoriKamar,
		KategoriKamar:        pasienData.KategoriKamar,
		KdKamar:              pasienData.KdKamar,
		Kamar:                pasienData.Kamar,
		KdBed:                pasienData.KdBed,
		Bed:                  pasienData.Bed,
		KdInstalasi:          pasienData.KdInstalasi,
		NamaInstalasi:        pasienData.NamaInstalasi,
		KdUnitBpjs:           pasienData.KdUnitBpjs,
		KdUnitLayanan:        pasienData.KdUnitLayanan,
		UnitLayanan:          pasienData.UnitLayanan,
		KdDokter:             pasienData.KdDokter,
		KdDokterBpjs:         pasienData.KdDokterBpjs,
		Dokter:               pasienData.Dokter,
		KdInstalasiTujuan:    input.KdInstalasiTujuan,
		NamaInstalasiTujuan:  input.NamaInstalasiTujuan,
		KdUnitBpjsTujuan:     input.KdUnitBpjsTujuan,
		KdUnitLayananTujuan:  input.KdUnitLayananTujuan,
		UnitLayananTujuan:    input.UnitLayananTujuan,
		KdDokterTujuan:       input.KdDokterTujuan,
		KdDokterBpjsTujuan:   input.KdDokterBpjsTujuan,
		DokterTujuan:         input.DokterTujuan,
		Keterangan:           input.Keterangan,
		StatusSelesaiLayanan: false,
	}

	if err := s.database.Table("erm.pasien_rawat_bersama").Create(&pasienRawatBersama).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data pasien rawat bersama: %v", err)
	}

	return &pasienRawatBersama, nil
}

func (s *pasienRawatBersamaService) GetListPasienRawatBersamaPengirim(params ListPasienRawatBersamaParams) ([]PasienRawatBersama, int64, error) {
	var pasienRawatBersamas []PasienRawatBersama
	var total int64

	query := s.database.Table("erm.pasien_rawat_bersama").
		Select(`
		pasien_rawat_bersama.*,
		(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_bersama.no_registrasi) as cppt,
		(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_radiologi,
		(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_lab,
		(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_obat,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_bersama.no_registrasi) as diagnosa_dokter,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_bersama.no_registrasi) as diagnosa_perawat,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_bersama.no_registrasi) as tindakan_cppt_dokter,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_bersama.no_registrasi) as tindakan_cppt_perawat,
		(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_bhp,
		(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_amhp,
		(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_bersama.no_registrasi) as tindakan,
		(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_bersama.no_registrasi) as asesmen_awal_medis,
		GREATEST(
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_bersama.no_registrasi),
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_bersama.no_registrasi)
		) as koding
		`).
		Where("status_selesai_layanan = ?", false)

	if params.NoRegistrasi != "" {
		query = query.Where("no_registrasi = ?", params.NoRegistrasi)
	}

	if params.TanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", params.TanggalRegistrasi)
	} else if params.TanggalAwal != "" || params.TanggalAkhir != "" {
		if params.TanggalAwal == "" || params.TanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			params.TanggalAwal, params.TanggalAkhir)
	}

	if params.KdInstalasi != 0 {
		query = query.Where("kd_instalasi = ?", params.KdInstalasi)
	}

	if len(params.KdUnitLayanan) > 0 {
		query = query.Where("kd_unit_layanan IN ?", params.KdUnitLayanan)
	}

	if params.KdDokter != 0 {
		query = query.Where("kd_dokter = ?", params.KdDokter)
	}

	if params.KdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs = ?", params.KdDokterBpjs)
	}

	if params.KdUnitBpjs != "" {
		query = query.Where("kd_unit_bpjs = ?", params.KdUnitBpjs)
	}

	if params.KdRuangan != 0 {
		query = query.Where("kd_ruangan = ?", params.KdRuangan)
	}

	if params.Search != "" {
		query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(params.Limit).Offset(params.Offset).
		Order("id DESC").
		Find(&pasienRawatBersamas).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pasienRawatBersamas, total, nil
}

func (s *pasienRawatBersamaService) GetListPasienRawatBersamaPenerima(params ListPasienRawatBersamaParams) ([]PasienRawatBersama, int64, error) {
	var pasienRawatBersamas []PasienRawatBersama
	var total int64

	if len(params.KdUnitLayananTujuan) == 0 {
		return nil, 0, fmt.Errorf("parameter kd_unit_layanan_tujuan harus diisi")
	}

	query := s.database.Table("erm.pasien_rawat_bersama").
		Select(`
		pasien_rawat_bersama.*,
		(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_rawat_bersama.no_registrasi) as cppt,
		(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_radiologi,
		(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_lab,
		(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_obat,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_rawat_bersama.no_registrasi) as diagnosa_dokter,
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_rawat_bersama.no_registrasi) as diagnosa_perawat,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_rawat_bersama.no_registrasi) as tindakan_cppt_dokter,
		(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_rawat_bersama.no_registrasi) as tindakan_cppt_perawat,
		(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_bhp,
		(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_rawat_bersama.no_registrasi) as order_amhp,
		(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_rawat_bersama.no_registrasi) as tindakan,
		(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_rawat_bersama.no_registrasi) as asesmen_awal_medis,
		GREATEST(
			(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_rawat_bersama.no_registrasi),
			(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_rawat_bersama.no_registrasi)
		) as koding
		`).
		Where("status_selesai_layanan = ?", false).
		Where("status_invite IN (?)", []string{"terkirim", "selesai"})

	if params.NoRegistrasi != "" {
		query = query.Where("no_registrasi = ?", params.NoRegistrasi)
	}

	if params.TanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", params.TanggalRegistrasi)
	} else if params.TanggalAwal != "" || params.TanggalAkhir != "" {
		if params.TanggalAwal == "" || params.TanggalAkhir == "" {
			return nil, 0, fmt.Errorf("tanggal_awal dan tanggal_akhir harus diisi keduanya")
		}

		query = query.Where("TO_DATE(tanggal_registrasi, 'DD-MM-YYYY') BETWEEN TO_DATE(?, 'DD-MM-YYYY') AND TO_DATE(?, 'DD-MM-YYYY')",
			params.TanggalAwal, params.TanggalAkhir)
	}

	if params.KdInstalasi != 0 {
		query = query.Where("kd_instalasi_tujuan = ?", params.KdInstalasi)
	}

	query = query.Where("kd_unit_layanan_tujuan IN ?", params.KdUnitLayananTujuan)

	if params.KdDokterBpjs != "" {
		query = query.Where("kd_dokter_bpjs_tujuan = ?", params.KdDokterBpjs)
	}

	if params.KdUnitBpjs != "" {
		query = query.Where("kd_unit_bpjs_tujuan = ?", params.KdUnitBpjs)
	}

	if params.KdRuangan != 0 {
		query = query.Where("kd_ruangan_tujuan = ?", params.KdRuangan)
	}

	if params.Search != "" {
		query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(params.Limit).Offset(params.Offset).
		Order("id DESC").
		Find(&pasienRawatBersamas).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pasienRawatBersamas, total, nil
}

func (s *pasienRawatBersamaService) KirimPasienRawatBersama(id string) error {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		First(&pasienRawatBersama).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data pasien rawat bersama dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mengambil data pasien rawat bersama: %v", err)
	}

	if pasienRawatBersama.StatusInvite == "terkirim" {
		return fmt.Errorf("data pasien rawat bersama dengan id %s sudah terkirim", id)
	}

	pasienRawatBersama.StatusInvite = "terkirim"
	pasienRawatBersama.WaktuInviteTerkirim = time.Now().Format("2006-01-02 15:04:05")

	if err := s.database.Table("erm.pasien_rawat_bersama").Save(&pasienRawatBersama).Error; err != nil {
		return fmt.Errorf("gagal memperbarui status_invite: %v", err)
	}

	// if err := s.SendAllData(id); err != nil {
	// 	fmt.Printf("[WARN] Gagal mengirim status melalui NATS: %v\n", err)
	// }

	return nil
}

func (s *pasienRawatBersamaService) UpdatePasienRawatBersamaPengirim(input *PasienRawatBersamaUpdate) (*PasienRawatBersama, error) {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", input.ID).
		First(&pasienRawatBersama).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien rawat bersama dengan id %d tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien rawat bersama: %v", err)
	}

	pasienRawatBersama.NoRegistrasi = input.NoRegistrasi
	pasienRawatBersama.Diagnosa = input.Diagnosa
	pasienRawatBersama.KdInstalasiTujuan = input.KdInstalasiTujuan
	pasienRawatBersama.NamaInstalasiTujuan = input.NamaInstalasiTujuan
	pasienRawatBersama.KdUnitBpjsTujuan = input.KdUnitBpjsTujuan
	pasienRawatBersama.KdUnitLayananTujuan = input.KdUnitLayananTujuan
	pasienRawatBersama.UnitLayananTujuan = input.UnitLayananTujuan
	pasienRawatBersama.KdDokterTujuan = input.KdDokterTujuan
	pasienRawatBersama.KdDokterBpjsTujuan = input.KdDokterBpjsTujuan
	pasienRawatBersama.DokterTujuan = input.DokterTujuan
	pasienRawatBersama.Keterangan = input.Keterangan

	if err := s.database.Table("erm.pasien_rawat_bersama").Save(&pasienRawatBersama).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data pasien rawat bersama: %v", err)
	}

	return &pasienRawatBersama, nil
}

func (s *pasienRawatBersamaService) SendPasienRawatBersama(id string) error {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		First(&pasienRawatBersama).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data rawat bersama dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data rawat bersama: %v", err)
	}

	if pasienRawatBersama.StatusInvite == "terkirim" {
		return fmt.Errorf("data rawat bersama sudah terkirim sebelumnya")
	}

	// Update status
	updates := map[string]interface{}{
		"status_invite":         "terkirim",
		"waktu_invite_terkirim": time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("gagal mengupdate status rawat bersama: %v", err)
	}

	// if err := s.SendAllData(id); err != nil {
	// 	fmt.Printf("[WARN] Gagal mengirim status melalui NATS: %v\n", err)
	// }

	return nil
}

func (s *pasienRawatBersamaService) DeletePasienRawatBersama(id string) error {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		First(&pasienRawatBersama).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data rawat bersama dengan id %d tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data rawat bersama: %v", err)
	}

	if pasienRawatBersama.StatusInvite == "terkirim" {
		return fmt.Errorf("tidak dapat menghapus data rawat bersama yang sudah terkirim")
	}

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		Delete(&PasienRawatBersama{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data rawat bersama: %v", err)
	}

	return nil
}

func (s *pasienRawatBersamaService) UpdateStatusSelesaiLayanan(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	result := s.database.Model(&PasienRawatBersama{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status_selesai_layanan": true,
			"waktu_selesai_layanan":  time.Now().Format("2006-01-02 15:04:05"),
		})

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("data rawat bersama dengan id %s tidak ditemukan", id)
	}

	// if err := s.SendAllData(id); err != nil {
	// 	fmt.Printf("[WARN] Gagal mengirim status melalui NATS: %v\n", err)
	// }

	return nil
}

func (s *pasienRawatBersamaService) GetPasienRawatBersamaById(id string) (*PasienRawatBersama, error) {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		First(&pasienRawatBersama).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data rawat bersama dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data rawat bersama: %v", err)
	}

	return &pasienRawatBersama, nil
}

func (s *pasienRawatBersamaService) GetPasienRawatBersamaByNoRegistrasi(noRegistrasi string) (*PasienRawatBersama, error) {
	var pasienRawatBersama PasienRawatBersama

	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasienRawatBersama).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data rawat bersama dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data rawat bersama: %v", err)
	}

	return &pasienRawatBersama, nil
}

func (s *pasienRawatBersamaService) SendAllData(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var pasienRawatBersama PasienRawatBersama
	if err := s.database.Table("erm.pasien_rawat_bersama").
		Where("id = ?", id).
		First(&pasienRawatBersama).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien rawat bersama: %v", err)
	}

	dataJson, err := json.Marshal(pasienRawatBersama)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("terima.rawat.bersama", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim data ke terima.rawat.bersama: %v", err)
	}


	return nil
}
