package pasienkonsul

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKonsulService interface {
	CreatePasienKonsul(input *PasienKonsulCreate) (*PasienKonsul, error)
	GetListPasienKonsulPengirim(params ListPasienKonsulParams) ([]PasienKonsul, int64, error)
	GetListPasienKonsulPenerima(params ListPasienKonsulParams) ([]PasienKonsul, int64, error)
	UpdatePasienKonsulResponse(input *PasienKonsulResponse) (*PasienKonsul, error)
	UpdatePasienKonsulPengirim(input *PasienKonsulUpdate) (*PasienKonsul, error)
	SendPasienKonsul(id string) error
	DeletePasienKonsul(id string) error
	UpdateStatusSelesaiLayanan(id string) error
	GetPasienKonsulById(id string) (*PasienKonsul, error)
	GetPasienKonsulByNoRegistrasi(noRegistrasi string) (*PasienKonsul, error)
	SendStatus(id string) error
	GetPasienKonsulByID(id string) (*PasienKonsul, error)
	BatalkanKonsul(input *PasienKonsulBatalkan) (*PasienKonsul, error)
}

type ListPasienKonsulParams struct {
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

type pasienKonsulService struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewPasienKonsulService(database *gorm.DB, nc *nats.Conn) PasienKonsulService {
	return &pasienKonsulService{
		database: database,
		nc:       nc,
	}
}

func (s *pasienKonsulService) CreatePasienKonsul(input *PasienKonsulCreate) (*PasienKonsul, error) {
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if input.KategoriPasien == "" {
		return nil, fmt.Errorf("kategori_pasien tidak boleh kosong")
	}

	if input.KdUnitLayananTujuan == 0 {
		return nil, fmt.Errorf("kd_instalasi_tujuan tidak boleh kosong")
	}

	if input.KdDokterTujuan == 0 {
		return nil, fmt.Errorf("kd_dokter_tujuan tidak boleh kosong")
	}

	var existingKonsul PasienKonsul
	if err := s.database.Table("erm.pasien_konsul").
		Where("no_registrasi = ? AND kd_dokter_tujuan = ? AND kd_dokter_bpjs_tujuan = ?",
			input.NoRegistrasi, input.KdDokterTujuan, input.KdDokterBpjsTujuan).
		First(&existingKonsul).Error; err == nil {
		return nil, fmt.Errorf("konsul dengan dokter %s sudah ada untuk pasien %s dengan nomor registrasi %s", input.DokterTujuan, existingKonsul.NamaPasien, input.NoRegistrasi)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("gagal memeriksa duplikasi konsul: %v", err)
	}

	var tableName string
	kategori := strings.ToLower(input.KategoriPasien)
	var pasienData Pasien

	var KdInstalasi int

	switch kategori {
	case "rawat jalan":
		tableName = "erm.pasien_rawat_jalan"
		KdInstalasi = 1
	case "rawat inap":
		tableName = "erm.pasien_rawat_inap"
		KdInstalasi = 2
	case "igd":
		tableName = "erm.pasien_igd"
		KdInstalasi = 3
	case "radioterapi":
		tableName = "erm.pasien_radioterapi"
		KdInstalasi = 51
	case "kemoterapi":
		tableName = "erm.pasien_kemoterapi"
		KdInstalasi = 57
	case "hemodialisa":
		tableName = "erm.pasien_hemodialisa"
		KdInstalasi = 32
	case "rehab medik":
		tableName = "erm.pasien_rehabilitasi_medis"
		KdInstalasi = 4
	default:
		return nil, fmt.Errorf("kategori pasien tidak valid: %s kategori harus rawat jalan, rawat inap, igd, radioterapi, kemoterapi, hemodialisa atau rebah medik", input.KategoriPasien)
	}

	if err := s.database.Table(tableName).
		Where("no_registrasi = ?", input.NoRegistrasi).
		First(&pasienData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien dengan no_registrasi %s tidak ditemukan di %s", input.NoRegistrasi, tableName)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien: %v", err)
	}

	now := time.Now()
	pasienKonsul := PasienKonsul{
		ID:                   now.Format("20060102150405"),
		NoRegistrasi:         input.NoRegistrasi,
		Diagnosa:             input.Diagnosa,
		KategoriPasien:       input.KategoriPasien,
		NoRm:                 pasienData.NoRm,
		NamaPasien:           pasienData.NamaPasien,
		JenisKelamin:         pasienData.JenisKelamin,
		TanggalLahir:         pasienData.TanggalLahir,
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
		KdInstalasi:          KdInstalasi,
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
		KeteranganRequest:    input.KeteranganRequest,
		NoAntrian:            pasienData.NoAntrian,
		StatusKedatangan:     false,
		StatusSelesaiLayanan: false,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.database.Table("erm.pasien_konsul").Create(&pasienKonsul).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data pasien konsul: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) GetListPasienKonsulPengirim(params ListPasienKonsulParams) ([]PasienKonsul, int64, error) {
	var pasienKonsuls []PasienKonsul
	var total int64

	query := s.database.Table("erm.pasien_konsul").
		Select(`
	pasien_konsul.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_konsul.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_konsul.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_konsul.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_konsul.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_konsul.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_konsul.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_konsul.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_konsul.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_konsul.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_konsul.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_konsul.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_konsul.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_konsul.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_konsul.no_registrasi)
	) as koding
`)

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

	var filterKdUnitLayanan []int
	if len(params.KdUnitLayanan) > 0 {
		filterKdUnitLayanan = params.KdUnitLayanan
		query = query.Where("kd_unit_layanan IN ?", filterKdUnitLayanan)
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

	query = query.Where("status_konsul != ?", "batal")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(params.Limit).Offset(params.Offset).
		Order("id DESC").
		Find(&pasienKonsuls).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pasienKonsuls, total, nil
}

func (s *pasienKonsulService) GetListPasienKonsulPenerima(params ListPasienKonsulParams) ([]PasienKonsul, int64, error) {
	var pasienKonsuls []PasienKonsul
	var total int64

	if len(params.KdUnitLayananTujuan) == 0 {
		return nil, 0, fmt.Errorf("parameter kd_unit_layanan_tujuan harus diisi")
	}

	query := s.database.Table("erm.pasien_konsul").
		Select(`
	pasien_konsul.*,
	(SELECT COUNT(*) FROM erm.cppt WHERE cppt.no_registrasi = pasien_konsul.no_registrasi) as cppt,
	(SELECT COUNT(*) FROM erm.order_radiologi WHERE order_radiologi.no_registrasi = pasien_konsul.no_registrasi) as order_radiologi,
	(SELECT COUNT(*) FROM erm.order_lab WHERE order_lab.no_registrasi = pasien_konsul.no_registrasi) as order_lab,
	(SELECT COUNT(*) FROM erm.order_obat WHERE order_obat.no_registrasi = pasien_konsul.no_registrasi) as order_obat,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder WHERE diagnosa_sekunder.noregistrasi = pasien_konsul.no_registrasi) as diagnosa_dokter,
	(SELECT COUNT(*) FROM erm.diagnosa_sekunder_perawat WHERE diagnosa_sekunder_perawat.noregistrasi = pasien_konsul.no_registrasi) as diagnosa_perawat,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter WHERE tindakan_cppt_dokter.noregistrasi = pasien_konsul.no_registrasi) as tindakan_cppt_dokter,
	(SELECT COUNT(*) FROM erm.tindakan_cppt_perawat WHERE tindakan_cppt_perawat.noregistrasi = pasien_konsul.no_registrasi) as tindakan_cppt_perawat,
	(SELECT COUNT(*) FROM erm.order_bhp WHERE order_bhp.no_registrasi = pasien_konsul.no_registrasi) as order_bhp,
	(SELECT COUNT(*) FROM erm.order_amhp WHERE order_amhp.no_registrasi = pasien_konsul.no_registrasi) as order_amhp,
	(SELECT COUNT(*) FROM erm.tindakan WHERE tindakan.no_registrasi = pasien_konsul.no_registrasi) as tindakan,
	(SELECT COUNT(*) FROM erm.asesmen_awal_medis WHERE asesmen_awal_medis.no_registrasi = pasien_konsul.no_registrasi) as asesmen_awal_medis,
	GREATEST(
		(SELECT COUNT(*) FROM erm.tindakan_cppt_dokter_rekam_medik WHERE tindakan_cppt_dokter_rekam_medik.no_registrasi = pasien_konsul.no_registrasi),
		(SELECT COUNT(*) FROM erm.diagnosa_sekunder_rekam_medik WHERE diagnosa_sekunder_rekam_medik.no_registrasi = pasien_konsul.no_registrasi)
	) as koding
`).
		Where("status_selesai_layanan = ?", false).
		Where("status_konsul IN (?)", []string{"terkirim", "selesai"}).
		Where("status_konsul != ?", "batal")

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

	if params.KdDokterBpjsTujuan != "" {
		query = query.Where("kd_dokter_bpjs_tujuan = ?", params.KdDokterBpjsTujuan)
	}

	if len(params.KdUnitLayananTujuan) > 0 {
		query = query.Where("kd_unit_layanan_tujuan IN ?", params.KdUnitLayananTujuan)
	}

	if params.KdUnitBpjs != "" {
		query = query.Where("kd_unit_bpjs_tujuan = ?", params.KdUnitBpjs)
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
		Find(&pasienKonsuls).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pasienKonsuls, total, nil
}

func (s *pasienKonsulService) UpdatePasienKonsulResponse(input *PasienKonsulResponse) (*PasienKonsul, error) {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", input.ID).
		First(&pasienKonsul).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien konsul dengan id %d tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien konsul: %v", err)
	}

	pasienKonsul.KeteranganResponse = input.KeteranganResponse
	pasienKonsul.StatusKonsul = "selesai"
	pasienKonsul.UpdatedAt = time.Now()
	pasienKonsul.TanggalJawabanKonsul = time.Now().Format("02-01-2006 15:04:05")

	if err := s.database.Table("erm.pasien_konsul").Save(&pasienKonsul).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui keterangan_response: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) UpdatePasienKonsulPengirim(input *PasienKonsulUpdate) (*PasienKonsul, error) {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", input.ID).
		First(&pasienKonsul).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien konsul dengan id %d tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien konsul: %v", err)
	}

	pasienKonsul.NoRegistrasi = input.NoRegistrasi
	pasienKonsul.Diagnosa = input.Diagnosa
	pasienKonsul.KategoriPasien = input.KategoriPasien
	pasienKonsul.KdInstalasiTujuan = input.KdInstalasiTujuan
	pasienKonsul.NamaInstalasiTujuan = input.NamaInstalasiTujuan
	pasienKonsul.KdUnitBpjsTujuan = input.KdUnitBpjsTujuan
	pasienKonsul.KdUnitLayananTujuan = input.KdUnitLayananTujuan
	pasienKonsul.UnitLayananTujuan = input.UnitLayananTujuan
	pasienKonsul.KdDokterTujuan = input.KdDokterTujuan
	pasienKonsul.KdDokterBpjsTujuan = input.KdDokterBpjsTujuan
	pasienKonsul.DokterTujuan = input.DokterTujuan
	pasienKonsul.KeteranganRequest = input.KeteranganRequest

	if err := s.database.Table("erm.pasien_konsul").Save(&pasienKonsul).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data pasien konsul: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) SendPasienKonsul(id string) error {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data konsul dengan id %d tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data konsul: %v", err)
	}

	payload := map[string]interface{}{
		"id":                     pasienKonsul.ID,
		"no_registrasi":          pasienKonsul.NoRegistrasi,
		"diagnosa":               pasienKonsul.Diagnosa,
		"kategori_pasien":        pasienKonsul.KategoriPasien,
		"no_rm":                  pasienKonsul.NoRm,
		"nama_pasien":            pasienKonsul.NamaPasien,
		"tanggal_lahir":          pasienKonsul.TanggalLahir,
		"jenis_kelamin":          pasienKonsul.JenisKelamin,
		"standar_pelayanan":      pasienKonsul.StandarPelayanan,
		"kelas":                  pasienKonsul.Kelas,
		"cara_bayar":             pasienKonsul.CaraBayar,
		"no_sep":                 pasienKonsul.NoSep,
		"no_peserta_bpjs":        pasienKonsul.NoPesertaBpjs,
		"tanggal_registrasi":     pasienKonsul.TanggalRegistrasi,
		"jam_masuk":              pasienKonsul.JamMasuk,
		"kd_instalasi":           pasienKonsul.KdInstalasi,
		"kd_gedung":              pasienKonsul.KdGedung,
		"gedung":                 pasienKonsul.Gedung,
		"kd_ruangan":             pasienKonsul.KdRuangan,
		"ruangan":                pasienKonsul.Ruangan,
		"kd_kategori_kamar":      pasienKonsul.KdKategoriKamar,
		"kategori_kamar":         pasienKonsul.KategoriKamar,
		"kd_kamar":               pasienKonsul.KdKamar,
		"kamar":                  pasienKonsul.Kamar,
		"kd_bed":                 pasienKonsul.KdBed,
		"bed":                    pasienKonsul.Bed,
		"nama_instalasi":         pasienKonsul.NamaInstalasi,
		"kd_unit_layanan":        pasienKonsul.KdUnitLayanan,
		"unit_layanan":           pasienKonsul.UnitLayanan,
		"kd_dokter":              pasienKonsul.KdDokter,
		"kd_dokter_bpjs":         pasienKonsul.KdDokterBpjs,
		"dokter":                 pasienKonsul.Dokter,
		"kd_instalasi_tujuan":    pasienKonsul.KdInstalasiTujuan,
		"nama_instalasi_tujuan":  pasienKonsul.NamaInstalasiTujuan,
		"kd_unit_layanan_tujuan": pasienKonsul.KdUnitLayananTujuan,
		"unit_layanan_tujuan":    pasienKonsul.UnitLayananTujuan,
		"kd_dokter_tujuan":       pasienKonsul.KdDokterTujuan,
		"kd_dokter_bpjs_tujuan":  pasienKonsul.KdDokterBpjsTujuan,
		"dokter_tujuan":          pasienKonsul.DokterTujuan,
		"keterangan_request":     pasienKonsul.KeteranganRequest,
		"keterangan_response":    pasienKonsul.KeteranganResponse,
		"status_kedatangan":      pasienKonsul.StatusKedatangan,
		"status_selesai_layanan": pasienKonsul.StatusSelesaiLayanan,
		"alasan_batal":           pasienKonsul.AlasanBatal,
		"status_konsul":          pasienKonsul.StatusKonsul,
		"no_antrian":             pasienKonsul.NoAntrian,
		"waktu_konsul_terkirim":  time.Now().Format("02-01-2006 15:04:05"),
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	if _, err := s.nc.Request("terima.pasien.konsul", dataJson, 500*time.Millisecond); err != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err)
	}

	updates := map[string]interface{}{
		"status_konsul":         "terkirim",
		"waktu_konsul_terkirim": time.Now().Format("02-01-2006 15:04:05"),
	}

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("gagal update status konsul: %v", err)
	}

	return nil
}

func (s *pasienKonsulService) DeletePasienKonsul(id string) error {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data konsul dengan id %d tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data konsul: %v", err)
	}

	if pasienKonsul.StatusKonsul == "terkirim" {
		return fmt.Errorf("tidak dapat menghapus data konsul yang sudah terkirim")
	}

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		Delete(&PasienKonsul{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data konsul: %v", err)
	}

	return nil
}

func (s *pasienKonsulService) UpdateStatusSelesaiLayanan(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	result := s.database.Model(&PasienKonsul{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status_selesai_layanan": true,
			"waktu_selesai_layanan":  time.Now().Format("2006-01-02 15:04:05"),
		})

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("data konsul dengan id %s tidak ditemukan", id)
	}

	return nil
}

func (s *pasienKonsulService) GetPasienKonsulById(id string) (*PasienKonsul, error) {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data konsul dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data konsul: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) GetPasienKonsulByNoRegistrasi(noRegistrasi string) (*PasienKonsul, error) {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data konsul dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data konsul: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) SendStatus(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var pasienKonsul PasienKonsul
	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		First(&pasienKonsul).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien konsul: %v", err)
	}

	payload := PasienKonsulStatus{
		NoRegistrasi:         pasienKonsul.NoRegistrasi,
		StatusSelesaiLayanan: pasienKonsul.StatusSelesaiLayanan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	_, err = s.nc.Request("konsul.status", dataJson, 500*time.Millisecond)
	if err != nil {
		return fmt.Errorf("gagal mengirim status ke konsul.status: %v", err)
	}

	return nil
}

func (s *pasienKonsulService) GetPasienKonsulByID(id string) (*PasienKonsul, error) {
	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", id).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data konsul dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data konsul: %v", err)
	}

	return &pasienKonsul, nil
}

func (s *pasienKonsulService) BatalkanKonsul(input *PasienKonsulBatalkan) (*PasienKonsul, error) {
	if input.ID == "" {
		return nil, fmt.Errorf("id tidak boleh kosong")
	}

	if input.AlasanBatal == "" {
		return nil, fmt.Errorf("alasan batal tidak boleh kosong")
	}

	var pasienKonsul PasienKonsul

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", input.ID).
		First(&pasienKonsul).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data konsul dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data konsul: %v", err)
	}

	updates := map[string]interface{}{
		"status_konsul": "batal",
		"alasan_batal":  input.AlasanBatal,
	}

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", input.ID).
		Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("gagal membatalkan konsul: %v", err)
	}

	if err := s.database.Table("erm.pasien_konsul").
		Where("id = ?", input.ID).
		First(&pasienKonsul).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data konsul yang sudah diupdate: %v", err)
	}

	return &pasienKonsul, nil
}
